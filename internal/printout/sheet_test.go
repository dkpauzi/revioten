package printout

// Test lembar isi seperti form asli (D-241): tanpa kolom Rev, segitiga di sel
// yang berubah, judul kolom, bingkai, dan nomor halaman.

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/template"
)

// pfmeaV1Fields adalah kolom PFMEA v1 (migrasi 00012 dan 00056).
func pfmeaV1Fields() []template.Field {
	row := func(key, kind, label, group string) template.Field {
		return template.Field{ID: "f-" + label, Area: template.AreaRow, Key: key, Kind: kind, Label: label, Group: group}
	}
	rating := func(key, scale, label, group string, set int) template.Field {
		f := row(key, template.KindRating, label, group)
		f.RatingScale, f.RatingSet = scale, set
		return f
	}
	rpn := func(label, group string, set int) template.Field {
		f := row("", template.KindRPN, label, group)
		f.RatingSet = set
		return f
	}
	const now, after = "Current Process", "Action Results"
	return []template.Field{
		row("", template.KindOperationNumber, "Process Item No.", ""), row("", template.KindProcess, "Process Step / Function", ""),
		row("requirement", template.KindText, "Requirement", ""), row("failure_mode", template.KindText, "Potential Failure Mode", ""),
		row("failure_effect", template.KindText, "Potential Effect(s) of Failure", ""), rating("severity", "severity", "Severity", "", 1),
		row("special_characteristic", template.KindSymbol, "Class", ""), row("failure_cause", template.KindText, "Potential Cause(s) / Mechanism(s) of Failure", ""),
		row("prevention_control", template.KindText, "Current Process Controls Prevention", now), rating("occurrence", "occurrence", "Occurrence", now, 1),
		row("detection_control", template.KindText, "Current Process Controls Detection", now), rating("detection", "detection", "Detection", now, 1),
		rpn("RPN", "", 1), row("recommended_action", template.KindText, "Recommended Action", ""),
		row("responsibility_target", template.KindText, "Responsibility & Target Completion Date", ""), row("action_taken", template.KindText, "Actions Taken & Completion Date", after),
		rating("severity_after", "severity", "Result Severity", after, 2), rating("occurrence_after", "occurrence", "Result Occurrence", after, 2),
		rating("detection_after", "detection", "Result Detection", after, 2), rpn("Result RPN", after, 2),
	}
}

// pfmeaSheet: PFMEA revisi 2 dengan satu baris berubah (occurrence 3 menjadi
// 2, jadi RPN ikut berubah), satu baris baru, dan satu langkah baru.
func pfmeaSheet(t *testing.T) Sheet {
	t.Helper()
	content := func(mode string, occ float64) map[string]any {
		return map[string]any{"f-Requirement": "Correct part", "f-Potential Failure Mode": mode, "f-Severity": 7.0, "f-Occurrence": occ, "f-Detection": 6.0}
	}
	row := func(id, op, process string, c map[string]any) document.SnapshotRow {
		return document.SnapshotRow{ID: id, OperationNumber: op, ProcessName: process, Content: c}
	}
	prev := document.Snapshot{DocumentType: "pfmea", Revision: 1, Rows: []document.SnapshotRow{
		row("a", "1", "Receiving", content("Wrong part", 3)), row("b", "1", "Receiving", content("Damaged part", 2))}}
	cur := document.Snapshot{Number: "SF-AB-001", DocumentType: "pfmea", Revision: 2, Models: []string{"X100A"}, Rows: []document.SnapshotRow{
		row("a", "1", "Receiving", content("Wrong part", 2)), row("b", "1", "Receiving", content("Damaged part", 2)),
		row("c", "1", "Receiving", content("Wrong quantity", 2)), row("d", "2", "Kitting", content("Mixed part", 2))}}
	return Build(Input{Snapshot: cur, Previous: &prev, Format: template.FormatVersion{RiskMethod: template.RiskRPN, Fields: pfmeaV1Fields()},
		Layout:       Layout{Paper: "A3", Orientation: "landscape", FontSize: 7, RevisionMarks: true, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}},
		CustomerName: "Customer AB", RevisionLabel: "-02", Status: "DRAFT"})
}

// marked memberi judul kolom sel yang bertanda di satu baris.
func marked(sh Sheet, row int) string {
	var out []string
	for i := range sh.Columns {
		if sh.Rows[row].marked(i) {
			out = append(out, sh.Columns[i].Label)
		}
	}
	return strings.Join(out, ",")
}

// TestMarksPerCell (R-REV-09, D-241): tanda ada di sel yang berubah, bukan di
// kolom tersendiri.
func TestMarksPerCell(t *testing.T) {
	sh := pfmeaSheet(t)
	if sh.MarkLabel != "02" {
		t.Errorf("tulisan di segitiga %q, ingin 02", sh.MarkLabel)
	}
	for row, want := range []string{"OCC,RPN", "", "Requirement", "Process Step / Function"} {
		if got := marked(sh, row); got != want {
			t.Errorf("tanda di baris %d: %q, ingin %q", row+1, got, want)
		}
	}
	// Tanpa saklar atau tanpa revisi terbit sebelumnya, tidak ada tanda.
	in := sh.Input
	in.Layout.RevisionMarks = false
	if off := Build(in); marked(off, 0) != "" {
		t.Error("tanda tetap ada walau revision_marks mati")
	}
	in = sh.Input
	in.Previous = nil
	if first := Build(in); marked(first, 0) != "" {
		t.Error("revisi pertama bertanda")
	}
}

// TestPrintLabels: judul cetak PFMEA seperti form asli; label format yang
// sudah pendek dipakai apa adanya.
func TestPrintLabels(t *testing.T) {
	sh := pfmeaSheet(t)
	var got []string
	for _, c := range sh.Columns {
		l := c.Label
		if c.Vertical {
			l += "|"
		}
		got = append(got, l)
	}
	want := "Process Item No.,Process Step / Function,Requirement,Potential Failure Mode,Potential Effect(s) of Failure,SEV|,Class|," +
		"Potential Cause(s) / Mechanism(s) of Failure,Controls Prevention,OCC|,Controls Detection,DET|,RPN|,Recommended Action," +
		"Responsibility & Target Completion Date,Actions Taken & Completion Date,SEV|,OCC|,DET|,RPN|"
	if s := strings.Join(got, ","); s != want {
		t.Errorf("judul kolom:\n%s\ningin:\n%s", s, want)
	}
	if l, _ := printLabel("pfmea", template.Field{Kind: template.KindRating, RatingScale: "severity", Label: "S"}); l != "S" {
		t.Errorf("label pendek diganti menjadi %q", l)
	}
	if _, v := printLabel("cp", template.Field{Kind: template.KindSymbol, Label: "Special Characteristics"}); v {
		t.Error("judul simbol CP ditulis ke bawah")
	}
}

// TestSheetHTML: lembar isi di PDF.
func TestSheetHTML(t *testing.T) {
	page, err := HTML(pfmeaSheet(t))
	if err != nil {
		t.Fatal(err)
	}
	s := string(page)
	for _, no := range []string{">Rev<", "▲", "#d9d9d9; text-align: center; vertical-align: middle; }\nthead"} {
		if strings.Contains(s, no) {
			t.Errorf("lembar isi masih memuat %q", no)
		}
	}
	// Kolom tanpa grup menempati dua baris judul; judul nilai ditulis ke bawah.
	if got := strings.Count(s, `<th rowspan="2"`); got != 11 {
		t.Errorf("%d judul setinggi dua baris, ingin 11", got)
	}
	for _, want := range []string{"S<br>E<br>V", "Page 1 of 1", `class="frame"`, "Controls Prevention"} {
		if !strings.Contains(s, want) {
			t.Errorf("lembar isi tanpa %q", want)
		}
	}
	// Empat segitiga berisi 02: OCC dan RPN di bawah angka, dua di samping teks.
	if beside, below := strings.Count(s, `<svg class="rv"`), strings.Count(s, `<svg class="rn"`); beside != 2 || below != 2 {
		t.Errorf("segitiga di samping %d dan di bawah %d, ingin 2 dan 2", beside, below)
	}
	if !regexp.MustCompile(`<svg class="rv"[^>]*>.*?stroke="#ff0000".*?>02</text></svg>`).MatchString(s) {
		t.Error("segitiga tidak merah atau tidak berisi 02")
	}
}

// TestSheetXLSX: lembar isi di Excel, dengan susunan yang sama.
func TestSheetXLSX(t *testing.T) {
	sh := pfmeaSheet(t)
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	find := func(text string) (int, int) {
		rows, _ := f.GetRows("PFMEA")
		for r, row := range rows {
			for c, v := range row {
				if v == text {
					return c + 1, r + 1
				}
			}
		}
		t.Fatalf("Excel tanpa sel %q", text)
		return 0, 0
	}
	// Judul "SEV" digabung dua baris, ditulis ke bawah, tanpa warna isi.
	col, head := find("SEV")
	merged, _ := f.GetMergeCells("PFMEA")
	ok := false
	for _, m := range merged {
		ok = ok || (m.GetStartAxis() == cell(col, head) && m.GetEndAxis() == cell(col, head+1))
	}
	if !ok || col != 6 {
		t.Errorf("SEV di kolom %d, digabung dua baris: %v", col, ok)
	}
	id, _ := f.GetCellStyle("PFMEA", cell(col, head))
	style, _ := f.GetStyle(id)
	if style.Alignment == nil || style.Alignment.TextRotation != 255 || len(style.Fill.Color) != 0 || style.Font.Family != formFont {
		t.Errorf("gaya judul SEV: %+v", style)
	}
	// Garis tebal di bawah judul kolom dan di tepi lembar.
	side := func(col, row int, side string) int {
		id, _ := f.GetCellStyle("PFMEA", cell(col, row))
		style, _ := f.GetStyle(id)
		for _, b := range style.Border {
			if b.Type == side {
				return b.Style
			}
		}
		return 0
	}
	last := head + 1 + len(sh.Rows)
	if side(3, head+1, "bottom") != medium || side(1, 1, "left") != medium || side(20, last, "right") != medium || side(8, last, "bottom") != medium || side(8, 1, "top") != medium {
		t.Error("lembar tanpa bingkai tebal")
	}
	// Segitiga diikat ke sel yang berubah: OCC (kolom 10) dan RPN (13) di baris
	// pertama, Requirement (3) di baris ketiga, proses (2) di baris keempat.
	drawing := drawingXML(t, body)
	got := map[string]bool{}
	for _, m := range anchorRowRe.FindAllStringSubmatch(drawing, -1) {
		if strings.Contains(m[0], `prst="triangle"`) {
			got[m[1]+":"+m[2]] = strings.Contains(m[0], ">02<") && strings.Contains(m[0], `<a:srgbClr val="FF0000"`)
		}
	}
	first := head + 1 // baris isi pertama, dihitung dari nol
	for _, want := range []string{cellKey(9, first), cellKey(12, first), cellKey(2, first+2), cellKey(1, first+3)} {
		if !got[want] {
			t.Errorf("tidak ada segitiga merah 02 di %s: %v", want, got)
		}
	}
	if len(got) != 4 {
		t.Errorf("%d segitiga, ingin 4", len(got))
	}
	// Tulisan di sel bertanda digeser ke kanan segitiganya.
	id, _ = f.GetCellStyle("PFMEA", cell(3, first+3))
	if style, _ := f.GetStyle(id); style.Alignment == nil || style.Alignment.Indent == 0 {
		t.Error("tulisan di sel bertanda tertutup segitiga")
	}
	hf, _ := f.GetHeaderFooter("PFMEA")
	if !strings.Contains(hf.OddHeader, "Page &P of 1") || strings.Contains(hf.OddFooter, "Page") {
		t.Errorf("nomor halaman tidak di kanan atas: %+v", hf)
	}
}

// cellKey menulis jangkar shape: kolom dan baris mulai nol.
func cellKey(col, row int) string { return fmt.Sprintf("%d:%d", col, row) }

// TestExcelFontSize: lembar Excel selebar kertasnya, jadi tulisan tidak
// mengecil saat dicetak dan sama besar dengan PDF.
func TestExcelFontSize(t *testing.T) {
	sh := pfmeaSheet(t)
	total := 0.0
	for _, w := range widthsChars(sh) {
		total += excelColPx(w) * 0.75
	}
	if scale := (420 - 16) * mmPt / total; scale < 0.99 || scale > 1.02 {
		t.Errorf("skala cetak Excel %.3f, ingin sekitar 1", scale)
	}
}

// TestShapeFontSize: Excel hanya mau membuka berkas bila ukuran huruf shape
// bilangan bulat (perseratus point).
func TestShapeFontSize(t *testing.T) {
	for name, sh := range map[string]Sheet{"CP": tokairikaSheet(), "PFD": tokairikaPFD(), "PFMEA": pfmeaSheet(t)} {
		body, err := XLSX(sh)
		if err != nil {
			t.Fatal(err)
		}
		if bad := regexp.MustCompile(`sz="\d*\.[^"]*"`).FindString(drawingXML(t, body)); bad != "" {
			t.Errorf("%s: ukuran huruf %s", name, bad)
		}
	}
}

// TestDiagramMarks (E-167): langkah PFD yang berubah diberi segitiga di sampingnya.
func TestDiagramMarks(t *testing.T) {
	fields := []template.Field{{ID: "op", Area: template.AreaRow, Kind: template.KindOperationNumber, Label: "No"}, {ID: "pr", Area: template.AreaRow, Kind: template.KindProcess, Label: "Process"},
		{ID: "sy", Area: template.AreaRow, Kind: template.KindSelect, Key: "flow_symbol", Label: "Flow Symbol", Options: []template.Option{{Key: "process", Label: "Process"}, {Key: "decision", Label: "Decision"}}},
		{ID: "ng", Area: template.AreaRow, Kind: template.KindSelect, Key: "ng_disposition", Label: "NG Disposition", Options: []template.Option{{Key: "scrap", Label: "Scrap"}, {Key: "rework", Label: "Rework"}}}}
	row := func(id, op, name, symbol, ng string) document.SnapshotRow {
		return document.SnapshotRow{ID: id, OperationNumber: op, ProcessName: name, Content: map[string]any{"sy": symbol, "ng": ng}}
	}
	prev := document.Snapshot{DocumentType: "pfd", Rows: []document.SnapshotRow{row("a", "1", "Loading", "process", ""), row("b", "2", "AOI", "decision", "scrap")}}
	cur := document.Snapshot{Number: "SH-AB-001", DocumentType: "pfd", Revision: 1, Rows: []document.SnapshotRow{row("a", "1", "Loading", "process", ""), row("b", "2", "AOI", "decision", "rework"), row("c", "3", "Packing", "process", "")}}
	sh := Build(Input{Snapshot: cur, Previous: &prev, Format: template.FormatVersion{Fields: fields}, RevisionLabel: "-01",
		Layout: Layout{Paper: "A4", Orientation: "portrait", FontSize: 8, RevisionMarks: true, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}}})
	page, err := HTML(sh)
	if err != nil {
		t.Fatal(err)
	}
	var steps []string
	for _, m := range regexp.MustCompile(`data-mark="([^"]*)"`).FindAllStringSubmatch(string(page), -1) {
		steps = append(steps, m[1])
	}
	if strings.Join(steps, ",") != "2,3" {
		t.Errorf("langkah bertanda %v, ingin 2 dan 3", steps)
	}
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(drawingXML(t, body), `prst="triangle"`); got != 2 {
		t.Errorf("%d segitiga di Excel, ingin 2", got)
	}
}
