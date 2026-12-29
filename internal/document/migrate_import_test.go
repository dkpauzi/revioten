package document

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/numbering"
)

// I6 · Import set dokumen lama dari Excel (D-256). Satu baris satu set,
// dengan aturan yang sama dengan Enter one set. Preview tidak menyimpan apa
// pun, Import butuh Mode migrasi, baris yang salah ditolak sendiri, dan set
// yang sudah masuk dilewati, jadi berkas yang sama aman diunggah lagi.

// setFile menulis berkas Excel import set: sheet Sets dengan judul kolom
// template, lalu satu baris per isian. Isian time.Time ditulis sebagai sel
// tanggal Excel, seperti tanggal yang diketik di Excel.
func setFile(t *testing.T, rows ...[]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", SheetLegacySets); err != nil {
		t.Fatal(err)
	}
	header := make([]any, 0, len(setImportHeaders))
	for _, h := range setImportHeaders {
		header = append(header, h)
	}
	if err := f.SetSheetRow(SheetLegacySets, "A1", &header); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(SheetLegacySets, cell, &r); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// setRow menyusun satu baris berkas: customer, model, part number, lalu
// empat kolom PFD, PFMEA, dan CP. Dokumen yang tidak diisi diberi nil.
func setRow(customer, models, parts string, pfd, pfmea, cp []any) []any {
	row := []any{customer, models, parts}
	for _, d := range [][]any{pfd, pfmea, cp} {
		if d == nil {
			d = []any{"", "", "", ""}
		}
		row = append(row, d...)
	}
	return row
}

// doc memberi empat kolom satu dokumen: nomor, tanggal berlaku, penyusun, approver.
func doc(number string, date any) []any {
	return []any{number, date, "Budi Santoso", "Siti Aminah"}
}

// rowOf mencari baris laporan menurut nomor baris Excel.
func rowOf(t *testing.T, r SetImportReport, line int) SetImportRow {
	t.Helper()
	for _, row := range r.Rows {
		if row.Row == line {
			return row
		}
	}
	t.Fatalf("baris %d tidak ada di laporan: %+v", line, r.Rows)
	return SetImportRow{}
}

// problemAt memberi "kolom:kode" masalah pertama satu baris laporan.
func problemAt(row SetImportRow) string {
	if len(row.Problems) == 0 {
		return ""
	}
	return row.Problems[0].Field + ":" + row.Problems[0].Code
}

func TestImportLegacySets(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))

	// Template: sheet Sets dengan judul kolom, dan sheet Help. Tanpa E-10 ditolak.
	data, err := f.s.SetImportTemplate(ctx, staff)
	if err != nil {
		t.Fatal(err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	header, err := book.GetRows(SheetLegacySets)
	if err != nil || len(header) != 1 || !slices.Equal(header[0], setImportHeaders) {
		t.Errorf("judul template: %v, %v", header, err)
	}
	if idx, _ := book.GetSheetIndex("Help"); idx < 0 {
		t.Error("template tanpa sheet Help")
	}
	_ = book.Close()
	if _, err := f.s.SetImportTemplate(ctx, f.viewer); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("template tanpa E-10: %v", err)
	}

	// Nomor yang sudah ada di register dengan revisi awal 4 (D-225), tanpa dokumen.
	reg, err := f.numbers.Register(ctx, f.author, numbering.NewNumber{CustomerID: f.custAB, DocumentTypeID: f.numberTypeID(t, "cp"), InitialRevision: 4, IdempotencyKey: "i6-cp"})
	if err != nil {
		t.Fatal(err)
	}
	registeredCP := reg.Numbers[0].Number

	file := setFile(t,
		// 2: satu set lengkap, revisi di belakang setiap nomor.
		setRow("AB", "K-125", "PN-1", doc("SH-AB-050-02", "2025-03-10"), doc("SF-AB-050-03", "2025-04-01"), doc("SC-AB-050-06", "2025-05-02")),
		// 3: PFD saja, model ditulis huruf kecil, tanggal sebagai sel tanggal Excel.
		setRow("ab", "k-200", "", doc("SH-AB-051-01", time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)), nil, nil),
		// 4: customer tidak dikenal.
		setRow("XX", "K-125", "", doc("SH-XX-001-00", "2025-03-10"), nil, nil),
		// 5: model tidak dikenal.
		setRow("AB", "K-999", "", doc("SH-AB-052-00", "2025-03-10"), nil, nil),
		// 6: nomor baru tanpa revisi.
		setRow("AB", "K-125", "", doc("SH-AB-053", "2025-03-10"), nil, nil),
		// 7: nomor yang sama dengan baris 2.
		setRow("AB", "K-125", "", doc("SH-AB-050-02", "2025-03-10"), nil, nil),
		// 8: tanggal dan nama CP tanpa nomor.
		setRow("AB", "K-125", "", nil, nil, doc("", "2025-03-10")),
		// 9: baris kosong dilewati tanpa laporan.
		setRow("", "", "", nil, nil, nil),
		// 10: nomor terdaftar tanpa akhiran: revisi dari register.
		setRow("AB", "K-125", "", nil, nil, doc(registeredCP, "2025-07-01")),
		// 11: tanggal tidak sah, ditolak dengan pesan yang sama dengan Enter one set.
		setRow("AB", "K-125", "", doc("SH-AB-054-00", "10/03/2025"), nil, nil),
		// 12: part number bukan milik model yang ditulis.
		setRow("AB", "K-200", "PN-1", doc("SH-AB-055-00", "2025-03-10"), nil, nil),
	)

	// Preview tanpa Mode migrasi: laporan lengkap, tidak ada yang tersimpan.
	f.migrationMode(t, false)
	report, err := f.s.ImportSets(ctx, staff, file, false)
	if err != nil {
		t.Fatal(err)
	}
	wantInvalid := map[int]string{
		4:  "Customer code:not_allowed",
		5:  "Models:not_allowed",
		6:  "PFD:required",
		7:  "PFD:taken",
		8:  "CP:required",
		11: "PFD effective date:invalid_format",
		12: "Part numbers:not_allowed",
	}
	for line, want := range wantInvalid {
		if row := rowOf(t, report, line); row.Status != SetImportInvalid || problemAt(row) != want {
			t.Errorf("baris %d: %s %v; ingin invalid %s", line, row.Status, row.Problems, want)
		}
	}
	for _, line := range []int{2, 3, 10} {
		if row := rowOf(t, report, line); row.Status != SetImportNew || len(row.Problems) != 0 {
			t.Errorf("baris %d: %s %v; ingin new", line, row.Status, row.Problems)
		}
	}
	if row := rowOf(t, report, 2); !slices.Equal(row.Numbers, []string{"SH-AB-050", "SF-AB-050", "SC-AB-050"}) || row.CustomerCode != "AB" {
		t.Errorf("nomor baris 2: %+v", row)
	}
	if len(report.Rows) != 10 || report.New != 3 || report.Invalid != 7 || report.Existing != 0 || report.Committed {
		t.Errorf("ringkasan preview: %d baris, new %d, invalid %d, existing %d, committed %v", len(report.Rows), report.New, report.Invalid, report.Existing, report.Committed)
	}
	if f.registered(t, "SH-AB-050") || f.registered(t, "SH-AB-051") {
		t.Error("preview mendaftarkan nomor")
	}
	var docs int
	if err := f.pool.QueryRow(ctx, "SELECT count(*) FROM documents").Scan(&docs); err != nil || docs != 0 {
		t.Errorf("preview membuat dokumen: %d, %v", docs, err)
	}

	// Import tanpa Mode migrasi ditolak untuk seluruh berkas.
	if _, err := f.s.ImportSets(ctx, staff, file, true); code(t, err) != "migration_mode:not_allowed" {
		t.Errorf("import tanpa mode: %v", err)
	}
	// Tanpa E-10 ditolak, juga untuk Preview.
	if _, err := f.s.ImportSets(ctx, f.viewer, file, false); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("preview tanpa E-10: %v", err)
	}

	// Import: tiga set masuk, yang salah dilaporkan dan tidak menghalangi.
	f.migrationMode(t, true)
	report, err = f.s.ImportSets(ctx, staff, file, true)
	if err != nil {
		t.Fatal(err)
	}
	if report.New != 3 || report.Invalid != 7 || !report.Committed {
		t.Errorf("ringkasan import: new %d, invalid %d, committed %v", report.New, report.Invalid, report.Committed)
	}
	view, err := f.s.MigrationOverview(ctx, staff, f.custAB)
	if err != nil {
		t.Fatal(err)
	}
	revisions := map[string]int{}
	for _, d := range view.Documents {
		revisions[d.Number] = d.Revision
	}
	want := map[string]int{"SH-AB-050": 2, "SF-AB-050": 3, "SC-AB-050": 6, "SH-AB-051": 1, registeredCP: 4}
	for number, revision := range want {
		if got, ok := revisions[number]; !ok || got != revision {
			t.Errorf("%s: revisi %d (ada %v); ingin %d", number, got, ok, revision)
		}
	}
	if len(view.Documents) != len(want) {
		t.Errorf("dokumen lama: %v", revisions)
	}

	// Isi data hardcopy sama dengan berkas, dan satu baris menjadi satu set.
	var batches int
	if err := f.pool.QueryRow(ctx, "SELECT count(DISTINCT batch_id) FROM document_numbers WHERE number IN ('SH-AB-050', 'SF-AB-050', 'SC-AB-050')").Scan(&batches); err != nil || batches != 1 {
		t.Errorf("set baris 2 dalam %d batch: %v", batches, err)
	}
	var prepared, effective string
	var models, parts int
	if err := f.pool.QueryRow(ctx, `
		SELECT b.prepared_by, b.effective_date::text,
		       (SELECT count(*) FROM document_models m WHERE m.document_id = d.id),
		       (SELECT count(*) FROM document_part_numbers p WHERE p.document_id = d.id)
		FROM documents d
		JOIN document_numbers n ON n.id = d.document_number_id
		JOIN document_baselines b ON b.document_id = d.id
		WHERE n.number = 'SC-AB-050'`).Scan(&prepared, &effective, &models, &parts); err != nil {
		t.Fatal(err)
	}
	if prepared != "Budi Santoso" || effective != "2025-05-02" || models != 1 || parts != 1 {
		t.Errorf("CP baris 2: %s, %s, model %d, part number %d", prepared, effective, models, parts)
	}
	if err := f.pool.QueryRow(ctx, `
		SELECT b.effective_date::text FROM document_baselines b
		JOIN documents d ON d.id = b.document_id
		JOIN document_numbers n ON n.id = d.document_number_id
		WHERE n.number = 'SH-AB-051'`).Scan(&effective); err != nil || effective != "2025-06-15" {
		t.Errorf("tanggal dari sel tanggal Excel: %s, %v", effective, err)
	}

	// Berkas yang sama diunggah lagi: set yang sudah masuk dilewati.
	again, err := f.s.ImportSets(ctx, staff, file, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []int{2, 3, 10} {
		if row := rowOf(t, again, line); row.Status != SetImportExisting {
			t.Errorf("baris %d diunggah lagi: %s %v", line, row.Status, row.Problems)
		}
	}
	if again.New != 0 || again.Existing != 3 {
		t.Errorf("unggah lagi: new %d, existing %d", again.New, again.Existing)
	}

	// Sebagian set sudah punya dokumen: ditolak, dengan petunjuk mengosongkan kolomnya.
	partly, err := f.s.ImportSets(ctx, staff, setFile(t,
		setRow("AB", "K-200", "", doc("SH-AB-051-01", "2025-06-15"), doc("SF-AB-051-01", "2025-06-15"), nil),
	), false)
	if err != nil {
		t.Fatal(err)
	}
	if row := rowOf(t, partly, 2); row.Status != SetImportInvalid || problemAt(row) != "PFD:not_allowed" || !strings.Contains(row.Problems[0].Message, "SH-AB-051") {
		t.Errorf("sebagian sudah ada: %s %v", row.Status, row.Problems)
	}

	// Berkas yang bukan Excel, atau tanpa kolom template, ditolak utuh.
	if _, err := f.s.ImportSets(ctx, staff, []byte("bukan excel"), false); code(t, err) != "file:invalid_format" {
		t.Errorf("bukan excel: %v", err)
	}
	if _, err := f.s.ImportSets(ctx, staff, setFile(t), false); code(t, err) != "file:required" {
		t.Errorf("berkas kosong: %v", err)
	}
}
