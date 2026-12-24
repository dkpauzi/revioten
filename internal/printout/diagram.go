package printout

// Cetakan PFD sebagai halaman diagram (bagian B, E-144), mengikuti
// SH-TR-020-02: kepala form, legenda simbol, lalu alur yang turun dalam
// kolom. Setiap langkah berupa kotak "nomor. nama proses"; inspeksi berupa
// belah ketupat dengan tulisan itu langsung di dalamnya (D-241); NG menuju
// kotak SCRAP, NCP, atau REWORK di kiri. Bila satu kolom penuh, alur berlanjut ke kolom berikutnya,
// lalu ke halaman berikutnya, lewat konektor A, B, C dengan huruf yang sama
// di ujung dan pangkalnya. Setiap bagian per PCB mulai di kolom baru, dengan
// judulnya di atas (D-155, E-169). Tabel PFD tetap dipakai untuk mengisi di
// layar.
//
// Semua ukuran dalam milimeter, dari kiri atas area diagram. Pratinjau, PDF
// (SVG), Excel (shape), dan diagram di layar memakai tata letak yang sama
// (DiagramLayout).

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// DiagramStep adalah satu langkah PFD di diagram. Jump dan JumpLabel:
// lompatan ke langkah lain (D-227). Section: judul bagian per PCB, hanya di
// langkah pertama bagian itu.
type DiagramStep struct {
	Section   string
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
	JumpIn  string
}

// DiagramColumn adalah satu kolom alur: pusat garis alur, simbolnya,
// konektor masuk (In) di atas dan keluar (Out) di bawah, dan garis lompatan
// di dalam kolom itu. Title: judul bagian per PCB yang mulai di kolom ini.
type DiagramColumn struct {
	X       float64
	Title   string
	Nodes   []DiagramNode
	In, Out string
	Lines   []DiagramLine
}

// DiagramLine adalah lompatan di dalam satu kolom: dari simbol ke-From ke
// simbol ke-To (maju atau mundur), lewat garis tegak sejauh Lane milimeter di
// kanan garis alur.
type DiagramLine struct {
	From, To int
	Lane     float64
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
	// Lompatan (D-227): konektor lompatan di diagJumpConn dari pusat alur.
	// Garis lompatan mulai di diagLaneMM, atau di diagFarMM bila melewati
	// konektor, dan jalur berikutnya bergeser diagLaneStep.
	diagJumpConn = diagDiamondW/2 + 3 + diagConnR
	diagLaneMM   = diagDiamondW/2 + 5.5
	diagFarMM    = diagJumpConn + diagConnR + 1.5
	diagLaneStep = 3.0
	diagJoinMM   = 2.4  // garis lompatan bergabung sejauh ini di atas simbol tujuan
	diagTopMM    = 2.0  // langkah pertama dari atas area
	diagBusyMM   = 7.0  // sama, bila lompatan masuk butuh ruang di atasnya
	diagTitleMM  = 10.0 // sama, di bawah judul bagian per PCB
	// Judul bagian per PCB: garis dasar tulisan dan tinggi hurufnya.
	diagTitleY    = 4.0
	diagTitleFont = 3.2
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
// Lompatan (D-227): bila kedua langkah ada di kolom yang sama dan jalurnya
// bebas, lompatan digambar sebagai garis di kanan alur (maju atau mundur);
// selain itu sebagai konektor huruf (jumpLanes). Konektor kolom dan konektor
// lompatan memakai satu urutan huruf menurut urutan muncul.
func DiagramLayout(steps []DiagramStep, width, height float64) []DiagramPage {
	colW := width / diagColumns
	jumps, busy := diagramJumps(steps)

	// Kolom diisi dari atas; langkah yang tidak muat, dan bagian per PCB
	// berikutnya, mulai di kolom baru.
	var cols []DiagramColumn
	column, node := make([]int, len(steps)), make([]int, len(steps))
	var breaks []float64
	var ends []int // kolom yang alurnya berlanjut ke kolom berikutnya
	y := 0.0
	for i, s := range steps {
		w, h := diagSize(s)
		full := len(cols) > 0 && y+h+diagConnSpace > height
		if i == 0 || s.Section != "" || full {
			if i > 0 && s.Section == "" {
				breaks, ends = append(breaks, float64(i)-0.5), append(ends, len(cols)-1)
			}
			cols = append(cols, DiagramColumn{X: colW * (float64(len(cols)%diagColumns) + 0.6), Title: s.Section})
			switch {
			case s.Section != "":
				y = diagTitleMM
			case i > 0:
				y = diagConnSpace
			case busy[i]:
				y = diagBusyMM
			default:
				y = diagTopMM
			}
		}
		c := &cols[len(cols)-1]
		column[i], node[i] = len(cols)-1, len(c.Nodes)
		n := DiagramNode{Step: s, X: c.X, Y: y + h/2, W: w, H: h}
		if s.NG != "" && s.Symbol == "decision" {
			n.Down = "OK"
		}
		c.Nodes = append(c.Nodes, n)
		y += h + diagGap
	}

	lanes := jumpLanes(jumps, column, jumpRoom{Back: true, Near: diagLaneMM, Far: diagFarMM, Step: diagLaneStep, Limit: colW*0.4 - 1.5})
	atBreak, atTarget := connectorLetters(breaks, jumps, lanes, func(k int) float64 { return float64(k) })
	for i, c := range ends {
		cols[c].Out, cols[c+1].In = atBreak[i], atBreak[i]
	}
	for _, j := range jumps {
		c := &cols[column[j.From]]
		from := &c.Nodes[node[j.From]]
		if label := jumpText(from.Step.JumpLabel); label != "" {
			from.Jump, from.Down = label, jumpText(oppositeJump(from.Step.JumpLabel))
		}
		if lane, line := lanes[j.From]; line {
			c.Lines = append(c.Lines, DiagramLine{From: node[j.From], To: node[j.To], Lane: lane})
			continue
		}
		from.JumpOut = atTarget[j.To]
		cols[column[j.To]].Nodes[node[j.To]].JumpIn = atTarget[j.To]
	}

	pages := []DiagramPage{{}}
	for i, c := range cols {
		if i > 0 && i%diagColumns == 0 {
			pages = append(pages, DiagramPage{})
		}
		last := &pages[len(pages)-1]
		last.Columns = append(last.Columns, c)
	}
	return pages
}

// diagramJumps mengumpulkan lompatan antar langkah. Tujuannya dicari di bagian
// per PCB yang sama. busy: langkah yang melompat dan juga dituju lompatan lain.
func diagramJumps(steps []DiagramStep) (jumps []jump, busy []bool) {
	first := 0 // langkah pertama bagian ini
	for k, s := range steps {
		if s.Section != "" {
			first = k
		}
		target := strings.TrimSpace(s.Jump)
		if target == "" {
			continue
		}
		for j := first; j < len(steps) && (j == first || steps[j].Section == ""); j++ {
			if j != k && steps[j].Op == target {
				jumps = append(jumps, jump{k, j})
				break
			}
		}
	}
	busy = make([]bool, len(steps))
	for _, a := range jumps {
		for _, b := range jumps {
			busy[a.From] = busy[a.From] || b.To == a.From
		}
	}
	return jumps, busy
}

// diagramJumpParts menghitung gambar lompatan satu kolom diagram (mm).
func diagramJumpParts(c DiagramColumn) []jumpPart {
	var out []jumpPart
	enter := func(i int) jumpEnd {
		n := c.Nodes[i]
		top, above := n.Y-n.H/2, 0.0
		switch {
		case i > 0:
			above = c.Nodes[i-1].Y + c.Nodes[i-1].H/2
		case c.In != "":
			above = 2*diagConnR + 1
		}
		return jumpEnd{X: n.X, Y: n.Y, HalfW: n.W / 2, HalfH: n.H / 2, JoinY: top - math.Min(diagJoinMM, (top-above)/2),
			Start: i == 0 && c.In == "", Busy: n.Jump != "" || n.JumpOut != ""}
	}
	for _, l := range c.Lines {
		src, end := c.Nodes[l.From], enter(l.To)
		right, lane := src.X+src.W/2, c.X+l.Lane
		out = append(out,
			jumpPart{Kind: "line", X1: right, Y1: src.Y, X2: lane, Y2: src.Y},
			jumpPart{Kind: "line", X1: lane, Y1: src.Y, X2: lane, Y2: end.atY()})
		out = append(out, end.parts(lane)...)
		if src.Jump != "" {
			out = append(out, jumpPart{Kind: "label", X1: right + 2.6, Y1: src.Y - 1.6, Text: src.Jump})
		}
	}
	for i, n := range c.Nodes {
		x := c.X + diagJumpConn
		if n.JumpOut != "" {
			out = append(out, jumpPart{Kind: "arrow", X1: n.X + n.W/2, Y1: n.Y, X2: x - diagConnR, Y2: n.Y},
				jumpPart{Kind: "conn", X1: x, Y1: n.Y, Text: n.JumpOut})
			if n.Jump != "" {
				out = append(out, jumpPart{Kind: "label", X1: x, Y1: n.Y + labelSide(n.JumpIn)*(diagConnR+1.6), Text: n.Jump})
			}
		}
		if n.JumpIn != "" {
			end := enter(i)
			out = append(out, jumpPart{Kind: "conn", X1: x, Y1: end.atY(), Text: n.JumpIn})
			out = append(out, end.parts(x-diagConnR)...)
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
		if c.Title != "" {
			fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="%.2f" font-weight="bold" text-anchor="middle" data-section="%d">%s</text>`, left+colW/2, diagTitleY, diagTitleFont, ci, html.EscapeString(c.Title))
		}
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
	title := ""
	for _, g := range opGroups(sh.Ops) {
		if g.op == "" {
			if g.start < len(sh.Rows) && sh.Rows[g.start].Section != "" {
				title = sh.Rows[g.start].Section
			}
			continue
		}
		step, _ := stepOf(sh.Steps, sectionAt(sh.Sections, g.start), g.op)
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
		out = append(out, DiagramStep{Section: title, Op: g.op, Name: name, Symbol: symbol, NG: step.NG, Jump: step.Jump, JumpLabel: step.JumpLabel, Mark: mark})
		title = ""
	}
	return out
}

// isDiagram: PFD dicetak sebagai diagram.
func isDiagram(sh Sheet) bool { return sh.Snapshot.DocumentType == "pfd" }
