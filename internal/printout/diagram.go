package printout

// Cetakan PFD sebagai halaman diagram (bagian B, E-144), mengikuti
// SH-TR-020-02: kepala form, legenda simbol, lalu alur yang turun dalam
// kolom. Setiap langkah berupa kotak "nomor. nama proses"; inspeksi berupa
// belah ketupat dengan tulisan itu langsung di dalamnya (D-241); NG menuju
// kotak SCRAP, NCP, atau REWORK di kiri. Bila satu kolom penuh, alur berlanjut ke kolom berikutnya,
// lalu ke halaman berikutnya, lewat konektor A, B, C dengan huruf yang sama
// di ujung dan pangkalnya. Tabel PFD tetap dipakai untuk mengisi di layar.
//
// Semua ukuran dalam milimeter, dari kiri atas area diagram. Pratinjau, PDF
// (SVG), dan Excel (shape) memakai tata letak yang sama (DiagramLayout).

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strings"
)

// DiagramStep adalah satu langkah PFD di diagram. Jump dan JumpLabel:
// lompatan ke langkah lain (D-227).
type DiagramStep struct {
	Op        string
	Name      string
	Symbol    string
	NG        string
	Jump      string
	JumpLabel string
	Mark      string // tulisan di segitiga tanda revisi, misalnya 02; "" bila tidak berubah
}

// Label menulis isi kotak: "nomor. nama", seperti PFD referensi.
func (s DiagramStep) Label() string {
	switch {
	case s.Op == "":
		return s.Name
	case s.Name == "":
		return s.Op
	}
	return s.Op + ". " + s.Name
}

// DiagramNode adalah satu simbol: pusat (X, Y) dan ukuran luarnya. Jump,
// Down, JumpOut, dan JumpIn sama artinya dengan di FlowNode (D-227).
type DiagramNode struct {
	Step    DiagramStep
	X, Y    float64
	W, H    float64
	Jump    string
	Down    string
	JumpOut string
	JumpIn  []string
}

// DiagramColumn adalah satu kolom alur: pusat garis alur, simbolnya,
// konektor masuk (In) di atas dan keluar (Out) di bawah, dan garis lompatan
// di dalam kolom itu.
type DiagramColumn struct {
	X       float64
	Nodes   []DiagramNode
	In, Out string
	Lines   []DiagramLine
}

// DiagramLine adalah lompatan di dalam satu kolom: dari simbol ke-From ke
// simbol ke-To, lewat jalur ke-Lane di kanan alur (maju atau mundur).
type DiagramLine struct {
	From, To, Lane int
}

// DiagramPage adalah satu halaman diagram.
type DiagramPage struct {
	Columns []DiagramColumn
}

// Ukuran diagram.
const (
	diagColumns   = 2
	diagBoxW      = 34.0
	diagBoxH      = 11.0
	diagDiamondW  = 46.0
	diagDiamondH  = 19.0
	diagInnerW    = 28.0 // lebar tulisan di dalam belah ketupat
	diagGap       = 7.0  // jarak antar simbol, berisi panah
	diagConnR     = 3.0
	diagConnSpace = 10.0 // ruang konektor di atas atau bawah kolom
	diagNGW       = 19.0
	diagNGH       = 8.0
	diagNGGap     = 8.0 // panjang panah dari simbol ke kotak NG, berisi label NG
	diagFontMM    = 2.5 // tinggi huruf isi kotak (sekitar 7 pt)
	diagLegendMM  = 19.5
	// Lompatan (D-227): jalur pertama di kanan ujung belah ketupat, jalur
	// berikutnya bergeser diagLaneStep; konektor lompatan di diagJumpConn
	// dari pusat alur.
	diagLaneMM   = diagDiamondW/2 + 4
	diagLaneStep = 3.0
	diagJumpConn = diagDiamondW/2 + 3 + diagConnR
)

// diagSize memberi ukuran luar satu simbol.
func diagSize(s DiagramStep) (float64, float64) {
	switch s.Symbol {
	case "decision":
		return diagDiamondW, diagDiamondH
	case "connector":
		return 12, 12
	case "merge":
		return 16, 10
	}
	return diagBoxW, diagBoxH
}

// DiagramLayout menempatkan langkah ke kolom dan halaman. width dan height
// adalah ukuran area diagram satu halaman.
//
// Lompatan (D-227): bila kedua langkah ada di kolom yang sama, lompatan
// digambar sebagai garis di kanan alur (maju atau mundur); selain itu sebagai
// sepasang konektor. Konektor kolom dan konektor lompatan memakai satu urutan
// huruf menurut urutan muncul.
func DiagramLayout(steps []DiagramStep, width, height float64) []DiagramPage {
	colW := width / diagColumns
	var pages []DiagramPage
	page := DiagramPage{}
	index := 0
	col := DiagramColumn{X: colW * 0.6}
	y := 2.0
	// at: letak setiap langkah (halaman, kolom, simbol). ends: kolom yang
	// berlanjut ke kolom berikutnya, dengan langkah terakhirnya.
	type ref struct{ page, col, node int }
	at := make([]ref, len(steps))
	type end struct {
		ref  ref
		last int
	}
	var ends []end
	for i, s := range steps {
		w, h := diagSize(s)
		if len(col.Nodes) > 0 && y+h+diagConnSpace > height {
			ends = append(ends, end{ref: ref{len(pages), len(page.Columns), 0}, last: i - 1})
			page.Columns = append(page.Columns, col)
			index++
			if index == diagColumns {
				pages = append(pages, page)
				page = DiagramPage{}
				index = 0
			}
			col = DiagramColumn{X: colW*float64(index) + colW*0.6}
			y = diagConnSpace
		}
		at[i] = ref{len(pages), len(page.Columns), len(col.Nodes)}
		col.Nodes = append(col.Nodes, DiagramNode{Step: s, X: col.X, Y: y + h/2, W: w, H: h})
		if s.NG != "" && s.Symbol == "decision" {
			col.Nodes[len(col.Nodes)-1].Down = "OK"
		}
		y += h + diagGap
	}
	page.Columns = append(page.Columns, col)
	pages = append(pages, page)
	node := func(r ref) *DiagramNode { return &pages[r.page].Columns[r.col].Nodes[r.node] }

	type event struct {
		pos      float64
		end      int // kolom yang berlanjut: indeks di ends; -1 untuk lompatan
		from, to int
	}
	var events []event
	for i, e := range ends {
		events = append(events, event{pos: float64(e.last) + 0.5, end: i})
	}
	for k, s := range steps {
		to := -1
		if target := strings.TrimSpace(s.Jump); target != "" {
			for j, t := range steps {
				if j != k && t.Op == target {
					to = j
					break
				}
			}
		}
		if to < 0 {
			continue
		}
		n := node(at[k])
		if label := jumpText(s.JumpLabel); label != "" {
			n.Jump, n.Down = label, jumpText(oppositeJump(s.JumpLabel))
		}
		a, b := at[k], at[to]
		if a.page == b.page && a.col == b.col {
			c := &pages[a.page].Columns[a.col]
			right := colW*float64(a.col+1) - 1.5
			if lane := freeLane(c.Lines, a.node, b.node, int((right-c.X-diagLaneMM)/diagLaneStep)+1); lane >= 0 {
				c.Lines = append(c.Lines, DiagramLine{From: a.node, To: b.node, Lane: lane})
				continue
			}
		}
		events = append(events, event{pos: float64(min(k, to)), end: -1, from: k, to: to})
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].pos < events[j].pos })
	for n, e := range events {
		letter := ConnectorLetter(n)
		if e.end >= 0 {
			r := ends[e.end].ref
			pages[r.page].Columns[r.col].Out = letter
			if r.col+1 < len(pages[r.page].Columns) {
				pages[r.page].Columns[r.col+1].In = letter
			} else {
				pages[r.page+1].Columns[0].In = letter
			}
			continue
		}
		node(at[e.from]).JumpOut = letter
		in := node(at[e.to])
		in.JumpIn = append(in.JumpIn, letter)
	}
	// Kolom kosong terakhir (tanpa langkah dan tanpa konektor) dibuang.
	last := &pages[len(pages)-1]
	if c := last.Columns[len(last.Columns)-1]; len(c.Nodes) == 0 && c.In == "" {
		last.Columns = last.Columns[:len(last.Columns)-1]
	}
	return pages
}

// freeLane memberi jalur pertama (0 sampai lanes-1) yang tidak menumpuk
// dengan garis lain di kolom itu untuk lompatan dari simbol a ke b; -1 bila
// semua jalur terpakai.
func freeLane(lines []DiagramLine, a, b, lanes int) int {
	lo, hi := min(a, b), max(a, b)
	for lane := 0; lane < lanes; lane++ {
		free := true
		for _, l := range lines {
			if l.Lane == lane && lo < max(l.From, l.To) && min(l.From, l.To) < hi {
				free = false
				break
			}
		}
		if free {
			return lane
		}
	}
	return -1
}

// diagramJumpParts menghitung gambar lompatan satu kolom diagram (mm).
func diagramJumpParts(c DiagramColumn) []jumpPart {
	var out []jumpPart
	joinY := func(i int) float64 {
		n := c.Nodes[i]
		top := n.Y - n.H/2
		above := 0.0
		switch {
		case i > 0:
			above = c.Nodes[i-1].Y + c.Nodes[i-1].H/2
		case c.In != "":
			above = 2*diagConnR + 1
		}
		return top - math.Min(diagGap/2, (top-above)/2)
	}
	for _, l := range c.Lines {
		src := c.Nodes[l.From]
		lane := c.X + diagLaneMM + float64(l.Lane)*diagLaneStep
		jy := joinY(l.To)
		out = append(out,
			jumpPart{Kind: "line", X1: src.X + src.W/2, Y1: src.Y, X2: lane, Y2: src.Y},
			jumpPart{Kind: "line", X1: lane, Y1: src.Y, X2: lane, Y2: jy},
			jumpPart{Kind: "arrow", X1: lane, Y1: jy, X2: c.X, Y2: jy})
		if src.Jump != "" {
			out = append(out, jumpPart{Kind: "label", X1: (src.X + src.W/2 + lane) / 2, Y1: src.Y - 1.6, Text: src.Jump})
		}
	}
	for i, n := range c.Nodes {
		x := c.X + diagJumpConn
		if n.JumpOut != "" {
			out = append(out, jumpPart{Kind: "arrow", X1: n.X + n.W/2, Y1: n.Y, X2: x - diagConnR, Y2: n.Y},
				jumpPart{Kind: "conn", X1: x, Y1: n.Y, Text: n.JumpOut})
			if n.Jump != "" {
				out = append(out, jumpPart{Kind: "label", X1: x, Y1: n.Y - diagConnR - 1.6, Text: n.Jump})
			}
		}
		for k, letter := range n.JumpIn {
			jy := math.Max(diagConnR+0.3, joinY(i)) - float64(k)*(2*diagConnR+0.6)
			out = append(out, jumpPart{Kind: "conn", X1: x, Y1: jy, Text: letter},
				jumpPart{Kind: "arrow", X1: x - diagConnR, Y1: jy, X2: c.X, Y2: jy})
		}
	}
	return out
}

// wrapText membungkus teks per kata menjadi baris paling banyak max huruf.
// Kata yang lebih panjang dari max dibiarkan utuh di barisnya sendiri.
func wrapText(text string, max int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case len([]rune(line))+1+len([]rune(word)) <= max:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// boxChars: jumlah huruf per baris di dalam kotak selebar w.
func boxChars(w float64) int {
	return max(4, int((w-2)/(diagFontMM*0.55)))
}

// textLines menulis teks berbaris di tengah (cx, cy).
func textLines(b *strings.Builder, lines []string, cx, cy, font float64) {
	lh := font * 1.15
	top := cy - lh*float64(len(lines)-1)/2
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="%.2f" text-anchor="middle" dominant-baseline="central">`, cx, top, font)
	for i, l := range lines {
		fmt.Fprintf(b, `<tspan x="%.2f" y="%.2f">%s</tspan>`, cx, top+lh*float64(i), html.EscapeString(l))
	}
	b.WriteString(`</text>`)
}

// connectorCircle menggambar konektor bertulisan huruf.
func connectorCircle(b *strings.Builder, cx, cy, r float64, letter string) {
	fmt.Fprintf(b, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s data-connector="%s"/>`, cx, cy, r, strokeStyle, html.EscapeString(letter))
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="3" font-weight="bold" text-anchor="middle" dominant-baseline="central">%s</text>`, cx, cy, html.EscapeString(letter))
}

// diagNGSpan memberi letak kotak NG di kiri simbol: kiri kotak dan lebarnya.
func diagNGSpan(n DiagramNode, colLeft float64) (float64, float64) {
	right := n.X - n.W/2 - diagNGGap
	x := math.Max(colLeft+1, right-diagNGW)
	return x, right - x
}

// nodeLines membungkus tulisan satu simbol selebar bentuknya.
func nodeLines(n DiagramNode) []string {
	w := n.W
	if n.Step.Symbol == "decision" {
		w = diagInnerW
	}
	return wrapText(n.Step.Label(), boxChars(w))
}

// diagramNode menggambar satu langkah dengan cabang NG-nya.
func diagramNode(b *strings.Builder, n DiagramNode, colLeft float64) {
	s := n.Step
	if s.NG != "" {
		from := n.X - n.W/2
		boxX, boxW := diagNGSpan(n, colLeft)
		ngBox(b, boxX, n.Y-diagNGH/2, boxW, diagNGH, s.NG, 2.6)
		arrow(b, from, n.Y, boxX+boxW, n.Y)
		fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="2.6"%s text-anchor="middle">NG</text>`, (from+boxX+boxW)/2, n.Y-1.5, labelStyle("NG"))
	}
	if n.Down != "" {
		fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="2.4"%s data-down="%s">%s</text>`, n.X+1.2, n.Y+n.H/2+3, labelStyle(n.Down), html.EscapeString(n.Down), html.EscapeString(n.Down))
	}
	fmt.Fprintf(b, `<g data-step="%s">`, html.EscapeString(s.Op))
	symbolShape(b, s.Symbol, n.X, n.Y, n.W, n.H)
	if s.Symbol == "merge" || s.Symbol == "connector" {
		textLines(b, []string{s.Op}, n.X, n.Y-1, diagFontMM)
	} else {
		textLines(b, nodeLines(n), n.X, n.Y, diagFontMM)
	}
	b.WriteString(`</g>`)
	if s.Mark != "" {
		x, y := diagramMark(n)
		b.WriteString(markSVG(s.Mark, fmt.Sprintf(`x="%.2f" y="%.2f" width="%.2f" height="%.2f" data-mark="%s"`, x, y, diagMarkWMM, diagMarkHMM, html.EscapeString(s.Op))))
	}
}

// DiagramSVG menggambar satu halaman diagram selebar width dan setinggi height.
func DiagramSVG(page DiagramPage, width, height float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="diagram" xmlns="http://www.w3.org/2000/svg" width="%.2fmm" height="%.2fmm" viewBox="0 0 %.2f %.2f">`, width, height, width, height)
	b.WriteString(arrowDefs)
	colW := width / diagColumns
	for ci, c := range page.Columns {
		left := colW * float64(ci)
		prev := math.NaN()
		if c.In != "" {
			connectorCircle(&b, c.X, diagConnR+1, diagConnR, c.In)
			prev = 2*diagConnR + 1
		}
		partsSVG(&b, diagramJumpParts(c), diagConnR, 2.4)
		for _, n := range c.Nodes {
			if !math.IsNaN(prev) {
				arrow(&b, c.X, prev, c.X, n.Y-n.H/2)
			}
			diagramNode(&b, n, left)
			prev = n.Y + n.H/2
		}
		if c.Out != "" {
			if math.IsNaN(prev) {
				prev = 0
			}
			bottom := height - diagConnR - 1
			arrow(&b, c.X, prev, c.X, bottom-diagConnR)
			connectorCircle(&b, c.X, bottom, diagConnR, c.Out)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// legendItems: simbol dan nama di legenda, dalam satu baris. Nama dipecah di
// tanda |.
var legendItems = []struct{ symbol, ng, label string }{
	{"process", "", "PROCESS"}, {"alternate_process", "", "ALTERNATE|PROCESS"}, {"decision", "", "DECISION"},
	{"connector", "", "CONNECTOR"}, {"merge", "", "MERGE"}, {"document", "", "DOCUMENT"},
	{"", "scrap", "SCRAP"}, {"", "ncp", "NCP"}, {"", "rework", "REWORK"},
}

// Legenda (mm): tulisan "Legend" di kiri, lalu satu tempat per simbol dengan
// namanya di bawahnya.
const (
	legendLeft  = 20.0
	legendY     = 6.2 // pusat simbol
	legendBoxW  = 12.0
	legendBoxH  = 6.0
	legendTextY = 11.0 // baris pertama nama
	legendLine  = 2.5
)

// legendSize memberi ukuran satu simbol di legenda.
func legendSize(symbol string) (float64, float64) {
	switch symbol {
	case "decision":
		return legendBoxW, legendBoxH + 1.2
	case "connector":
		return legendBoxH, legendBoxH
	case "merge":
		return 6.8, legendBoxH
	}
	return legendBoxW, legendBoxH
}

// legendX memberi pusat simbol ke-i di legenda selebar width.
func legendX(i int, width float64) float64 {
	return legendLeft + (width-legendLeft)/float64(len(legendItems))*(float64(i)+0.5)
}

// DiagramLegendSVG menggambar legenda selebar width, di antara dua garis.
func DiagramLegendSVG(width float64) string {
	var b strings.Builder
	h := diagLegendMM - 2
	fmt.Fprintf(&b, `<svg class="legend" xmlns="http://www.w3.org/2000/svg" width="%.2fmm" height="%.2fmm" viewBox="0 0 %.2f %.2f">`, width, h, width, h)
	fmt.Fprintf(&b, `<path d="M0 0.3H%[1]vM0 %[2]vH%[1]v" fill="none" stroke="#000" stroke-width="0.35"/>`, width, h-0.3)
	fmt.Fprintf(&b, `<text x="3" y="%.2f" font-size="3.4" font-weight="bold">Legend</text>`, h/2+1)
	for i, it := range legendItems {
		x := legendX(i, width)
		if it.ng != "" {
			ngBox(&b, x-legendBoxW/2, legendY-legendBoxH/2, legendBoxW, legendBoxH, it.ng, 2.3)
		} else {
			w, sh := legendSize(it.symbol)
			symbolShape(&b, it.symbol, x, legendY, w, sh)
		}
		for j, l := range strings.Split(it.label, "|") {
			fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="2.2" text-anchor="middle" dominant-baseline="central">%s</text>`, x, legendTextY+float64(j)*legendLine, html.EscapeString(l))
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// diagramSteps menyusun langkah diagram dari model cetak PFD: baris pertama
// setiap nomor langkah, dengan simbol dan arah NG dari Steps.
func diagramSteps(sh Sheet) []DiagramStep {
	var out []DiagramStep
	for _, g := range opGroups(sh.Ops) {
		if g.op == "" {
			continue
		}
		step := sh.Steps[g.op]
		symbol := step.Symbol
		if symbol == "" {
			symbol = "process"
		}
		name := ""
		if g.start < len(sh.Processes) {
			name = sh.Processes[g.start]
		}
		mark := ""
		for _, r := range sh.Rows[g.start:min(g.end+1, len(sh.Rows))] {
			if r.changed() {
				mark = sh.MarkLabel
			}
		}
		out = append(out, DiagramStep{Op: g.op, Name: name, Symbol: symbol, NG: step.NG, Jump: step.Jump, JumpLabel: step.JumpLabel, Mark: mark})
	}
	return out
}

// isDiagram: PFD dicetak sebagai diagram.
func isDiagram(sh Sheet) bool { return sh.Snapshot.DocumentType == "pfd" }
