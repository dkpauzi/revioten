package printout

// Kepala lembar dan cover di Excel (bagian C, E-144), dengan susunan yang
// sama dengan head.go. Kolom kepala adalah kolom "logis" (misalnya tujuh
// kolom kepala CP) yang dipetakan ke kolom lembar menurut lebar relatifnya,
// lalu digabung. Logo ditempel dengan jangkar satu sel, supaya ukurannya
// tidak ikut melebar seperti shape (lihat xlsxdraw.go).

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"slices"

	"github.com/xuri/excelize/v2"
)

// headWriter menulis kepala di satu sheet.
type headWriter struct {
	f      *excelize.File
	name   string
	cols   [][2]int // kolom lembar (mulai 1) untuk setiap kolom logis
	scale  float64  // skala muat-lebar Excel
	styles map[string]int
	size   float64
}

// logicalCols membagi kolom lembar selebar widths (piksel) menjadi kolom
// logis menurut persentase pcts. Setiap kolom logis mendapat paling sedikit
// satu kolom lembar.
func logicalCols(widths []float64, pcts []float64) [][2]int {
	total := 0.0
	for _, w := range widths {
		total += w
	}
	out := make([][2]int, len(pcts))
	col, acc, want := 0, 0.0, 0.0
	for i, p := range pcts {
		want += p / 100 * total
		start := col
		for col < len(widths) && (col == start || acc+widths[col]/2 <= want) && len(widths)-col > len(pcts)-1-i {
			acc += widths[col]
			col++
		}
		out[i] = [2]int{start + 1, max(start+1, col)}
	}
	out[len(pcts)-1][1] = len(widths)
	return out
}

// headFontRel: huruf kepala lembar dibagi huruf isinya, seperti .fh di head.go.
const headFontRel = 1.08

// Tebal garis sel Excel.
const (
	thin   = 1
	medium = 2
)

// cellStyle adalah gaya satu sel. rel: ukuran huruf dibagi ukuran huruf
// layout; garis tepi 0 berarti tanpa garis.
type cellStyle struct {
	rel                      float64
	bold, italic, underline  bool
	color, fill              string
	family                   string // "" berarti huruf form (formFont)
	align, valign            string
	wrap, shrink             bool // shrink: huruf mengecil supaya muat satu baris
	indent                   int
	left, right, top, bottom int
}

// boxed memberi garis tipis di keempat sisi.
func (s cellStyle) boxed() cellStyle {
	s.left, s.right, s.top, s.bottom = thin, thin, thin, thin
	return s
}

// styled membuat atau mengambil gaya.
func (h *headWriter) styled(c cellStyle) int {
	key := fmt.Sprintf("%+v", c)
	if id, ok := h.styles[key]; ok {
		return id
	}
	font := &excelize.Font{Family: formFont, Size: math.Max(5, h.size*c.rel), Bold: c.bold, Italic: c.italic, Color: c.color}
	if c.underline {
		font.Underline = "single"
	}
	if c.family != "" {
		font.Family = c.family
	}
	s := &excelize.Style{Font: font, Alignment: &excelize.Alignment{Horizontal: c.align, Vertical: c.valign, WrapText: c.wrap, ShrinkToFit: c.shrink, Indent: c.indent}}
	if c.fill != "" {
		s.Fill = excelize.Fill{Type: "pattern", Color: []string{c.fill}, Pattern: 1}
	}
	for _, b := range []struct {
		side  string
		style int
	}{{"left", c.left}, {"right", c.right}, {"top", c.top}, {"bottom", c.bottom}} {
		if b.style != 0 {
			s.Border = append(s.Border, excelize.Border{Type: b.side, Color: "000000", Style: b.style})
		}
	}
	id, _ := h.f.NewStyle(s)
	h.styles[key] = id
	return id
}

// style membuat atau mengambil gaya: ukuran relatif, tebal, bergaris, rata.
func (h *headWriter) style(rel float64, bold, border bool, align, valign string, wrap bool) int {
	c := cellStyle{rel: rel, bold: bold, align: align, valign: valign, wrap: wrap}
	if border {
		c = c.boxed()
	}
	return h.styled(c)
}

// frame memberi garis tebal di keempat tepi luar kolom c1 sampai c2, baris r1
// sampai r2.
func frame(f *excelize.File, name string, c1, r1, c2, r2 int) error {
	return edges(f, name, c1, r1, c2, r2, "left", "right", "top", "bottom")
}

// edges memberi garis tebal di tepi luar sides, tanpa mengubah gaya lain sel itu.
func edges(f *excelize.File, name string, c1, r1, c2, r2 int, sides ...string) error {
	made := map[string]int{}
	edge := func(col, row int, sides ...string) error {
		id, err := f.GetCellStyle(name, cell(col, row))
		if err != nil {
			return err
		}
		key := fmt.Sprint(id, sides)
		if made[key] == 0 {
			s, err := f.GetStyle(id)
			if err != nil {
				return err
			}
			var keep []excelize.Border
			for _, b := range s.Border {
				if !slices.Contains(sides, b.Type) {
					keep = append(keep, b)
				}
			}
			for _, side := range sides {
				keep = append(keep, excelize.Border{Type: side, Color: "000000", Style: medium})
			}
			s.Border = keep
			if made[key], err = f.NewStyle(s); err != nil {
				return err
			}
		}
		return f.SetCellStyle(name, cell(col, row), cell(col, row), made[key])
	}
	for r := r1; r <= r2; r++ {
		for c := c1; c <= c2; c++ {
			var at []string
			for _, side := range sides {
				if side == "left" && c == c1 || side == "right" && c == c2 || side == "top" && r == r1 || side == "bottom" && r == r2 {
					at = append(at, side)
				}
			}
			if len(at) == 0 {
				continue
			}
			if err := edge(c, r, at...); err != nil {
				return err
			}
		}
	}
	return nil
}

// put menulis teks di kolom logis a sampai b, baris r1 sampai r2 (digabung).
func (h *headWriter) put(a, b, r1, r2 int, v string, style int) {
	c1, c2 := cell(h.cols[a][0], r1), cell(h.cols[b][1], r2)
	if c1 != c2 {
		_ = h.f.MergeCell(h.name, c1, c2)
	}
	_ = h.f.SetCellValue(h.name, c1, v)
	_ = h.f.SetCellStyle(h.name, c1, c2, style)
}

// height memberi tinggi baris (point lembar) untuk mm di kertas.
func (h *headWriter) height(r int, mm float64) {
	_ = h.f.SetRowHeight(h.name, r, math.Min(409, mm*mmPt/h.scale))
}

// logo menempel logo setinggi mm di sel kolom logis a, baris r, sejauh gap
// piksel dari sudut sel itu.
func (h *headWriter) logo(data []byte, a, r int, mm float64, gap int) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Height == 0 {
		return
	}
	px := mm * 96 / 25.4 / h.scale
	k := px / float64(cfg.Height)
	_ = h.f.AddPictureFromBytes(h.name, cell(h.cols[a][0], r), &excelize.Picture{Extension: ".png", File: data,
		Format: &excelize.GraphicOptions{ScaleX: k, ScaleY: k, OffsetX: gap, OffsetY: gap, Positioning: "oneCell"}})
}

// pngWidth memberi lebar gambar PNG (piksel).
func pngWidth(data []byte) (float64, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, fmt.Errorf("membaca gambar: %w", err)
	}
	return math.Max(1, float64(cfg.Width)), nil
}

// newHeadWriter menyiapkan penulis kepala untuk kolom lembar selebar widths
// (karakter) dan kolom logis pcts.
func newHeadWriter(f *excelize.File, name string, sh Sheet, widths []float64, pcts []float64) *headWriter {
	px := make([]float64, len(widths))
	sheetPt := 0.0
	for i, w := range widths {
		px[i] = excelColPx(w)
		sheetPt += px[i] * 0.75
	}
	content := (paperWidthMM(sh.Layout) - sh.Layout.MarginsMM.Left - sh.Layout.MarginsMM.Right) * mmPt
	scale := 1.0
	if sheetPt > 0 {
		scale = math.Min(1, content/sheetPt)
	}
	size := sh.Layout.FontSize
	if size <= 0 {
		size = 8
	}
	return &headWriter{f: f, name: name, cols: logicalCols(px, pcts), scale: scale, styles: map[string]int{}, size: size}
}

// paperWidthMM memberi lebar kertas layout dalam milimeter.
func paperWidthMM(l Layout) float64 {
	w, _ := paperMM(l)
	return w
}

// writeFormHead menulis kepala bentuk TR-020 untuk CP, PFMEA, dan PFD mulai
// baris 1. Hasilnya baris pertama sesudah kepala; ok false untuk jenis lain.
func writeFormHead(f *excelize.File, name string, sh Sheet, widths []float64) (int, bool) {
	hd := formHead(sh)
	// Ukuran huruf di kertas sama dengan kepala PDF, juga bila lembarnya
	// dikecilkan saat dicetak.
	writer := func(pcts ...float64) *headWriter {
		h := newHeadWriter(f, name, sh, widths, pcts)
		h.size *= headFontRel / h.scale
		return h
	}
	switch sh.Snapshot.DocumentType {
	case "cp":
		h := writer(11, 20, 33, 10, 14, 6, 6)
		th := h.style(1, true, true, "center", "center", true)
		l := h.style(1, true, true, "left", "center", false)
		v := h.style(1, false, true, "left", "center", true)
		small := h.style(0.75, false, true, "center", "center", true)
		h.put(0, 1, 1, 2, hd.Company, h.style(1.6, true, true, "right", "center", false))
		h.logo(sh.Logo, 0, 1, 9, 2)
		h.put(2, 2, 1, 2, "CONTROL PLAN", h.style(2, true, true, "center", "center", false))
		h.put(3, 3, 1, 2, "Department", th)
		h.put(4, 4, 1, 2, "Name", th)
		h.put(5, 6, 1, 1, "Signature", th)
		h.put(5, 5, 2, 2, "Date", th)
		h.put(6, 6, 2, 2, "Signature", th)
		h.height(1, 6)
		h.height(2, 6)
		view := newHeadView(sh)
		n := len(view.Slots)
		for i, s := range view.Slots {
			r := 3 + i
			h.height(r, 5)
			switch i {
			case 0:
				h.put(0, 0, r, r, "Control Plan No.", l)
				h.put(1, 1, r, r, sh.Number, v)
				h.put(2, 2, r, r+n-1, hd.PartNumbers+" "+hd.PartNames, h.style(2.2, true, true, "center", "center", true))
			case 1:
				h.put(0, 0, r, r, "Product", l)
				h.put(1, 1, r, r, hd.PartNames, v)
			case 2:
				h.put(0, 0, r, r+n-3, "Core Team", l)
				h.put(1, 1, r, r+n-3, hd.CoreTeam, h.style(1, false, true, "left", "top", true))
			}
			h.put(3, 3, r, r, s.Department, l)
			h.put(4, 4, r, r, s.Name, v)
			h.put(5, 5, r, r, s.Date, small)
			h.put(6, 6, r, r, s.Signature, small)
		}
		r := 3 + n
		h.height(r, 5)
		h.height(r+1, 5)
		h.put(0, 0, r, r, "Customer Name", l)
		h.put(1, 1, r, r, hd.Customer, v)
		h.put(2, 2, r, r+1, "Remark : "+hd.Remark, h.style(1, false, true, "left", "top", true))
		h.put(0, 0, r+1, r+1, "Rev. Description", l)
		h.put(1, 1, r+1, r+1, hd.Revision, v)
		return r + 2, true
	case "pfmea":
		h := writer(12, 22, 16, 20, 12, 18)
		l := h.style(1, false, false, "left", "center", false)
		filled := h.styled(cellStyle{rel: 1, align: "left", valign: "center", bottom: thin})
		h.put(0, 1, 1, 1, hd.Customer, h.styled(cellStyle{rel: 2, bold: true, color: "44546A", align: "left", valign: "top", wrap: true}))
		h.put(2, 4, 1, 1, "POTENTIAL\nPROCESS FAILURE MODE AND EFFECTS ANALYSIS\n( PROCESS FMEA )", h.style(1.5, true, false, "center", "center", true))
		h.height(1, 16)
		rows := [][]string{
			{"Part Name", hd.PartNames, "Process Responsibility", hd.Responsibility, "FMEA NO.", sh.Number},
			{"Part No.", hd.PartNumbers, "Key Date", hd.KeyDate, "Prepared by :", hd.PreparedBy},
			{"Model", hd.Models, "Revision", hd.Revision, "", ""},
		}
		for i, row := range rows {
			r := 2 + i
			h.height(r, 5)
			for c, text := range row {
				style := l
				if c%2 == 1 && row[c-1] != "" {
					style = filled
				}
				h.put(c, c, r, r, text, style)
			}
		}
		for i, row := range [][2]string{{"Process", hd.ProcessLine}, {"Core Team", ": " + hd.CoreTeam}, {"Remark", ": " + hd.Remark}} {
			r := 5 + i
			h.height(r, 5)
			h.put(0, 0, r, r, row[0], l)
			h.put(1, 5, r, r, row[1], filled)
		}
		h.height(8, 2)
		return 9, true
	case "pfd":
		h := writer(13.5, 38.5, 21, 9, 18)
		h.size = 9 / h.scale
		boxed := cellStyle{rel: 8.5 / 9, align: "center", valign: "center"}.boxed()
		h.put(3, 3, 1, 1, "DOC. NO", h.styled(boxed))
		h.put(4, 4, 1, 1, sh.Number, h.styled(boxed))
		h.put(0, 4, 2, 2, "Process Flow Chart for "+hd.Models+" Unit", h.style(17.0/9, true, false, "center", "center", false))
		h.height(1, 4.9)
		h.height(2, pfdTitleMM-4.9)
		for i, row := range [][2]string{{"CUSTOMER", hd.Customer}, {"MODEL", hd.Models}, {"PART NAME", hd.PartNames}, {"PART NUMBER", hd.PartNumbers}, {"PROCESS LINE", hd.ProcessLine}} {
			r := 3 + i
			h.height(r, pfdRowMM)
			h.put(0, 0, r, r, row[0], h.style(1, true, true, "left", "center", false))
			h.put(1, 1, r, r, row[1], h.style(1, false, true, "left", "center", false))
		}
		h.height(8, 3.6)
		return 9, true
	}
	return 0, false
}

// Kisi cover: kolom sempit yang sama lebar, supaya letak setiap bagian sama
// dengan cover PDF (head.go) walau jumlah penanda tangannya berbeda.
const (
	coverCols    = 48
	coverColW    = 2.3 // lebar kolom (karakter)
	coverWidthMM = 194.0
)

// writeCover menulis cover (R-PRT-07, D-241) di satu halaman A4 tegak, dengan
// susunan dan ukuran yang sama dengan CoverHTML.
func writeCover(f *excelize.File, name string, sh Sheet) error {
	widths, pcts := make([]float64, coverCols), make([]float64, coverCols)
	for i := range widths {
		widths[i], pcts[i] = coverColW, 100.0/coverCols
		if err := f.SetColWidth(name, colName(i+1), colName(i+1), coverColW); err != nil {
			return err
		}
	}
	showGrid := false
	if err := f.SetSheetView(name, 0, &excelize.ViewOptions{ShowGridLines: &showGrid}); err != nil {
		return err
	}
	cover := sh
	cover.Layout.Orientation, cover.Layout.Paper, cover.Layout.FontSize = "portrait", "A4", 10
	h := newHeadWriter(f, name, cover, widths, pcts)
	view := newHeadView(sh)
	hd := view.FormHead
	const last = coverCols - 1
	// Tinggi halaman: sebanding dengan lebar lembar, supaya bingkai memenuhi
	// area cetak. used: tinggi baris yang sudah ditulis (mm).
	m := cover.Layout.MarginsMM
	pageMM := (297 - m.Top - m.Bottom - 2*marginExtraMM) / (210 - m.Left - m.Right) * excelColPx(coverColW) * coverCols * 0.75 * h.scale / mmPt * 0.99
	r, used := 0, 0.0
	next := func(mm float64) int {
		r++
		h.height(r, mm)
		used += mm
		return r
	}
	fill := func(a, b, row int, s cellStyle) { h.put(a, b, row, row, "", h.styled(s)) }

	// Logo dan nomor dokumen, dengan garis tebal di bawahnya.
	next(5)
	number := cellStyle{rel: 1, bold: true, italic: true, align: "left", valign: "center", indent: 1, left: medium, bottom: medium}
	h.put(37, last, r, r, view.CoverNo+"   "+sh.Number, h.styled(number))
	h.logo(sh.Logo, 0, r, 10.4, 7)
	next(9)
	fill(0, last, r, cellStyle{rel: 1, bottom: medium})
	next(18.5)
	h.put(0, last, r, r, view.Title, h.styled(cellStyle{rel: 2, bold: true, underline: true, align: "center", valign: "center"}))

	line := cellStyle{rel: 1.4, bold: true, align: "left", valign: "center", bottom: thin}
	if len(sh.QRPNG) > 0 {
		if cfg, err := png.DecodeConfig(bytes.NewReader(sh.QRPNG)); err == nil && cfg.Height > 0 {
			k := 20 * 96 / 25.4 / h.scale / float64(cfg.Height)
			_ = f.AddPictureFromBytes(name, cell(43, r+1), &excelize.Picture{Extension: ".png", File: sh.QRPNG,
				Format: &excelize.GraphicOptions{ScaleX: k, ScaleY: k, OffsetX: 4, Positioning: "oneCell"}})
		}
	}
	for _, row := range [][2]string{{"Customer", hd.Customer}, {"Model Name", hd.Models}, {"Part Name", hd.PartNames}, {"Part Number", hd.PartNumbers}, {"Process or Line", hd.ProcessLine}} {
		next(6.4)
		h.put(6, 17, r, r, row[0], h.styled(line))
		h.put(18, 18, r, r, ":", h.styled(line))
		h.put(19, 41, r, r, row[1], h.styled(line))
	}

	// Riwayat revisi: garis tebal di tepi dan antar kolom, tipis antar baris.
	next(8)
	next(5.5)
	h.put(0, last, r, r, "Document Revision History", h.styled(cellStyle{rel: 1.05, bold: true, italic: true, align: "center", valign: "center"}))
	columns := [][2]int{{2, 3}, {4, 10}, {11, 14}, {15, 45}}
	history := func(mm float64, top, bottom int, values ...string) {
		next(mm)
		for i, v := range values {
			s := cellStyle{rel: 1, align: "center", valign: "center", wrap: true, left: medium, right: medium, top: top, bottom: bottom}
			if i == 3 && top != medium {
				s.align, s.indent = "left", 1
			}
			h.put(columns[i][0], columns[i][1], r, r, v, h.styled(s))
		}
	}
	history(6.4, medium, medium, "No", "Date", "Revision", "Description of Change")
	descMM := coverWidthMM / coverCols * float64(columns[3][1]-columns[3][0]+1)
	for i, x := range view.History {
		bottom := thin
		if i == len(view.History)-1 {
			bottom = medium
		}
		no, mm := fmt.Sprint(x.No), math.Max(6.4, float64(linesOf(x.Description, descMM, 10))*10*ptMM*1.25+1.5)
		history(mm, thin, bottom, no, x.Date, x.Revision, x.Description)
	}

	band := cellStyle{rel: 1.3, bold: true, align: "center", valign: "center", fill: "D9D9D9"}
	next(7)
	next(6.6)
	inhouse := band
	inhouse.underline = true
	h.put(0, last, r, r, "INHOUSE APPROVAL", h.styled(inhouse))
	stage, sign, person, _, title := next(6.4), next(19), next(5.6), next(3), next(7)
	slotTitle := h.styled(cellStyle{rel: 1.2, bold: true, align: "center", valign: "center", wrap: true})
	for i, s := range sh.Slots {
		// Slot dibagi rata; garis nama sedikit lebih pendek dari kolomnya.
		per := float64(coverCols-2) / float64(len(sh.Slots))
		a, b := 1+int(math.Round(per*float64(i))), int(math.Round(per*float64(i+1)))
		h.put(a, b, stage, stage, stageLabel(s.Stage), slotTitle)
		h.put(a, b, sign, sign, s.Signed, h.styled(cellStyle{rel: 0.8, italic: true, align: "center", valign: "bottom", wrap: true}))
		if b-a >= 4 {
			h.put(a+1, b-1, person, person, s.Name(), h.styled(cellStyle{rel: 1, align: "center", valign: "center", bottom: thin}))
		} else {
			h.put(a, b, person, person, s.Name(), h.styled(cellStyle{rel: 1, align: "center", valign: "center", bottom: thin}))
		}
		h.put(a, b, title, title, s.Title, slotTitle)
	}
	next(6)
	next(6.6)
	h.put(0, last, r, r, "CUSTOMER APPROVAL", h.styled(band))

	// Ruang tanda tangan customer mengisi sisa halaman.
	tail := 6.0
	if sh.ReleaseNote != "" {
		tail += 5
	}
	next(math.Max(20, pageMM-used-tail))
	next(6)
	h.put(2, 45, r, r, hd.Customer, h.styled(cellStyle{rel: 1, bold: true, italic: true, align: "center", valign: "center", top: thin}))
	if sh.ReleaseNote != "" {
		next(5)
		h.put(0, last, r, r, sh.ReleaseNote, h.styled(cellStyle{rel: 0.75, align: "center", valign: "center", wrap: true}))
	}
	if err := frame(f, name, 1, 1, coverCols, r); err != nil {
		return err
	}
	if err := pageSetup(f, name, cover, "", coverCols, r, 0, 0); err != nil {
		return err
	}
	// Selalu satu halaman, juga bila printer memakai kertas Letter.
	one, center := 1, true
	if err := f.SetPageLayout(name, &excelize.PageLayoutOptions{FitToWidth: &one, FitToHeight: &one}); err != nil {
		return err
	}
	return f.SetPageMargins(name, &excelize.PageLayoutMarginsOptions{Horizontally: &center})
}
