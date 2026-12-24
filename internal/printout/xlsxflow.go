package printout

// Kolom Process Flow dan halaman di Excel (C3, D-122, G11). Excel memakai
// rencana halaman yang sama dengan PDF dan pratinjau: tinggi baris tetap,
// pemisah halaman manual di awal setiap halaman, sel nomor langkah dan proses
// digabung per halaman, dan alur sebagai shape (simbol, garis, konektor).
// Shape ditulis ulang setiap kali berkas dibuat, jadi tidak ada yang perlu
// digeser tangan.

import (
	"math"

	"github.com/xuri/excelize/v2"
)

// excelColPx: lebar kolom Excel (nilai width di berkas) dalam piksel layar,
// dengan rumus Excel untuk huruf bawaan Calibri 11 (lebar angka 7 piksel).
// excelize sendiri menghitung 8 piksel per huruf, jadi posisi shape tidak
// memakai hitungan excelize (lihat xlsxdraw.go).
func excelColPx(width float64) float64 { return math.Floor((math.Floor(256*width) + 18) / 256 * 7) }

// mmPt: milimeter ke point.
const mmPt = 72 / 25.4

// xlsxPage menyimpan baris Excel setiap baris isi.
type xlsxLayout struct {
	plan     Plan
	rowPt    []float64 // tinggi baris Excel (pt) setiap baris Sheet.Rows
	excelRow []int     // nomor baris Excel setiap baris Sheet.Rows
	flowPx   float64   // lebar kolom alur (piksel)
	pxPerMM  float64   // piksel lembar per milimeter kertas
}

// planRows menghitung tinggi baris Excel dari rencana halaman. Excel
// mengecilkan halaman supaya muat selebar kertas (FitToWidth), jadi tinggi
// baris dibagi skala itu, supaya di kertas tingginya sama dengan rencana.
// Bila kepala form Excel lebih tinggi dari rencananya, baris sedikit
// dirapatkan, supaya pemisah halaman Excel tidak bergeser.
func planRows(sh Sheet, plan Plan, widths []float64, headPt float64) []float64 {
	sheetPt := 0.0
	for _, w := range widths {
		sheetPt += excelColPx(w) * 0.75
	}
	scale := 1.0
	if sheetPt > 0 {
		scale = math.Min(1, plan.ContentW*mmPt/sheetPt)
	}
	// Ruang baris per halaman di Excel, dalam point lembar kerja: tinggi kertas
	// dikurangi margin (pageSetup menambah 6 mm atas dan bawah), lalu kepala.
	printable := (plan.PaperH - sh.Layout.MarginsMM.Top - sh.Layout.MarginsMM.Bottom - 12) * mmPt / scale
	available := printable - headPt
	planned := plan.AvailableMM * mmPt / scale
	squeeze := 1.0
	if planned > 0 && available < planned {
		squeeze = available / planned
	}
	out := make([]float64, len(plan.RowsMM))
	for i, h := range plan.RowsMM {
		out[i] = math.Min(409, h*mmPt/scale*squeeze)
	}
	return out
}

// writeFlowXLSX memasang pemisah halaman, sel gabungan, dan shape alur.
func writeFlowXLSX(f *excelize.File, name string, sh Sheet, x xlsxLayout) error {
	pages := pagesOf(sh, x.plan)
	for p, pg := range x.plan.Pages {
		if len(pg.Rows) == 0 {
			continue
		}
		if p > 0 {
			if err := f.InsertPageBreak(name, cell(1, x.excelRow[pg.Rows[0]])); err != nil {
				return err
			}
		}
		// Sel nomor langkah dan proses digabung per langkah di halaman ini.
		for i, hr := range pages[p].Rows {
			for c, hc := range hr.Cells {
				if hc.Rowspan > 1 && !hc.Skip {
					top := x.excelRow[pg.Rows[i]]
					col := c + 1
					if err := f.MergeCell(name, cell(col, top), cell(col, top+hc.Rowspan-1)); err != nil {
						return err
					}
				}
			}
		}
		if err := markShapes(f, name, sh, x, pg, pages[p]); err != nil {
			return err
		}
		if sh.FlowColumn < 0 {
			continue
		}
		if err := flowShapes(f, name, sh, x, pg); err != nil {
			return err
		}
	}
	return nil
}

// markShapes menempel segitiga tanda revisi di sel yang berubah (R-REV-09,
// D-241): di kiri atas sel, atau di bawah tulisannya di kolom sempit.
func markShapes(f *excelize.File, name string, sh Sheet, x xlsxLayout, pg PlanPage, content PageContent) error {
	for i, row := range content.Rows {
		for c, hc := range row.Cells {
			if hc.Mark == "" {
				continue
			}
			top := x.excelRow[pg.Rows[i]]
			mm := func(v float64) float64 { return v * x.pxPerMM }
			d := &drawer{f: f, name: name, col: c, n: 10000*(c+1) + top, font: x.pxPerMM * 25.4 / 96, row: func(float64) (int, float64) { return top, 0 }}
			left, y, w, h := 0.6, 0.6, markWMM, markHMM
			if hc.Mark == MarkBeside {
				// Tulisan digeser ke kanan segitiga.
				if err := indentCell(f, name, cell(c+1, top), int(math.Ceil(mm(markWMM+markGapMM)/indentPx))); err != nil {
					return err
				}
			} else {
				y, w, h = float64(linesOf(hc.Text, x.plan.ColumnsMM[c], sh.Layout.FontSize))*lineMM(sh.Layout.FontSize)+2*markLowGap, markLowWMM, markLowHMM
			}
			if err := d.mark(mm(left), mm(y), mm(w), mm(h), sh.MarkLabel, markPt(w)); err != nil {
				return err
			}
		}
	}
	return nil
}

// indentPx: lebar satu tingkat indentasi Excel di layar 100%.
const indentPx = 9

// indentCell menggeser tulisan satu sel ke kanan, tanpa mengubah gaya lainnya.
func indentCell(f *excelize.File, name, at string, indent int) error {
	id, err := f.GetCellStyle(name, at)
	if err != nil {
		return err
	}
	s, err := f.GetStyle(id)
	if err != nil {
		return err
	}
	if s.Alignment == nil {
		s.Alignment = &excelize.Alignment{}
	}
	s.Alignment.Horizontal, s.Alignment.Indent = "left", indent
	if id, err = f.NewStyle(s); err != nil {
		return err
	}
	return f.SetCellStyle(name, at, at, id)
}

// px: point ke piksel layar Excel (96 dpi).
func px(pt float64) float64 { return pt * 96 / 72 }

// flowShapes menggambar alur satu halaman. Setiap shape dijangkarkan di baris
// tempat ia berada, dengan jarak di dalam baris itu (xlsxdraw.go). Bentuknya
// sama dengan FlowSVG: kotak NG di kiri, garis siku berpanah, OK hanya di belah ketupat.
func flowShapes(f *excelize.File, name string, sh Sheet, x xlsxLayout, pg PlanPage) error {
	scale := x.flowPx / (x.plan.ColumnsMM[sh.FlowColumn] * 96 / 25.4) // piksel lembar per piksel kertas
	mm := func(v float64) float64 { return v * 96 / 25.4 * scale }
	tops := make([]float64, len(pg.Rows))
	y := 0.0
	for i, r := range pg.Rows {
		tops[i] = y
		y += px(x.rowPt[r])
	}
	height := y
	// Setiap shape diikat ke kolom alur dan ke baris tempat ia mulai.
	d := &drawer{f: f, name: name, col: sh.FlowColumn, font: scale, row: func(y float64) (int, float64) {
		i := len(tops) - 1
		for i > 0 && tops[i] > y {
			i--
		}
		return x.excelRow[pg.Rows[i]], tops[i]
	}}
	widthMM := x.plan.ColumnsMM[sh.FlowColumn]
	cx := mm(flowX(widthMM))
	ys := make([]float64, len(pg.Nodes))
	for i, n := range pg.Nodes {
		ys[i] = tops[n.Row] + mm(n.centerMM())
	}
	r := mm(connRMM)
	prev := math.NaN()
	if pg.In != "" {
		prev = mm(connEdgeMM) + r
	}
	for i, n := range pg.Nodes {
		_, h := flowSize(n.Symbol)
		if !math.IsNaN(prev) && !n.Start {
			if err := d.line(cx, prev, cx, ys[i]-mm(h)/2, true); err != nil {
				return err
			}
		}
		prev = ys[i] + mm(h)/2
	}
	if pg.Out != "" {
		if math.IsNaN(prev) {
			prev = 0
		}
		if err := d.line(cx, prev, cx, height-mm(connEdgeMM)-r, true); err != nil {
			return err
		}
	}
	if pg.In != "" {
		if err := d.shape("ellipse", cx-r, mm(connEdgeMM)-r, 2*r, 2*r, []string{pg.In}, 7); err != nil {
			return err
		}
	}
	// Lompatan di kanan alur (D-227), dengan ukuran yang sama dengan FlowSVG.
	same := func(v float64) float64 { return v }
	if err := partsXLSX(d, cpJumpParts(pg, ys, cx, mm), same, same, r, mm(5), mm(3), 6); err != nil {
		return err
	}
	for i, n := range pg.Nodes {
		yy := ys[i]
		w, h := flowSize(n.Symbol)
		if n.Down != "" {
			if err := d.label(cx+mm(0.5), yy+mm(h)/2+mm(0.2), mm(4), mm(2.8), n.Down, 6); err != nil {
				return err
			}
		}
		if n.NG != "" {
			// Kotak NG lurus di kiri simbol, sejajar dengan pusatnya (D-227).
			from := cx - mm(w)/2
			bx, bw := ngBoxSpan(flowX(widthMM), w)
			boxX, boxW, boxH := mm(bx), mm(bw), mm(ngBoxHMM)
			if err := d.ngBox(boxX, yy-boxH/2, boxW, boxH, n.NG, 6); err != nil {
				return err
			}
			if err := d.line(from, yy, boxX+boxW, yy, true); err != nil {
				return err
			}
			if err := d.label(boxX+boxW+mm(0.5), yy-mm(3.4), from-boxX-boxW-mm(1), mm(3), "NG", 6); err != nil {
				return err
			}
		}
		if err := d.shape(excelShape(n.Symbol), cx-mm(w)/2, yy-mm(h)/2, mm(w), mm(h), []string{n.Op}, 7); err != nil {
			return err
		}
	}
	if pg.Out != "" {
		if err := d.shape("ellipse", cx-r, height-mm(connEdgeMM)-r, 2*r, 2*r, []string{pg.Out}, 7); err != nil {
			return err
		}
	}
	return nil
}
