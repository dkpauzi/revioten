package printout

import (
	"archive/zip"
	"bytes"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/template"
)

// D-227 (E-147): kolom Process Flow Control Plan v1 cukup lebar untuk kotak
// NG di kiri dan lompatan di kanan, dan kotak NG lurus ke samping kiri.

// cpV1Fields: kolom baris Control Plan v1 yang tampil, menurut jenisnya.
func cpV1Fields() []template.Field {
	fields := []template.Field{{Kind: template.KindProcessFlow}, {Kind: template.KindOperationNumber}, {Kind: template.KindProcess}}
	for _, key := range []string{"machine_tool", "product_characteristic", "product_specification", "process_characteristic", "process_specification"} {
		fields = append(fields, template.Field{Kind: "text", Key: key})
	}
	fields = append(fields, template.Field{Kind: template.KindProductCharNo}, template.Field{Kind: template.KindProcessCharNo}, template.Field{Kind: template.KindSymbol})
	for _, key := range []string{"evaluation_technique", "control_method", "sample_frequency", "owner", "relevant_document", "pokayoke", "reaction_plan"} {
		fields = append(fields, template.Field{Kind: "text", Key: key})
	}
	return fields
}

// TestFlowColumnWidth: dengan layout bawaan (A3 landscape, margin 8 mm, tanda
// revisi), kolom Process Flow Control Plan v1 paling sedikit minFlowWidthMM.
func TestFlowColumnWidth(t *testing.T) {
	sh := Sheet{FlowColumn: 0, OpColumn: 1, ProcessColumn: 2}
	for _, f := range cpV1Fields() {
		sh.Columns = append(sh.Columns, Column{Label: f.Key, Width: defaultWidth(f)})
	}
	sh.Layout = Layout{Paper: "A3", Orientation: "landscape", FontSize: 7, RevisionMarks: true, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}}
	plan := BuildPlan(sh)
	if w := plan.ColumnsMM[0]; w < minFlowWidthMM {
		t.Errorf("kolom Process Flow %.1f mm, ingin paling sedikit %.0f mm", w, minFlowWidthMM)
	}
}

var ngRect = regexp.MustCompile(`<rect x="([0-9.]+)" y="([0-9.]+)" width="([0-9.]+)" height="([0-9.]+)" [^>]*data-ng-box`)

// TestNGBoxSideways: kotak NG sejajar dengan pusat simbol (lurus ke kiri),
// di kiri simbol, dan cukup lebar untuk tulisan REWORK.
func TestNGBoxSideways(t *testing.T) {
	const width = 41.5
	for _, symbol := range []string{"decision", "process"} {
		svg := FlowSVG(PlanPage{Rows: []int{0}, Nodes: []FlowNode{{Op: "5", Symbol: symbol, NG: "rework"}}}, []float64{0}, 12, width)
		m := ngRect.FindStringSubmatch(svg)
		if m == nil {
			t.Fatalf("%s: kotak NG tidak ada:\n%s", symbol, svg)
		}
		x, y, w, h := num(m[1]), num(m[2]), num(m[3]), num(m[4])
		w0, _ := flowSize(symbol)
		if mid := y + h/2; mid < nodeTopMM-0.01 || mid > nodeTopMM+0.01 {
			t.Errorf("%s: tengah kotak NG di %.2f, pusat simbol %.2f", symbol, mid, nodeTopMM)
		}
		if w < 12 {
			t.Errorf("%s: kotak NG %.2f mm, ingin paling sedikit 12 mm", symbol, w)
		}
		if x < 0 || x+w > flowX(width)-w0/2 {
			t.Errorf("%s: kotak NG %.2f..%.2f tidak di kiri simbol (%.2f)", symbol, x, x+w, flowX(width)-w0/2)
		}
		// Tulisan NG tidak mepet: panahnya paling sedikit 5,5 mm, dan kotaknya
		// tidak menempel di garis kolom (D-241).
		if gap := flowX(width) - w0/2 - x - w; gap < 5.49 || x < flowEdgeMM-0.01 {
			t.Errorf("%s: panah NG %.2f mm, kotak NG %.2f mm dari tepi", symbol, gap, x)
		}
	}
}

func num(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// jumpSteps: skenario pemilik (D-227). 20 AOI: OK langsung ke 40 (melewati
// VMI 30); 50 Finish 2nd side: No kembali ke 10 Loading PCB.
func jumpSteps() map[string]Step {
	return map[string]Step{
		"10": {Symbol: "process"},
		"20": {Symbol: "decision", Jump: "40", JumpLabel: "ok"},
		"30": {Symbol: "process", NG: "ncp"},
		"40": {Symbol: "process"},
		"50": {Symbol: "decision", Jump: "10", JumpLabel: "no"},
		"60": {Symbol: "process"},
	}
}

var jumpOps = []string{"10", "20", "30", "40", "50", "60"}

// TestFlowJumpsOnePage: lompatan maju menjadi garis, lompatan mundur menjadi
// sepasang konektor huruf; garis ke bawah mendapat label lawannya.
func TestFlowJumpsOnePage(t *testing.T) {
	pages := flowPages(jumpOps, nil, [][]int{{0, 1, 2, 3, 4, 5}}, jumpSteps())
	p := pages[0]
	if !reflect.DeepEqual(p.Lines, []FlowLine{{From: 1, To: 3}}) {
		t.Errorf("garis lompatan %+v, ingin 20 ke 40", p.Lines)
	}
	if n := p.Nodes[1]; n.Jump != "OK" || n.Down != "NG" || n.JumpOut != "" {
		t.Errorf("langkah 20: %+v", n)
	}
	if n := p.Nodes[4]; n.Jump != "No" || n.Down != "Yes" || n.JumpOut != "A" {
		t.Errorf("langkah 50: %+v", n)
	}
	if n := p.Nodes[0]; n.JumpIn != "A" {
		t.Errorf("langkah 10: konektor masuk %q, ingin A", n.JumpIn)
	}
}

// TestFlowJumpLetters: konektor halaman dan konektor lompatan memakai satu
// urutan huruf menurut urutan muncul, tanpa huruf ganda.
func TestFlowJumpLetters(t *testing.T) {
	pages := flowPages(jumpOps, nil, [][]int{{0, 1, 2}, {3, 4, 5}}, jumpSteps())
	// Urutan muncul: 10 (tujuan No dari 50) = A, 20 (OK ke 40, menyeberang
	// halaman) = B, bawah halaman 1 = C.
	got := []string{pages[0].Nodes[0].JumpIn, pages[0].Nodes[1].JumpOut, pages[0].Out, pages[1].In, pages[1].Nodes[0].JumpIn, pages[1].Nodes[1].JumpOut}
	want := []string{"A", "B", "C", "C", "B", "A"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("huruf %v, ingin %v", got, want)
	}
	if len(pages[0].Lines)+len(pages[1].Lines) != 0 {
		t.Errorf("lompatan menyeberang halaman tidak boleh menjadi garis: %+v %+v", pages[0].Lines, pages[1].Lines)
	}
}

// TestFlowJumpOverlap: Control Plan hanya punya satu jalur garis. Lompatan yang
// pendek mendapatnya, dan yang panjang menjadi konektor di luar garis itu.
func TestFlowJumpOverlap(t *testing.T) {
	steps := map[string]Step{"1": {Symbol: "decision", Jump: "4", JumpLabel: "ok"}, "2": {Symbol: "decision", Jump: "3", JumpLabel: "ok"}}
	pages := flowPages([]string{"1", "2", "3", "4"}, nil, [][]int{{0, 1, 2, 3}}, steps)
	p := pages[0]
	if !reflect.DeepEqual(p.Lines, []FlowLine{{From: 1, To: 2}}) || p.Nodes[0].JumpOut != "A" || p.Nodes[3].JumpIn != "A" {
		t.Errorf("garis %+v, langkah 1 %+v, langkah 4 %+v", p.Lines, p.Nodes[0], p.Nodes[3])
	}
}

// TestFlowJumpBlocked: kasus pemilik di Control Plan. OK dari AOI melewati
// konektor No milik 2nd side, jadi OK juga menjadi konektor.
func TestFlowJumpBlocked(t *testing.T) {
	steps := map[string]Step{"1": {Symbol: "process"}, "2": {Symbol: "decision", Jump: "5", JumpLabel: "ok"}, "3": {Symbol: "process"},
		"4": {Symbol: "decision", Jump: "1", JumpLabel: "no"}, "5": {Symbol: "process"}}
	p := flowPages([]string{"1", "2", "3", "4", "5"}, nil, [][]int{{0, 1, 2, 3, 4}}, steps)[0]
	if len(p.Lines) != 0 || p.Nodes[1].JumpOut != "B" || p.Nodes[4].JumpIn != "B" || p.Nodes[3].JumpOut != "A" || p.Nodes[0].JumpIn != "A" {
		t.Errorf("garis %+v, simbol %+v", p.Lines, p.Nodes)
	}
}

// TestJumpSharedLetter: dua lompatan ke langkah yang sama memakai satu huruf,
// dan konektor masuknya hanya satu.
func TestJumpSharedLetter(t *testing.T) {
	steps := map[string]Step{"1": {Symbol: "process"}, "2": {Symbol: "decision", Jump: "1", JumpLabel: "no"}, "3": {Symbol: "decision", Jump: "1", JumpLabel: "no"}}
	p := flowPages([]string{"1", "2", "3"}, nil, [][]int{{0, 1, 2}}, steps)[0]
	if p.Nodes[0].JumpIn != "A" || p.Nodes[1].JumpOut != "A" || p.Nodes[2].JumpOut != "A" {
		t.Errorf("huruf %+v", p.Nodes)
	}
}

// TestFlowJumpSections: tujuan dicari di bagian per PCB yang sama.
func TestFlowJumpSections(t *testing.T) {
	steps := map[string]Step{"1": {Symbol: "process"}, "2": {Symbol: "decision", Jump: "1", JumpLabel: "no"}}
	ops := []string{"", "1", "2", "", "1", "2"}
	sec := []string{"a", "a", "a", "b", "b", "b"}
	pages := flowPages(ops, sec, [][]int{{0, 1, 2, 3, 4, 5}}, steps)
	p := pages[0]
	if p.Nodes[1].JumpOut != "A" || p.Nodes[0].JumpIn != "A" || p.Nodes[3].JumpOut != "B" || p.Nodes[2].JumpIn != "B" {
		t.Errorf("lompatan per bagian: %+v", p.Nodes)
	}
	// Alur bagian kedua tidak tersambung ke bagian pertama (D-155, E-169):
	// tidak ada panah ke langkah pertamanya, dan tidak ada konektor halaman
	// bila halaman berganti tepat di antara dua bagian.
	if !p.Nodes[0].Start || p.Nodes[1].Start || !p.Nodes[2].Start || p.Nodes[3].Start {
		t.Errorf("langkah pertama setiap bagian: %+v", p.Nodes)
	}
	split := flowPages(ops, sec, [][]int{{0, 1, 2}, {3, 4, 5}}, steps)
	if split[0].Out != "" || split[1].In != "" {
		t.Errorf("konektor halaman %q ke %q di antara dua bagian", split[0].Out, split[1].In)
	}
}

// TestSectionSteps (E-169): nomor langkah yang sama di dua bagian per PCB
// memakai simbol bagiannya sendiri, di PFD (dari baris) dan di Control Plan
// (dari langkah PFD yang dibekukan, dengan kunci bagian).
func TestSectionSteps(t *testing.T) {
	in := Input{}
	in.Snapshot.DocumentType = "pfd"
	in.Format.Fields = []template.Field{{ID: "s", Area: "row", Key: "flow_symbol"}, {ID: "n", Area: "row", Key: "ng_disposition"},
		{ID: "j", Area: "row", Key: "jump_to"}, {ID: "l", Area: "row", Key: "jump_label"}}
	in.Snapshot.Sections = []document.SnapshotSection{{ID: "id-a", Name: "MAIN BOARD"}, {ID: "id-b", Name: "LED BOARD"}}
	in.Snapshot.Rows = []document.SnapshotRow{
		{SectionID: "id-a", OperationNumber: "1", ProcessName: "Loading", Content: map[string]any{"s": "process"}},
		{SectionID: "id-a", OperationNumber: "2", ProcessName: "AOI", Content: map[string]any{"s": "decision", "n": "scrap"}},
		{SectionID: "id-b", OperationNumber: "1", ProcessName: "Loading", Content: map[string]any{"s": "process"}},
		{SectionID: "id-b", OperationNumber: "2", ProcessName: "Router", Content: map[string]any{"s": "process"}},
		{SectionID: "id-b", OperationNumber: "3", ProcessName: "ICT", Content: map[string]any{"s": "decision", "j": "1", "l": "no"}},
	}
	in.Layout = Layout{Paper: "A4", Orientation: "portrait", MarginsMM: Margins{Top: 10, Right: 10, Bottom: 12, Left: 10}}
	cols := BuildPlan(Build(in)).Diagram[0].Columns
	if len(cols) != 2 || cols[0].Title != "MAIN BOARD" || cols[1].Title != "LED BOARD" || cols[0].Out != "" || cols[1].In != "" {
		t.Fatalf("kolom per bagian: %+v", cols)
	}
	if a, b := cols[0].Nodes[1].Step, cols[1].Nodes[1].Step; a.Symbol != "decision" || a.NG != "scrap" || b.Symbol != "process" || b.NG != "" {
		t.Errorf("langkah 2: %+v dan %+v", a, b)
	}
	if len(cols[1].Lines) != 1 || cols[1].Lines[0].To != 0 {
		t.Errorf("lompatan bagian kedua: %+v", cols[1].Lines)
	}

	steps := stepsOfFlow([]document.FlowStep{{SectionKey: "a", Operation: "2", Symbol: "decision", NG: "scrap"}, {SectionKey: "b", Operation: "2", Symbol: "process"}})
	p := flowPages([]string{"2", "2", "2"}, []string{"a", "b", "removed"}, [][]int{{0, 1, 2}}, steps)[0]
	if len(p.Nodes) == 0 || p.Nodes[0].NG != "scrap" {
		t.Fatalf("simbol per bagian: %+v", p.Nodes)
	}
	for section, want := range map[string]string{"a": "decision", "b": "process", "removed": "decision"} {
		if s, _ := stepOf(steps, section, "2"); s.Symbol != want {
			t.Errorf("bagian %s: %q, ingin %q", section, s.Symbol, want)
		}
	}
}

// TestJumpWarnings: tujuan yang tidak ada, ke diri sendiri, dan lompatan di
// simbol selain Decision.
func TestJumpWarnings(t *testing.T) {
	steps := map[string]Step{
		"1": {Symbol: "process", Jump: "3", JumpLabel: "ok"},
		"2": {Symbol: "decision", Jump: "2"},
		"3": {Symbol: "decision", Jump: "9"},
		"4": {Symbol: "decision", Jump: "1", JumpLabel: "no"},
	}
	got := jumpWarnings([]string{"1", "2", "3", "4"}, nil, steps)
	want := []PlanWarning{
		{Kind: WarnJumpNotDecision, Operation: "1", Target: "3"},
		{Kind: WarnJumpSelf, Operation: "2", Target: "2"},
		{Kind: WarnJumpUnknown, Operation: "3", Target: "9"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("peringatan\n got %+v\nwant %+v", got, want)
	}
}

// diagramJumpSteps: skenario pemilik sebagai langkah diagram PFD.
func diagramJumpSteps() []DiagramStep {
	steps := jumpSteps()
	var out []DiagramStep
	for _, op := range jumpOps {
		s := steps[op]
		out = append(out, DiagramStep{Op: op, Name: "Step " + op, Symbol: s.Symbol, NG: s.NG, Jump: s.Jump, JumpLabel: s.JumpLabel})
	}
	return out
}

// TestDiagramJumps: di kolom yang sama, lompatan maju dan mundur menjadi garis
// di jalur yang berbeda; di kolom yang berbeda menjadi konektor huruf yang
// berurutan dengan konektor kolom.
func TestDiagramJumps(t *testing.T) {
	pages := DiagramLayout(diagramJumpSteps(), 194, 250)
	c := pages[0].Columns[0]
	if !reflect.DeepEqual(c.Lines, []DiagramLine{{From: 1, To: 3, Lane: diagLaneMM}, {From: 4, To: 0, Lane: diagLaneMM + diagLaneStep}}) {
		t.Errorf("garis satu kolom: %+v", c.Lines)
	}
	if c.Nodes[1].Jump != "OK" || c.Nodes[1].Down != "NG" || c.Nodes[4].Down != "Yes" {
		t.Errorf("label: %+v", c.Nodes)
	}
	svg := DiagramSVG(pages[0], 194, 250)
	for _, want := range []string{`data-jump="line"`, `data-jump-label="OK"`, `data-jump-label="No"`, `data-down="Yes"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG tidak memuat %s", want)
		}
	}

	// Ruang untuk tiga langkah per kolom: 10, 20, 30 | 40, 50, 60.
	pages = DiagramLayout(diagramJumpSteps(), 194, 75)
	cols := pages[0].Columns
	if len(cols) != 2 {
		t.Fatalf("%d kolom, ingin 2", len(cols))
	}
	got := []string{cols[0].Nodes[0].JumpIn, cols[0].Nodes[1].JumpOut, cols[0].Out, cols[1].In, cols[1].Nodes[0].JumpIn, cols[1].Nodes[1].JumpOut}
	if want := []string{"A", "B", "C", "C", "B", "A"}; !reflect.DeepEqual(got, want) {
		t.Errorf("huruf %v, ingin %v", got, want)
	}
	for _, p := range diagramJumpParts(cols[0]) {
		if p.Kind == "conn" && p.X1+diagConnR > 194/2 {
			t.Errorf("konektor lompatan keluar dari kolom: %.2f", p.X1+diagConnR)
		}
	}
}

// TestFlowJumpsFit: di kolom Process Flow Control Plan v1 dengan bobot bawaan, garis,
// konektor, dan label lompatan muat di kanan, dan kotak NG 12 mm di kiri.
func TestFlowJumpsFit(t *testing.T) {
	sh := Sheet{FlowColumn: 0, OpColumn: 1, ProcessColumn: 2}
	for _, f := range cpV1Fields() {
		sh.Columns = append(sh.Columns, Column{Label: f.Key, Width: defaultWidth(f)})
	}
	sh.Layout = Layout{Paper: "A3", Orientation: "landscape", FontSize: 7, RevisionMarks: true, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}}
	width := BuildPlan(sh).ColumnsMM[0]
	cx := flowX(width)
	if x, w := ngBoxSpan(cx, shapeWMM+2); w < 12-0.01 || x < flowEdgeMM-0.01 {
		t.Errorf("kotak NG di kolom %.1f mm: x %.2f lebar %.2f", width, x, w)
	}
	pages := flowPages(jumpOps, nil, [][]int{{0, 1, 2, 3, 4, 5}}, jumpSteps())
	ys := make([]float64, len(pages[0].Nodes))
	for i := range ys {
		ys[i] = float64(i)*12 + nodeTopMM
	}
	same := func(v float64) float64 { return v }
	parts := cpJumpParts(pages[0], ys, cx, same)
	if len(parts) == 0 {
		t.Fatal("tidak ada gambar lompatan")
	}
	for _, p := range parts {
		right := math.Max(p.X1, p.X2)
		switch p.Kind {
		case "conn":
			right = p.X1 + connRMM
		case "label":
			right = p.X1 + 1.8
		}
		if right > width-0.3 {
			t.Errorf("%s %q sampai %.2f mm, kolom %.2f mm", p.Kind, p.Text, right, width)
		}
	}
	svg := FlowSVG(pages[0], []float64{0, 12, 24, 36, 48, 60}, 72, width)
	for _, want := range []string{`data-jump-label="OK"`, `data-jump-label="No"`, `data-down="NG"`, `data-down="Yes"`, `data-connector="A"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG tidak memuat %s", want)
		}
	}
}

// jumpFlow mengubah langkah Tokairika menjadi skenario lompatan pemilik:
// AOI (5.7.1) NG ke VMI di bawahnya, OK langsung ke Router (6.1); Dust
// removal (6.2) diganti Finish 2nd side: Yes lanjut, No kembali ke Loading
// PCB (5.1).
func jumpFlow(steps map[string]Step, names []string, ops []string) []string {
	steps["5.7.1"] = Step{Symbol: "decision", Jump: "6.1", JumpLabel: "ok"}
	steps["6.2"] = Step{Symbol: "decision", Jump: "5.1", JumpLabel: "no"}
	for i, op := range ops {
		if op == "6.2" {
			names[i] = "Finish 2nd side"
		}
	}
	return names
}

// jumpCP: CP Tokairika dengan kolom Control Plan v1 dan lompatan pemilik.
func jumpCP() Sheet {
	cp := tokairikaSheet()
	cp.Columns = nil
	for _, f := range cpV1Fields() {
		label := f.Key
		switch f.Kind {
		case template.KindProcessFlow:
			label = "Process Flow"
		case template.KindOperationNumber:
			label = "No"
		case template.KindProcess:
			label = "Process Name / Operation Description"
		}
		cp.Columns = append(cp.Columns, Column{Label: label, Width: defaultWidth(f)})
	}
	for i := range cp.Rows {
		cells := []string{"", cp.Ops[i], "", "Barcode Scanner"}
		for len(cells) < len(cp.Columns) {
			cells = append(cells, "--")
		}
		cp.Rows[i].Cells = cells
	}
	cp.Layout = Layout{Paper: "A3", Orientation: "landscape", FontSize: 7, RevisionMarks: true, Cover: true, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}}
	cp.Processes = jumpFlow(cp.Steps, cp.Processes, cp.Ops)
	for i := range cp.Rows {
		cp.Rows[i].Cells[2] = cp.Processes[i]
	}
	return cp
}

// writeJumpSamples menulis contoh CP dan PFD dengan lompatan untuk diperiksa
// mata: sample-cp-jump dan sample-pfd-jump, dan yang sama dengan dua bagian
// per PCB: sample-cp-pcb dan sample-pfd-pcb (HTML, PDF, Excel).
func writeJumpSamples(t *testing.T, dir string) {
	pfd := tokairikaPFD()
	pfd.Processes = jumpFlow(pfd.Steps, pfd.Processes, pfd.Ops)
	for name, sh := range map[string]Sheet{"sample-cp-jump": jumpCP(), "sample-pfd-jump": pfd,
		"sample-cp-pcb": twoBoards(jumpCP()), "sample-pfd-pcb": twoBoards(pfd)} {
		page, err := HTML(sh)
		if err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, name+".html"), page, 0o600)
		if browser, err := FindBrowser(""); err == nil {
			if pdf, err := PDF(t.Context(), browser, page); err == nil {
				_ = os.WriteFile(filepath.Join(dir, name+".pdf"), pdf, 0o600)
			}
		}
		if body, err := XLSX(sh); err == nil {
			_ = os.WriteFile(filepath.Join(dir, name+".xlsx"), body, 0o600)
		}
	}
}

// TestJumpXLSX: Excel menggambar konektor lompatan sebagai shape juga: dua
// per batas halaman dan dua untuk No dari Finish 2nd side ke Loading PCB.
func TestJumpXLSX(t *testing.T) {
	sh := jumpCP()
	plan := BuildPlan(sh)
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	drawing := ""
	for _, zf := range zr.File {
		if strings.HasPrefix(zf.Name, "xl/drawings/drawing") && strings.HasSuffix(zf.Name, ".xml") {
			rc, _ := zf.Open()
			data, _ := io.ReadAll(rc)
			rc.Close()
			drawing += string(data)
		}
	}
	if got, want := strings.Count(drawing, `prst="ellipse"`), 2*(len(plan.Pages)-1)+2; got != want {
		t.Errorf("%d konektor di Excel, ingin %d", got, want)
	}
	for _, label := range []string{">OK<", ">No<", ">Yes<"} {
		if !strings.Contains(drawing, label) {
			t.Errorf("Excel tidak memuat label %s", label)
		}
	}
}

// twoBoards mengulang isi satu lembar menjadi dua bagian per PCB (D-155).
// Bagian kedua tidak punya cabang NG, jadi simbolnya berbeda dari bagian
// pertama walaupun nomor langkahnya sama (E-169).
func twoBoards(sh Sheet) Sheet {
	out := sh
	out.Rows, out.Ops, out.Processes, out.Sections = nil, nil, nil, nil
	out.Steps = map[string]Step{}
	for _, board := range []string{"MAIN BOARD", "LED BOARD"} {
		out.Rows, out.Ops, out.Processes, out.Sections = append(out.Rows, Row{Section: board}), append(out.Ops, ""), append(out.Processes, ""), append(out.Sections, board)
		out.Steps[stepKey(board, "")] = Step{}
		for i, r := range sh.Rows {
			out.Rows, out.Ops, out.Processes, out.Sections = append(out.Rows, r), append(out.Ops, sh.Ops[i]), append(out.Processes, sh.Processes[i]), append(out.Sections, board)
		}
		for op, step := range sh.Steps {
			if board == "LED BOARD" {
				step.NG = ""
			}
			out.Steps[stepKey(board, op)] = step
		}
	}
	return out
}
