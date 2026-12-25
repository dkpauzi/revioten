package printout

// Rencana halaman (C3, D-122, G11): satu perhitungan untuk pratinjau, PDF, dan
// Excel, supaya ketiganya punya pemisah halaman, simbol Process Flow, dan
// konektor yang sama.
//
// Tinggi baris tidak bisa diukur di server, jadi diperkirakan dari panjang
// teks dan lebar kolom, lalu dipakai sebagai tinggi tetap di ketiga keluaran.
// Perkiraannya sengaja sedikit longgar, supaya teks tidak terpotong.

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Step adalah satu langkah PFD: simbol alur, untuk inspeksi arah NG
// (R-DOC-09), dan lompatan ke langkah lain (D-227): Jump nomor langkah
// tujuan, JumpLabel ok, ng, yes, atau no.
type Step struct {
	Symbol    string
	NG        string
	Jump      string
	JumpLabel string
}

// FlowNode adalah satu simbol di kolom Process Flow: baris ke-Row di halamannya.
type FlowNode struct {
	Row    int
	Op     string
	Symbol string
	NG     string
	// TopMM: pusat simbol dari atas barisnya. Biasanya nodeTopMM; di baris
	// paling atas halaman yang punya konektor masuk, simbolnya digeser ke
	// bawah konektor (D-226). 0 dianggap nodeTopMM.
	TopMM float64
	// Lompatan (D-227). Jump: label garis lompatan (OK, NG, Yes, No); Down:
	// label garis lurus ke bawah (lawan Jump, atau OK di belah ketupat yang
	// punya kotak NG). JumpOut: huruf konektor lompatan yang keluar dari
	// simbol ini; JumpIn: huruf konektor lompatan yang menuju simbol ini.
	Jump    string
	Down    string
	JumpOut string
	JumpIn  string
	// Start: langkah pertama dokumen atau bagian per PCB, tanpa garis alur
	// dari atasnya (D-155).
	Start bool
}

// FlowLine adalah lompatan maju di satu halaman, digambar sebagai garis di
// kanan alur: dari simbol ke-From ke simbol ke-To di Nodes halaman itu.
type FlowLine struct {
	From, To int
}

// centerMM memberi pusat simbol dari atas barisnya.
func (n FlowNode) centerMM() float64 {
	if n.TopMM == 0 {
		return nodeTopMM
	}
	return n.TopMM
}

// PlanPage adalah satu halaman: indeks baris Sheet.Rows, simbol alur, dan
// konektor di atas (In) dan di bawah (Out) halaman bila alur berlanjut.
type PlanPage struct {
	Rows  []int
	Nodes []FlowNode
	In    string
	Out   string
	Lines []FlowLine
	// Filled: halaman ini berakhir lebih awal karena baris awal langkah
	// dipindah ke halaman berikutnya, jadi baris terakhirnya dipertinggi
	// sampai halaman penuh (D-226).
	Filled bool
}

// Plan adalah rencana halaman satu cetakan. Semua ukuran dalam milimeter.
type Plan struct {
	PaperW, PaperH float64
	ContentW       float64   // lebar area isi (kertas dikurangi margin kiri dan kanan)
	HeadMM         float64   // kepala form: judul, isian header, blok tanda tangan
	TheadMM        float64   // judul kolom (grup dan label)
	GroupRowMM     float64   // tinggi baris judul grup; 0 bila tidak ada
	LabelRowMM     float64   // tinggi baris label kolom
	AvailableMM    float64   // ruang baris per halaman
	ColumnsMM      []float64 // lebar setiap kolom isi
	RowsMM         []float64 // tinggi setiap baris Sheet.Rows
	Pages          []PlanPage
	// PFD dicetak sebagai diagram (bagian B): satu DiagramPage per halaman,
	// legenda setinggi LegendMM, dan area diagram DiagramW x DiagramH.
	Diagram            []DiagramPage
	LegendMM           float64
	DiagramW, DiagramH float64
	// Warnings: hal yang perlu diperiksa penyusun sebelum mencetak (D-227),
	// ditampilkan di atas pratinjau.
	Warnings []PlanWarning
}

// Ukuran huruf ke milimeter: 1 pt = 0,3528 mm. Lebar rata-rata huruf Arial
// Narrow kira-kira 0,42 ukurannya dan Arial setengahnya, jadi 0,52 cukup untuk
// keduanya; tinggi baris 1,3 kali ukurannya.
const ptMM = 0.3528

// pageNoMM: ruang nomor halaman di atas bingkai lembar isi (D-241). footMM:
// ruang kaki halaman di bawahnya.
const (
	pageNoMM = 4.0
	footMM   = 6.0
)

func roundMM(v float64) float64 { return math.Round(v*10) / 10 }

func charMM(font float64) float64 { return font * ptMM * 0.52 }
func lineMM(font float64) float64 { return font * ptMM * 1.3 }

// cellPadMM: jarak teks ke garis sel, atas ditambah bawah.
const cellPadMM = 2.0

// flowRowMM: tinggi paling kecil baris yang memulai satu langkah, supaya
// simbol alur muat.
const flowRowMM = 9.0

// connGapMM: panjang panah dari konektor masuk ke simbol pertama halaman.
const connGapMM = 2.0

// shiftedTopMM memberi pusat simbol di baris paling atas halaman yang punya
// konektor masuk: di bawah konektor, dengan panah pendek di antaranya (D-226).
func shiftedTopMM(symbol string) float64 {
	_, h := flowSize(symbol)
	return connEdgeMM + connRMM + connGapMM + h/2
}

// topRowMM memberi tinggi paling kecil baris awal langkah yang menjadi baris
// paling atas halaman 2 dan seterusnya: simbol yang digeser beserta jarak
// bawah yang sama dengan baris biasa.
func topRowMM(symbol string) float64 {
	_, h := flowSize(symbol)
	return shiftedTopMM(symbol) + h/2 + (flowRowMM - nodeTopMM - shapeHMM/2)
}

// linesOf menghitung banyak baris teks satu sel selebar widthMM, dengan
// membungkus per kata seperti browser dan Excel: kata yang tidak muat pindah
// ke baris berikutnya, dan kata yang lebih panjang dari satu baris dipotong.
func linesOf(text string, widthMM, font float64) int {
	perLine := int(math.Max(1, math.Floor((widthMM-cellPadMM)/charMM(font))))
	n := 0
	for _, part := range strings.Split(text, "\n") {
		lines, used := 1, 0
		for _, word := range strings.Fields(part) {
			w := utf8.RuneCountInString(word)
			switch {
			case used == 0:
				used = w
			case used+1+w <= perLine:
				used += 1 + w
				continue
			default:
				lines++
				used = w
			}
			for used > perLine {
				lines++
				used -= perLine
			}
		}
		n += lines
	}
	return n
}

// heightOf memperkirakan tinggi satu baris tabel dari isinya.
func heightOf(cells []string, widthsMM []float64, font float64) float64 {
	lines := 1
	for i, v := range cells {
		if i < len(widthsMM) {
			lines = max(lines, linesOf(v, widthsMM[i], font))
		}
	}
	return float64(lines)*lineMM(font) + cellPadMM
}

// paperMM memberi lebar dan tinggi kertas menurut layout.
func paperMM(l Layout) (float64, float64) {
	w, h := 297.0, 420.0
	if l.Paper == "A4" {
		w, h = 210, 297
	}
	if l.Orientation == "landscape" {
		w, h = h, w
	}
	return w, h
}

// Paginate membagi baris ke halaman menurut tingginya. Setiap halaman berisi
// paling sedikit satu baris, juga bila baris itu lebih tinggi dari halaman.
// kept[p] true berarti halaman p berakhir karena aturan tepi halaman: baris
// berikutnya sebenarnya masih muat.
func Paginate(heights []float64, available float64, edges pageEdges) (pages [][]int, kept []bool) {
	pages = [][]int{{}}
	kept = []bool{false}
	used := 0.0
	for i := 0; i < len(heights); i++ {
		h := heights[i]
		need := h
		if i < len(edges.Keep) && edges.Keep[i] && i+1 < len(heights) {
			need += heights[i+1]
		}
		last := len(pages) - 1
		if len(pages[last]) == 0 || used+need <= available {
			pages[last] = append(pages[last], i)
			used += h
			continue
		}
		kept[last] = used+h <= available
		// Langkah terakhir yang tidak punya cukup ruang untuk konektor di
		// bawahnya pindah seluruhnya ke halaman berikutnya (E-166), dan judul
		// bagian per PCB selalu bersama baris pertama bagiannya.
		for first := pages[last][0]; i > first; {
			start := edges.start(i - 1)
			title := i-1 < len(edges.Title) && edges.Title[i-1]
			if start <= first || !title && used+edges.lack(heights, i-1) <= available {
				break
			}
			for ; i > start; i-- {
				used -= heights[i-1]
			}
			pages[last] = pages[last][:start-first]
			kept[last] = true
		}
		h = heights[i]
		if i < len(edges.TopMin) {
			h = math.Max(h, edges.TopMin[i])
		}
		pages = append(pages, []int{i})
		kept = append(kept, false)
		used = h
	}
	return pages, kept
}

// pageEdges adalah aturan tepi halaman per baris; semuanya boleh kosong.
type pageEdges struct {
	// Keep: baris ini tidak boleh menjadi baris terakhir halaman selama masih
	// ada baris sesudahnya. Baris pertama satu langkah selalu bersama baris
	// berikutnya (D-226).
	Keep []bool
	// TopMin: tinggi paling kecil baris ini bila menjadi baris paling atas
	// halaman 2 dan seterusnya, untuk ruang konektor masuk (D-226).
	TopMin []float64
	// Start: baris pertama langkah yang memuat baris ini. Bottom: tinggi
	// paling kecil langkah itu, dari baris pertamanya sampai baris ini, bila
	// halaman berakhir di sini dan alurnya berlanjut: ruang simbol, tulisan
	// OK, dan konektor keluar (E-166).
	Start  []int
	Bottom []float64
	// Title: baris judul bagian per PCB (D-155), tidak pernah menjadi baris
	// terakhir halaman.
	Title []bool
}

func (e pageEdges) start(row int) int {
	if row < len(e.Start) {
		return e.Start[row]
	}
	return row
}

// lack memberi kekurangan tinggi langkah yang memuat baris row bila halaman
// berakhir di baris itu; 0 bila cukup.
func (e pageEdges) lack(heights []float64, row int) float64 {
	if row >= len(e.Bottom) {
		return 0
	}
	have := 0.0
	for i := e.start(row); i <= row; i++ {
		have += heights[i]
	}
	return math.Max(0, e.Bottom[row]-have)
}

// outGapMM: jarak dari simbol ke konektor keluar di bawah halaman, tanpa dan
// dengan tulisan OK di sampingnya (E-166).
const (
	outGapMM   = 2.0
	outLabelMM = 4.4
	// stepLabelMM: tinggi paling kecil langkah yang punya tulisan di garis ke
	// bawahnya, atau konektor masuk di samping simbolnya, supaya tidak
	// tertimpa langkah berikutnya.
	stepLabelMM = 14.0
)

// bottomRowMM memberi tinggi paling kecil langkah terakhir satu halaman yang
// alurnya berlanjut ke halaman berikutnya.
func bottomRowMM(n FlowNode) float64 {
	_, h := flowSize(n.Symbol)
	gap := outGapMM
	if n.Down != "" {
		gap = outLabelMM
	}
	return math.Ceil((n.centerMM()+h/2+gap+connRMM+connEdgeMM)*10) / 10
}

// opGroup adalah baris berurutan dengan nomor langkah yang sama.
type opGroup struct {
	start, end int
	op         string
}

// opGroups mengelompokkan baris berurutan menurut nomor langkah saja. Satu
// langkah boleh punya beberapa proses (di CP Tokairika langkah 2 berisi IQC
// untuk beberapa material), tetapi simbolnya tetap satu.
func opGroups(ops []string) []opGroup {
	var groups []opGroup
	for i, op := range ops {
		if n := len(groups); n > 0 && op != "" && groups[n-1].op == op && groups[n-1].end == i-1 {
			groups[n-1].end = i
			continue
		}
		groups = append(groups, opGroup{start: i, end: i, op: op})
	}
	return groups
}

// ConnectorLetter memberi huruf konektor ke-n: A sampai Z, lalu AA, AB, ...
func ConnectorLetter(n int) string {
	s := ""
	for i := n; i >= 0; i = i/26 - 1 {
		s = string(rune('A'+i%26)) + s
	}
	return s
}

// flowPages menempatkan simbol dan konektor. Simbol ada di baris pertama
// setiap langkah; simbolnya dari PFD, atau "process" bila langkah itu tidak
// ada di PFD. Konektor dipasang di setiap batas halaman yang dilewati alur.
// Karena dihitung dari baris, menambah atau menghapus baris menggeser simbol
// dan konektor sendiri (G11).
//
// Setiap bagian per PCB punya alurnya sendiri (sec: kunci bagian setiap
// baris): langkah pertamanya tidak tersambung ke bagian sebelumnya, dan
// simbolnya dicari di bagian yang sama (D-155, E-169).
//
// Lompatan (D-227): lompatan maju di halaman yang sama menjadi garis di kanan
// alur; lompatan mundur, yang menyeberang halaman, atau yang garisnya akan
// menumpuk dengan garis lain menjadi sepasang konektor. Konektor halaman dan
// konektor lompatan memakai satu urutan huruf menurut urutan muncul. sec
// memberi nomor bagian per PCB setiap baris (nil berarti satu bagian), karena
// tujuan lompatan dicari di bagian yang sama.
func flowPages(ops, sec []string, pages [][]int, steps map[string]Step) []PlanPage {
	var flowing []opGroup
	for _, g := range opGroups(ops) {
		if g.op != "" {
			flowing = append(flowing, g)
		}
	}
	first := func(p int) int { return pages[p][0] }
	last := func(p int) int { return pages[p][len(pages[p])-1] }
	crosses := func(p int) bool {
		if len(pages[p]) == 0 || len(pages[p+1]) == 0 {
			return false
		}
		started, continues := map[string]bool{}, map[string]bool{}
		for _, g := range flowing {
			section := sectionAt(sec, g.start)
			started[section] = started[section] || g.start <= last(p)
			continues[section] = continues[section] || g.end >= first(p+1)
		}
		for section := range started {
			if started[section] && continues[section] {
				return true
			}
		}
		return false
	}
	out := make([]PlanPage, len(pages))
	// page dan node: letak simbol setiap langkah (indeks di flowing).
	page, node := make([]int, len(flowing)), make([]int, len(flowing))
	var jumps []jump
	for p, rows := range pages {
		pos := map[int]int{}
		for i, r := range rows {
			pos[r] = i
		}
		out[p] = PlanPage{Rows: rows}
		for k, g := range flowing {
			row, ok := pos[g.start]
			if !ok {
				continue
			}
			n, to := flowNode(flowing, k, sec, steps)
			n.Row = row
			page[k], node[k] = p, len(out[p].Nodes)
			out[p].Nodes = append(out[p].Nodes, n)
			if to >= 0 {
				jumps = append(jumps, jump{k, to})
			}
		}
	}

	lanes := jumpLanes(jumps, page, jumpRoom{Near: jumpLaneMM, Far: jumpFarMM, Step: jumpFarMM, Limit: jumpLaneMM})
	var breaks []float64
	var ends []int // halaman yang alurnya berlanjut
	for p := 0; p+1 < len(pages); p++ {
		if crosses(p) {
			breaks, ends = append(breaks, float64(last(p))+0.5), append(ends, p)
		}
	}
	atBreak, atTarget := connectorLetters(breaks, jumps, lanes, func(k int) float64 { return float64(flowing[k].start) })
	for i, p := range ends {
		out[p].Out, out[p+1].In = atBreak[i], atBreak[i]
	}
	for _, j := range jumps {
		p := page[j.From]
		if _, line := lanes[j.From]; line {
			out[p].Lines = append(out[p].Lines, FlowLine{From: node[j.From], To: node[j.To]})
			continue
		}
		out[p].Nodes[node[j.From]].JumpOut = atTarget[j.To]
		out[page[j.To]].Nodes[node[j.To]].JumpIn = atTarget[j.To]
	}
	// Simbol di baris paling atas digeser ke bawah konektor masuk (D-226).
	for p := range out {
		if out[p].In == "" {
			continue
		}
		for i, n := range out[p].Nodes {
			if n.Row == 0 {
				out[p].Nodes[i].TopMM = shiftedTopMM(n.Symbol)
			}
		}
	}
	return out
}

// flowNode membentuk simbol langkah ke-k dari langkah PFD-nya, dan memberi
// langkah tujuan lompatannya (-1 bila tidak ada). Langkah yang tidak ada di
// PFD memakai simbol proses.
func flowNode(flowing []opGroup, k int, sec []string, steps map[string]Step) (FlowNode, int) {
	g := flowing[k]
	section := sectionAt(sec, g.start)
	step, _ := stepOf(steps, section, g.op)
	if step.Symbol == "" {
		step.Symbol = "process"
	}
	n := FlowNode{Op: g.op, Symbol: step.Symbol, NG: step.NG, TopMM: nodeTopMM}
	n.Start = k == 0 || sectionAt(sec, flowing[k-1].start) != section
	if step.NG != "" && step.Symbol == "decision" {
		n.Down = "OK"
	}
	to := jumpTarget(flowing, k, step.Jump, sec)
	if label := jumpText(step.JumpLabel); to >= 0 && label != "" {
		n.Jump, n.Down = label, jumpText(oppositeJump(step.JumpLabel))
	}
	// Langkah pertama yang melompat dan juga dituju lompatan lain: sisi
	// kanannya terpakai, jadi lompatan yang masuk butuh ruang di atasnya.
	if n.Start && to >= 0 && jumpedTo(flowing, k, sec, steps) {
		n.TopMM = startTopMM
	}
	return n, to
}

// jumpedTo melaporkan apakah ada lompatan yang menuju langkah ke-k.
func jumpedTo(flowing []opGroup, k int, sec []string, steps map[string]Step) bool {
	for j, g := range flowing {
		step, _ := stepOf(steps, sectionAt(sec, g.start), g.op)
		if jumpTarget(flowing, j, step.Jump, sec) == k {
			return true
		}
	}
	return false
}

// startTopMM: pusat simbol langkah pertama yang butuh ruang lompatan di atasnya.
const startTopMM = 8.7

// jumpTarget memberi indeks langkah tujuan lompatan langkah ke-k di flowing:
// langkah dengan nomor op di bagian yang sama, bukan langkah itu sendiri.
// -1 bila tidak ada lompatan atau tujuannya tidak ditemukan.
func jumpTarget(flowing []opGroup, k int, op string, sec []string) int {
	op = strings.TrimSpace(op)
	if op == "" {
		return -1
	}
	for j, g := range flowing {
		if j != k && g.op == op && sectionAt(sec, g.start) == sectionAt(sec, flowing[k].start) {
			return j
		}
	}
	return -1
}

// BuildPlan menghitung rencana halaman satu model cetak.
func BuildPlan(sh Sheet) Plan {
	if isQCPC(sh) {
		return qcpcPlan(sh)
	}
	l := sh.Layout
	font := l.FontSize
	if font <= 0 {
		font = 8
	}
	w, h := paperMM(l)
	p := Plan{PaperW: w, PaperH: h, ContentW: w - l.MarginsMM.Left - l.MarginsMM.Right}

	total := 0.0
	for _, c := range sh.Columns {
		total += c.Width
	}
	if total == 0 {
		total = 1
	}
	for _, c := range sh.Columns {
		p.ColumnsMM = append(p.ColumnsMM, c.Width/total*p.ContentW)
	}

	// Kepala form menurut jenis dokumen (head.go).
	p.HeadMM = headMM(sh)
	if isDiagram(sh) {
		p.LegendMM = diagLegendMM
		p.DiagramW = p.ContentW
		p.DiagramH = h - l.MarginsMM.Top - l.MarginsMM.Bottom - pageNoMM - p.HeadMM - p.LegendMM - footMM
		p.Diagram = DiagramLayout(diagramSteps(sh), p.DiagramW, p.DiagramH)
		p.Pages = make([]PlanPage, len(p.Diagram))
		p.Warnings = jumpWarnings(sh.Ops, sh.Sections, sh.Steps)
		return p
	}
	// Judul kolom: baris grup (bila ada) dan baris label.
	p.GroupRowMM, p.LabelRowMM = headRowsMM(sh.Columns, p.ColumnsMM, font)
	p.TheadMM = p.LabelRowMM + p.GroupRowMM
	p.AvailableMM = h - l.MarginsMM.Top - l.MarginsMM.Bottom - pageNoMM - p.HeadMM - p.TheadMM - footMM

	ops := make([]string, len(sh.Rows))
	starts := map[int]bool{}
	for _, g := range opGroups(sh.Ops) {
		if g.op != "" {
			starts[g.start] = true
		}
	}
	for i, r := range sh.Rows {
		if i < len(sh.Ops) {
			ops[i] = sh.Ops[i]
		}
		height := rowMM(r, p.ColumnsMM, font)
		if r.Cells == nil {
			height = lineMM(font) + cellPadMM // baris judul bagian per PCB
		}
		if sh.FlowColumn >= 0 && starts[i] {
			height = math.Max(height, flowRowMM)
		}
		p.RowsMM = append(p.RowsMM, math.Round(height*10)/10)
	}
	edges := pageEdges{}
	if sh.FlowColumn >= 0 {
		edges = p.flowEdges(sh)
	}
	for _, r := range sh.Rows {
		edges.Title = append(edges.Title, r.Section != "")
	}
	pages, kept := Paginate(p.RowsMM, p.AvailableMM, edges)
	for pi, rows := range pages {
		if len(rows) == 0 {
			continue
		}
		if r := rows[0]; pi > 0 && r < len(edges.TopMin) {
			p.RowsMM[r] = math.Max(p.RowsMM[r], edges.TopMin[r])
		}
		// Ruang konektor keluar di bawah langkah terakhir (E-166).
		if r := rows[len(rows)-1]; pi < len(pages)-1 && edges.start(r) >= rows[0] {
			p.RowsMM[r] = roundMM(p.RowsMM[r] + edges.lack(p.RowsMM, r))
		}
	}
	p.Pages = flowPages(ops, sh.Sections, pages, sh.Steps)
	if sh.FlowColumn >= 0 {
		p.Warnings = jumpWarnings(sh.Ops, sh.Sections, sh.Steps)
		if w := p.ColumnsMM[sh.FlowColumn]; w < minFlowWidthMM {
			p.Warnings = append(p.Warnings, PlanWarning{Kind: WarnFlowNarrow, WidthMM: math.Round(w*10) / 10})
		}
	}
	// Halaman yang berakhir karena baris awal langkah dipindah diisi penuh:
	// baris terakhirnya dipertinggi sampai ruang halaman habis (D-226).
	for pi, rows := range pages {
		if !kept[pi] || len(rows) == 0 {
			continue
		}
		used := 0.0
		for _, r := range rows {
			used += p.RowsMM[r]
		}
		if slack := math.Floor((p.AvailableMM-used)*10) / 10; slack > 0 {
			last := rows[len(rows)-1]
			p.RowsMM[last] = math.Round((p.RowsMM[last]+slack)*10) / 10
			p.Pages[pi].Filled = true
		}
	}
	return p
}

// flowEdges menyiapkan aturan tepi halaman dokumen yang punya kolom Process
// Flow, dan meninggikan langkah yang tulisan di bawah simbolnya tidak muat.
func (p *Plan) flowEdges(sh Sheet) pageEdges {
	n := len(sh.Rows)
	e := pageEdges{Keep: make([]bool, n), TopMin: make([]float64, n), Start: make([]int, n), Bottom: make([]float64, n)}
	var flowing []opGroup
	for _, g := range opGroups(sh.Ops) {
		if g.op != "" {
			flowing = append(flowing, g)
		}
	}
	for i := range e.Start {
		e.Start[i] = i
	}
	// heightMM memberi tinggi baris from sampai baris to.
	heightMM := func(from, to int) float64 {
		sum := 0.0
		for r := from; r <= to; r++ {
			sum += p.RowsMM[r]
		}
		return sum
	}
	for k, g := range flowing {
		node, _ := flowNode(flowing, k, sh.Sections, sh.Steps)
		_, h := flowSize(node.Symbol)
		continues := k+1 < len(flowing) && sectionAt(sh.Sections, flowing[k+1].start) == sectionAt(sh.Sections, g.start)
		e.Keep[g.start] = true
		p.RowsMM[g.start] = roundMM(p.RowsMM[g.start] + node.TopMM - nodeTopMM)
		// Tinggi langkah untuk tulisan dan konektor di samping garis ke bawahnya.
		label := 0.0
		if continues && (node.Down != "" || node.Start && jumpedTo(flowing, k, sh.Sections, sh.Steps)) {
			label = stepLabelMM - nodeTopMM
			p.RowsMM[g.end] = roundMM(p.RowsMM[g.end] + math.Max(0, label+node.TopMM-heightMM(g.start, g.end)))
		}
		// Langkah pertama satu bagian tidak pernah punya konektor masuk di atasnya.
		if !node.Start {
			top := topRowMM(node.Symbol)
			if label > 0 {
				top = math.Max(top, label+shiftedTopMM(node.Symbol)-heightMM(g.start+1, g.end))
			}
			e.TopMin[g.start] = math.Ceil(top*10) / 10
		}
		for r := g.start; r <= g.end; r++ {
			e.Start[r] = g.start
			if continues || r < g.end {
				e.Bottom[r] = bottomRowMM(node)
			}
		}
		// Halaman yang mulai dengan sisa baris langkah sebelumnya: simbol ini
		// tetap di bawah konektor masuknya.
		if !node.Start {
			need := shiftedTopMM(node.Symbol) - h/2
			for r := flowing[k-1].start + 1; r <= flowing[k-1].end; r++ {
				lack := need - heightMM(r, flowing[k-1].end) - (node.centerMM() - h/2)
				e.TopMin[r] = roundMM(p.RowsMM[r] + math.Max(0, lack))
			}
		}
	}
	return e
}
