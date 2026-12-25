package printout

// Shape alur di Excel (bagian B): kotak, belah ketupat, kotak NG, garis
// berpanah, dan konektor, untuk kolom Process Flow CP dan diagram PFD.
//
// excelize belum bisa memberi kepala panah pada garis dan belum bisa membuat
// teks shape rata tengah. Keduanya ditambahkan sesudah berkas ditulis
// (fixDrawings): shape diberi nama berawalan "arrow-end", "arrow-start", atau
// "c-", lalu XML drawing-nya dilengkapi.

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// drawer menggambar shape di satu sheet, dengan posisi lokal dalam piksel
// Excel. Shape diikat ke selnya, bukan ke jarak dari atas lembar: Excel
// membulatkan tinggi setiap baris menurut skala layar dan saat mencetak, jadi
// jarak dari atas lembar makin meleset makin ke bawah (E-164).
//
//   - Alur CP: setiap shape diikat ke baris tempat ia mulai, supaya tetap
//     sejajar dengan langkahnya.
//   - Diagram PFD (page): semua shape satu halaman menjadi satu grup yang
//     diikat ke baris pertama halaman itu, supaya letaknya satu sama lain tetap.
//
// Jangkar dan ukuran ditulis di nama shape (lihat place), lalu fixDrawingXML
// mengganti jangkar buatan excelize. Ukurannya tetap, jadi bentuk tidak
// memanjang walau lebar kolom dan tinggi baris di Excel berbeda.
type drawer struct {
	f    *excelize.File
	name string
	page bool // shape digabung menjadi satu grup per halaman
	col  int  // kolom jangkar, mulai 0
	// row memberi baris jangkar (mulai 1) untuk posisi y, dan jarak atas baris itu.
	row func(y float64) (int, float64)
	n   int // nomor urut nama shape
	// font: pengali ukuran huruf shape, untuk lembar yang dikecilkan saat
	// dicetak; 0 berarti tidak diubah.
	font float64
	// pen: tebal garis alur (point); 0 berarti tebal bawaan (outline).
	pen float64
}

// pt memberi ukuran huruf di lembar untuk ukuran size di kertas, dibulatkan
// ke setengah point: Excel menolak berkas dengan pecahan yang lebih kecil dari
// seperseratus point.
func (d *drawer) pt(size float64) float64 {
	if d.font > 0 {
		size *= d.font
	}
	return math.Round(size*2) / 2
}

// place memberi nama shape beserta jangkarnya, dalam EMU:
// awalan+nomor@jenis,baris,kolom,x,y,lebar,tinggi. Jenis: cell atau page.
func (d *drawer) place(prefix string, x, y, w, h float64) string {
	row, top := d.row(y)
	d.n++
	kind := "cell"
	if d.page {
		kind = "page"
	}
	emu := func(v float64) int { return int(math.Round(math.Max(0, v) * 9525)) }
	return fmt.Sprintf("%s%d@%s,%d,%d,%d,%d,%d,%d", prefix, d.n, kind, row-1, d.col, emu(x), emu(y-top), emu(w), emu(h))
}

func solid(color string) excelize.Fill {
	return excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{strings.ToUpper(color)}}
}

var (
	black   = solid("000000")
	white   = solid("FFFFFF")
	outline = excelize.LineOptions{Width: 1.25, Fill: black}
)

// shapeLook adalah warna dan garis satu shape.
type shapeLook struct {
	fill  excelize.Fill
	line  excelize.LineOptions
	color string // warna tulisan
	bold  bool
}

var (
	boldLook  = shapeLook{fill: white, line: outline, color: "000000", bold: true}
	plainLook = shapeLook{fill: white, line: outline, color: "000000"}
	// Kotak tujuan NG: kuning, tulisan merah, garis lebih tebal (D-241).
	ngLook = shapeLook{fill: solid(colorNGBox), line: excelize.LineOptions{Width: 1.5, Fill: black}, color: strings.ToUpper(colorNG)}
	// Segitiga tanda revisi: garis merah, isi putih.
	markLook = shapeLook{fill: white, line: excelize.LineOptions{Width: 1, Fill: solid(colorMark)}, color: "000000"}
)

// excelShapes: jenis shape Excel untuk setiap simbol alur.
var excelShapes = map[string]string{"decision": "flowChartDecision", "merge": "flowChartMerge", "connector": "flowChartConnector",
	"alternate_process": "flowChartPreparation", "document": "flowChartDocument"}

func excelShape(symbol string) string {
	if t := excelShapes[symbol]; t != "" {
		return t
	}
	return "flowChartProcess"
}

// shape menggambar satu shape putih dengan teks tebal rata tengah, satu
// paragraf per baris.
func (d *drawer) shape(typ string, x, y, w, h float64, lines []string, size float64) error {
	return d.draw(typ, x, y, w, h, lines, size, boldLook)
}

// draw menggambar satu shape dengan teks rata tengah.
func (d *drawer) draw(typ string, x, y, w, h float64, lines []string, size float64, look shapeLook) error {
	s := &excelize.Shape{Cell: "A1", Type: typ, Width: uint(math.Max(1, math.Round(w))), Height: uint(math.Max(1, math.Round(h))), Fill: look.fill, Line: look.line,
		Format: excelize.GraphicOptions{Name: d.place("c-", x, y, w, h)}}
	for _, l := range lines {
		s.Paragraph = append(s.Paragraph, excelize.RichTextRun{Text: l, Font: &excelize.Font{Bold: look.bold, Size: d.pt(size), Color: look.color, Family: formFont}})
	}
	return d.f.AddShape(d.name, s)
}

// line menggambar garis mendatar atau tegak dari (x1, y1) ke (x2, y2). Bila
// arrow, ujung (x2, y2) diberi kepala panah.
func (d *drawer) line(x1, y1, x2, y2 float64, arrow bool) error {
	prefix := "line-"
	if arrow {
		prefix = "arrow-end-"
		if x2 < x1 || y2 < y1 {
			prefix = "arrow-start-"
		}
	}
	left, top := math.Min(x1, x2), math.Min(y1, y2)
	w, h := math.Abs(x2-x1), math.Abs(y2-y1)
	// Garis mendatar atau tegak: tebal nol di arah lainnya.
	if w < 1 {
		w = 0
	}
	if h < 1 {
		h = 0
	}
	pen := outline
	if d.pen > 0 {
		pen.Width = d.pen
	}
	s := &excelize.Shape{Cell: "A1", Type: "line", Width: uint(math.Max(1, math.Round(w))), Height: uint(math.Max(1, math.Round(h))), Line: pen,
		Format: excelize.GraphicOptions{Name: d.place(prefix, left, top, w, h)}}
	return d.f.AddShape(d.name, s)
}

// mark menggambar segitiga tanda revisi bertulisan label.
func (d *drawer) mark(x, y, w, h float64, label string, size float64) error {
	return d.draw("triangle", x, y, w, h, []string{label}, size, markLook)
}

// text menulis nama hitam tanpa garis tepi (legenda), rata tengah bila center.
func (d *drawer) text(x, y, w, h float64, label string, size float64, bold, center bool) error {
	prefix := "t-"
	if center {
		prefix = "tc-"
	}
	return d.write(prefix, x, y, w, h, label, size, "000000", bold)
}

// label menulis label garis alur (NG, OK, Yes, No) tanpa garis tepi, di
// tengah kotaknya, dengan warnanya (D-241).
func (d *drawer) label(x, y, w, h float64, label string, size float64) error {
	color, bold := labelColor(label)
	return d.write("tc-", x, y, w, h, label, size, color, bold)
}

func (d *drawer) write(prefix string, x, y, w, h float64, label string, size float64, color string, bold bool) error {
	s := &excelize.Shape{Cell: "A1", Type: "rect", Width: uint(math.Max(1, math.Round(w))), Height: uint(math.Max(1, math.Round(h))),
		Line:      excelize.LineOptions{Width: 0},
		Format:    excelize.GraphicOptions{Name: d.place(prefix, x, y, w, h)},
		Paragraph: []excelize.RichTextRun{{Text: label, Font: &excelize.Font{Bold: bold, Size: d.pt(size), Color: strings.ToUpper(color), Family: formFont}}}}
	return d.f.AddShape(d.name, s)
}

// ngBox menggambar kotak tujuan NG: predefined process untuk SCRAP dan NCP,
// kotak proses untuk REWORK.
func (d *drawer) ngBox(x, y, w, h float64, ng string, size float64) error {
	typ := "flowChartPredefinedProcess"
	if !predefined(ng) {
		typ = "flowChartProcess"
	}
	return d.draw(typ, x, y, w, h, []string{ngLabel(ng)}, size, ngLook)
}

var (
	anchorRe   = regexp.MustCompile(`(?s)<xdr:twoCellAnchor[^>]*>\s*<xdr:from>.*?</xdr:to>(.*?)</xdr:twoCellAnchor>`)
	placeRe    = regexp.MustCompile(`name="[^"]*@(cell|page),(\d+),(\d+),(\d+),(\d+),(\d+),(\d+)"`)
	xfrmRe     = regexp.MustCompile(`(?s)<a:xfrm>.*?</a:xfrm>`)
	clientRe   = regexp.MustCompile(`(?s)<xdr:clientData.*`)
	spRe       = regexp.MustCompile(`(?s)<xdr:sp\b.*?</xdr:sp>`)
	nameRe     = regexp.MustCompile(`<xdr:cNvPr [^>]*name="([^"]*)"`)
	lnCloseRe  = regexp.MustCompile(`</a:ln>`)
	lnEmptyRe  = regexp.MustCompile(`<a:ln( [^>]*)?/>`)
	bodyTopRe  = regexp.MustCompile(`anchor="t"`)
	paraOpenRe = regexp.MustCompile(`<a:p>`)
	noLineRe   = regexp.MustCompile(`<a:ln( [^>]*)?>.*?</a:ln>|<a:ln( [^>]*)?/>`)
)

// shapeBox adalah posisi dan ukuran shape dalam EMU, dari sudut sel jangkarnya.
type shapeBox struct{ x, y, w, h int }

// boxOf membaca empat angka terakhir nama shape (lihat place).
func boxOf(p []string) shapeBox {
	n := func(s string) int { v, _ := strconv.Atoi(s); return v }
	return shapeBox{n(p[0]), n(p[1]), n(p[2]), n(p[3])}
}

// cellAnchor mengikat isi (shape atau grup, dengan clientData-nya) ke satu sel
// dengan ukuran tetap. Baris dan kolom mulai 0.
func cellAnchor(col, row string, b shapeBox, content string) string {
	return fmt.Sprintf(`<xdr:oneCellAnchor><xdr:from><xdr:col>%s</xdr:col><xdr:colOff>%d</xdr:colOff><xdr:row>%s</xdr:row><xdr:rowOff>%d</xdr:rowOff></xdr:from><xdr:ext cx="%d" cy="%d"/>%s</xdr:oneCellAnchor>`,
		col, b.x, row, b.y, b.w, b.h, content)
}

// pageGroup mengumpulkan shape satu halaman diagram PFD menjadi satu grup.
type pageGroup struct {
	shapes                   strings.Builder
	left, top, right, bottom int
}

func pageMark(row string) string { return "[[halaman " + row + "]]" }

// add menambah satu shape. Di dalam grup, letaknya ditulis di xfrm-nya sendiri.
func (g *pageGroup) add(b shapeBox, content string) {
	if g.shapes.Len() == 0 {
		g.left, g.top = b.x, b.y
	}
	g.left, g.top = min(g.left, b.x), min(g.top, b.y)
	g.right, g.bottom = max(g.right, b.x+b.w), max(g.bottom, b.y+b.h)
	xfrm := fmt.Sprintf(`<a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, b.x, b.y, b.w, b.h)
	g.shapes.WriteString(xfrmRe.ReplaceAllString(clientRe.ReplaceAllString(content, ""), xfrm))
}

// anchor menulis grup yang diikat ke baris row (mulai 0) di kolom pertama.
func (g *pageGroup) anchor(row string) string {
	b := shapeBox{g.left, g.top, g.right - g.left, g.bottom - g.top}
	frame := fmt.Sprintf(`<a:off x="%[1]d" y="%[2]d"/><a:ext cx="%[3]d" cy="%[4]d"/><a:chOff x="%[1]d" y="%[2]d"/><a:chExt cx="%[3]d" cy="%[4]d"/>`, b.x, b.y, b.w, b.h)
	return cellAnchor("0", row, b, `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="`+groupID+row+`" name="Diagram `+row+`"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr><xdr:grpSpPr><a:xfrm>`+
		frame+`</a:xfrm></xdr:grpSpPr>`+g.shapes.String()+`</xdr:grpSp><xdr:clientData/>`)
}

// groupID adalah awalan ID grup, supaya tidak sama dengan ID shape excelize,
// yang dihitung mulai 1.
const groupID = "10000"

// fixDrawingXML melengkapi XML drawing: jangkar sel, kepala panah, teks rata
// tengah, dan label tanpa garis tepi.
func fixDrawingXML(x string) string {
	pages := map[string]*pageGroup{}
	x = anchorRe.ReplaceAllStringFunc(x, func(a string) string {
		m := anchorRe.FindStringSubmatch(a)
		p := placeRe.FindStringSubmatch(m[1])
		if p == nil {
			return a
		}
		row, box := p[2], boxOf(p[4:])
		if p[1] == "cell" {
			return cellAnchor(p[3], row, box, m[1])
		}
		// Tempat grup ditandai di shape pertamanya, lalu diisi di bawah.
		g, found := pages[row]
		if !found {
			g = &pageGroup{}
			pages[row] = g
		}
		g.add(box, m[1])
		if found {
			return ""
		}
		return pageMark(row)
	})
	for row, g := range pages {
		x = strings.Replace(x, pageMark(row), g.anchor(row), 1)
	}
	return spRe.ReplaceAllStringFunc(x, func(sp string) string {
		m := nameRe.FindStringSubmatch(sp)
		if m == nil {
			return sp
		}
		end := ""
		switch {
		case strings.HasPrefix(m[1], "arrow-end-"):
			end = `<a:tailEnd type="triangle"/>`
		case strings.HasPrefix(m[1], "arrow-start-"):
			end = `<a:headEnd type="triangle"/>`
		case strings.HasPrefix(m[1], "c-"):
			sp = bodyTopRe.ReplaceAllString(sp, `anchor="ctr"`)
			sp = strings.Replace(sp, `wrap="none"`, `wrap="square" lIns="0" rIns="0" tIns="0" bIns="0"`, 1)
			return paraOpenRe.ReplaceAllString(sp, `<a:p><a:pPr algn="ctr"/>`)
		case strings.HasPrefix(m[1], "t-"), strings.HasPrefix(m[1], "tc-"):
			// Tanpa jarak dalam dan boleh melewati kotaknya, supaya label pendek
			// di ruang sempit tidak terpotong.
			sp = strings.ReplaceAll(sp, `Overflow="clip"`, `Overflow="overflow"`)
			sp = strings.Replace(sp, `wrap="none"`, `wrap="none" lIns="0" rIns="0" tIns="0" bIns="0"`, 1)
			if strings.HasPrefix(m[1], "tc-") {
				sp = paraOpenRe.ReplaceAllString(sp, `<a:p><a:pPr algn="ctr"/>`)
			}
			sp = bodyTopRe.ReplaceAllString(sp, `anchor="ctr"`)
			sp = noLineRe.ReplaceAllString(sp, `<a:ln><a:noFill/></a:ln>`)
			return strings.Replace(sp, `<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill>`, `<a:noFill/>`, 1)
		}
		if end == "" {
			return sp
		}
		if lnCloseRe.MatchString(sp) {
			return lnCloseRe.ReplaceAllString(sp, end+`</a:ln>`)
		}
		return lnEmptyRe.ReplaceAllStringFunc(sp, func(ln string) string {
			return strings.TrimSuffix(ln, "/>") + ">" + end + "</a:ln>"
		})
	})
}

// fixDrawings menjalankan fixDrawingXML pada setiap drawing di berkas Excel.
func fixDrawings(body []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(f.Name, "xl/drawings/drawing") && strings.HasSuffix(f.Name, ".xml") {
			data = []byte(fixDrawingXML(string(data)))
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: f.Modified})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
