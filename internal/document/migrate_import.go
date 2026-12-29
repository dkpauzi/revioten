package document

// Import set dokumen lama dari Excel (I6, D-256).
//
// Satu baris berkas adalah satu set: kode customer, model, part number, lalu
// empat kolom untuk PFD, PFMEA, dan CP (nomor dengan revisi di belakangnya,
// tanggal berlaku, penyusun, approver). Setiap baris dimasukkan lewat
// enterSet, jalan yang sama dengan Enter one set, jadi aturan dan pesannya
// sama. Satu baris satu transaksi: baris yang ditolak tidak menghalangi baris
// lain. Preview menjalankan transaksi yang sama lalu membatalkannya, jadi
// laporannya sama dengan Import tanpa menyimpan apa pun. Set yang semua
// nomornya sudah punya dokumen dilewati, jadi berkas yang sama aman diunggah
// lagi. Isi baris, riwayat revisi, dan scan tidak diimpor.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/problem"
)

// SheetLegacySets adalah nama sheet di template.
const SheetLegacySets = "Sets"

// MaxSetImportBytes adalah ukuran berkas paling besar.
const MaxSetImportBytes = 5 << 20 // 5 MB

// maxSetImportRows adalah jumlah set paling banyak dalam satu berkas.
const maxSetImportRows = 500

// maxSetImportCell memotong isi sel yang sangat panjang sebelum diperiksa;
// batas sebenarnya diperiksa aturan Enter one set.
const maxSetImportCell = 1000

// Hasil satu baris import.
const (
	SetImportNew      = "new"      // masuk (Import) atau akan masuk (Preview)
	SetImportExisting = "existing" // semua dokumennya sudah ada, dilewati
	SetImportInvalid  = "invalid"  // ditolak, lihat Problems
)

// setColumns adalah judul empat kolom satu jenis dokumen.
type setColumns struct {
	key, label, number, date, prepared, approved string
}

func columnsFor(key, label string) setColumns {
	return setColumns{key: key, label: label, number: label, date: label + " effective date", prepared: label + " prepared by", approved: label + " approved by"}
}

// setDocColumns urut seperti di berkas dan seperti set dicetak.
var setDocColumns = []setColumns{
	columnsFor(numbering.KeyPFD, "PFD"),
	columnsFor(numbering.KeyPFMEA, "PFMEA"),
	columnsFor(numbering.KeyCP, "CP"),
}

// Judul kolom umum.
const (
	colCustomer = "Customer code"
	colModels   = "Models"
	colParts    = "Part numbers"
)

// setImportHeaders adalah judul kolom template, urut seperti di berkas.
var setImportHeaders = func() []string {
	out := []string{colCustomer, colModels, colParts}
	for _, c := range setDocColumns {
		out = append(out, c.number, c.date, c.prepared, c.approved)
	}
	return out
}()

// SetImportRow adalah satu baris berkas beserta hasilnya.
type SetImportRow struct {
	Row          int // nomor baris di Excel, mulai dari 2
	CustomerCode string
	Numbers      []string // nomor dokumen set ini tanpa revisi, urut PFD, PFMEA, CP
	Status       string
	Problems     []problem.Problem // Field berisi judul kolom, misalnya "PFD effective date"
}

// SetImportReport adalah laporan satu Preview atau Import.
type SetImportReport struct {
	Rows      []SetImportRow
	New       int
	Existing  int
	Invalid   int
	Committed bool
}

// errPreview membatalkan transaksi satu baris saat Preview.
var errPreview = errors.New("pratinjau: transaksi dibatalkan dengan sengaja")

// SetImportTemplate membuat berkas Excel template (E-10): sheet Sets dengan
// judul kolom dan sheet Help. Template tidak memuat baris contoh.
func (s *Service) SetImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error) {
	if err := s.authz.Authorize(ctx, actor, access.MigrateDocuments, access.Resource{}); err != nil {
		return nil, err
	}
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", SheetLegacySets); err != nil {
		return nil, err
	}
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	// Kolom tanggal bertipe teks, supaya 2025-03-10 tetap tertulis apa adanya.
	text, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return nil, err
	}
	header := make([]any, 0, len(setImportHeaders))
	for _, h := range setImportHeaders {
		header = append(header, h)
	}
	_ = f.SetSheetRow(SheetLegacySets, "A1", &header)
	for i, h := range setImportHeaders {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(SheetLegacySets, col, col, float64(max(14, len(h)+2)))
		if strings.HasSuffix(h, " effective date") {
			_ = f.SetColStyle(SheetLegacySets, col, text)
		}
	}
	last, _ := excelize.CoordinatesToCellName(len(setImportHeaders), 1)
	_ = f.SetCellStyle(SheetLegacySets, "A1", last, bold)

	if _, err := f.NewSheet("Help"); err != nil {
		return nil, err
	}
	help := [][]any{
		{"Column", "What to fill in"},
		{"One row", "One set of legacy documents: the PFD, PFMEA, and CP that belong together. Fill in only the documents the set has."},
		{colCustomer, "Required. The current or an old code of the customer, for example AB."},
		{colModels, "Required. The names of the models of the set, separated by commas, as in Master data, Models."},
		{colParts, "Optional. Part numbers of those models, separated by commas."},
		{"PFD, PFMEA, CP", "The document number with its current revision at the end, for example SH-AB-010-02. Without a revision, the initial revision in the register is used."},
		{"... effective date", "Required for each document: the effective date on the hard copy, as YYYY-MM-DD or as an Excel date."},
		{"... prepared by, ... approved by", "Required for each document: the names on the hard copy."},
		{"Again", "Sets that are already entered are skipped, so the same file can be uploaded again."},
	}
	for i, line := range help {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		_ = f.SetSheetRow("Help", cell, &line)
	}
	_ = f.SetCellStyle("Help", "A1", "B1", bold)
	_ = f.SetColWidth("Help", "A", "A", 30)
	_ = f.SetColWidth("Help", "B", "B", 110)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("menulis template set dokumen lama: %w", err)
	}
	return buf.Bytes(), nil
}

// setImport adalah keadaan satu Preview atau Import: data yang dibaca sekali
// untuk seluruh berkas.
type setImport struct {
	s         *Service
	actor     access.Actor
	commit    bool
	customers map[string]string // kode customer (juga kode lama) -> ID
	read      func(string) numbering.LegacyText
	seen      map[string]int // nomor -> baris pertama yang memuatnya
	allowed   map[string]bool
	models    map[string][]db.ListModelsRow
	parts     map[string][]db.ListPartNumbersRow
}

// ImportSets membaca berkas set dokumen lama (E-10). commit false memberi
// laporan saja (Preview) dan bisa kapan saja; commit true juga menyimpan
// baris yang benar dan hanya bisa selama Mode migrasi menyala.
func (s *Service) ImportSets(ctx context.Context, actor access.Actor, data []byte, commit bool) (SetImportReport, error) {
	if err := s.authz.Authorize(ctx, actor, access.MigrateDocuments, access.Resource{}); err != nil {
		return SetImportReport{}, err
	}
	if len(data) > MaxSetImportBytes {
		return SetImportReport{}, setFileProblem(problem.TooLong, "The file is larger than 5 MB.")
	}
	lines, err := readSetFile(data)
	if err != nil {
		return SetImportReport{}, err
	}
	if commit {
		if err := requireMigrationMode(ctx, s.q); err != nil {
			return SetImportReport{}, err
		}
	}
	customers, err := s.numbers.CustomersByCode(ctx)
	if err != nil {
		return SetImportReport{}, err
	}
	read, err := s.numbers.LegacyTextReader(ctx)
	if err != nil {
		return SetImportReport{}, err
	}
	im := &setImport{
		s: s, actor: actor, commit: commit, customers: customers, read: read,
		seen: map[string]int{}, allowed: map[string]bool{},
		models: map[string][]db.ListModelsRow{}, parts: map[string][]db.ListPartNumbersRow{},
	}
	report := SetImportReport{Committed: commit}
	for _, l := range lines {
		row, err := im.row(ctx, l)
		if err != nil {
			return SetImportReport{}, err
		}
		switch row.Status {
		case SetImportNew:
			report.New++
		case SetImportExisting:
			report.Existing++
		default:
			report.Invalid++
		}
		report.Rows = append(report.Rows, row)
	}
	return report, nil
}

// setLine adalah satu baris berkas yang tidak kosong.
type setLine struct {
	row   int               // nomor baris di Excel, mulai dari 2
	cells map[string]string // isi menurut judul kolom template
}

// row memeriksa, dan bila commit menyimpan, satu baris berkas. Error hanya
// untuk kegagalan yang bukan salah isi baris.
func (im *setImport) row(ctx context.Context, l setLine) (SetImportRow, error) {
	r := SetImportRow{Row: l.row, CustomerCode: strings.ToUpper(l.cells[colCustomer])}
	reject := func(field, code, message string) (SetImportRow, error) {
		r.Status = SetImportInvalid
		r.Problems = append(r.Problems, problem.Problem{Field: field, Code: code, Message: message})
		return r, nil
	}

	// Customer, dan hak E-10 untuk customer itu.
	if r.CustomerCode == "" {
		return reject(colCustomer, problem.Required, "Write the customer code.")
	}
	customerID, known := im.customers[r.CustomerCode]
	if !known {
		return reject(colCustomer, problem.NotAllowed, fmt.Sprintf("%s is not a customer code.", r.CustomerCode))
	}
	allowed, checked := im.allowed[customerID]
	if !checked {
		err := im.s.authz.Authorize(ctx, im.actor, access.MigrateDocuments, access.Resource{CustomerID: customerID})
		if err != nil && !errors.Is(err, access.ErrForbidden) {
			return r, err
		}
		allowed = err == nil
		im.allowed[customerID] = allowed
	}
	if !allowed {
		return reject(colCustomer, problem.NotAllowed, "You cannot enter legacy documents of this customer.")
	}

	// Dokumen set: dokumen yang keempat kolomnya kosong tidak dibuat.
	var docs []LegacySetDocument
	var texts []numbering.LegacyText
	var columns []setColumns
	for _, c := range setDocColumns {
		number, date := l.cells[c.number], excelDate(l.cells[c.date])
		prepared, approved := l.cells[c.prepared], l.cells[c.approved]
		if number == "" && date == "" && prepared == "" && approved == "" {
			continue
		}
		if number == "" {
			return reject(c.number, problem.Required, fmt.Sprintf("Write the %s number.", c.label))
		}
		text := im.read(number)
		if !text.Valid {
			return reject(c.number, problem.InvalidFormat, fmt.Sprintf("%s is not a document number. Write it with its revision at the end, for example SH-AB-010-02.", number))
		}
		if earlier, twice := im.seen[text.Number]; twice {
			return reject(c.number, problem.Taken, fmt.Sprintf("%s is also in row %d.", text.Number, earlier))
		}
		im.seen[text.Number] = l.row
		r.Numbers = append(r.Numbers, text.Number)
		docs = append(docs, LegacySetDocument{TypeKey: c.key, Number: text.Number, Revision: text.Revision, EffectiveDate: date, PreparedBy: prepared, ApprovedBy: approved})
		texts = append(texts, text)
		columns = append(columns, c)
	}
	if len(docs) == 0 {
		return reject(setDocColumns[0].number, problem.Required, "Write the number of at least one document of the set.")
	}

	// Model dan part number menurut nama, milik customer itu.
	modelIDs, p, err := im.modelIDs(ctx, customerID, r.CustomerCode, l.cells[colModels])
	if err != nil || p != nil {
		if p != nil {
			return reject(colModels, p.Code, p.Message)
		}
		return r, err
	}
	partIDs, p, err := im.partIDs(ctx, customerID, r.CustomerCode, l.cells[colParts], modelIDs)
	if err != nil || p != nil {
		if p != nil {
			return reject(colParts, p.Code, p.Message)
		}
		return r, err
	}

	// Nomor yang sudah ada di register: sudah punya dokumen, atau memberi
	// revisi awal bila revisinya tidak ditulis (D-225).
	found, err := im.s.q.FindLegacyNumbers(ctx, db.FindLegacyNumbersParams{CustomerID: customerID, Numbers: r.Numbers})
	if err != nil {
		return r, fmt.Errorf("mencari nomor lama: %w", err)
	}
	registered := map[string]db.FindLegacyNumbersRow{}
	for _, n := range found {
		registered[n.Number] = n
	}
	var withDocument []int
	for i, d := range docs {
		n, ok := registered[d.Number]
		if ok && n.HasDocument {
			withDocument = append(withDocument, i)
			continue
		}
		if !texts[i].HasRevision {
			if !ok {
				return reject(columns[i].number, problem.Required, fmt.Sprintf("Write the revision at the end of the number, for example %s-02.", d.Number))
			}
			docs[i].Revision = int(n.InitialRevision)
		}
	}
	switch {
	case len(withDocument) == len(docs):
		r.Status = SetImportExisting
		return r, nil
	case len(withDocument) > 0:
		i := withDocument[0]
		return reject(columns[i].number, problem.NotAllowed, fmt.Sprintf("%s already has a document. Leave its columns empty to enter the other documents of the set.", docs[i].Number))
	}

	// Masukkan lewat jalan Enter one set, satu transaksi untuk baris ini.
	// ASUMSI E-196: berkas tidak punya kolom format, jadi FormSetID kosong dan
	// set memakai form set customer (atau bawaan), seperti isian awal Enter one set.
	set := LegacySet{CustomerID: customerID, ModelIDs: modelIDs, PartNumberIDs: partIDs, Documents: docs}
	ordered, err := checkLegacySet(set)
	if err == nil {
		err = db.WithTx(ctx, im.s.pool, func(tx pgx.Tx) error {
			q := im.s.q.WithTx(tx)
			if im.commit {
				if err := requireMigrationMode(ctx, q); err != nil {
					return err
				}
			}
			if _, err := im.s.enterSet(ctx, q, im.actor, set, ordered); err != nil {
				return err
			}
			if !im.commit {
				return errPreview
			}
			return nil
		})
	}
	var invalid *problem.ValidationError
	switch {
	case err == nil, errors.Is(err, errPreview):
		r.Status = SetImportNew
		return r, nil
	case errors.As(err, &invalid):
		for _, p := range invalid.Problems {
			// Mode migrasi dimatikan di tengah import: hentikan seluruh berkas.
			if p.Field == "migration_mode" {
				return r, err
			}
			r.Problems = append(r.Problems, problem.Problem{Field: setField(p.Field), Code: p.Code, Message: p.Message})
		}
		r.Status = SetImportInvalid
		return r, nil
	default:
		return r, fmt.Errorf("memasukkan set baris %d: %w", l.row, err)
	}
}

// modelIDs mencari model menurut nama (dipisah koma) di antara model
// customer yang belum EOL, seperti pilihan di Enter one set. Nama dicocokkan
// persis, lalu tanpa membedakan huruf besar kecil.
func (im *setImport) modelIDs(ctx context.Context, customerID, code, cell string) ([]string, *problem.Problem, error) {
	names := splitList(cell)
	if len(names) == 0 {
		return nil, &problem.Problem{Code: problem.Required, Message: "Write at least one model."}, nil
	}
	list, ok := im.models[customerID]
	if !ok {
		var err error
		if list, err = im.s.q.ListModels(ctx, customerID); err != nil {
			return nil, nil, fmt.Errorf("membaca model: %w", err)
		}
		im.models[customerID] = list
	}
	var ids []string
	for _, name := range names {
		var match *db.ListModelsRow
		for i := range list {
			if list[i].Name == name {
				match = &list[i]
				break
			}
			if match == nil && strings.EqualFold(list[i].Name, name) {
				match = &list[i]
			}
		}
		switch {
		case match == nil:
			return nil, &problem.Problem{Code: problem.NotAllowed, Message: fmt.Sprintf("%s is not a model of %s.", name, code)}, nil
		case match.EolAt != nil:
			return nil, &problem.Problem{Code: problem.NotAllowed, Message: fmt.Sprintf("%s is marked EOL.", match.Name)}, nil
		}
		ids = append(ids, match.ID)
	}
	return uniqueIDs(ids), nil, nil
}

// partIDs mencari part number menurut teksnya (dipisah koma). Part number
// harus milik salah satu model baris itu.
func (im *setImport) partIDs(ctx context.Context, customerID, code, cell string, modelIDs []string) ([]string, *problem.Problem, error) {
	numbers := splitList(cell)
	if len(numbers) == 0 {
		return nil, nil, nil
	}
	list, ok := im.parts[customerID]
	if !ok {
		var err error
		if list, err = im.s.q.ListPartNumbers(ctx, customerID); err != nil {
			return nil, nil, fmt.Errorf("membaca part number: %w", err)
		}
		im.parts[customerID] = list
	}
	var ids []string
	for _, number := range numbers {
		var match *db.ListPartNumbersRow
		for i := range list {
			if strings.EqualFold(list[i].Number, number) && (match == nil || list[i].Number == number) {
				match = &list[i]
			}
		}
		switch {
		case match == nil:
			return nil, &problem.Problem{Code: problem.NotAllowed, Message: fmt.Sprintf("%s is not a part number of %s.", number, code)}, nil
		case !containsID(modelIDs, match.ModelID):
			return nil, &problem.Problem{Code: problem.NotAllowed, Message: fmt.Sprintf("%s belongs to the model %s, which is not in Models.", match.Number, match.ModelName)}, nil
		}
		ids = append(ids, match.ID)
	}
	return uniqueIDs(ids), nil, nil
}

// setField menerjemahkan nama field penolakan Enter one set ke judul kolom
// berkas, misalnya documents.cp.effective_date menjadi "CP effective date".
func setField(field string) string {
	switch {
	case strings.HasPrefix(field, "documents."):
		parts := strings.SplitN(field, ".", 3)
		c := setDocColumns[0]
		for _, d := range setDocColumns {
			if d.key == parts[1] {
				c = d
			}
		}
		if len(parts) < 3 {
			return c.number
		}
		switch parts[2] {
		case "effective_date":
			return c.date
		case "prepared_by":
			return c.prepared
		case "approved_by":
			return c.approved
		}
		return c.number
	case strings.HasPrefix(field, "model_ids"):
		return colModels
	case strings.HasPrefix(field, "part_number_ids"):
		return colParts
	case field == "customer_id":
		return colCustomer
	}
	return field
}

// readSetFile membaca sheet Sets (atau sheet pertama). Judul kolom dicocokkan
// tanpa membedakan huruf besar kecil, jadi urutannya bebas. Isi sel dibaca
// mentah, supaya tanggal Excel terbaca sebagai angka tanggalnya.
func readSetFile(data []byte) ([]setLine, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, setFileProblem(problem.InvalidFormat, "Choose an Excel file (.xlsx) made from the template.")
	}
	defer f.Close()
	sheet := SheetLegacySets
	if idx, _ := f.GetSheetIndex(sheet); idx < 0 {
		sheet = f.GetSheetName(0)
	}
	rows, err := f.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil || len(rows) == 0 {
		return nil, setFileProblem(problem.InvalidFormat, "The Sets sheet is empty. Use the template.")
	}
	column := map[string]int{}
	for i, h := range rows[0] {
		column[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, h := range setImportHeaders {
		if _, ok := column[strings.ToLower(h)]; !ok {
			return nil, setFileProblem(problem.InvalidFormat, fmt.Sprintf("The column %q is missing. Use the template.", h))
		}
	}
	var out []setLine
	for y, row := range rows[1:] {
		l := setLine{row: y + 2, cells: map[string]string{}}
		empty := true
		for _, h := range setImportHeaders {
			i := column[strings.ToLower(h)]
			if i >= len(row) {
				continue
			}
			text := strings.TrimSpace(row[i])
			if runes := []rune(text); len(runes) > maxSetImportCell {
				text = string(runes[:maxSetImportCell])
			}
			if text != "" {
				l.cells[h] = text
				empty = false
			}
		}
		if !empty {
			out = append(out, l)
		}
	}
	switch {
	case len(out) == 0:
		return nil, setFileProblem(problem.Required, "The file has no sets.")
	case len(out) > maxSetImportRows:
		return nil, setFileProblem(problem.TooLong, fmt.Sprintf("Import at most %d sets at a time.", maxSetImportRows))
	}
	return out, nil
}

// excelDate menulis tanggal sel Excel sebagai YYYY-MM-DD. Teks yang sudah
// YYYY-MM-DD dibiarkan; angka dibaca sebagai tanggal Excel. Selain itu teks
// dikembalikan apa adanya, lalu ditolak aturan tanggal Enter one set.
func excelDate(text string) string {
	if text == "" {
		return ""
	}
	if _, err := time.Parse(time.DateOnly, text); err == nil {
		return text
	}
	if v, err := strconv.ParseFloat(text, 64); err == nil && v >= 1 {
		if day, err := excelize.ExcelDateToTime(v, false); err == nil {
			return day.Format(time.DateOnly)
		}
	}
	return text
}

// splitList memecah isi sel menurut koma, tanpa isian kosong.
func splitList(cell string) []string {
	var out []string
	for _, part := range strings.Split(cell, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func containsID(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// setFileProblem membuat penolakan untuk seluruh berkas.
func setFileProblem(code, message string) error {
	return &problem.ValidationError{Problems: []problem.Problem{{Field: "file", Code: code, Message: message}}}
}
