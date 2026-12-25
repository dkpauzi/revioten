package printout

// Lembar QCPC di Excel (sesi Q2), dari hitungan yang sama dengan PDF
// (qcpcLayout). Kepala ditulis di setiap halaman, karena halaman pertama
// berbeda dari halaman berikutnya dan setiap PCB punya nomor part sendiri;
// judul berulang Excel hanya bisa mengulang baris yang sama.
//
// Satu lembar Excel hanya punya satu susunan kolom, sedangkan blok kepala
// punya batas sendiri. Batas yang dekat dengan garis kolom tabel memakai garis
// itu; batas lain membelah kolom tabel, dan sel tabelnya digabung.
// ASUMSI E-187

import (
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/xuri/excelize/v2"
)

// Tebal dan bentuk garis Excel yang hanya dipakai QCPC.
const (
	dotted     = 4
	thick      = 5
	doubleLine = 6
)

const (
	qcpcSnapMM   = 8.0 // batas blok kepala boleh bergeser sejauh ini ke garis tabel
	qcpcNumberMM = 20.0
	// qcpcEdgeMM: kolom di antara kedua bingkai; lebih sempit dari ini Excel
	// tidak mencetak sebagian garisnya. Jarak di dalamnya berkurang sebanyak itu.
	qcpcEdgeMM  = 2.2
	qcpcInnerMM = qcpcGapMM + qcpcPadXMM - qcpcEdgeMM
	// colWider: saat dicetak, kolom Excel bisa selebar ini dari hitungan di
	// layar 100%, karena lebar huruf bawaannya dihitung ulang untuk printer
	// (terukur dengan Excel dan Microsoft Print to PDF; lihat juga
	// gridColMaxPt). Kolom dibuat lebih sempit supaya selalu muat di kertas.
	// ASUMSI E-188
	colWider = 1.067
)

// qcpcGrid adalah garis tegak lembar (mm dari kiri isi), berurutan.
type qcpcGrid struct{ cuts []float64 }

// at memberi garis untuk batas di x: garis terdekat sesudah after yang jaraknya
// paling jauh tol, atau garis baru.
func (g *qcpcGrid) at(x, tol, after float64) float64 {
	best, found := 0.0, false
	for _, c := range g.cuts {
		if c > after+2 && math.Abs(c-x) <= tol && (!found || math.Abs(c-x) < math.Abs(best-x)) {
			best, found = c, true
		}
	}
	if found {
		return best
	}
	g.cuts = append(g.cuts, x)
	sort.Float64s(g.cuts)
	return x
}

// row memberi garis untuk beberapa batas berurutan mulai x, menurut lebar
// setiap bagiannya.
func (g *qcpcGrid) row(x float64, widths ...float64) []float64 {
	out := []float64{g.at(x, qcpcSnapMM, -10)}
	for _, w := range widths {
		x += w
		out = append(out, g.at(x, qcpcSnapMM, out[len(out)-1]))
	}
	return out
}

// Kolom lembar: dua kolom jarak bingkai, lalu kolom isi mulai kolom ketiga.
const qcpcFirstCol = 3

// col memberi kolom lembar yang mulai di garis x.
func (g qcpcGrid) col(x float64) int {
	return qcpcFirstCol + slices.IndexFunc(g.cuts, func(c float64) bool { return math.Abs(c-x) < 0.001 })
}

// qcpcWriter menulis satu lembar QCPC.
type qcpcWriter struct {
	*headWriter
	q     qcpcSheet
	grid  qcpcGrid
	d     *drawer
	edges []float64 // letak kiri setiap kolom lembar (piksel), mulai kolom 1
	last  int       // kolom lembar terakhir (bingkai luar)
	k     float64   // point lembar per milimeter tinggi
	tops  []float64 // letak atas setiap baris lembar (piksel), mulai baris 1
	// Garis blok kepala.
	left, right, number, records, slots []float64
	columns                             []float64
}

// put menulis teks di antara garis a dan b, baris r1 sampai r2.
func (w *qcpcWriter) put(a, b float64, r1, r2 int, text string, s cellStyle) {
	w.headWriter.put(w.grid.col(a)-1, w.grid.col(b)-2, r1, r2, text, w.styled(s))
}

// row menambah satu baris lembar setinggi mm dan memberi nomornya.
func (w *qcpcWriter) row(mm float64) int {
	pt := math.Max(1, math.Floor(math.Min(409, mm*w.k)*4)/4)
	r := len(w.tops)
	_ = w.f.SetRowHeight(w.name, r, pt)
	w.tops = append(w.tops, w.tops[r-1]+pt*96/72)
	return r
}

// anchor mengikat shape berikutnya ke sel yang memuat titik (x, y) piksel dari
// sudut lembar, dan memberi jarak titik itu dari sudut selnya.
func (w *qcpcWriter) anchor(x, y float64) (float64, float64) {
	col := sort.SearchFloat64s(w.edges, x+0.001) // kolom yang mulai sebelum x
	row := sort.SearchFloat64s(w.tops, y+0.001)
	w.d.col = col - 1
	w.d.row = func(float64) (int, float64) { return row, 0 }
	return x - w.edges[col-1], y - w.tops[row-1]
}

func pxOf(mm float64) float64 { return mm * 96 / 25.4 }

// Warna dan garis simbol QCPC, sama dengan qcpcSymbolSVG.
var (
	starLook     = shapeLook{fill: solid("ffe600"), line: excelize.LineOptions{Width: 1.25, Fill: solid("e00000")}, color: "000000"}
	regLook      = shapeLook{fill: white, line: excelize.LineOptions{Width: 1.25, Fill: black}, color: "000000"}
	qcpcMarkLook = shapeLook{fill: white, line: excelize.LineOptions{Width: 1, Fill: solid("e00000")}, color: "E00000"}
)

// symbol menggambar satu simbol 5 mm dengan sudut kiri atas di (x, y) piksel.
func (w *qcpcWriter) symbol(key string, x, y float64) error {
	x, y = w.anchor(x, y)
	if key == "regulation" {
		return w.d.draw("flowChartMerge", x, y, pxOf(5), pxOf(4.4), []string{"R"}, 5, regLook)
	}
	return w.d.draw("star5", x, y, pxOf(5), pxOf(5), nil, 5, starLook)
}

// writeQCPC menulis lembar QCPC.
func writeQCPC(f *excelize.File, name string, sh Sheet) error {
	q := qcpcLayout(sh)
	w := &qcpcWriter{q: q, d: &drawer{f: f, name: name}, tops: []float64{0}}
	w.headWriter = &headWriter{f: f, name: name, scale: 1, styles: map[string]int{}, size: q.Font}
	if err := w.setGrid(); err != nil {
		return err
	}
	showGrid := false
	if err := f.SetSheetView(name, 0, &excelize.ViewOptions{ShowGridLines: &showGrid}); err != nil {
		return err
	}
	// Tinggi lembar mengikuti ruang di antara margin Excel, yang lebih kecil
	// dari ruang PDF karena watermark dan kaki halaman ada di margin.
	w.k = (q.HeightMM - 2*marginExtraMM) * 0.99 / (q.InnerH + 2*(qcpcGapMM+qcpcPadYMM)) * mmPt

	v := qcpcView{qcpcSheet: q, Count: len(q.Pages), Heads: q.heads(), MarkText: qcpcNumber(sh.MarkLabel)}
	for i, page := range q.Pages {
		if i > 0 {
			if err := f.InsertPageBreak(name, cell(1, len(w.tops))); err != nil {
				return err
			}
		}
		v.No, v.Page = i+1, page
		if err := w.page(v); err != nil {
			return err
		}
	}
	// Skala tetap 100%: "muat selebar kertas" mengubah skala menurut lebar
	// lembar, dan pemisah halaman manual harus tetap berlaku (E-164).
	if err := pageSetup(f, name, sh, "", w.last, len(w.tops)-1, 0, 100); err != nil {
		return err
	}
	first := uint(1)
	if err := f.SetPageLayout(name, &excelize.PageLayoutOptions{FirstPageNumber: &first}); err != nil {
		return err
	}
	hash := sh.ContentHash
	if len(hash) > 12 {
		hash = hash[:12]
	}
	header := ""
	if sh.Watermark != "" {
		header = "&C&\"Arial,Bold\"&16&KC00000" + sh.Watermark
	}
	// Jumlah halaman ditulis dari hitungan, karena &N ikut menghitung cover.
	return f.SetHeaderFooter(name, &excelize.HeaderFooterOptions{OddHeader: header,
		OddFooter: fmt.Sprintf("&L&\"Arial\"&8%s%s · %s · SHA-256 %s&R&\"Arial\"&8Page &P of %d", sh.Number, sh.RevisionLabel, sh.Status, hash, len(q.Pages))})
}

// setGrid menyusun garis tegak lembar dan lebar kolomnya.
func (w *qcpcWriter) setGrid() error {
	q := w.q
	x := 0.0
	w.columns = []float64{0}
	for _, c := range q.Columns {
		x += c.WidthMM
		w.columns = append(w.columns, x)
	}
	w.grid.cuts = slices.Clone(w.columns)
	g := &w.grid
	w.left = g.row(0, q.wide(qcpcLeftLbl), q.wide(qcpcLeftW-qcpcLeftLbl))
	w.right = g.row(q.InnerW-q.wide(qcpcRightW), q.wide(qcpcRightLbl), q.wide(qcpcRightW-qcpcRightLbl))
	var parts []float64
	for _, p := range qcpcRecordPct {
		parts = append(parts, q.wide(qcpcRecordW)*p/100)
	}
	w.records = g.row(0, parts...)
	n := len(qcpcStages) + len(q.Signers)
	parts = parts[:0]
	for range n {
		parts = append(parts, q.wide(qcpcApproveW)/float64(n))
	}
	w.slots = g.row(q.InnerW-q.wide(qcpcApproveW), parts...)
	from := g.at(q.wide(qcpcNumberX), qcpcNumberMM, w.left[2])
	w.number = []float64{from, g.at(q.wide(qcpcNumberX+qcpcNumberW), qcpcNumberMM, from)}

	widths := []float64{qcpcEdgeMM, qcpcInnerMM}
	for i := 1; i < len(g.cuts); i++ {
		widths = append(widths, g.cuts[i]-g.cuts[i-1])
	}
	widths = append(widths, qcpcInnerMM, qcpcEdgeMM)
	w.last = len(widths)
	w.edges = []float64{0}
	for i, mm := range widths {
		px := math.Max(3, math.Floor(pxOf(mm)/colWider))
		width := (px*256/7-18)/256 + 0.01 // kebalikan excelColPx
		if err := w.f.SetColWidth(w.name, colName(i+1), colName(i+1), width); err != nil {
			return err
		}
		w.edges = append(w.edges, w.edges[i]+excelColPx(width))
		w.cols = append(w.cols, [2]int{i + 1, i + 1})
	}
	return nil
}

// box menulis satu kotak kepala: judul di kiri dan isian di kanan.
func (w *qcpcWriter) box(g []float64, rows []int, pairs []Pair) {
	text := cellStyle{rel: 10 / qcpcFontPt, bold: true, align: "left", valign: "center", wrap: true, top: thin, bottom: thin}
	for i, p := range pairs {
		label, value := text, text
		label.left, value.right = thin, thin
		label.indent = 1
		w.put(g[0], g[1], rows[i], rows[i], p.Label, label)
		w.put(g[1], g[2], rows[i], rows[i], ": "+p.Value, value)
	}
}

// page menulis satu halaman.
func (w *qcpcWriter) page(v qcpcView) error {
	q := w.q
	end := w.columns[len(w.columns)-1]
	top := w.row(qcpcGapMM)
	w.row(qcpcPadYMM)

	title := w.row(v.High(qcpcBoxTopMM))
	w.put(0, end, title, title, v.Title, cellStyle{rel: 17 / qcpcFontPt, bold: true, underline: true, family: "Arial", align: "center", valign: "bottom"})
	w.logo(v.Logo, qcpcFirstCol-1, title, v.High(10), int(pxOf(1)))
	var rows []int
	for _, h := range q.BoxRows {
		rows = append(rows, w.row(h))
	}
	w.box(w.left, rows, v.Left())
	w.box(w.right, rows, q.Right)
	w.put(w.number[0], w.number[1], rows[1], rows[1], "NUMBER : "+v.Number+v.RevisionLabel,
		cellStyle{rel: 11 / qcpcFontPt, bold: true, family: "Arial", align: "left", valign: "center", bottom: thin})
	w.row(v.High(qcpcTopGapMM))
	used := q.TopMM
	if v.Page.First {
		w.middle(v)
		used += q.MidMM()
	}
	w.heads(v)
	used += q.TheadMM()
	if err := w.table(v); err != nil {
		return err
	}
	for _, r := range v.Page.Rows {
		used += r.HeightMM
	}
	form := w.row(v.High(qcpcFormNoMM))
	w.put(0, w.grid.cuts[1], form, form, v.FormNumber(), cellStyle{rel: 8 / qcpcFontPt, family: "Arial", align: "left", valign: "center"})
	w.row(q.InnerH - used - v.High(qcpcFormNoMM+qcpcLegendMM))
	legend := w.row(v.High(qcpcLegendMM))
	if len(q.Legend) > 0 {
		w.put(0, w.grid.cuts[1], legend, legend, "SYMBOL OF LEGEND :", cellStyle{rel: 10 / qcpcFontPt, bold: true, align: "left", valign: "center"})
		if err := w.legend(legend); err != nil {
			return err
		}
	}
	w.row(qcpcPadYMM)
	w.frames(top, w.row(qcpcGapMM))
	return nil
}

// middle menulis REVISION RECORD dan kotak persetujuan.
func (w *qcpcWriter) middle(v qcpcView) {
	q := w.q
	w.row(v.High(qcpcMidTopMM))
	var rows []int
	for _, h := range q.MidRows {
		rows = append(rows, w.row(h))
	}
	w.row(v.High(qcpcMidEndMM))
	text := cellStyle{rel: 9 / qcpcFontPt, align: "center", valign: "center", wrap: true}.boxed()
	bold := text
	bold.bold = true
	w.put(0, w.grid.cuts[1], rows[0], rows[0], "REVISION RECORD :", cellStyle{rel: 1, bold: true, align: "left", valign: "center"})
	for i, r := range q.Records {
		for c, value := range []string{r.Revision, r.Date, r.Items, r.Description, r.Approval} {
			s := text
			if c == 3 {
				s.align = "left"
			}
			w.put(w.records[c], w.records[c+1], rows[i+1], rows[i+1], value, s)
		}
	}
	for c, label := range []string{"NO", "DATE", "TOT ITEM", "REASON", "APPROVAL"} {
		w.put(w.records[c], w.records[c+1], rows[5], rows[5], label, bold)
	}
	n := len(qcpcStages)
	w.put(w.slots[0], w.slots[n], rows[0], rows[0], v.ApprovedBy(), bold)
	w.put(w.slots[n], w.slots[len(w.slots)-1], rows[0], rows[0], v.Supplier(), bold)
	sign := text
	sign.rel, sign.italic = 8/qcpcFontPt, true
	for i := range len(w.slots) - 1 {
		slot := Slot{}
		if i < n {
			slot.Stage = qcpcStages[i]
		} else {
			slot = q.Signers[i-n]
		}
		a, b := w.slots[i], w.slots[i+1]
		w.put(a, b, rows[1], rows[1], qcpcStageTitle(slot.Stage), bold)
		w.put(a, b, rows[2], rows[4], slot.Signed, sign)
		w.put(a, b, rows[5], rows[5], slot.Name(), text)
	}
}

// heads menulis judul kolom tiga tingkat, dengan garis ganda di bawahnya.
func (w *qcpcWriter) heads(v qcpcView) {
	var rows [3]int
	for i, h := range w.q.HeadRows {
		rows[i] = w.row(h)
	}
	// next: kolom pertama yang belum terisi di setiap baris judul.
	var next [3]int
	for i, list := range v.Heads {
		for _, h := range list {
			for i > 0 && w.taken(i, next[i]) {
				next[i]++
			}
			s := cellStyle{rel: 9 / qcpcFontPt, bold: true, align: "center", valign: "center", wrap: true}.boxed()
			if h.Small {
				s.rel = 8 / qcpcFontPt
			}
			if h.Last {
				s.bottom = doubleLine
			}
			w.put(w.columns[next[i]], w.columns[next[i]+h.Colspan], rows[i], rows[i+h.Rowspan-1], h.Text, s)
			next[i] += h.Colspan
		}
	}
}

// taken melaporkan apakah kolom c di baris judul ke-row tertutup judul di
// atasnya: kolom tanpa grup setinggi tiga baris, dan di baris ketiga juga
// kolom tanpa judul bersama.
func (w *qcpcWriter) taken(row, c int) bool {
	if c >= len(w.q.Columns) {
		return false
	}
	col := w.q.Columns[c]
	return col.Group == "" || row == 2 && col.Sub == ""
}

// table menulis baris isi beserta simbol dan segitiga tanda revisinya.
func (w *qcpcWriter) table(v qcpcView) error {
	first := len(w.tops)
	for _, r := range v.Page.Rows {
		w.row(r.HeightMM)
	}
	end := len(w.tops) - 1
	for i, r := range v.Page.Rows {
		for c, cell := range r.Cells {
			if cell.Skip {
				continue
			}
			col := w.q.Columns[c]
			r1, r2 := first+i, first+i+cell.Rows-1
			s := cellStyle{rel: 1, align: "left", valign: "center", wrap: true, left: thin, right: thin, top: dotted, bottom: dotted}
			if col.Center {
				s.align = "center"
			}
			if r1 == first {
				s.top = doubleLine
			}
			if r2 == end {
				s.bottom = thin
			}
			text := cell.printed()
			if cell.Symbol != "" || cell.Mark {
				text, s.align = w.q.wrapCell(col, cell), "left"
			}
			w.put(w.columns[c], w.columns[c+1], r1, r2, text, s)
			if err := w.signs(v, cell, w.columns[c+1], r1, r2); err != nil {
				return err
			}
		}
	}
	return nil
}

// signs menggambar simbol dan segitiga di kanan sel, di tengah tingginya.
func (w *qcpcWriter) signs(v qcpcView, c qcpcCell, right float64, r1, r2 int) error {
	x := w.edges[w.grid.col(right)-1] - pxOf(1)
	middle := (w.tops[r1-1] + w.tops[r2]) / 2
	if c.Mark {
		x -= pxOf(5.4)
		px, py := w.anchor(x, middle-pxOf(4.9)/2)
		if err := w.d.draw("triangle", px, py, pxOf(5.4), pxOf(4.9), []string{v.MarkText}, 6, qcpcMarkLook); err != nil {
			return err
		}
		x -= pxOf(1)
	}
	if c.Symbol != "" {
		return w.symbol(c.Symbol, x-pxOf(5), middle-pxOf(5)/2)
	}
	return nil
}

// legend menggambar simbol dan artinya di baris row.
func (w *qcpcWriter) legend(row int) error {
	x := w.edges[qcpcFirstCol-1] + pxOf(50)
	middle := (w.tops[row-1] + w.tops[row]) / 2
	font := w.q.Font * 10 / qcpcFontPt
	for _, s := range w.q.Legend {
		if err := w.symbol(s.Key, x, middle-pxOf(5)/2); err != nil {
			return err
		}
		x += pxOf(8)
		label := ": " + s.Name
		width := pxOf(narrowMM(label, font))
		px, py := w.anchor(x, middle-pxOf(2.2))
		if err := w.d.text(px, py, width, pxOf(4.4), label, font, false, false); err != nil {
			return err
		}
		x += width + pxOf(18)
	}
	return nil
}

// frames menggambar bingkai tebal di tepi halaman dan bingkai tipis di dalamnya,
// di kolom dan baris jarak yang kosong. Bingkai tipis ditulis di kedua sel yang
// bersebelahan, karena Excel kadang tidak mencetak garis yang hanya ditulis di
// satu sel.
func (w *qcpcWriter) frames(top, bottom int) {
	set := func(col, row int, s cellStyle) {
		_ = w.f.SetCellStyle(w.name, cell(col, row), cell(col, row), w.styled(s))
	}
	at := func(yes bool, style int) int {
		if yes {
			return style
		}
		return 0
	}
	for r := top; r <= bottom; r++ {
		inside := r > top && r < bottom
		set(1, r, cellStyle{left: thick, right: at(inside, thin), top: at(r == top, thick), bottom: at(r == bottom, thick)})
		set(w.last, r, cellStyle{right: thick, left: at(inside, thin), top: at(r == top, thick), bottom: at(r == bottom, thick)})
		if inside {
			set(2, r, cellStyle{left: thin, top: at(r == top+1, thin), bottom: at(r == bottom-1, thin)})
			set(w.last-1, r, cellStyle{right: thin, top: at(r == top+1, thin), bottom: at(r == bottom-1, thin)})
		}
	}
	for c := 2; c < w.last; c++ {
		set(c, top, cellStyle{top: thick, bottom: thin})
		set(c, bottom, cellStyle{bottom: thick, top: thin})
		if c > 2 && c < w.last-1 {
			set(c, top+1, cellStyle{top: thin})
			set(c, bottom-1, cellStyle{bottom: thin})
		}
	}
}
