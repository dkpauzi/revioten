package printout

import (
	"fmt"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dkpauzi/revioten/internal/document"
)

// Sesi Q4 · Lembar depan QCPC (D-252): alur, daftar part, catatan, dan kotak
// tanda tangan di A4 mendatar. Isinya karangan, sama dengan bagian 4
// docs/rencana/mockup-qcpc.html.

// frontPartsIn meniru daftar part di mockup.
var frontPartsIn = []document.FrontPart{
	{Number: "12A345-6789", Name: "MAIN BOARD LH", Material: "-", Sourcing: document.SourcingIn, Supplier: "PT. PABRIK CONTOH"},
	{Number: "PCB-0001-A", Name: "PCB 4 layer", Material: "FR-4", Sourcing: document.SourcingOut, Supplier: "PT. PCB CONTOH"},
	{Number: "RES-0103-J", Name: "Resistor 10k", Material: "Ceramic", Sourcing: document.SourcingOut, Supplier: "CV. KOMPONEN SATU"},
	{Number: "SLD-0305-P", Name: "Solder paste", Material: "SAC305", Sourcing: document.SourcingOut, Supplier: "CV. SOLDER CONTOH"},
}

// frontFlowIn memberi langkah PFD dari baris qcpcRows, dengan lambang form.
// AOI (langkah 8) melompati pemeriksaan visual ke langkah 10.
func frontFlowIn() []document.FlowStep {
	symbols := map[string]string{"2": "quantity_quality", "3": "storage", "5": "quality", "8": "quality", "9": "quality", "11": "quality", "12": "process_quality", "13": "wip", "14": "shipment"}
	var out []document.FlowStep
	for _, r := range qcpcRows {
		if len(out) > 0 && out[len(out)-1].Operation == r[0] {
			continue
		}
		s := document.FlowStep{Operation: r[0], ProcessID: "p-" + r[1], ProcessName: r[1], Symbol: "process", RowID: "pfd-" + r[0], QCPCSymbol: symbols[r[0]]}
		if s.QCPCSymbol == "" {
			s.QCPCSymbol = "process"
		}
		if s.Operation == "8" {
			s.Symbol, s.NG, s.Jump, s.JumpLabel = "decision", "ncp", "10", "ok"
		}
		out = append(out, s)
	}
	return out
}

// frontInput adalah qcpcInput dengan isi lembar depan yang sama di kedua
// revisi.
func frontInput() Input {
	in := qcpcInput()
	in.Snapshot.Flow, in.Previous.Flow = frontFlowIn(), frontFlowIn()
	in.Snapshot.Parts = append([]document.FrontPart{}, frontPartsIn...)
	in.Previous.Parts = append([]document.FrontPart{}, frontPartsIn...)
	return in
}

func fronts(t *testing.T, in Input) []frontSheet {
	t.Helper()
	return qcpcLayout(Build(in)).Front
}

// texts memberi semua tulisan satu lembar depan, dari kotak dan gambarnya.
func (f frontSheet) texts() []string {
	var out []string
	for _, c := range f.Cells {
		if c.Text != "" {
			out = append(out, c.Text)
		}
	}
	for _, p := range f.Drawing {
		if p.Text != "" {
			out = append(out, p.Text)
		}
	}
	return out
}

func (f frontSheet) count(kind string) int {
	n := 0
	for _, p := range f.Drawing {
		if p.Kind == kind {
			n++
		}
	}
	return n
}

// has menghitung kotak atau gambar bertulisan persis text.
func (f frontSheet) has(text string) int {
	n := 0
	for _, s := range f.texts() {
		if s == text {
			n++
		}
	}
	return n
}

// TestFrontSheet: isi lembar depan sama dengan mockup.
func TestFrontSheet(t *testing.T) {
	list := fronts(t, frontInput())
	if len(list) != 1 {
		t.Fatalf("%d lembar depan, ingin 1", len(list))
	}
	f := list[0]
	for _, s := range []string{"QUALITY CONTROL PROCESS CHART", "DIAGRAM FLOW PROCESS", "LAMBANG dan SIMBOL FLOW PROCESS", "IDENTIFIKASI INPUT PROSES", "CATATAN PENGENDALIAN DOKUMEN",
		"= PROSES", "= SHIPMENT/DELIVERY", "PT. INDONESIA KOITO", "12A345-6789", "MATERIAL\n(Base on Dwg)", "NOMOR PART", "PCB-0001-A", "CV. SOLDER CONTOH",
		"1. Part Receiving", "14. Delivery", "OK", "NG", "05-Feb-24", "Change SPI solder volume limit", "Dibuat", "Andi", "Budi", "Citra", "Process. Eng", "NPI Manager"} {
		if f.has(s) == 0 {
			t.Errorf("tulisan %q tidak ada", s)
		}
	}
	if got := f.count(drawSymbol); got != 14+8 {
		t.Errorf("%d lambang, ingin 14 langkah dan 8 di legenda", got)
	}
	if got := f.has("O"); got != 4 {
		t.Errorf("%d tanda SOURCING, ingin 4", got)
	}
	// Kotak customer: Diperiksa dan Disetujui, sama dengan kotak supplier.
	if f.has("Diperiksa") != 2 || f.has("Disetujui") != 2 {
		t.Errorf("Diperiksa %d kali, Disetujui %d kali, ingin 2", f.has("Diperiksa"), f.has("Disetujui"))
	}
	// Tidak ada yang berubah sejak revisi sebelumnya, jadi tanpa segitiga.
	if f.marks() != 0 {
		t.Errorf("%d segitiga, ingin 0", f.marks())
	}
}

func (f frontSheet) marks() int {
	n := f.count(drawMark)
	for _, c := range f.Cells {
		if c.Mark {
			n++
		}
	}
	return n
}

// TestFrontCells: kotak tidak saling menimpa dan tidak keluar dari bingkai,
// juga dengan tulisan panjang dan lima penanda tangan.
func TestFrontCells(t *testing.T) {
	long := frontInput()
	long.Snapshot.PartNumbers = []string{"12A345-6789", "12A345-6790", "12A345-6791", "12A345-6792", "12A345-6793", "12A345-6794", "12A345-6795", "12A345-6796", "12A345-6797"}
	long.Snapshot.Parts[1].Name = "PRINTED CIRCUIT BOARD FOUR LAYER WITH IMMERSION GOLD FINISH AND BLUE SOLDER MASK"
	long.History[1].Description = strings.Repeat("Change the storage humidity limit and add a label check. ", 6)
	for i := range 2 {
		long.Slots = append(long.Slots, Slot{Title: "QA / QC Manager", Stage: "approved", Names: []string{fmt.Sprintf("Bartholomeus Contoh Panjang %d", i)}, Signed: "Signed digitally 2026-12-01"})
	}
	for name, in := range map[string]Input{"mockup": frontInput(), "panjang": long} {
		for _, f := range fronts(t, in) {
			for i, a := range f.Cells {
				if a.X < 0 || a.Y < 0 || a.X+a.W > frontW+0.01 || a.Y+a.H > frontH+0.01 {
					t.Errorf("%s: kotak %q keluar dari bingkai: %+v", name, a.Text, a)
				}
				for _, l := range strings.Split(a.Text, "\n") {
					if !a.Arial && narrowMM(l, a.Pt) > a.W*1.08 {
						t.Errorf("%s: tulisan %q lebih lebar dari kotaknya", name, l)
					}
				}
				for _, b := range f.Cells[i+1:] {
					if a.X+0.01 < b.X+b.W && b.X+0.01 < a.X+a.W && a.Y+0.01 < b.Y+b.H && b.Y+0.01 < a.Y+a.H {
						t.Errorf("%s: kotak %q menimpa %q", name, a.Text, b.Text)
					}
				}
			}
		}
	}
}

// TestFrontNotes: catatan pengendalian dokumen selalu mengisi kotaknya sampai
// bawah. Bila riwayatnya tidak muat, revisi terbaru yang ditulis, dan baris
// pertama menyebut revisi mana yang hanya ada di cover internal (D-253).
func TestFrontNotes(t *testing.T) {
	for n := range 14 {
		in := frontInput()
		in.History = nil
		for i := range n {
			in.History = append(in.History, HistoryRow{Revision: fmt.Sprintf("%02d", i), Date: "2026-10-23", Description: strings.Repeat("Change the storage humidity limit. ", 1+i%3)})
		}
		height, last, first, notices := 0.0, "", "", []string(nil)
		for _, c := range fronts(t, in)[0].Cells {
			if c.X == frontLeftW && c.W == 10 {
				height += c.H
				if c.Text != "" {
					last = c.Text
					if first == "" {
						first = c.Text
					}
				}
			}
			if strings.Contains(c.Text, "see the internal cover") {
				notices = append(notices, c.Text)
				if c.Y > frontH-frontNoteRows*frontBlockMM+0.01 || strings.Contains(c.Text, "\n") {
					t.Errorf("%d revisi: %q bukan satu baris di paling atas", n, c.Text)
				}
			}
		}
		var want []string
		switch {
		case first == "1":
			want = []string{"Revision 0: see the internal cover"}
		case n > 0 && first != "0":
			oldest, _ := strconv.Atoi(first)
			want = []string{fmt.Sprintf("Revisions 0 to %d: see the internal cover", oldest-1)}
		}
		if !slices.Equal(notices, want) {
			t.Errorf("%d revisi mulai dari %q: keterangan %q, ingin %q", n, first, notices, want)
		}
		if n == 13 && len(notices) == 0 {
			t.Error("13 revisi: tidak ada keterangan bahwa riwayatnya tidak lengkap")
		}
		if want := frontNoteRows * frontBlockMM; height < want-0.01 || height > want+0.01 {
			t.Errorf("%d revisi: tinggi catatan %.2f mm, ingin %.2f", n, height, want)
		}
		if n > 0 && last != strconv.Itoa(n-1) {
			t.Errorf("%d revisi: revisi terbawah %q", n, last)
		}
	}
}

// longFlow memberi alur sepanjang n langkah tanpa lompatan.
func longFlow(n int) []document.FlowStep {
	var out []document.FlowStep
	for i := range n {
		op := strconv.Itoa(i + 1)
		out = append(out, document.FlowStep{Operation: op, ProcessID: "p" + op, ProcessName: "Solder Paste Inspection", RowID: "r" + op, QCPCSymbol: document.FlowSymbols[i%8].Key})
	}
	return out
}

// TestFrontFlowSheets: sampai 14 langkah dua kolom, sampai 30 langkah tiga
// kolom, dan sisanya di lembar berikutnya dengan nomor langkah sambungannya.
func TestFrontFlowSheets(t *testing.T) {
	for _, c := range []struct{ steps, sheets, columns int }{{1, 1, 1}, {7, 1, 1}, {8, 1, 2}, {14, 1, 2}, {15, 1, 3}, {30, 1, 3}, {31, 2, 3}, {61, 3, 3}} {
		in := frontInput()
		in.Snapshot.Flow, in.Previous = longFlow(c.steps), nil
		list := fronts(t, in)
		if len(list) != c.sheets {
			t.Errorf("%d langkah: %d lembar, ingin %d", c.steps, len(list), c.sheets)
			continue
		}
		steps, columns := 0, map[float64]bool{}
		for _, f := range list {
			for _, p := range f.Drawing {
				if p.Kind == drawSymbol && p.K > 0.5 {
					steps++
					columns[p.X] = true
				}
			}
		}
		if steps != c.steps || len(columns) != c.columns {
			t.Errorf("%d langkah: %d tergambar di %d kolom, ingin %d kolom", c.steps, steps, len(columns), c.columns)
		}
		if c.sheets > 1 && (list[0].has("→ 31") != 1 || list[1].has("30 →") != 1) {
			t.Errorf("%d langkah: sambungan ke lembar berikutnya tidak ditulis", c.steps)
		}
	}
}

// TestFrontPartSheets: 39 baris part satu lembar. Lembar tambahannya tidak
// mengulang alur, tetapi menunjuk halamannya.
func TestFrontPartSheets(t *testing.T) {
	in := frontInput()
	in.Previous = nil
	in.Snapshot.Parts = nil
	for i := range 45 {
		in.Snapshot.Parts = append(in.Snapshot.Parts, document.FrontPart{Number: fmt.Sprintf("PN-%03d", i+1), Name: "Chip", Sourcing: document.SourcingOut})
	}
	list := fronts(t, in)
	if len(list) != 2 {
		t.Fatalf("%d lembar, ingin 2", len(list))
	}
	if list[0].has("PN-039") != 1 || list[0].has("PN-040") != 0 || list[1].has("PN-040") != 1 || list[1].has("45") != 1 {
		t.Error("part ke-40 tidak pindah ke lembar kedua, atau nomor urutnya tidak berlanjut")
	}
	if list[1].has("See page 1") != 1 || list[1].has("1. Part Receiving") != 0 {
		t.Error("lembar kedua mengulang alur, atau tidak menunjuk halamannya")
	}
	// Setiap lembar tetap berisi 39 baris, juga yang kosong.
	for i, f := range list {
		rows := 0
		for _, c := range f.Cells {
			if c.X == frontLeftW && c.Pt == frontPartFont {
				rows++
			}
		}
		if rows != frontPartRows {
			t.Errorf("lembar %d: %d baris part", i+1, rows)
		}
	}
}

// boardsInput: dua PCB dengan alur dan part masing-masing.
func boardsInput() Input {
	in := frontInput()
	in.Previous = nil
	in.Snapshot.PartNumbers, in.Snapshot.PartNames = []string{"PN-LH", "PN-RH"}, []string{"MAIN BOARD LH", "MAIN BOARD RH"}
	in.Snapshot.Sections = []document.SnapshotSection{{ID: "s1", Name: "LH", PartNumbers: []string{"PN-LH"}}, {ID: "s2", Name: "RH", PartNumbers: []string{"PN-RH"}}}
	in.SectionKeys = map[string]string{"s1": "a", "s2": "b"}
	rows, flow, parts := in.Snapshot.Rows, in.Snapshot.Flow, in.Snapshot.Parts
	in.Snapshot.Rows, in.Snapshot.Flow, in.Snapshot.Parts = nil, nil, nil
	for i, key := range []string{"a", "b"} {
		for _, r := range rows {
			r.ID, r.SectionID = r.ID+key, in.Snapshot.Sections[i].ID
			in.Snapshot.Rows = append(in.Snapshot.Rows, r)
		}
		for _, s := range flow {
			s.SectionKey, s.RowID = key, s.RowID+key
			in.Snapshot.Flow = append(in.Snapshot.Flow, s)
		}
	}
	for i, p := range parts {
		p.SectionKey = []string{"a", "b"}[i%2]
		in.Snapshot.Parts = append(in.Snapshot.Parts, p)
	}
	return in
}

// TestFrontBoards: setiap PCB punya lembar depan dengan part-nya sendiri, dan
// semua lembar depan ada di depan tabel.
func TestFrontBoards(t *testing.T) {
	sh := Build(boardsInput())
	q := qcpcLayout(sh)
	if len(q.Front) != 2 {
		t.Fatalf("%d lembar depan, ingin 2", len(q.Front))
	}
	if q.Front[0].has("PN-LH") != 1 || q.Front[0].has("PN-RH") != 0 || q.Front[1].has("PN-RH") != 1 {
		t.Error("nomor part lembar depan tidak mengikuti PCB-nya")
	}
	if q.Front[0].has("PCB-0001-A") != 0 || q.Front[1].has("PCB-0001-A") != 1 || q.Front[1].count(drawSymbol) != 14+8 {
		t.Error("daftar part atau alur bercampur antar PCB")
	}
	page := qcpcHTML(t, sh)
	total := q.Count()
	last := -1
	for i := range total {
		at := strings.Index(page, fmt.Sprintf("Page %d of %d", i+1, total))
		if at <= last {
			t.Fatalf("halaman %d dari %d tidak ada atau tidak berurutan", i+1, total)
		}
		last = at
	}
	if strings.LastIndex(page, `class="front"`) > strings.Index(page, `class="sheet"`) {
		t.Error("lembar depan ada sesudah tabel")
	}
}

// TestFrontMarks: lambang, langkah, dan part yang berubah mendapat segitiga
// (D-241); part baru ditandai sekali.
func TestFrontMarks(t *testing.T) {
	in := frontInput()
	in.Snapshot.Flow[2].QCPCSymbol = "process"
	in.Snapshot.Parts[1].Supplier, in.Snapshot.Parts[1].Material = "PT. PCB BARU", "CEM-3"
	in.Snapshot.Parts = append(in.Snapshot.Parts, document.FrontPart{Number: "LBL-01", Name: "Label", Supplier: "CV. LABEL"})
	f := fronts(t, in)[0]
	if f.count(drawMark) != 1 {
		t.Errorf("%d segitiga di alur, ingin 1", f.count(drawMark))
	}
	var marked []string
	for _, c := range f.Cells {
		if c.Mark {
			marked = append(marked, c.Text)
		}
	}
	if got := strings.Join(marked, "|"); got != "CEM-3|PT. PCB BARU|LBL-01" {
		t.Errorf("part bertanda: %s", got)
	}
	wantCount(t, "segitiga di HTML", qcpcHTML(t, Build(in)), `class="qf-m"`, 3)

	// Revisi pertama, layout tanpa tanda revisi, dan revisi sebelumnya yang
	// belum punya lembar depan tidak menandai alur.
	first := in
	first.Previous = nil
	plain := in
	plain.Layout.RevisionMarks = false
	old := frontInput()
	old.Previous.Flow = nil
	for name, c := range map[string]Input{"revisi pertama": first, "tanpa tanda": plain, "tanpa alur lama": old} {
		if n := fronts(t, c)[0].marks(); n != 0 {
			t.Errorf("%s: %d segitiga", name, n)
		}
	}
	// Snapshot sebelum sesi Q3 tidak punya ID baris dan lambang: langkahnya
	// dicocokkan lewat nomor dan proses, dengan lambang bawaan.
	before := frontInput()
	for i := range before.Previous.Flow {
		before.Previous.Flow[i].RowID, before.Previous.Flow[i].QCPCSymbol = "", ""
	}
	for i := range before.Snapshot.Flow {
		before.Snapshot.Flow[i].QCPCSymbol = document.DefaultFlowSymbol(before.Snapshot.Flow[i].Symbol)
	}
	if n := fronts(t, before)[0].marks(); n != 0 {
		t.Errorf("snapshot lama: %d segitiga", n)
	}
}

// TestFrontQR: gambar QR ada di cover internal. Tanpa cover itu, QR pindah ke
// lembar depan, supaya cetakannya tetap bisa diperiksa (M6.5).
func TestFrontQR(t *testing.T) {
	in := frontInput()
	in.QRPNG = in.Logo
	for _, cover := range []bool{true, false} {
		in.Layout.Cover = cover
		if got := fronts(t, in)[0].QR; got == cover {
			t.Errorf("cover internal %v: QR di lembar depan %v", cover, got)
		}
	}
}

var frontGroupRe = regexp.MustCompile(`<g data-flow="([a-z_]+)" transform="translate\(([\d.-]+) ([\d.-]+)\) scale\(([\d.]+)\)`)

// readFront membaca garis dan benda dari SVG lembar depan. Bentuk lambang
// diambil dari tepi luarnya.
func readFront(svg string) (lines []segment, boxes []box) {
	shapes := map[string]box{
		"process": {shape: "ellipse", hw: 5.7, hh: 4.4}, "quality": {shape: "diamond", hw: 6.2, hh: 4.4}, "quantity": {shape: "rect", hw: 6.2, hh: 3.5},
		"storage": {shape: "up", hw: 6.2, hh: 4.4}, "wip": {shape: "ellipse", hw: 3.4, hh: 2.2}, "quantity_quality": {shape: "rect", hw: 6.2, hh: 4.4},
		"process_quality": {shape: "ellipse", hw: 6.2, hh: 4.4}, "shipment": {shape: "down", hw: 6.2, hh: 4.4},
	}
	for _, m := range frontGroupRe.FindAllStringSubmatch(svg, -1) {
		n := func(i int) float64 { v, _ := strconv.ParseFloat(m[i], 64); return v }
		b := shapes[m[1]]
		b.name, b.x, b.y, b.hw, b.hh = "lambang "+m[1], n(2), n(3), b.hw*n(4), b.hh*n(4)
		boxes = append(boxes, b)
	}
	for _, e := range strings.Split(svg, "<") {
		n := func(name string) float64 { v, _ := strconv.ParseFloat(attr(e, name), 64); return v }
		switch {
		case strings.HasPrefix(e, "line "):
			lines = append(lines, segment{n("x1"), n("y1"), n("x2"), n("y2")})
		case strings.HasPrefix(e, "text ") && !strings.Contains(e, "#e00000"): // bukan nomor di segitiga revisi
			_, text, _ := strings.Cut(e, ">")
			b := box{"tulisan " + text, "text", n("x"), n("y"), narrowMM(text, n("font-size")/ptMM) / 2, n("font-size") * 0.4}
			if attr(e, "text-anchor") != "middle" {
				b.x += b.hw
			}
			boxes = append(boxes, b)
		}
	}
	return lines, boxes
}

// frontCase memeriksa satu alur; jumps[i] adalah langkah tujuan langkah ke-i,
// atau -1.
func frontCase(t *testing.T, jumps []int, labels []string) bool {
	t.Helper()
	var steps []frontStep
	for i, to := range jumps {
		s := document.FlowStep{Operation: strconv.Itoa(i + 1), ProcessName: "Solder Paste Printing", QCPCSymbol: document.FlowSymbols[(i*5+len(jumps))%8].Key}
		if to >= 0 {
			s.Symbol, s.Jump, s.JumpLabel = "decision", strconv.Itoa(to+1), labels[i%len(labels)]
		}
		steps = append(steps, frontStep{FlowStep: s, Mark: i%4 == 0})
	}
	symbols := 0
	for p, page := range frontFlow(steps) {
		svg := frontSVG(append(frontLegend(), page...), "2")
		lines, boxes := readFront(svg)
		if got := hits(lines, boxes); len(got) > 0 {
			t.Errorf("%d langkah, lompatan %v, lembar %d:\n  %s", len(jumps), jumps, p+1, strings.Join(got, "\n  "))
			return false
		}
		for _, b := range boxes {
			if strings.HasPrefix(b.name, "lambang") {
				symbols++
			}
			if b.x-b.hw < 0 || b.x+b.hw > frontLeftW || b.y+b.hh > frontH-frontDrawY {
				t.Errorf("%d langkah: %s keluar dari panel", len(jumps), b.name)
				return false
			}
		}
		for _, l := range lines {
			if min(l.x1, l.x2) < 0.5 || max(l.x1, l.x2) > frontLeftW-0.5 || max(l.y1, l.y2) > frontH-frontDrawY-0.5 {
				t.Errorf("%d langkah: garis %v keluar dari panel", len(jumps), l)
				return false
			}
		}
	}
	// Pemeriksaannya hanya berarti bila semua lambang terbaca; delapan di
	// antaranya legenda setiap lembar.
	if want := len(steps) + 8*((len(steps)+frontInPage-1)/frontInPage); symbols != want {
		t.Errorf("%d lambang terbaca dari %d", symbols, want)
		return false
	}
	return true
}

// TestFrontNoCollisions mencoba setiap pasangan lompatan di alur 9 langkah
// (dua kolom), lalu alur acak sampai 45 langkah (tiga kolom, dua lembar).
func TestFrontNoCollisions(t *testing.T) {
	const n = 9
	failed := 0
	run := func(jumps []int) {
		if failed < 5 && !frontCase(t, jumps, []string{"ok", "no", "ng", "yes"}) {
			failed++
		}
	}
	for a := range n {
		for b := a; b < n; b++ {
			for toA := range n {
				for toB := range n {
					if toA == a || toB == b || a == b && toA != toB {
						continue
					}
					jumps := noJumps(n)
					jumps[a], jumps[b] = toA, toB
					run(jumps)
				}
			}
		}
	}
	rnd := rand.New(rand.NewSource(1))
	for range 800 {
		jumps := noJumps(2 + rnd.Intn(44))
		for range rnd.Intn(8) {
			if from, to := rnd.Intn(len(jumps)), rnd.Intn(len(jumps)); from != to {
				jumps[from] = to
			}
		}
		run(jumps)
	}
}
