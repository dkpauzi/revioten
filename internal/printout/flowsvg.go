package printout

// Gambar kolom Process Flow untuk PDF (C3, D-122, G11): satu SVG per halaman,
// dalam milimeter, dari rencana halaman. Ukurannya sama dengan pratinjau
// (web/src/lib/documents/PreviewSheet.svelte) dan shape Excel (xlsx.go).
//
// Bentuknya mengikuti CP SC-TR-020-04 (bagian B, E-144): tujuan NG berupa
// kotak di kiri alur (SCRAP dan NCP berbentuk predefined process, REWORK
// kotak proses biasa), sejajar dengan simbolnya dan disambung panah lurus ke
// kiri (D-227); label OK hanya di bawah belah ketupat; garis alur berpanah
// dari simbol ke simbol. Sisi kanan alur dipakai lompatan (flowjump.go).

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// Ukuran simbol alur dalam milimeter.
const (
	shapeWMM   = 12.0
	shapeHMM   = 6.5
	nodeTopMM  = 4.5 // pusat simbol dari atas baris
	connRMM    = 2.6 // jari-jari lingkaran konektor
	connEdgeMM = 3.2 // pusat konektor dari tepi atas atau bawah area baris
	ngBoxWMM   = 16.0
	ngBoxHMM   = 5.5
	// minFlowWidthMM: lebar kolom Process Flow paling kecil untuk kotak NG di
	// kiri (12 mm) dan lompatan di kanan (garis dan konektor), D-227, D-241.
	minFlowWidthMM = 41.0
	ngGapMM        = 5.5 // panjang panah dari simbol ke kotak NG, berisi label NG
	flowEdgeMM     = 1.6 // jarak kotak NG dari garis kiri kolom
)

// Warna alur seperti form asli (D-241): kotak tujuan NG kuning dengan tulisan
// merah, label NG merah, dan label OK biru.
const (
	colorNGBox = "ffff00"
	colorNG    = "ff0000"
	colorOK    = "0000ff"
)

// labelColor memberi warna label garis alur, dan apakah hurufnya tebal. Label
// lain (Yes, No) hitam.
func labelColor(label string) (string, bool) {
	switch label {
	case "NG":
		return colorNG, true
	case "OK":
		return colorOK, true
	}
	return "000000", false
}

// labelStyle memberi warna dan tebal label garis alur untuk SVG.
func labelStyle(label string) string {
	if c, bold := labelColor(label); bold {
		return ` fill="#` + c + `" font-weight="bold"`
	}
	return ""
}

// ngLabel memberi tulisan arah NG, seperti di CP Tokairika.
func ngLabel(ng string) string {
	switch ng {
	case "scrap":
		return "SCRAP"
	case "ncp":
		return "NCP"
	case "rework":
		return "REWORK"
	}
	return strings.ToUpper(ng)
}

// predefined: SCRAP dan NCP digambar sebagai predefined process; REWORK
// sebagai kotak proses biasa (legenda PFD SH-TR-020-02).
func predefined(ng string) bool { return ng != "rework" }

// flowX memberi pusat garis alur di dalam kolom selebar width. Alur sedikit
// ke kanan, supaya kotak NG muat di kirinya; di kolom yang pas-pasan pusatnya
// digeser sampai kotak NG 12 mm muat, selama konektor lompatan di kanan masih
// muat (D-227).
func flowX(width float64) float64 {
	right := width - jumpConnMM - connRMM - 0.8
	return math.Max(math.Max(width*0.6, math.Min(flowLeftNeedMM, right)), shapeWMM/2+1)
}

// flowLeftNeedMM: jarak pusat alur dari tepi kiri supaya kotak NG 12 mm muat
// di kiri belah ketupat: tepi + 12 kotak + panah + setengah belah ketupat.
const flowLeftNeedMM = flowEdgeMM + 12 + ngGapMM + (shapeWMM+2)/2

// arrowDefs adalah penanda kepala panah untuk garis alur.
const arrowDefs = `<defs><marker id="arrow" viewBox="0 0 6 6" refX="6" refY="3" markerUnits="userSpaceOnUse" markerWidth="1.8" markerHeight="1.8" orient="auto"><path d="M0,0 L6,3 L0,6 z" fill="#000"/></marker></defs>`

// Garis hitam simbol dan panah 0,45 mm, garis kotak tujuan NG 0,5 mm.
const (
	blackLine   = `stroke="#000" stroke-width="0.45"`
	strokeStyle = `fill="#fff" ` + blackLine
	ngBoxLine   = `stroke="#000" stroke-width="0.5"`
)

// arrow menggambar garis berkepala panah di ujungnya.
func arrow(b *strings.Builder, x1, y1, x2, y2 float64) {
	fmt.Fprintf(b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s marker-end="url(#arrow)"/>`, x1, y1, x2, y2, blackLine)
}

// ngBox menggambar kotak tujuan NG dengan tulisannya. font dalam milimeter.
func ngBox(b *strings.Builder, x, y, w, h float64, ng string, font float64) {
	fmt.Fprintf(b, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#%s" %s data-ng-box="%s"/>`, x, y, w, h, colorNGBox, ngBoxLine, html.EscapeString(ng))
	if predefined(ng) {
		in := math.Min(1.4, w/8)
		fmt.Fprintf(b, `<line class="pp" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s/>`, x+in, y, x+in, y+h, blackLine)
		fmt.Fprintf(b, `<line class="pp" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s/>`, x+w-in, y, x+w-in, y+h, blackLine)
	}
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="%.2f" fill="#%s" text-anchor="middle" dominant-baseline="central">%s</text>`, x+w/2, y+h/2, font, colorNG, html.EscapeString(ngLabel(ng)))
}

// symbolShape menggambar bentuk satu simbol berpusat di (cx, y) dengan lebar
// w dan tinggi h. Belah ketupat memakai ukuran itu sebagai ukuran luarnya.
func symbolShape(b *strings.Builder, symbol string, cx, y, w, h float64) {
	l, r, t, bt := cx-w/2, cx+w/2, y-h/2, y+h/2
	attr := fmt.Sprintf(`%s data-symbol="%s"`, strokeStyle, html.EscapeString(symbol))
	switch symbol {
	case "decision":
		fmt.Fprintf(b, `<path d="M %.2f %.2f L %.2f %.2f L %.2f %.2f L %.2f %.2f Z" %s/>`, cx, t, r, y, cx, bt, l, y, attr)
	case "merge":
		fmt.Fprintf(b, `<path d="M %.2f %.2f L %.2f %.2f L %.2f %.2f Z" %s/>`, l, t, r, t, cx, bt, attr)
	case "connector":
		fmt.Fprintf(b, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s/>`, cx, y, h/2, attr)
	case "alternate_process":
		// Segi enam (flowChartPreparation), seperti legenda PFD referensi.
		in := math.Min(2, w/6)
		fmt.Fprintf(b, `<polygon points="%.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f" %s/>`,
			l+in, t, r-in, t, r, y, r-in, bt, l+in, bt, l, y, attr)
	case "document":
		fmt.Fprintf(b, `<path d="M %.2f %.2f L %.2f %.2f L %.2f %.2f Q %.2f %.2f %.2f %.2f T %.2f %.2f Z" %s/>`, l, t, r, t, r, bt-1, cx+w/4, bt-2.6, cx, bt-1, l, bt-1, attr)
	default:
		fmt.Fprintf(b, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" %s/>`, l, t, w, h, attr)
	}
}

// flowSize memberi ukuran simbol di kolom Process Flow CP.
func flowSize(symbol string) (float64, float64) {
	if symbol == "decision" {
		return shapeWMM + 2, shapeHMM + 1.6
	}
	return shapeWMM, shapeHMM
}

// ngBoxSpan memberi letak kotak NG di kiri simbol selebar w berpusat di cx:
// kiri kotak dan lebarnya. Kotak paling lebar ngBoxWMM dan paling sedikit 6 mm.
func ngBoxSpan(cx, w float64) (float64, float64) {
	from := cx - w/2
	boxW := math.Max(6, math.Min(ngBoxWMM, from-ngGapMM-flowEdgeMM))
	return math.Max(flowEdgeMM, from-ngGapMM-boxW), boxW
}

// ngBranch menggambar cabang NG: kotak tujuan lurus di kiri simbol, sejajar
// dengan pusatnya, disambung panah mendatar dengan label NG di atasnya
// (D-227).
func ngBranch(b *strings.Builder, n FlowNode, cx, y float64) {
	w, _ := flowSize(n.Symbol)
	from := cx - w/2
	boxX, boxW := ngBoxSpan(cx, w)
	ngBox(b, boxX, y-ngBoxHMM/2, boxW, ngBoxHMM, n.NG, 2.2)
	arrow(b, from, y, boxX+boxW, y)
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="2.2"%s text-anchor="middle">NG</text>`, (from+boxX+boxW)/2, y-1.2, labelStyle("NG"))
}

// FlowSVG menggambar alur satu halaman. tops: posisi atas setiap baris halaman
// itu dari atas area baris; height: tinggi area baris; width: lebar kolom.
func FlowSVG(page PlanPage, tops []float64, height, width float64) string {
	var b strings.Builder
	cx := flowX(width)
	fmt.Fprintf(&b, `<svg class="flow" xmlns="http://www.w3.org/2000/svg" width="%.2fmm" height="%.2fmm" viewBox="0 0 %.2f %.2f">`, width, height, width, height)
	b.WriteString(arrowDefs)
	ys := make([]float64, len(page.Nodes))
	for i, n := range page.Nodes {
		ys[i] = tops[n.Row] + n.centerMM()
	}
	connector := func(y float64, letter string) {
		fmt.Fprintf(&b, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s data-connector="%s"/>`, cx, y, connRMM, strokeStyle, html.EscapeString(letter))
		fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="2.8" font-weight="bold" text-anchor="middle" dominant-baseline="central">%s</text>`, cx, y, html.EscapeString(letter))
	}
	// Garis berpanah: dari konektor atas atau simbol sebelumnya ke simbol berikutnya.
	prev := math.NaN()
	if page.In != "" {
		prev = connEdgeMM + connRMM
	}
	for i, n := range page.Nodes {
		_, h := flowSize(n.Symbol)
		if !math.IsNaN(prev) && !n.Start {
			arrow(&b, cx, prev, cx, ys[i]-h/2)
		}
		prev = ys[i] + h/2
	}
	if page.Out != "" {
		if math.IsNaN(prev) {
			prev = 0
		}
		arrow(&b, cx, prev, cx, height-connEdgeMM-connRMM)
	}
	if page.In != "" {
		connector(connEdgeMM, page.In)
	}
	// Lompatan di kanan alur (D-227), di bawah simbol.
	partsSVG(&b, cpJumpParts(page, ys, cx, func(v float64) float64 { return v }), connRMM, jumpFontMM)
	for i, n := range page.Nodes {
		y := ys[i]
		w, h := flowSize(n.Symbol)
		if n.NG != "" {
			ngBranch(&b, n, cx, y)
		}
		if n.Down != "" {
			fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="2.2"%s data-down="%s">%s</text>`, cx+0.8, y+h/2+2.6, labelStyle(n.Down), html.EscapeString(n.Down), html.EscapeString(n.Down))
		}
		symbolShape(&b, n.Symbol, cx, y, w, h)
		fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="2.6" font-weight="bold" text-anchor="middle" dominant-baseline="central" data-step="%s">%s</text>`, cx, y, html.EscapeString(n.Op), html.EscapeString(n.Op))
	}
	if page.Out != "" {
		connector(height-connEdgeMM, page.Out)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
