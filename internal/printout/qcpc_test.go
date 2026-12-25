package printout

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/settings"
	"github.com/dkpauzi/revioten/internal/template"
)

// Sesi Q2 · Lembar tabel QCPC Koito (D-247, D-248). Isinya karangan, sama
// dengan docs/rencana/mockup-qcpc.html.

// qcpcFormat meniru format QCPC Koito (migrasi 00065 dan 00066).
func qcpcFormat() template.FormatVersion {
	f := template.FormatVersion{
		DocumentTypeKey: "cp", RiskMethod: template.RiskNone, PrintForm: template.PrintQCPC, FormNumber: "F-PIK-QA-022",
		Symbols: []template.Symbol{{Key: "important_character", Name: "Important Point"}, {Key: "regulation", Name: "Customer Regulation"}},
	}
	add := func(area, key, kind, label, group string) {
		id := key
		if id == "" {
			id = kind
			key = ""
		}
		f.Fields = append(f.Fields, template.Field{ID: "f-" + id, Key: key, Area: area, Kind: kind, Label: label, Group: group, Position: len(f.Fields) + 1})
	}
	add("header", "phase", template.KindSelect, "PRODUCTION CODE", "")
	f.Fields[0].Options = []template.Option{{Key: "pre_launch", Label: "PRE LAUNCH"}, {Key: "production", Label: "MASS PRODUCTION"}}
	add("header", "packaging", template.KindText, "PACKAGING", "")
	add("header", "marking", template.KindText, "MARKING", "")
	add("row", "", template.KindOperationNumber, "NO", "PROCESS")
	add("row", "", template.KindProcess, "PROCESS NAME", "PROCESS")
	add("row", "machine_tool", template.KindText, "FACILITIES / Machinaries", "PROCESS")
	add("row", "relevant_document", template.KindText, "STANDARD OPERATION", "PROCESS")
	add("row", "control_point", template.KindText, "POINT", "CONTROL POINT")
	add("row", "special_char_class", template.KindSymbol, "SYMBOL", "CONTROL POINT")
	add("row", "specification_tolerance", template.KindText, "STANDARD", "CONTROL POINT")
	add("row", "evaluation_technique", template.KindText, "TOOLS / METHOD", "CONTROL POINT")
	add("row", "initial_frequency", template.KindText, "FREQUENCY INITIAL", "CHECK POINT")
	add("row", "sample_frequency", template.KindText, "FREQUENCY REGULAR", "CHECK POINT")
	add("row", "data_record", template.KindText, "DATA RECORD", "CHECK POINT")
	add("row", "reaction_plan", template.KindText, "RE-ACTION PLAN", "")
	add("row", "row_remarks", template.KindText, "REMARKS", "")
	return f
}

// qcpcRow adalah satu baris isi: langkah, proses, mesin, WI, titik, simbol,
// standar, alat, frekuensi awal, frekuensi rutin, catatan, dan reaksi.
type qcpcRowIn [12]string

var qcpcRows = []qcpcRowIn{
	{"1", "Part Receiving", "Barcode scanner", "WI-001", "Quantity", "", "Same as delivery note", "Count", "", "Every delivery", "Receiving record", "Hold the lot and inform the supplier"},
	{"1", "Part Receiving", "", "", "Packaging condition", "", "No damage, not wet", "Visual", "", "Every delivery", "Receiving record", "Hold the lot and inform the supplier"},
	{"2", "Incoming Inspection", "LCR meter", "WI-002\nWI-003", "Component value", "important_character", "Same as part list", "LCR meter", "New part", "5 pcs / lot", "Incoming check sheet", "Put a red tag, move to the NG area"},
	{"2", "Incoming Inspection", "LCR meter", "", "PCB surface", "", "No scratch, no stain", "Microscope", "", "5 pcs / lot", "Incoming check sheet", "Put a red tag, move to the NG area"},
	{"3", "Material Storage", "Dry cabinet", "WI-004", "Humidity", "", "Max 10 %RH", "Hygrometer", "", "2 / shift", "Storage check sheet", "Move the parts, bake before use"},
	{"4", "Solder Paste Printing", "Printing machine", "WI-005", "Squeegee pressure", "", "5 to 7 kg", "Machine display", "At model change", "1 / shift", "Setting record", "Stop the machine, call the engineer"},
	{"4", "Solder Paste Printing", "", "", "Stencil condition", "", "No clog, no damage", "Visual", "At model change", "4 / shift", "Cleaning record", "Clean or change the stencil"},
	{"5", "Solder Paste Inspection", "SPI machine", "WI-006", "Solder paste volume", "important_character", "70 to 130 %", "SPI machine", "At model change", "100 %", "SPI data", "Stop the line, check the printer"},
	{"6", "Component Mounting", "Mounting machine", "WI-007", "Part position", "", "Same as drawing", "Visual", "At model change", "1 / shift", "First article sheet", "Stop the machine, correct the program"},
	{"6", "Component Mounting", "", "", "Part polarity", "regulation", "Same as drawing", "Visual", "At model change", "1 / shift", "First article sheet", "Stop the machine, correct the program"},
	{"7", "Reflow Soldering", "Reflow oven", "WI-008", "Peak temperature", "important_character", "235 to 245 °C", "Thermal profiler", "At model change", "1 / day", "Profile record", "Hold the boards, adjust the oven"},
	{"8", "Optical Inspection", "AOI machine", "WI-009", "Solder joint", "", "Same as limit sample", "AOI machine", "At model change", "100 %", "AOI data", "NG goes to visual inspection"},
	{"9", "Visual Inspection", "Magnifier", "WI-010", "Board appearance", "", "Same as limit sample", "Visual", "", "100 %", "Visual check sheet", "Put a red tag, move to the NG area"},
	{"10", "Board Separation", "Router", "WI-011", "Cut edge", "", "No burr, no crack", "Visual", "At bit change", "1 / shift", "Setting record", "Change the bit"},
	{"11", "Function Test", "Function tester", "WI-012", "Output current", "important_character", "340 to 360 mA", "Function tester", "Master sample", "100 %", "Test data", "Test again once, then NG area"},
	{"12", "Final Inspection", "Magnifier", "WI-013", "Label and appearance", "regulation", "Same as limit sample", "Visual", "", "100 %", "Final check sheet", "Sort the lot"},
	{"12", "Final Inspection", "", "", "Quantity", "", "Same as label", "Count", "", "Every box", "Final check sheet", "Count again"},
	{"13", "Packing", "Packing table", "WI-014", "Packing method", "", "Same as packing standard", "Visual", "", "Every box", "Packing record", "Pack again"},
	{"14", "Delivery", "Truck", "WI-015", "Delivery note", "", "Same as order", "Visual", "", "Every delivery", "Delivery record", "Hold the delivery"},
}

func qcpcSnapshotRow(id string, r qcpcRowIn) document.SnapshotRow {
	content := map[string]any{}
	for i, key := range []string{"machine_tool", "relevant_document", "control_point", "special_char_class", "specification_tolerance",
		"evaluation_technique", "initial_frequency", "sample_frequency", "data_record", "reaction_plan"} {
		if v := r[i+2]; v != "" {
			content["f-"+key] = v
		}
	}
	return document.SnapshotRow{ID: id, ProcessID: "p-" + r[1], ProcessName: r[1], OperationNumber: r[0], Content: content}
}

// qcpcInput: revisi 2 dengan satu perubahan (batas volume pasta) dan tiga
// revisi di riwayat.
func qcpcInput() Input {
	snap := document.Snapshot{
		Number: "SC-AB-001", DocumentType: "cp", CustomerCode: "AB", Revision: 2, Models: []string{"Model Uji"},
		PartNumbers: []string{"12A345-6789"}, PartNames: []string{"MAIN BOARD LH"},
		Header: map[string]any{"f-phase": "production", "f-packaging": "Tray", "f-marking": "Laser marking"},
	}
	prev := snap
	for i, r := range qcpcRows {
		row := qcpcSnapshotRow(fmt.Sprintf("r-%d", i+1), r)
		snap.Rows = append(snap.Rows, row)
		if r[4] == "Solder paste volume" {
			r[6] = "60 to 140 %"
		}
		prev.Rows = append(prev.Rows, qcpcSnapshotRow(row.ID, r))
	}
	return Input{
		Snapshot: snap, Previous: &prev, Format: qcpcFormat(),
		Layout:       Layout{Paper: "A3", Orientation: "landscape", FontSize: 9.5, MarginsMM: Margins{7, 7, 7, 7}, RevisionMarks: true},
		CustomerName: "PT. INDONESIA KOITO", CompanyName: "PT. PABRIK CONTOH", RevisionLabel: "-02", Status: "DRAFT", Watermark: "UNCONTROLLED COPY",
		ContentHash: strings.Repeat("ab", 32), Logo: settings.DefaultLogo,
		Slots: []Slot{{Title: "Process. Eng", Stage: "prepared", Names: []string{"Andi"}}, {Title: "Engineer", Stage: "checked", Names: []string{"Budi"}},
			{Title: "NPI Manager", Stage: "approved", Names: []string{"Citra"}}},
		History: []HistoryRow{
			{No: 1, Date: "2024-02-05", Revision: "-00", Description: "Initial release", Items: "-", Approval: "Citra"},
			{No: 2, Date: "2025-07-08", Revision: "-01", Description: "Change storage humidity limit, add label check at receiving", Items: "2", Approval: "Citra"},
			{No: 3, Date: "2026-10-23", Revision: "-02", Description: "Change SPI solder volume limit", Items: "1"},
		},
	}
}

func qcpcHTML(t *testing.T, sh Sheet) string {
	t.Helper()
	page, err := HTML(sh)
	if err != nil {
		t.Fatal(err)
	}
	return string(page)
}

func wantCount(t *testing.T, where, text, part string, want int) {
	t.Helper()
	if got := strings.Count(text, part); got != want {
		t.Errorf("%s: %q %d kali, ingin %d", where, part, got, want)
	}
}

// TestQCPCSheet: susunan lembar sama dengan mockup. Halaman pertama memuat
// REVISION RECORD dan kotak persetujuan; kepala atas, judul kolom, nomor form,
// dan legenda ada di setiap halaman.
func TestQCPCSheet(t *testing.T) {
	sh := Build(qcpcInput())
	if sh.Title != "QUALITY CONTROL PROCESS CHART" {
		t.Errorf("judul: %q", sh.Title)
	}
	page := qcpcHTML(t, sh)
	const pages = 2
	wantCount(t, "halaman", page, `class="sheet"`, pages)
	// Judul, nomor form, dan watermark juga ada di lembar depan (sesi Q4).
	for _, s := range []string{"QUALITY CONTROL PROCESS CHART</", "F-PIK-QA-022", `class="wm"`} {
		wantCount(t, "setiap halaman", page, s, 1+pages)
	}
	for _, s := range []string{"NUMBER : SC-AB-001-02", ": PT. INDONESIA KOITO", ": 12A345-6789", ": MAIN BOARD LH",
		": MASS PRODUCTION", ": Tray", ": Laser marking", "RE-ACTION PLAN", ">FREQUENCY<", ">INITIAL<", ">REGULAR<", ">CHECK POINT<",
		"SYMBOL OF LEGEND", ": Important Point", ": Customer Regulation"} {
		wantCount(t, "setiap halaman", page, s, pages)
	}
	for _, s := range []string{"REVISION RECORD :", "TOT ITEM", "APPROVED BY PT. INDONESIA KOITO", "SUPPLIER : PT. PABRIK CONTOH", "<td>Andi<", "<td>Budi<", "Page 1 of 3", "Page 2 of 3", "Page 3 of 3"} {
		wantCount(t, "halaman pertama", page, s, 1)
	}
	// Kolom simbol menjadi gambar di kolom POINT: empat bintang dan dua
	// segitiga di isi, dan satu di legenda setiap halaman.
	wantCount(t, "bintang", page, `data-symbol="important_character"`, 4+pages)
	wantCount(t, "segitiga R", page, `data-symbol="regulation"`, 2+pages)
	if strings.Contains(page, ">SYMBOL<") {
		t.Error("kolom SYMBOL masih tercetak")
	}
	// Satu segitiga merah, bertulisan 2 tanpa nol di depan.
	wantCount(t, "tanda revisi", page, `class="qc-mk"`, 1)
	if !regexp.MustCompile(`class="qc-mk"[^>]*>.*?>2</text>`).MatchString(page) {
		t.Error("segitiga tanda revisi tidak bertulisan 2")
	}
	// Bukan bentuk Control Plan internal.
	for _, s := range []string{"Core Team", "Control Plan No.", `class="pageno"`} {
		if strings.Contains(page, s) {
			t.Errorf("lembar QCPC memuat %q", s)
		}
	}
}

// partsOf memberi isi sel satu kolom di setiap halaman: teks dan jumlah baris
// gabungannya.
func partsOf(q qcpcSheet, col int) [][]string {
	var out [][]string
	for _, pg := range q.Pages {
		var page []string
		for _, r := range pg.Rows {
			if c := r.Cells[col]; !c.Skip && !r.Blank {
				page = append(page, fmt.Sprintf("%s/%d", c.Text, c.Rows))
			}
		}
		out = append(out, page)
	}
	return out
}

// TestQCPCMergedCells: FACILITIES dan STANDARD OPERATION digabung per langkah
// bila isinya sama atau sel di bawahnya kosong, dan ditulis lagi bila
// langkahnya terbelah halaman.
func TestQCPCMergedCells(t *testing.T) {
	in := qcpcInput()
	in.Previous = nil
	in.Snapshot.Rows = nil
	add := func(op, process, machine, doc string) {
		in.Snapshot.Rows = append(in.Snapshot.Rows, qcpcSnapshotRow(fmt.Sprintf("r-%d", len(in.Snapshot.Rows)), qcpcRowIn{op, process, machine, doc, "Point", "", "Standard"}))
	}
	add("1", "A", "M1", "W1")
	add("1", "A", "", "")
	add("1", "A", "M1", "W2")
	add("2", "B", "M1", "")
	add("2", "B", "M2", "W2")
	add("2", "C", "M2", "W2") // nomor langkah sama, proses lain
	add("", "", "M9", "")     // tanpa nomor langkah: tidak digabung
	add("", "", "M9", "")
	q := qcpcLayout(Build(in))
	want := map[int][]string{
		0: {"1/3", "2/3", "/1", "/1"},
		1: {"A/3", "B/2", "C/1", "/1", "/1"},
		2: {"M1/3", "M1/1", "M2/1", "M2/1", "M9/1", "M9/1"},
		3: {"W1/2", "W2/1", "/1", "W2/1", "W2/1", "/1", "/1"},
	}
	for col, list := range want {
		if got := partsOf(q, col); len(got) != 1 || !slices.Equal(got[0], list) {
			t.Errorf("kolom %d: %v, ingin %v", col, got, list)
		}
	}

	// Satu langkah lebih panjang dari satu halaman: isinya ditulis lagi.
	in.Snapshot.Rows = nil
	for range 40 {
		add("1", "A", "", "")
	}
	in.Snapshot.Rows[0].Content["f-machine_tool"] = "M1"
	q = qcpcLayout(Build(in))
	if len(q.Pages) < 2 {
		t.Fatalf("%d halaman", len(q.Pages))
	}
	for p, parts := range partsOf(q, 2) {
		if len(parts) != 1 || !strings.HasPrefix(parts[0], "M1/") {
			t.Errorf("halaman %d: FACILITIES %v", p+1, parts)
		}
	}
}

// heightOK memeriksa bahwa setiap halaman tidak lebih tinggi dari bingkainya,
// dan mengembalikan sisa ruang halaman terakhir setiap PCB.
func heightOK(t *testing.T, q qcpcSheet) {
	t.Helper()
	for p, pg := range q.Pages {
		used := q.TopMM + q.TheadMM()
		if pg.First {
			used += q.MidMM()
		}
		for _, r := range pg.Rows {
			used += r.HeightMM
		}
		room := q.InnerH - q.BottomMM - used
		if room < -0.01 {
			t.Errorf("halaman %d lebih tinggi %.1f mm dari bingkainya", p+1, -room)
		}
		if pg.Last && room >= q.RowMinMM {
			t.Errorf("halaman %d masih punya %.1f mm kosong tanpa baris kosong", p+1, room)
		}
	}
}

// TestQCPCPages: baris kosong mengisi halaman terakhir sampai bawah, langkah
// yang terbelah tidak meninggalkan satu baris, dan dokumen tanpa baris tetap
// punya satu halaman.
func TestQCPCPages(t *testing.T) {
	sh := Build(qcpcInput())
	q := qcpcLayout(sh)
	heightOK(t, q)
	if len(q.Pages) != 2 || !q.Pages[0].First || q.Pages[1].First || !q.Pages[1].Last {
		t.Fatalf("halaman: %d", len(q.Pages))
	}
	if q.Pages[0].Rows[len(q.Pages[0].Rows)-1].Blank {
		t.Error("halaman pertama berisi baris kosong")
	}
	content := 0
	for _, pg := range q.Pages {
		for _, r := range pg.Rows {
			if !r.Blank {
				content++
			}
		}
	}
	if content != len(qcpcRows) {
		t.Errorf("%d baris isi, ingin %d", content, len(qcpcRows))
	}
	if n := len(q.Pages[1].Rows); !q.Pages[1].Rows[n-1].Blank {
		t.Error("halaman terakhir tidak diisi baris kosong")
	}

	in := qcpcInput()
	in.Snapshot.Rows, in.Previous = nil, nil
	q = qcpcLayout(Build(in))
	heightOK(t, q)
	if len(q.Pages) != 1 || !q.Pages[0].First || !q.Pages[0].Last || len(q.Pages[0].Rows) < 10 {
		t.Errorf("dokumen kosong: %d halaman", len(q.Pages))
	}

	// Baris pertama satu langkah tidak pernah menjadi baris terakhir halaman
	// bila langkahnya berlanjut.
	for n := 10; n < 60; n++ {
		in.Snapshot.Rows = nil
		for i := range n {
			in.Snapshot.Rows = append(in.Snapshot.Rows, qcpcSnapshotRow(fmt.Sprint("x", i), qcpcRowIn{fmt.Sprint(i/3 + 1), "P", "", "", "Point"}))
		}
		q = qcpcLayout(Build(in))
		heightOK(t, q)
		for p, pg := range q.Pages[:len(q.Pages)-1] {
			last, next := pg.Rows[len(pg.Rows)-1], q.Pages[p+1].Rows[0]
			if c := last.Cells[0]; !c.Skip && c.Rows == 1 && next.Cells[0].Text == c.Text {
				t.Errorf("%d baris: langkah %s terbelah sesudah baris pertamanya", n, c.Text)
			}
		}
	}
}

// TestQCPCBoards: setiap PCB mulai di halaman baru dengan nomor dan nama
// part-nya; REVISION RECORD dan kotak persetujuan hanya sekali.
func TestQCPCBoards(t *testing.T) {
	in := qcpcInput()
	s := &in.Snapshot
	s.PartNumbers, s.PartNames = []string{"11A-1", "22B-2", "22B-3"}, []string{"MAIN BOARD", "SUB BOARD", "SUB BOARD"}
	s.Sections = []document.SnapshotSection{{ID: "s-1", Name: "Main PCB", PartNumbers: []string{"11A-1"}}, {ID: "s-2", Name: "Sub PCB", PartNumbers: []string{"22B-2", "22B-3"}}}
	for i := range s.Rows {
		s.Rows[i].SectionID = "s-1"
		if i >= 6 {
			s.Rows[i].SectionID = "s-2"
		}
	}
	in.SectionKeys = map[string]string{"s-1": "main", "s-2": "sub"}
	sh := Build(in)
	q := qcpcLayout(sh)
	heightOK(t, q)
	if len(q.Pages) != 2 || q.Pages[0].PartNo != "11A-1" || q.Pages[0].PartName != "MAIN BOARD" || q.Pages[1].PartNo != "22B-2, 22B-3" || q.Pages[1].PartName != "SUB BOARD" {
		t.Fatalf("halaman: %+v", q.Pages)
	}
	if !q.Pages[0].Last || !q.Pages[1].Last {
		t.Error("halaman terakhir setiap PCB harus diisi baris kosong")
	}
	page := qcpcHTML(t, sh)
	wantCount(t, "PCB", page, "REVISION RECORD :", 1)
	wantCount(t, "PCB", page, "APPROVED BY PT. INDONESIA KOITO", 1)
}

// TestQCPCRecords: empat revisi terakhir, yang terbaru paling bawah.
func TestQCPCRecords(t *testing.T) {
	in := qcpcInput()
	records := func() (out []string) {
		for _, r := range qcpcLayout(Build(in)).Records {
			out = append(out, r.Revision+"|"+r.Date+"|"+r.Items+"|"+r.Approval)
		}
		return out
	}
	want := []string{"|||", "0|05-Feb-24|-|Citra", "1|08-Jul-25|2|Citra", "2|23-Oct-26|1|"}
	if got := records(); !slices.Equal(got, want) {
		t.Errorf("%q, ingin %q", got, want)
	}
	in.History = append(in.History, HistoryRow{Revision: "-03", Items: "4"}, HistoryRow{Revision: "-10", Items: "5"})
	if got := records(); len(got) != 4 || !strings.HasPrefix(got[0], "1|") || got[3] != "10||5|" {
		t.Errorf("lebih dari empat revisi: %q", got)
	}
}

// TestQCPCMoreSigners: rute dengan lebih dari tiga penanda tangan menambah
// kolom SUPPLIER; tanda tangan digital tercetak di kotaknya.
func TestQCPCMoreSigners(t *testing.T) {
	in := qcpcInput()
	in.Slots = append(in.Slots, Slot{Title: "QA / QC Mgr.", Stage: "approved", Names: []string{"Dewi"}, Signed: "Signed digitally 2026-10-23"}, Slot{Title: "Plant Mgr.", Stage: "approved"})
	sh := Build(in)
	page := qcpcHTML(t, sh)
	wantCount(t, "SUPPLIER", page, `<td colspan="5"`, 1)
	wantCount(t, "SUPPLIER", page, "Signed digitally 2026-10-23", 1)
	wantCount(t, "SUPPLIER", page, ">APPROVED<", 1+3)
	in.Slots = nil
	page = qcpcHTML(t, Build(in))
	wantCount(t, "tanpa rute", page, ">PREPARED<", 2)
	for _, slots := range [][]Slot{nil, sh.Slots} {
		in.Slots = slots
		if _, err := XLSX(Build(in)); err != nil {
			t.Errorf("Excel dengan %d penanda tangan: %v", len(slots), err)
		}
	}
}

// TestQCPCLongText: isian panjang menambah tinggi kepala dan baris, bukan
// terpotong.
func TestQCPCLongText(t *testing.T) {
	in := qcpcInput()
	short := qcpcLayout(Build(in))
	var parts []string
	for i := range 12 {
		parts = append(parts, fmt.Sprintf("12A345-67%02d", i))
	}
	in.Snapshot.PartNumbers = parts
	in.History[2].Description = strings.Repeat("Change the solder volume limit. ", 8)
	in.Snapshot.Rows[0].Content["f-machine_tool"] = strings.Repeat("Barcode scanner, label printer, ", 6)
	q := qcpcLayout(Build(in))
	heightOK(t, q)
	if q.TopMM <= short.TopMM || q.MidMM() <= short.MidMM() {
		t.Errorf("kepala %.1f mm dan riwayat %.1f mm tidak bertambah", q.TopMM, q.MidMM())
	}
	// Langkah 1 berisi dua baris yang FACILITIES-nya digabung.
	if c := q.Pages[0].Rows[0].Cells[2]; c.Rows != 2 || c.HeightMM < q.textMM(c.Text, q.Columns[2].WidthMM) {
		t.Errorf("sel gabungan %d baris setinggi %.1f mm", c.Rows, c.HeightMM)
	}
}

// TestQCPCOtherSymbol: simbol tanpa gambar dicetak namanya dan tidak masuk
// legenda.
func TestQCPCOtherSymbol(t *testing.T) {
	in := qcpcInput()
	in.Format.Symbols = append(in.Format.Symbols, template.Symbol{Key: "k-1", Name: "Safety"})
	in.Snapshot.Rows[0].Content["f-special_char_class"] = "k-1"
	page := qcpcHTML(t, Build(in))
	wantCount(t, "simbol lain", page, ">Safety<", 1)
	if strings.Contains(page, ": Safety") {
		t.Error("simbol tanpa gambar masuk legenda")
	}
}

// TestQCPCMarkNewRow: baris baru di langkah yang sudah ada ditandai di POINT,
// bukan di FACILITIES yang digabung dengan baris di atasnya.
func TestQCPCMarkNewRow(t *testing.T) {
	in := qcpcInput()
	in.Snapshot.Rows = slices.Insert(in.Snapshot.Rows, 6, qcpcSnapshotRow("r-baru", qcpcRowIn{"4", "Solder Paste Printing", "Printing machine", "WI-005", "Print speed", "", "20 mm/s"}))
	q := qcpcLayout(Build(in))
	var got []string
	for _, pg := range q.Pages {
		for _, r := range pg.Rows {
			for c, cell := range r.Cells {
				if cell.Mark && !cell.Skip {
					got = append(got, fmt.Sprintf("%d %s", c, cell.Text))
				}
			}
		}
	}
	if want := []string{"4 Print speed", "5 70 to 130 %"}; !slices.Equal(got, want) {
		t.Errorf("tanda: %q, ingin %q", got, want)
	}
}

// xlsxParts membaca isi XML satu berkas Excel.
func xlsxParts(t *testing.T, body []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = string(data)
	}
	return out
}

// TestQCPCXLSX: Excel memakai halaman yang sama dengan PDF. Kepala ditulis di
// setiap halaman, jadi tidak ada judul berulang, dan setiap halaman muat di
// kertasnya.
func TestQCPCXLSX(t *testing.T) {
	sh := Build(qcpcInput())
	q := qcpcLayout(sh)
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Lembar depan (sesi Q4) ada di depan tabelnya; isinya di TestFrontXLSX.
	name := "QCPC"
	if got := strings.Join(f.GetSheetList(), ","); got != "QCPC Cover,QCPC" {
		t.Errorf("lembar: %s", got)
	}
	rows, err := f.GetRows(name)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, r := range rows {
		for _, v := range r {
			count[v]++
		}
	}
	for text, want := range map[string]int{
		"QUALITY CONTROL PROCESS CHART": 2, "NUMBER : SC-AB-001-02": 2, "FREQUENCY": 2, "INITIAL": 2, "RE-ACTION PLAN": 2, "F-PIK-QA-022": 2,
		"REVISION RECORD :": 1, "TOT ITEM": 1, "SUPPLIER : PT. PABRIK CONTOH": 1, "Citra": 3, ": MAIN BOARD LH": 2,
		"Part Receiving": 1, "Barcode scanner": 1, "WI-002\nWI-003": 1, "70 to 130 %": 1, "SYMBOL": 0,
	} {
		if count[text] != want {
			t.Errorf("%q %d kali, ingin %d", text, count[text], want)
		}
	}
	for _, d := range f.GetDefinedName() {
		if d.Name == "_xlnm.Print_Titles" {
			t.Errorf("judul berulang: %s", d.RefersTo)
		}
	}
	parts := xlsxParts(t, body)
	drawing := parts["xl/drawings/drawing2.xml"]
	wantCount(t, "bintang", drawing, `prst="star5"`, 4+2)
	wantCount(t, "segitiga R", drawing, `prst="flowChartMerge"`, 2+2)
	wantCount(t, "tanda revisi", drawing, `prst="triangle"`, 1)
	// Nomor halaman mulai sesudah lembar depan.
	footer := sheetXML(t, body, name)
	if !strings.Contains(footer, "Page &amp;P of 3") || strings.Contains(footer, "&amp;N") || !strings.Contains(footer, `firstPageNumber="2"`) {
		t.Error("kaki halaman tanpa Page n of 3 mulai dari 2")
	}

	// Tinggi setiap halaman muat di antara margin, dan lebarnya muat di kertas.
	breaks := append(breaksIn(footer), len(rows))
	if len(breaks) != len(q.Pages) {
		t.Fatalf("%d halaman Excel, ingin %d", len(breaks), len(q.Pages))
	}
	margins, err := f.GetPageMargins(name)
	if err != nil {
		t.Fatal(err)
	}
	room := (297/25.4 - *margins.Top - *margins.Bottom) * 72
	from := 1
	area := ""
	for _, d := range f.GetDefinedName() {
		if d.Name == "_xlnm.Print_Area" {
			area = strings.ReplaceAll(d.RefersTo[strings.LastIndex(d.RefersTo, ":")+1:], "$", "")
		}
	}
	cols, lastRow, err := excelize.CellNameToCoordinates(area)
	if err != nil {
		t.Fatal(err)
	}
	breaks[len(breaks)-1] = lastRow
	for p, last := range breaks {
		used := 0.0
		for r := from; r <= last; r++ {
			h, err := f.GetRowHeight(name, r)
			if err != nil {
				t.Fatal(err)
			}
			used += h
		}
		if used > room || used < room*0.97 {
			t.Errorf("halaman %d setinggi %.0f pt, ruangnya %.0f pt", p+1, used, room)
		}
		from = last + 1
	}
	px := 0.0
	for c := 1; c <= cols; c++ {
		w, err := f.GetColWidth(name, colName(c))
		if err != nil {
			t.Fatal(err)
		}
		px += excelColPx(w)
	}
	// Excel melebarkan kolom sampai 6,7% saat mencetak.
	if want := 406 * 96 / 25.4 / 1.067; px > want || px < want-40 || math.IsNaN(px) {
		t.Errorf("lebar lembar %.0f px, ingin sekitar %.0f px", px, want)
	}
}

// TestSampleQCPC menulis contoh untuk diperiksa mata, bila
// REVIOTEN_SAMPLE_DIR diisi.
func TestSampleQCPC(t *testing.T) {
	dir := os.Getenv("REVIOTEN_SAMPLE_DIR")
	if dir == "" {
		t.Skip("REVIOTEN_SAMPLE_DIR kosong")
	}
	boards := qcpcInput()
	s := &boards.Snapshot
	s.PartNumbers, s.PartNames = []string{"11A-1", "22B-2"}, []string{"MAIN BOARD", "SUB BOARD"}
	s.Sections = []document.SnapshotSection{{ID: "s-1", Name: "Main PCB", PartNumbers: []string{"11A-1"}}, {ID: "s-2", Name: "Sub PCB", PartNumbers: []string{"22B-2"}}}
	for i := range s.Rows {
		s.Rows[i].SectionID = "s-1"
		if i >= 8 {
			s.Rows[i].SectionID = "s-2"
		}
	}
	boards.Layout.Cover = true
	long := qcpcInput()
	long.Slots = append(long.Slots, Slot{Title: "QA / QC Mgr.", Stage: "approved", Names: []string{"Dewi"}, Signed: "Signed digitally 2026-10-23"}, Slot{Title: "Plant Mgr.", Stage: "approved"})
	for i := range 3 {
		for _, r := range long.Snapshot.Rows[:len(qcpcRows)] {
			r.ID = fmt.Sprintf("%s-%d", r.ID, i)
			long.Snapshot.Rows = append(long.Snapshot.Rows, r)
		}
	}
	long.Previous = nil
	browser, err := FindBrowser("")
	if err != nil {
		t.Log("PDF dilewati:", err)
	}
	// Lembar depan (sesi Q4): seperti mockup dengan satu lambang dan satu part
	// berubah, alur 24 langkah dengan lompatan, dan alur 38 langkah.
	front := frontInput()
	front.Snapshot.Flow[2].QCPCSymbol = "process"
	front.Snapshot.Parts[1].Supplier = "PT. PCB BARU"
	front.Layout.Cover = true
	three, sheets := frontInput(), frontInput()
	three.Previous, sheets.Previous = nil, nil
	three.Slots = long.Slots
	three.Snapshot.Flow, sheets.Snapshot.Flow = longFlow(24), longFlow(38)
	for from, to := range map[int]string{3: "7", 5: "7", 9: "20", 12: "10", 18: "24"} {
		step := &three.Snapshot.Flow[from-1]
		step.Symbol, step.QCPCSymbol, step.Jump, step.JumpLabel = "decision", "quality", to, "ok"
	}
	for i := range 60 {
		sheets.Snapshot.Parts = append(sheets.Snapshot.Parts, document.FrontPart{Number: fmt.Sprintf("PN-%03d", i), Name: "Chip capacitor 100 nF 50 V X7R 0603 automotive grade", Sourcing: document.SourcingOut, Supplier: "PT. PABRIK CONTOH"})
	}
	// Riwayat yang tidak muat (D-253).
	sheets.History = nil
	for i := range 13 {
		sheets.History = append(sheets.History, HistoryRow{No: i + 1, Date: "2026-10-23", Revision: fmt.Sprintf("-%02d", i), Description: "Change SPI solder volume limit"})
	}
	for name, in := range map[string]Input{"qcpc": front, "qcpc-pcb": boards, "qcpc-panjang": long, "qcpc-24": three, "qcpc-38": sheets, "qcpc-depan-pcb": boardsInput()} {
		sh := Build(in)
		page, err := HTML(sh)
		if err != nil {
			t.Fatal(err)
		}
		body, err := XLSX(sh)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string][]byte{".html": page, ".xlsx": body}
		if browser != "" {
			if files[".pdf"], err = PDF(t.Context(), browser, page); err != nil {
				t.Fatal(err)
			}
		}
		for ext, data := range files {
			if err := os.WriteFile(filepath.Join(dir, "sample-"+name+ext), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
