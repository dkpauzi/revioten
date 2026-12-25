package printout

// Excel A3 dan A4 (M6.2, R-PRT-01). Satu sheet cover (bila layout memintanya)
// dan satu sheet isi. Sheet isi punya judul kolom yang berulang di setiap
// halaman, area cetak, muat satu halaman lebar, dan header berisi watermark
// (M6.4) serta footer berisi nomor, revisi, status, halaman, dan hash (M6.9).
// Excel tidak menghitung tinggi baris dengan teks terbungkus untuk berkas
// buatan program, jadi tingginya diambil dari rencana halaman (plan.go).

import (
	"bytes"
	"fmt"
	"math"

	"github.com/xuri/excelize/v2"
)

// Ukuran kertas Excel (ECMA-376): 8 = A3, 9 = A4.
var paperSize = map[string]int{"A3": 8, "A4": 9}

// XLSX menulis model cetak sebagai berkas Excel.
func XLSX(sh Sheet) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	st, err := newStyles(f, sh.Layout.FontSize, boldHeads(sh))
	if err != nil {
		return nil, err
	}
	data := sheetName(sh)
	if err := f.SetSheetName("Sheet1", data); err != nil {
		return nil, err
	}
	// Lembar di depan isi: cover, lalu lembar depan QCPC (sesi Q4). Semuanya
	// dipindah sebelum ditulis, karena nama terdefinisi (area cetak) menyimpan
	// nomor urut sheet.
	type sheetWriter struct {
		name  string
		write func(*excelize.File, string, Sheet) error
	}
	var before []sheetWriter
	if sh.Layout.Cover {
		before = append(before, sheetWriter{"Cover", writeCover})
	}
	if isQCPC(sh) {
		before = append(before, sheetWriter{frontSheetName, writeQCPCFront})
	}
	for _, s := range before {
		if _, err := f.NewSheet(s.name); err != nil {
			return nil, err
		}
		if err := f.MoveSheet(s.name, data); err != nil {
			return nil, err
		}
	}
	if len(before) > 0 {
		f.SetActiveSheet(0)
	}
	for _, s := range before {
		if err := s.write(f, s.name, sh); err != nil {
			return nil, err
		}
	}
	write := writeData
	switch {
	case isQCPC(sh):
		write = func(f *excelize.File, name string, sh Sheet, _ styles) error { return writeQCPC(f, name, sh) }
	case isDiagram(sh):
		write = writeDiagram
	}
	if err := write(f, data, sh, st); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	// Kepala panah dan teks rata tengah shape alur (xlsxdraw.go).
	return fixDrawings(buf.Bytes())
}

func sheetName(sh Sheet) string {
	if isQCPC(sh) {
		return "QCPC"
	}
	switch sh.Snapshot.DocumentType {
	case "pfd":
		return "PFD"
	case "pfmea":
		return "PFMEA"
	case "cp":
		return "CP"
	}
	return "Document"
}

type styles struct{ title, label, value, head, headDown, cell, section, small, flow int }

func newStyles(f *excelize.File, size float64, boldHead bool) (styles, error) {
	border := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1}, {Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1}, {Type: "bottom", Color: "000000", Style: 1},
	}
	wrap := &excelize.Alignment{WrapText: true, Vertical: "top"}
	mk := func(s *excelize.Style) int {
		id, err := f.NewStyle(s)
		if err != nil {
			panic(err) // gaya tetap; gagal berarti bug
		}
		return id
	}
	var out styles
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("membuat gaya Excel: %v", r)
			}
		}()
		out.title = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size + 6, Bold: true}})
		out.label = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size, Bold: true}, Border: border, Alignment: wrap})
		out.value = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size}, Border: border, Alignment: wrap})
		// Judul kolom putih seperti form asli; headDown ditulis ke bawah.
		head := func(rotation int) int {
			return mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size, Bold: boldHead}, Border: border,
				Alignment: &excelize.Alignment{WrapText: true, Vertical: "center", Horizontal: "center", TextRotation: rotation}})
		}
		out.head, out.headDown = head(0), head(255)
		out.cell = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size}, Border: border, Alignment: wrap})
		out.section = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size + 1, Bold: true}, Border: border, Fill: excelize.Fill{Type: "pattern", Color: []string{"F2F2F2"}, Pattern: 1}})
		// Kolom Process Flow: hanya garis kiri dan kanan, seperti CP referensi.
		out.flow = mk(&excelize.Style{Border: border[:2]})
		out.small = mk(&excelize.Style{Font: &excelize.Font{Family: formFont, Size: size - 1, Italic: true}, Border: border, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}})
	}()
	return out, err
}

func cell(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}

// widthsChars mengubah lebar relatif menjadi lebar kolom Excel (jumlah
// karakter), sehingga lembar selebar area cetak kertas pada skala 100%. Dengan
// begitu tulisan di Excel tercetak sebesar tulisan di PDF.
func widthsChars(sh Sheet) []float64 {
	usable := paperWidthMM(sh.Layout) - sh.Layout.MarginsMM.Left - sh.Layout.MarginsMM.Right
	total := 0.0
	for _, c := range sh.Columns {
		total += c.Width
	}
	if total == 0 {
		total = 1
	}
	out := make([]float64, 0, len(sh.Columns))
	for _, c := range sh.Columns {
		px := math.Floor(c.Width / total * usable * 96 / 25.4)
		out = append(out, math.Max(1, (px*256/7-18)/256+0.01)) // kebalikan excelColPx
	}
	return out
}

// marginExtraMM: margin atas dan bawah Excel ditambah sebesar ini, untuk
// watermark dan kaki halaman.
const marginExtraMM = 6

// pageSetup mengatur kertas, margin, area cetak, judul berulang, watermark, dan
// kaki halaman. zoom 0 berarti lembar dikecilkan sampai muat selebar kertas;
// selain itu skala tetap dalam persen, dan lembar diletakkan di tengah. pages
// adalah jumlah halaman lembar isi, untuk "Page 1 of 3" di kanan atas (D-241);
// 0 untuk cover, yang tidak bernomor halaman.
func pageSetup(f *excelize.File, name string, sh Sheet, titleRows string, lastCol, lastRow, pages int, zoom uint) error {
	size := paperSize[sh.Layout.Paper]
	orient := sh.Layout.Orientation
	one, zero := 1, 0
	layout := excelize.PageLayoutOptions{Size: &size, Orientation: &orient, FitToWidth: &one, FitToHeight: &zero}
	fit, center := zoom == 0, zoom != 0
	if zoom != 0 {
		layout = excelize.PageLayoutOptions{Size: &size, Orientation: &orient, AdjustTo: &zoom}
	}
	if err := f.SetPageLayout(name, &layout); err != nil {
		return err
	}
	if err := f.SetSheetProps(name, &excelize.SheetPropsOptions{FitToPage: &fit}); err != nil {
		return err
	}
	inch := func(mm float64) *float64 { v := mm / 25.4; return &v }
	m := sh.Layout.MarginsMM
	// Nomor halaman tepat di atas bingkai; watermark lebih tinggi, jadi mulai
	// lebih atas.
	headerMM := m.Top + marginExtraMM - 4
	if sh.Watermark != "" {
		headerMM = m.Top + marginExtraMM - 7.5
	}
	if err := f.SetPageMargins(name, &excelize.PageLayoutMarginsOptions{Top: inch(m.Top + marginExtraMM), Right: inch(m.Right), Bottom: inch(m.Bottom + marginExtraMM), Left: inch(m.Left),
		Header: inch(math.Max(3, headerMM)), Footer: inch(4), Horizontally: &center}); err != nil {
		return err
	}
	area := fmt.Sprintf("'%s'!$A$1:$%s$%d", name, colName(lastCol), lastRow)
	if err := f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: area, Scope: name}); err != nil {
		return err
	}
	if titleRows != "" {
		if err := f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!%s", name, titleRows), Scope: name}); err != nil {
			return err
		}
	}
	hash := sh.ContentHash
	if len(hash) > 12 {
		hash = hash[:12]
	}
	footer := fmt.Sprintf("&L&\"Arial\"&8%s %s · %s&R&\"Arial\"&8SHA-256 %s", sh.Number, sh.RevisionLabel, sh.Status, hash)
	header := ""
	if sh.Watermark != "" {
		header = "&C&\"Arial,Bold\"&16&KC00000" + sh.Watermark
	}
	if pages > 0 {
		// Jumlah halaman ditulis dari rencana, karena &N ikut menghitung cover
		// bila seluruh berkas dicetak.
		header += fmt.Sprintf("&R&\"%s\"&7Page &P of %d", formFont, pages)
		first := uint(1)
		if err := f.SetPageLayout(name, &excelize.PageLayoutOptions{FirstPageNumber: &first}); err != nil {
			return err
		}
	}
	return f.SetHeaderFooter(name, &excelize.HeaderFooterOptions{OddHeader: header, OddFooter: footer})
}

func colName(c int) string {
	name, _ := excelize.ColumnNumberToName(c)
	return name
}

// writeData menulis sheet isi: kepala form, judul kolom, lalu tabel.
func writeData(f *excelize.File, name string, sh Sheet, st styles) error {
	widths := widthsChars(sh)
	cols := len(widths)
	sheetPt := 0.0
	for i, w := range widths {
		sheetPt += excelColPx(w) * 0.75
		if err := f.SetColWidth(name, colName(i+1), colName(i+1), w); err != nil {
			return err
		}
	}
	row, ok := writeFormHead(f, name, sh, widths)
	if !ok {
		row = writeHead(f, name, sh, st, cols, 0)
	}
	// Rencana halaman yang sama dengan PDF dan pratinjau (C3).
	plan := BuildPlan(sh)
	paperToSheet := sheetPt / (plan.ContentW * mmPt) // point lembar per point kertas
	row = writeColumnHeads(f, name, sh, st, row, plan, paperToSheet)
	// Judul berulang di setiap halaman: kepala form dan judul kolom, seperti
	// CP Tokairika (baris 2 sampai 16), supaya setiap halaman punya ruang yang sama.
	head := row - 1
	headPt := 0.0
	for r := 1; r <= head; r++ {
		h, err := f.GetRowHeight(name, r)
		if err != nil {
			return err
		}
		headPt += h
	}
	x := xlsxLayout{plan: plan, rowPt: planRows(sh, plan, widths, headPt), pxPerMM: paperToSheet * 96 / 25.4}
	if sh.FlowColumn >= 0 {
		x.flowPx = excelColPx(widths[sh.FlowColumn])
	}
	for ri, r := range sh.Rows {
		x.excelRow = append(x.excelRow, row)
		_ = f.SetRowHeight(name, row, x.rowPt[ri])
		if r.Section != "" || r.Cells == nil {
			_ = f.MergeCell(name, cell(1, row), cell(cols, row))
			_ = f.SetCellValue(name, cell(1, row), r.Section)
			_ = f.SetCellStyle(name, cell(1, row), cell(cols, row), st.section)
			row++
			continue
		}
		_ = f.SetCellStyle(name, cell(1, row), cell(cols, row), st.cell)
		for i, v := range r.Cells {
			// Kolom alur dikosongkan: alurnya digambar sebagai shape.
			if i == sh.FlowColumn {
				_ = f.SetCellStyle(name, cell(i+1, row), cell(i+1, row), st.flow)
				continue
			}
			_ = f.SetCellValue(name, cell(i+1, row), v)
		}
		row++
	}
	if err := writeFlowXLSX(f, name, sh, x); err != nil {
		return err
	}
	// Bingkai tebal di sekeliling setiap halaman dan di bawah judul kolom.
	if err := frame(f, name, 1, 1, cols, head); err != nil {
		return err
	}
	for _, pg := range plan.Pages {
		if len(pg.Rows) == 0 {
			continue
		}
		if err := edges(f, name, 1, x.excelRow[pg.Rows[0]], cols, x.excelRow[pg.Rows[len(pg.Rows)-1]], "left", "right", "bottom"); err != nil {
			return err
		}
	}
	return pageSetup(f, name, sh, fmt.Sprintf("$1:$%d", head), cols, row-1, len(plan.Pages), 0)
}

// writeColumnHeads menulis judul kolom mulai baris row: judul grup di baris
// pertama, dan kolom tanpa grup setinggi dua baris (D-241). Hasilnya baris
// pertama sesudah judul.
func writeColumnHeads(f *excelize.File, name string, sh Sheet, st styles, row int, plan Plan, paperToSheet float64) int {
	height := func(r int, mm float64) { _ = f.SetRowHeight(name, r, math.Min(409, mm*mmPt*paperToSheet)) }
	put := func(c1, c2, r1, r2 int, text string, style int) {
		if c1 != c2 || r1 != r2 {
			_ = f.MergeCell(name, cell(c1, r1), cell(c2, r2))
		}
		_ = f.SetCellValue(name, cell(c1, r1), text)
		_ = f.SetCellStyle(name, cell(c1, r1), cell(c2, r2), style)
	}
	groups := headGroups(sh.Columns)
	label := row
	if groups != nil {
		height(row, plan.GroupRowMM)
		label = row + 1
		for _, g := range groups {
			if g.Title != "" {
				put(g.First+1, g.Last+1, row, row, g.Title, st.head)
			}
		}
	}
	height(label, plan.LabelRowMM)
	for i, c := range sh.Columns {
		style, top := st.head, label
		if c.Vertical {
			style = st.headDown
		}
		if groups != nil && c.Group == "" {
			top = row
		}
		put(i+1, i+1, top, label, c.Label, style)
	}
	return label + 1
}

// writeHead menulis kepala form (judul, isian header, blok tanda tangan)
// selebar cols kolom, mulai baris 1. Hasilnya baris pertama sesudah kepala.
// perRow: jumlah pasangan label dan isi per baris; 0 berarti menurut lebar.
func writeHead(f *excelize.File, name string, sh Sheet, st styles, cols, perRow int) int {
	row := 1
	_ = f.SetCellValue(name, cell(1, row), sh.Title)
	_ = f.SetCellStyle(name, cell(1, row), cell(1, row), st.title)
	_ = f.SetCellValue(name, cell(cols, row), sh.Number+" "+sh.RevisionLabel)
	_ = f.SetCellStyle(name, cell(cols, row), cell(cols, row), st.title)
	row += 2
	// Header: pasangan label dan nilai, beberapa pasangan per baris.
	if perRow <= 0 {
		perRow = max(1, cols/4)
	}
	span := max(1, cols/(perRow*2))
	for i := 0; i < len(sh.Header); i += perRow {
		col := 1
		for _, p := range sh.Header[i:min(i+perRow, len(sh.Header))] {
			labelEnd, valueEnd := col+span-1, col+2*span-1
			_ = f.MergeCell(name, cell(col, row), cell(labelEnd, row))
			_ = f.MergeCell(name, cell(labelEnd+1, row), cell(valueEnd, row))
			_ = f.SetCellValue(name, cell(col, row), p.Label)
			_ = f.SetCellStyle(name, cell(col, row), cell(labelEnd, row), st.label)
			_ = f.SetCellValue(name, cell(labelEnd+1, row), p.Value)
			_ = f.SetCellStyle(name, cell(labelEnd+1, row), cell(valueEnd, row), st.value)
			col = valueEnd + 1
		}
		row++
	}
	row++
	// Blok tanda tangan di setiap sheet: dari rute (R-APR-08). Dengan cover,
	// sheet isi menulis "Refer approval sheet" (R-PRT-07).
	if len(sh.Slots) > 0 {
		per := max(1, cols/len(sh.Slots))
		for i, s := range sh.Slots {
			start := 1 + i*per
			end := start + per - 1
			if i == len(sh.Slots)-1 {
				end = cols
			}
			_ = f.MergeCell(name, cell(start, row), cell(end, row))
			_ = f.SetCellValue(name, cell(start, row), s.Title)
			_ = f.SetCellStyle(name, cell(start, row), cell(end, row), st.head)
			_ = f.MergeCell(name, cell(start, row+1), cell(end, row+1))
			sign := s.Signed
			if sh.Layout.Cover {
				sign = "Refer approval sheet"
			}
			_ = f.SetCellValue(name, cell(start, row+1), sign)
			_ = f.SetCellStyle(name, cell(start, row+1), cell(end, row+1), st.small)
			_ = f.MergeCell(name, cell(start, row+2), cell(end, row+2))
			_ = f.SetCellValue(name, cell(start, row+2), s.Name())
			_ = f.SetCellStyle(name, cell(start, row+2), cell(end, row+2), st.value)
		}
		_ = f.SetRowHeight(name, row+1, 28)
		row += 4
	}
	return row
}
