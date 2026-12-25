package printout

// Tanda revisi (R-REV-09, D-121, D-241): segitiga merah berisi nomor revisi di
// sel yang berubah sejak revisi terbit sebelumnya, seperti yang digambar tangan
// di form asli. Tidak ada kolom tersendiri. Hanya tanda revisi yang dicetak.

import (
	"fmt"
	"html"
	"slices"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/template"
)

// Ukuran segitiga (mm). Di kolom yang cukup lebar segitiga ada di kiri atas sel
// dan tulisannya di sampingnya; di kolom sempit segitiga ada di bawah tulisan.
const (
	markWMM     = 6.4
	markHMM     = 4.8
	markGapMM   = 0.6
	markLowWMM  = 5.4
	markLowHMM  = 4.05
	markLowGap  = 0.3
	markMinCol  = 17.0 // lebar kolom paling kecil untuk segitiga di samping tulisan
	diagMarkWMM = 8.0
	diagMarkHMM = 6.0
	colorMark   = "ff0000"
)

// Letak segitiga di satu sel.
const (
	MarkBeside = "beside"
	MarkBelow  = "below"
)

// markPlace memilih letak segitiga menurut lebar kolom.
func markPlace(widthMM float64) string {
	if widthMM >= markMinCol {
		return MarkBeside
	}
	return MarkBelow
}

// marks menandai isian yang berubah, satu nilai per kolom untuk setiap baris.
//
//   - Baris lama: setiap kolom yang tulisannya berubah, termasuk RPN dan AP
//     yang dihitung ulang. Nomor karakteristik tidak ditandai, karena ikut
//     bergeser bila ada baris baru di atasnya (D-222).
//   - Baris baru ditandai sekali, di isian pertamanya; langkah baru di nama
//     prosesnya (ASUMSI E-168). Di QCPC mesin dan WI digabung dengan baris di
//     atasnya, jadi baris baru ditandai di isian sesudahnya, yaitu POINT.
func marks(in Input, fields []template.Field) map[string][]bool {
	out := map[string][]bool{}
	if !in.Layout.RevisionMarks || in.Previous == nil {
		return out
	}
	before, steps := map[string]document.SnapshotRow{}, map[string]bool{}
	for _, r := range in.Previous.Rows {
		before[r.ID] = r
		steps[r.OperationNumber] = true
	}
	for _, r := range in.Snapshot.Rows {
		row := make([]bool, len(fields))
		old, found := before[r.ID]
		newStep := !found && r.OperationNumber != "" && !steps[r.OperationNumber]
		first := -1
		for i, f := range fields {
			now := cellText(in.Format, f, r.Content[f.ID], r.Content, r, in.Snapshot)
			switch f.Kind {
			case template.KindProcessFlow, template.KindProductCharNo, template.KindProcessCharNo, template.KindDocumentNumber:
				continue
			case template.KindOperationNumber, template.KindProcess:
				if newStep && f.Kind == template.KindProcess {
					row[i] = true
				}
			default:
				joined := in.Format.PrintForm == template.PrintQCPC && slices.Contains(qcpcJoined, f.Key)
				if first < 0 && now != "" && now != "--" && !joined {
					first = i
				}
			}
			if found {
				row[i] = now != cellText(in.Format, f, old.Content[f.ID], old.Content, old, *in.Previous)
			}
		}
		if !found && !newStep && first >= 0 {
			row[first] = true
		}
		out[r.ID] = row
	}
	return out
}

// marked melaporkan apakah kolom ke-c baris ini bertanda.
func (r Row) marked(c int) bool { return c < len(r.Marks) && r.Marks[c] }

// changed melaporkan apakah ada isian baris ini yang bertanda.
func (r Row) changed() bool {
	for _, m := range r.Marks {
		if m {
			return true
		}
	}
	return false
}

// markSVG menggambar segitiga bertulisan label. attrs menentukan letak dan
// ukurannya (kelas CSS di sel, atau x, y, width, height di diagram PFD).
func markSVG(label, attrs string) string {
	return fmt.Sprintf(`<svg %s viewBox="0 0 12 9"><path d="M6 .6L11.3 8.5H.7z" fill="#fff" stroke="#%s" stroke-width=".8"/><text x="6" y="7.5" font-size="3.5" text-anchor="middle" fill="#000">%s</text></svg>`,
		attrs, colorMark, html.EscapeString(label))
}

// markPt memberi ukuran huruf (pt) di segitiga selebar widthMM, sebanding
// dengan markSVG.
func markPt(widthMM float64) float64 { return widthMM / 12 * 3.5 / ptMM }

// cellMarkSVG menggambar segitiga di satu sel; "" bila sel tidak bertanda.
func cellMarkSVG(label, place string) string {
	switch place {
	case MarkBeside:
		return markSVG(label, `class="rv"`)
	case MarkBelow:
		return markSVG(label, `class="rn"`)
	}
	return ""
}

// cellMM memberi tinggi satu sel dari tulisannya, dengan ruang untuk segitiga
// bila bertanda.
func cellMM(text string, widthMM, font float64, mark bool) float64 {
	if !mark {
		return float64(linesOf(text, widthMM, font))*lineMM(font) + cellPadMM
	}
	if markPlace(widthMM) == MarkBeside {
		return max(float64(linesOf(text, widthMM-markWMM-markGapMM, font))*lineMM(font), markHMM) + cellPadMM
	}
	return float64(linesOf(text, widthMM, font))*lineMM(font) + markLowGap + markLowHMM + cellPadMM
}

// rowMM memberi tinggi satu baris tabel dari isi dan tandanya.
func rowMM(r Row, widthsMM []float64, font float64) float64 {
	h := lineMM(font) + cellPadMM
	for i, v := range r.Cells {
		if i < len(widthsMM) {
			h = max(h, cellMM(v, widthsMM[i], font, r.marked(i)))
		}
	}
	return h
}

// diagramMark memberi letak segitiga satu langkah PFD: di samping kanan
// simbolnya. Belah ketupat dan langkah dengan lompatan memakai sudut kanan
// atas, karena garis lompatan keluar dari sisi kanannya (D-227).
func diagramMark(n DiagramNode) (x, y float64) {
	switch {
	case n.Step.Symbol == "decision":
		return n.X + n.W/2 - 7.5, n.Y - n.H/2
	case n.Jump != "" || n.JumpOut != "":
		return n.X + n.W/2 + 1.2, n.Y - diagMarkHMM - 0.5
	}
	return n.X + n.W/2 + 1.2, n.Y - diagMarkHMM/2
}
