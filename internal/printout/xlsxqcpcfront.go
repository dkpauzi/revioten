package printout

// Lembar depan QCPC di Excel (sesi Q4, D-252), dari kotak dan gambar yang sama
// dengan PDF (qcpcfront.go). Lembarnya sendiri, karena kertasnya A4 mendatar
// sedangkan tabelnya A3.
//
// Garis kolom diambil dari tepi kiri dan kanan semua kotak. Tepi yang dekat
// dengan garis kolom daftar part memakai garis itu, supaya tidak ada kolom yang
// terlalu sempit untuk dicetak. Garis baris diambil dari tepi atas dan bawah.
// ASUMSI E-187

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

// frontSheetName: nama lembar Excel untuk lembar depan QCPC.
const frontSheetName = "QCPC Cover"

const (
	// frontSnapMM: tepi kotak boleh bergeser sejauh ini ke garis kolom lain.
	frontSnapMM = 2.0
	// frontK: ukuran lembar Excel dibagi ukuran PDF. Excel bisa mengganti A4
	// dengan Letter (E-164), yang lebarnya 279,4 mm: 287 mm x 0,93 muat di antara
	// margin 5 mm. Isinya yang dikecilkan, bukan skala cetaknya: di skala selain
	// 100% Excel membulatkan setiap baris ke bawah, jadi lembarnya makin kecil.
	frontK = 0.93
	// frontBaseFont: ukuran huruf acuan gaya sel; ukuran tiap kotak ada di Pt.
	frontBaseFont = 10.0
	frontPen      = 0.75 // tebal garis gambar (point)
)

// frontWriter menulis semua lembar depan ke satu lembar Excel, satu halaman per
// lembar depan.
type frontWriter struct {
	qcpcWriter
	cuts map[float64]int // kolom lembar yang mulai di tepi kotak itu
	mark string
}

// frontKey membulatkan letak, supaya tepi yang sama dihitung sekali.
func frontKey(mm float64) float64 { return math.Round(mm*100) / 100 }

// frontPX dan frontPY memberi piksel lembar Excel untuk ukuran mm di PDF.
// Kolom dibuat lebih sempit, karena Excel melebarkannya saat mencetak (E-188).
func frontPX(mm float64) float64 { return pxOf(mm) * frontK / colWider }
func frontPY(mm float64) float64 { return pxOf(mm) * frontK }

// writeQCPCFront menulis lembar depan.
func writeQCPCFront(f *excelize.File, name string, sh Sheet) error {
	q := qcpcLayout(sh)
	w := &frontWriter{mark: qcpcNumber(sh.MarkLabel)}
	w.q, w.d, w.tops = q, &drawer{f: f, name: name, pen: frontPen}, []float64{0}
	w.headWriter = &headWriter{f: f, name: name, scale: 1, styles: map[string]int{}, size: frontBaseFont * frontK}
	if err := w.setCuts(q.Front); err != nil {
		return err
	}
	showGrid := false
	if err := f.SetSheetView(name, 0, &excelize.ViewOptions{ShowGridLines: &showGrid}); err != nil {
		return err
	}
	for i, sheet := range q.Front {
		if i > 0 {
			if err := f.InsertPageBreak(name, cell(1, len(w.tops))); err != nil {
				return err
			}
		}
		if err := w.sheet(sheet); err != nil {
			return err
		}
	}
	paper := sh
	paper.Layout.Paper, paper.Layout.Orientation = "A4", "landscape"
	paper.Layout.MarginsMM = Margins{Top: frontMarginMM, Right: frontMarginMM, Bottom: frontMarginMM, Left: frontMarginMM}
	if err := pageSetup(f, name, paper, "", w.last, len(w.tops)-1, 0, 100); err != nil {
		return err
	}
	first := uint(1)
	if err := f.SetPageLayout(name, &excelize.PageLayoutOptions{FirstPageNumber: &first}); err != nil {
		return err
	}
	// Spasi sesudah ukuran huruf: nomor form yang mulai dengan angka tidak
	// terbaca sebagai bagian dari ukurannya.
	form := strings.ReplaceAll(sh.Format.FormNumber, "&", "&&")
	return f.SetHeaderFooter(name, &excelize.HeaderFooterOptions{OddHeader: qcpcHeader(sh),
		OddFooter: fmt.Sprintf("&L&\"Arial\"&8 %s&R&\"Arial\"&8 %s   Page &P of %d", form, qcpcFooter(sh), q.Count())})
}

// qcpcHeader dan qcpcFooter: watermark di atas, dan nomor dokumen di bawah.
// Jumlah halamannya ditulis dari hitungan, karena &N ikut menghitung cover.
func qcpcHeader(sh Sheet) string {
	if sh.Watermark == "" {
		return ""
	}
	return "&C&\"Arial,Bold\"&16&KC00000" + sh.Watermark
}

func qcpcFooter(sh Sheet) string {
	hash := sh.ContentHash
	return fmt.Sprintf("%s%s · %s · SHA-256 %s", sh.Number, sh.RevisionLabel, sh.Status, hash[:min(12, len(hash))])
}

// setCuts menyusun garis tegak lembar dan lebar kolomnya. Garis kolom daftar
// part dan tepi panel selalu dipakai; tepi lain bergeser ke garis terdekat bila
// jaraknya paling jauh tol.
func (w *frontWriter) setCuts(sheets []frontSheet) error {
	fixed := []float64{0, frontKey(frontLeftW), frontKey(frontW)}
	x := frontLeftW
	for _, p := range frontPartPct {
		x += p / 100 * (frontW - frontLeftW)
		fixed = append(fixed, frontKey(x))
	}
	// tol kurang dari setengah kotak tersempit, jadi kedua tepi satu kotak
	// tidak pernah jatuh di garis yang sama.
	tol := frontSnapMM
	var all []float64
	for _, s := range sheets {
		for _, c := range s.Cells {
			all = append(all, frontKey(c.X), frontKey(c.X+c.W))
			tol = math.Min(tol, c.W/2-0.05)
		}
	}
	sort.Float64s(all)
	all = slices.Compact(all)
	lines, at := slices.Clone(fixed), map[float64]float64{}
	last := -math.MaxFloat64
	for _, x := range all {
		best := fixed[0]
		for _, c := range fixed {
			if math.Abs(c-x) < math.Abs(best-x) {
				best = c
			}
		}
		switch {
		case math.Abs(best-x) <= tol:
			at[x] = best
		case x-last <= tol:
			at[x] = last
		default:
			at[x], last = x, x
			lines = append(lines, x)
		}
	}
	sort.Float64s(lines)
	lines = slices.Compact(lines)
	w.cuts, w.edges, w.last = map[float64]int{}, []float64{0}, len(lines)-1
	for x, cut := range at {
		w.cuts[x] = slices.Index(lines, cut) + 1
	}
	for i := 1; i < len(lines); i++ {
		px := math.Max(3, math.Floor(frontPX(lines[i]))-math.Floor(frontPX(lines[i-1])))
		width := (px*256/7-18)/256 + 0.01 // kebalikan excelColPx
		if err := w.f.SetColWidth(w.name, colName(i), colName(i), width); err != nil {
			return err
		}
		w.edges = append(w.edges, w.edges[i-1]+excelColPx(width))
		w.cols = append(w.cols, [2]int{i, i})
	}
	return nil
}

// sheet menulis satu lembar depan.
func (w *frontWriter) sheet(s frontSheet) error {
	first := len(w.tops)
	var ys []float64
	for _, c := range s.Cells {
		ys = append(ys, frontKey(c.Y), frontKey(c.Y+c.H))
	}
	sort.Float64s(ys)
	ys = slices.Compact(ys)
	// Hitungan tepi yang sama bisa berbeda 0,01 mm karena pembulatan.
	ys = slices.CompactFunc(ys, func(a, b float64) bool { return math.Abs(a-b) < 0.05 })
	// Tinggi baris Excel kelipatan 0,75 pt. Yang dibulatkan letaknya, bukan
	// tingginya, supaya selisihnya tidak menumpuk ke bawah.
	pt := func(mm float64) float64 { return math.Round(mm*mmPt*frontK/0.75) * 0.75 }
	for i := 1; i < len(ys); i++ {
		h := pt(ys[i]) - pt(ys[i-1])
		r := len(w.tops)
		if err := w.f.SetRowHeight(w.name, r, h); err != nil {
			return err
		}
		w.tops = append(w.tops, w.tops[r-1]+h*96/72)
	}
	row := func(y float64) int {
		i := slices.IndexFunc(ys, func(v float64) bool { return math.Abs(v-y) < 0.05 })
		return first + i
	}
	for _, c := range s.Cells {
		if err := w.cell(c, row(c.Y), row(c.Y+c.H)-1); err != nil {
			return err
		}
	}
	if err := frame(w.f, w.name, 1, first, w.last, len(w.tops)-1); err != nil {
		return err
	}
	if len(w.q.Logo) > 0 {
		w.logo(w.q.Logo, 0, first, 8*frontK, int(frontPY(1.5)))
	}
	if s.QR {
		x, y := w.edges[w.last]-frontPY(frontQRMM+1.5), w.tops[first-1]+frontPY(frontInfoY-0.5)
		if err := w.picture(w.q.QRPNG, x, y, frontPY(frontQRMM)); err != nil {
			return err
		}
	}
	return w.drawing(s.Drawing, row(frontDrawY))
}

// cell menulis satu kotak di baris r1 sampai r2.
func (w *frontWriter) cell(c frontCell, r1, r2 int) error {
	s := cellStyle{rel: c.Pt / frontBaseFont, bold: c.Bold, italic: c.Italic, align: "center", valign: "center"}
	if s.rel == 0 {
		s.rel = 1
	}
	if c.Left {
		s.align = "left"
	}
	if c.Arial {
		s.family = "Arial"
	}
	if c.Fill != "" {
		s.fill = strings.ToUpper(c.Fill)
	}
	// Tulisan satu baris mengecil bila kolomnya sedikit lebih sempit; tulisan
	// beberapa baris sudah dibagi per baris.
	if s.wrap = strings.Contains(c.Text, "\n"); !s.wrap {
		s.shrink = c.Text != ""
	}
	for _, side := range []struct {
		bit   int
		style *int
	}{{sideTop, &s.top}, {sideRight, &s.right}, {sideBottom, &s.bottom}, {sideLeft, &s.left}} {
		if c.Sides&side.bit != 0 {
			*side.style = thin
		}
	}
	a, b := w.cuts[frontKey(c.X)], w.cuts[frontKey(c.X+c.W)]-1
	w.headWriter.put(a-1, b-1, r1, r2, c.Text, w.styled(s))
	if !c.Mark {
		return nil
	}
	x, y := w.anchor(w.edges[b]-frontPX(frontMarkW+0.5), (w.tops[r1-1]+w.tops[r2])/2-frontPY(frontMarkH)/2)
	return w.triangle(w.d, x, y, frontMarkW, frontMarkH)
}

// triangle menggambar segitiga tanda revisi selebar mmW dan setinggi mmH.
func (w *frontWriter) triangle(d *drawer, x, y, mmW, mmH float64) error {
	return d.draw("triangle", x, y, frontPX(mmW), frontPY(mmH), []string{w.mark}, mmH*mmPt*frontK*0.5, qcpcMarkLook)
}

// picture menempel gambar persegi selebar px di titik (x, y) piksel lembar.
func (w *frontWriter) picture(png []byte, x, y, px float64) error {
	col, row := sort.SearchFloat64s(w.edges, x+0.001), sort.SearchFloat64s(w.tops, y+0.001)
	size, err := pngWidth(png)
	if err != nil {
		return err
	}
	k := px / size
	return w.f.AddPictureFromBytes(w.name, cell(col, row), &excelize.Picture{Extension: ".png", File: png,
		Format: &excelize.GraphicOptions{ScaleX: k, ScaleY: k, OffsetX: int(x - w.edges[col-1]), OffsetY: int(y - w.tops[row-1]), Positioning: "oneCell"}})
}

// frontShapes: bentuk Excel setiap lambang, sama dengan frontSymbolSVG: jenis,
// setengah lebar, letak atas, dan letak bawah (mm dari titik tengah).
var frontShapes = map[string][]struct {
	typ               string
	half, top, bottom float64
}{
	"process":          {{"ellipse", 5.7, -4.4, 4.4}},
	"quality":          {{"flowChartDecision", 6.2, -4.4, 4.4}},
	"quantity":         {{"rect", 6.2, -3.5, 3.5}},
	"storage":          {{"triangle", 6.2, -4.4, 4.4}},
	"wip":              {{"ellipse", 3.4, -2.2, 2.2}},
	"quantity_quality": {{"rect", 6.2, -4.4, 4.4}, {"flowChartDecision", 6.2, -4.4, 4.4}},
	"process_quality":  {{"ellipse", 6.2, -4.4, 4.4}, {"flowChartDecision", 5.7, -2.7, 2.7}},
	"shipment":         {{"line", 6.2, -4.4, -4.4}, {"flowChartMerge", 6.2, -3.5, 4.4}},
}

var frontLook = shapeLook{fill: white, line: excelize.LineOptions{Width: frontPen, Fill: black}, color: "000000"}

// drawing menggambar legenda dan alur sebagai satu grup yang diikat ke baris
// pertama daerah gambar. Letak mendatar mengikuti lebar kolom di layar.
func (w *frontWriter) drawing(parts []frontPart, row int) error {
	d := &drawer{f: w.f, name: w.name, page: true, pen: frontPen, row: func(float64) (int, float64) { return row, 0 }}
	px, py := frontPX, frontPY
	// Kotak tak terlihat seluas daerah gambar: letak grup dihitung dari sudut
	// kiri atasnya, jadi grup selalu mulai di sudut sel.
	if err := d.text(0, 0, px(frontLeftW), py(frontH-frontDrawY)-2, "", 5, false, false); err != nil {
		return err
	}
	for _, p := range parts {
		var err error
		switch p.Kind {
		case drawLine, drawArrow:
			err = d.line(px(p.X), py(p.Y), px(p.X2), py(p.Y2), p.Kind == drawArrow)
		case drawSymbol:
			for _, s := range frontShapes[p.Symbol] {
				left, top, wide, high := px(p.X-s.half*p.K), py(p.Y+s.top*p.K), px(2*s.half*p.K), py((s.bottom-s.top)*p.K)
				if s.typ == "line" {
					err = d.line(left, top, left+wide, top, false)
				} else {
					err = d.draw(s.typ, left, top, wide, high, nil, 5, frontLook)
				}
				if err != nil {
					return err
				}
			}
		case drawText:
			size := p.Size * mmPt * frontK
			wide, high := pxOf(narrowMM(p.Text, size)), py(p.Size*1.3)
			left := px(p.X)
			if p.Center {
				left -= wide / 2
			}
			err = d.text(math.Max(0, left), py(p.Y)-high/2, wide, high, p.Text, size, false, p.Center)
		case drawMark:
			err = w.triangle(d, px(p.X), py(p.Y), p.X2-p.X, p.Y2-p.Y)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
