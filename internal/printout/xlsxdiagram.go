package printout

// Diagram PFD di Excel (bagian B). Kepala form ditulis sebagai sel dan
// berulang di setiap halaman; legenda dan alur setiap halaman digambar
// sebagai shape di satu blok baris, dengan pemisah halaman di awal blok.
// Lembar dibagi menjadi kisi kolom dan baris yang sama besar, supaya posisi
// milimeter dari DiagramLayout mudah diubah menjadi sel dan jarak.

import (
	"fmt"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	gridCols = 40  // jumlah kolom kisi
	gridColW = 3.0 // lebar kolom (karakter)
	// Lebar kolom kisi terbesar di layar berskala 100% sampai 200%: 15,75 pt di
	// 100%, 16,2 di 125%, dan 16,5 di 150%, ditambah sedikit ruang.
	gridColMaxPt = 16.8
	gridRowPt    = 15.0 // tinggi baris kisi (point)
	gridRowPx    = gridRowPt * 96 / 72
	diagFontPt   = 7.0
	diagTitlePt  = 9.0
)

// writeDiagram menulis sheet PFD sebagai diagram.
func writeDiagram(f *excelize.File, name string, sh Sheet, st styles) error {
	for i := 1; i <= gridCols; i++ {
		if err := f.SetColWidth(name, colName(i), colName(i), gridColW); err != nil {
			return err
		}
	}
	if err := f.SetSheetProps(name, &excelize.SheetPropsOptions{CustomHeight: boolPtr(true), DefaultRowHeight: floatPtr(gridRowPt)}); err != nil {
		return err
	}
	grid := make([]float64, gridCols)
	for i := range grid {
		grid[i] = gridColW
	}
	head, ok := writeFormHead(f, name, sh, grid)
	if !ok {
		head = writeHead(f, name, sh, st, gridCols, 3)
	}
	titleRows := fmt.Sprintf("$1:$%d", head-1)
	plan := BuildPlan(sh)

	// Diagram memenuhi lebar kisi: plan.ContentW milimeter sama dengan 40 kolom.
	sheetPt := excelColPx(gridColW) * gridCols * 0.75
	pxPerMM := sheetPt / 0.75 / plan.ContentW
	headPt := 0.0
	for r := 1; r < head; r++ {
		h, err := f.GetRowHeight(name, r)
		if err != nil {
			return err
		}
		headPt += h
	}
	blockRows := int(math.Ceil((plan.LegendMM + plan.DiagramH) * pxPerMM / gridRowPx))

	row := head
	for p, page := range plan.Diagram {
		if p > 0 {
			if err := f.InsertPageBreak(name, cell(1, row)); err != nil {
				return err
			}
		}
		top := row
		d := &drawer{f: f, name: name, page: true, row: func(float64) (int, float64) { return top, 0 }, font: pxPerMM * 25.4 / 96}
		mm := func(v float64) float64 { return v * pxPerMM }
		if err := diagramLegendXLSX(d, mm, plan.DiagramW); err != nil {
			return err
		}
		off := mm(plan.LegendMM)
		if err := diagramPageXLSX(d, mm, off, page, plan.DiagramW, plan.DiagramH); err != nil {
			return err
		}
		row = top + blockRows
	}
	// Bingkai lembar: tepi kepala berulang dan setiap blok halaman.
	if err := edges(f, name, 1, 1, gridCols, head-1, "left", "right", "top"); err != nil {
		return err
	}
	above, _ := f.NewStyle(&excelize.Style{Border: []excelize.Border{{Type: "top", Color: "000000", Style: thin}}})
	below, _ := f.NewStyle(&excelize.Style{Border: []excelize.Border{{Type: "bottom", Color: "000000", Style: thin}}})
	for p := range plan.Diagram {
		top := head + p*blockRows
		line := top + int(plan.LegendMM*pxPerMM/gridRowPx) - 1 // baris terakhir legenda
		_ = f.SetCellStyle(name, cell(1, top), cell(gridCols, top), above)
		_ = f.SetCellStyle(name, cell(1, line), cell(gridCols, line), below)
		if err := edges(f, name, 1, top, gridCols, top+blockRows-1, "left", "right", "bottom"); err != nil {
			return err
		}
	}
	return pageSetup(f, name, sh, titleRows, gridCols, row-1, len(plan.Diagram), diagramZoom(sh.Layout, headPt+float64(blockRows)*gridRowPt))
}

// diagramZoom memberi skala cetak (persen) supaya satu halaman diagram setinggi
// pagePt point lembar muat di kertas. Skalanya tetap, karena "muat satu halaman
// lebar" membelah halaman bila kertasnya lebih pendek, dan "muat sekian halaman
// tinggi" membuat Excel mengabaikan pemisah halaman manual (E-164).
func diagramZoom(l Layout, pagePt float64) uint {
	w, h := paperMM(l)
	// Excel mengganti A4 (210 x 297 mm) dengan Letter (215,9 x 279,4 mm) bila
	// printernya memakai Letter, jadi dihitung untuk sisi yang terpendek.
	if l.Paper == "A4" {
		if l.Orientation == "landscape" {
			w = math.Min(w, 279.4)
		} else {
			h = math.Min(h, 279.4)
		}
	}
	m := l.MarginsMM
	wide := (w - m.Left - m.Right) * mmPt / (gridCols * gridColMaxPt)
	high := (h - m.Top - m.Bottom - 2*marginExtraMM) * mmPt / pagePt
	return uint(math.Max(10, math.Floor(100*math.Min(wide, high))))
}

// diagramLegendXLSX menggambar legenda di atas setiap halaman, dengan ukuran
// yang sama dengan DiagramLegendSVG. Garis di atas dan di bawahnya adalah garis
// sel (writeDiagram), karena lebar kolom Excel ikut skala layar dan garis shape
// tidak selalu sampai ke tepi lembar.
func diagramLegendXLSX(d *drawer, mm func(float64) float64, width float64) error {
	h := diagLegendMM - 2
	if err := d.text(mm(3), mm(h/2-2.2), mm(14), mm(4), "Legend", 9.5, true, false); err != nil {
		return err
	}
	slot := (width - legendLeft) / float64(len(legendItems))
	for i, it := range legendItems {
		x := legendX(i, width)
		var err error
		if it.ng != "" {
			err = d.ngBox(mm(x-legendBoxW/2), mm(legendY-legendBoxH/2), mm(legendBoxW), mm(legendBoxH), it.ng, 6.5)
		} else {
			w, sh := legendSize(it.symbol)
			err = d.shape(excelShape(it.symbol), mm(x-w/2), mm(legendY-sh/2), mm(w), mm(sh), nil, 5)
		}
		if err != nil {
			return err
		}
		for j, l := range strings.Split(it.label, "|") {
			if err := d.text(mm(x-slot/2), mm(legendTextY+float64(j)*legendLine-1.4), mm(slot), mm(2.8), l, 6.2, false, true); err != nil {
				return err
			}
		}
	}
	return nil
}

// diagramPageXLSX menggambar satu halaman diagram mulai off piksel dari atas blok.
func diagramPageXLSX(d *drawer, mm func(float64) float64, off float64, page DiagramPage, width, height float64) error {
	y := func(v float64) float64 { return off + mm(v) }
	colW := width / diagColumns
	conn := func(cx, cy float64, letter string) error {
		return d.shape("ellipse", mm(cx-diagConnR), y(cy-diagConnR), mm(2*diagConnR), mm(2*diagConnR), []string{letter}, diagFontPt)
	}
	for ci, c := range page.Columns {
		left := colW * float64(ci)
		prev := math.NaN()
		if c.Title != "" {
			if err := d.text(mm(left), y(diagTitleY-diagTitleFont), mm(colW), mm(diagTitleFont+1.4), c.Title, diagTitlePt, true, true); err != nil {
				return err
			}
		}
		if c.In != "" {
			if err := conn(c.X, diagConnR+1, c.In); err != nil {
				return err
			}
			prev = 2*diagConnR + 1
		}
		// Lompatan (D-227), dengan ukuran yang sama dengan DiagramSVG.
		if err := partsXLSX(d, diagramJumpParts(c), mm, y, diagConnR, 5, 3.5, 6); err != nil {
			return err
		}
		for _, n := range c.Nodes {
			if !math.IsNaN(prev) {
				if err := d.line(mm(c.X), y(prev), mm(c.X), y(n.Y-n.H/2), true); err != nil {
					return err
				}
			}
			if err := diagramNodeXLSX(d, mm, y, n, left); err != nil {
				return err
			}
			prev = n.Y + n.H/2
		}
		if c.Out != "" {
			if math.IsNaN(prev) {
				prev = 0
			}
			bottom := height - diagConnR - 1
			if err := d.line(mm(c.X), y(prev), mm(c.X), y(bottom-diagConnR), true); err != nil {
				return err
			}
			if err := conn(c.X, bottom, c.Out); err != nil {
				return err
			}
		}
	}
	return nil
}

// diagramNodeXLSX menggambar satu langkah: simbol, teks, dan cabang NG.
func diagramNodeXLSX(d *drawer, mm func(float64) float64, y func(float64) float64, n DiagramNode, colLeft float64) error {
	s := n.Step
	if s.NG != "" {
		from := n.X - n.W/2
		boxX, boxW := diagNGSpan(n, colLeft)
		if err := d.ngBox(mm(boxX), y(n.Y-diagNGH/2), mm(boxW), mm(diagNGH), s.NG, diagFontPt); err != nil {
			return err
		}
		if err := d.line(mm(from), y(n.Y), mm(boxX+boxW), y(n.Y), true); err != nil {
			return err
		}
		if err := d.label(mm(boxX+boxW+1), y(n.Y-4.1), mm(from-boxX-boxW-2), mm(3.6), "NG", 7); err != nil {
			return err
		}
	}
	if n.Down != "" {
		if err := d.label(mm(n.X+0.8), y(n.Y+n.H/2+0.5), mm(5), mm(3.5), n.Down, 7); err != nil {
			return err
		}
	}
	lines := nodeLines(n)
	if s.Symbol == "merge" || s.Symbol == "connector" {
		lines = []string{s.Op}
	}
	if err := d.draw(excelShape(s.Symbol), mm(n.X-n.W/2), y(n.Y-n.H/2), mm(n.W), mm(n.H), lines, diagFontPt, plainLook); err != nil {
		return err
	}
	if s.Mark == "" {
		return nil
	}
	mx, my := diagramMark(n)
	return d.mark(mm(mx), y(my), mm(diagMarkWMM), mm(diagMarkHMM), s.Mark, markPt(diagMarkWMM))
}

func boolPtr(b bool) *bool        { return &b }
func floatPtr(v float64) *float64 { return &v }
