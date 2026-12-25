package printout

// Alur proses di lembar depan QCPC (sesi Q4, D-252). Dua kolom berisi tujuh
// langkah; alur yang lebih panjang memakai tiga kolom dengan lambang yang
// lebih kecil, paling banyak 30 langkah satu lembar. Pindah kolom memakai
// garis, dan pindah lembar ditulis dengan nomor langkah berikutnya.
//
// Lompatan (D-227) ada di kiri lambang. Bila jalurnya tidak bebas, lompatan
// ditulis "OK → 12", bukan konektor huruf seperti di PFD: lingkaran kecil di
// form ini berarti WIP stock station.

import (
	"math"
	"slices"
	"strings"

	"github.com/dkpauzi/revioten/internal/document"
)

const (
	frontFlowH   = frontH - frontDrawY - frontLegendMM // tinggi ruang alur
	frontFirstY  = 11.0                                // pusat langkah pertama setiap kolom
	frontLastY   = frontFlowH - 9.5                    // pusat langkah terakhir
	frontBelowY  = frontFlowH - 2.9                    // garis pindah kolom di bawah langkah terakhir
	frontAboveY  = 2.4                                 // garis yang sama di atas langkah pertama
	frontJoinMM  = 2.0                                 // lompatan bergabung sejauh ini di atas lambang tujuan
	frontGapMM   = 1.0                                 // jarak tulisan lompatan ke lambang
	frontInPage  = 30                                  // langkah satu lembar
	frontRowsMin = 7                                   // langkah satu kolom
)

// frontGrid adalah susunan kolom alur satu PCB (mm).
type frontGrid struct {
	columns, rows int
	k             float64 // besar lambang
	center        float64 // pusat lambang dari kiri kolom
	turn          float64 // garis naik dari kolom sebelumnya, dari kiri kolom
	name          float64 // awal nama proses dari pusat lambang
	font          float64 // tinggi huruf nama
	small         float64 // tinggi huruf label dan lompatan
	near, step    float64 // jalur lompatan pertama dan jaraknya
	limit         float64 // jalur terjauh
}

func (g frontGrid) columnW() float64 { return frontLeftW / float64(g.columns) }

// frontGridOf memilih susunan menurut jumlah langkah.
func frontGridOf(n int) frontGrid {
	if n <= 2*frontRowsMin {
		return frontGrid{columns: 2, rows: frontRowsMin, k: 1, center: 23, turn: 4, name: 9.5, font: 3.3, small: 2.6, near: 11, step: 2.5, limit: 17}
	}
	rows := (n + 2) / 3
	return frontGrid{columns: 3, rows: min(max(rows, frontRowsMin), frontInPage/3), k: 0.85, center: 19, turn: 2.3, name: 8.1, font: 2.9, small: 2.2, near: 9.4, step: 2.1, limit: 14.5}
}

// frontExtent memberi jarak tepi atas dan bawah setiap lambang dari pusatnya,
// dan jarak tepi kirinya setinggi pusat. Lambang lain 4,4 dan 6,2.
var frontExtent = map[string][2]float64{
	"process": {4.4, 5.7}, "quantity": {3.5, 6.2}, "storage": {4.4, 3.1}, "wip": {2.2, 3.4}, "shipment": {4.4, 3.45},
}

// frontNode adalah letak satu langkah.
type frontNode struct {
	x, y       float64
	half, left float64 // tepi atas dan bawah, dan tepi kiri, dari pusatnya
}

// frontSteps memberi langkah alur dan menandai yang berubah sejak revisi
// sebelumnya: lambang, nomor, nama proses, atau lompatannya, dan langkah baru.
func (q qcpcSheet) frontSteps() []frontStep {
	id := func(s document.FlowStep, byRow bool) string {
		if byRow {
			return s.RowID
		}
		return s.SectionKey + "\x00" + s.Operation + "\x00" + s.ProcessID
	}
	compare := q.Layout.RevisionMarks && q.Previous != nil && len(q.Previous.Flow) > 0
	// Snapshot sebelum sesi Q3 tidak punya ID baris PFD, jadi langkahnya
	// dicocokkan lewat nomor dan prosesnya.
	missing := func(s document.FlowStep) bool { return s.RowID == "" }
	byRow := compare && !slices.ContainsFunc(q.Previous.Flow, missing) && !slices.ContainsFunc(q.Snapshot.Flow, missing)
	before := map[string]document.FlowStep{}
	if compare {
		for _, s := range q.Previous.Flow {
			before[id(s, byRow)] = s
		}
	}
	var out []frontStep
	for _, s := range q.Snapshot.Flow {
		s.QCPCSymbol = stepSymbol(s)
		step := frontStep{FlowStep: s}
		if compare {
			old, found := before[id(s, byRow)]
			step.Mark = !found || stepSymbol(old) != s.QCPCSymbol || old.Operation != s.Operation || old.ProcessName != s.ProcessName ||
				strings.TrimSpace(old.Jump) != strings.TrimSpace(s.Jump) || old.JumpLabel != s.JumpLabel
		}
		out = append(out, step)
	}
	return out
}

// stepSymbol memberi lambang satu langkah; snapshot tanpa lambang memakai
// bawaannya.
func stepSymbol(s document.FlowStep) string {
	if frontSymbolSVG[s.QCPCSymbol] != "" {
		return s.QCPCSymbol
	}
	return document.DefaultFlowSymbol(s.Symbol)
}

// frontFlow menggambar alur satu PCB, satu daftar gambar per lembar.
func frontFlow(steps []frontStep) [][]frontPart {
	if len(steps) == 0 {
		return nil
	}
	g := frontGridOf(len(steps))
	inPage := g.columns * g.rows
	nodes, group := make([]frontNode, len(steps)), make([]int, len(steps))
	diagram := make([]DiagramStep, len(steps))
	for i, s := range steps {
		place := i % inPage
		extent, ok := frontExtent[s.QCPCSymbol]
		if !ok {
			extent = [2]float64{4.4, 6.2}
		}
		nodes[i] = frontNode{
			x:    float64(place/g.rows)*g.columnW() + g.center,
			y:    frontLegendMM + frontFirstY + float64(place%g.rows)*(frontLastY-frontFirstY)/float64(g.rows-1),
			half: extent[0] * g.k, left: extent[1] * g.k,
		}
		group[i] = i / g.rows
		diagram[i] = DiagramStep{Op: s.Operation, Jump: s.Jump}
	}
	jumps, _ := diagramJumps(diagram)
	lanes := jumpLanes(jumps, group, jumpRoom{Back: true, Written: true, Near: g.near, Far: g.limit + 1, Step: g.step, Limit: g.limit})
	target := map[int]int{}
	for _, j := range jumps {
		target[j.From] = j.To
	}

	out := make([][]frontPart, (len(steps)+inPage-1)/inPage)
	for i, s := range steps {
		page := &out[i/inPage]
		add := func(p ...frontPart) { *page = append(*page, p...) }
		n := nodes[i]
		top, bottom := n.y-n.half, n.y+n.half
		firstInPage, lastInPage := i%inPage == 0, i%inPage == inPage-1

		// Garis masuk. Langkah berikutnya di kolom yang sama digambar dari
		// langkah sebelumnya.
		switch {
		case i == 0:
		case firstInPage:
			y := frontLegendMM + 0.8
			add(frontPart{Kind: drawArrow, X: n.x, Y: y, X2: n.x, Y2: top},
				frontPart{Kind: drawText, X: n.x + 1.4, Y: y + 1.5, Text: steps[i-1].Operation + " →", Size: g.small})
		case i%g.rows == 0:
			prev := nodes[i-1]
			x, low, high := n.x-g.center+g.turn, frontLegendMM+frontBelowY, frontLegendMM+frontAboveY
			add(frontPart{Kind: drawLine, X: prev.x, Y: prev.y + prev.half, X2: prev.x, Y2: low},
				frontPart{Kind: drawLine, X: prev.x, Y: low, X2: x, Y2: low},
				frontPart{Kind: drawLine, X: x, Y: low, X2: x, Y2: high},
				frontPart{Kind: drawLine, X: x, Y: high, X2: n.x, Y2: high},
				frontPart{Kind: drawArrow, X: n.x, Y: high, X2: n.x, Y2: top})
		default:
			prev := nodes[i-1]
			add(frontPart{Kind: drawArrow, X: n.x, Y: prev.y + prev.half, X2: n.x, Y2: top})
		}
		if lastInPage && i+1 < len(steps) {
			low := frontLegendMM + frontBelowY + 1.6
			add(frontPart{Kind: drawArrow, X: n.x, Y: bottom, X2: n.x, Y2: low},
				frontPart{Kind: drawText, X: n.x + 1.4, Y: low - 1.4, Text: "→ " + steps[i+1].Operation, Size: g.small})
		}

		// Lompatan: garis di kiri, atau tulisan bila jalurnya tidak bebas.
		if to, ok := target[i]; ok {
			label := jumpText(s.JumpLabel)
			if lane, line := lanes[i]; line {
				end := nodes[to]
				x, join := n.x-lane, end.y-end.half-frontJoinMM
				add(frontPart{Kind: drawLine, X: n.x - n.left, Y: n.y, X2: x, Y2: n.y},
					frontPart{Kind: drawLine, X: x, Y: n.y, X2: x, Y2: join},
					frontPart{Kind: drawLine, X: x, Y: join, X2: end.x, Y2: join})
				if to == 0 { // tidak ada garis masuk lain di langkah pertama
					add(frontPart{Kind: drawArrow, X: end.x, Y: join, X2: end.x, Y2: end.y - end.half})
				}
				if label != "" {
					add(frontPart{Kind: drawText, X: n.x - (g.near+6.2*g.k)/2, Y: n.y - g.small*0.73, Text: label, Size: g.small, Center: true})
				}
			} else {
				text := strings.TrimSpace(label + " → " + steps[to].Operation)
				room := g.limit - n.left - frontGapMM
				size := fitPt(text, room*0.94, g.small/ptMM, 3) * ptMM
				width := math.Min(room, narrowMM(text, size/ptMM))
				add(frontPart{Kind: drawText, X: n.x - n.left - frontGapMM - width/2, Y: n.y, Text: text, Size: size, Center: true})
			}
			// Garis lurus ke bawah mendapat label lawannya. Langkah terakhir satu
			// kolom menulisnya di kiri, karena garis pindahnya berbelok ke kanan.
			if other := jumpText(oppositeJump(s.JumpLabel)); other != "" && i+1 < len(steps) {
				x := n.x + 1.4 + narrowMM(other, g.small/ptMM)/2
				if i%g.rows == g.rows-1 {
					x = 2*n.x - x
				}
				add(frontPart{Kind: drawText, X: x, Y: bottom + g.small*0.55, Text: other, Size: g.small, Center: true})
			}
		}

		add(frontPart{Kind: drawSymbol, X: n.x, Y: n.y, Symbol: s.QCPCSymbol, K: g.k})
		x := n.x + g.name
		if s.Mark {
			add(frontPart{Kind: drawMark, X: x, Y: n.y - 2.2, X2: x + 4.9, Y2: n.y + 2.2})
			x += 5.6
		}
		right := n.x - g.center + g.columnW() - 1
		add(frontName(s.FlowStep, x, n.y, right-x, g.font)...)
	}
	return out
}

// frontName menulis nomor dan nama proses di kanan lambang, paling banyak tiga
// baris. Nama yang lebih panjang memakai huruf yang lebih kecil.
func frontName(s document.FlowStep, x, y, width, size float64) []frontPart {
	text := s.ProcessName
	if s.Operation != "" {
		text = strings.TrimSpace(s.Operation + ". " + text)
	}
	const most = 3
	for size > 1.8 && len(narrowLines(text, width, size/ptMM)) > most {
		size -= 0.1
	}
	lines := wrapped(text, width, size/ptMM, most)
	var out []frontPart
	for i, l := range lines {
		out = append(out, frontPart{Kind: drawText, X: x, Y: y + (float64(i)-float64(len(lines)-1)/2)*size*1.2, Text: l, Size: size})
	}
	return out
}

// frontLegend menggambar arti kedelapan lambang, empat di setiap sisi.
func frontLegend() []frontPart {
	middle := frontLeftW / 2
	out := []frontPart{{Kind: drawLine, X: middle, Y: 0, X2: middle, Y2: frontLegendMM}}
	const rows = 4
	for i, s := range document.FlowSymbols {
		x := 16 + float64(i/rows)*middle
		y := 2.7 + float64(i%rows)*(frontLegendMM-5.2)/(rows-1)
		out = append(out, frontPart{Kind: drawSymbol, X: x, Y: y, Symbol: s.Key, K: 0.4},
			frontPart{Kind: drawText, X: x + 5, Y: y, Text: "= " + s.Label, Size: 2.5})
	}
	return out
}
