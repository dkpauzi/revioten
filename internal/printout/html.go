package printout

// HTML untuk PDF (M6.3). Model cetak yang sama dengan Excel ditulis sebagai
// HTML dengan @page sesuai layout, judul tabel yang berulang di setiap
// halaman (thead), watermark tetap di setiap halaman (M6.4), dan footer
// berisi nomor, revisi, status, hash, dan catatan rilis (M6.9).

import (
	"bytes"
	"encoding/base64"
	"html/template"
	"strings"

	"rsc.io/qr"
)

// QRPNG membuat gambar QR berisi alamat halaman verifikasi (M6.5).
func QRPNG(url string) ([]byte, error) {
	code, err := qr.Encode(url, qr.M)
	if err != nil {
		return nil, err
	}
	code.Scale = 4
	return code.PNG(), nil
}

var page = template.Must(template.New("page").Funcs(template.FuncMap{
	"mod3": func(i int) int { return i % 3 },
	"b64":  func(b []byte) string { return base64.StdEncoding.EncodeToString(b) },
	// down menulis satu huruf per baris; add dan inc untuk hitungan kecil.
	"down": func(s string) template.HTML {
		var out []string
		for _, r := range s {
			out = append(out, template.HTMLEscapeString(string(r)))
		}
		return template.HTML(strings.Join(out, "<br>"))
	},
	"add":      func(a, b float64) float64 { return a + b },
	"headcell": func(c Column, mm float64) headCell { return headCell{c, mm} },
	"inc":      func(i int) int { return i + 1 },
	"mark":     func(label, place string) template.HTML { return template.HTML(cellMarkSVG(label, place)) },
	"short": func(s string) string {
		if len(s) > 16 {
			return s[:16]
		}
		return s
	},
}).Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>{{.Number}} {{.RevisionLabel}}</title>
<style>
@page { size: {{.Layout.Paper}} {{.Layout.Orientation}}; margin: {{.Layout.MarginsMM.Top}}mm {{.Layout.MarginsMM.Right}}mm {{.Layout.MarginsMM.Bottom}}mm {{.Layout.MarginsMM.Left}}mm; }
@page cover { size: A4 portrait; margin: {{.Layout.MarginsMM.Top}}mm {{.Layout.MarginsMM.Right}}mm {{.Layout.MarginsMM.Bottom}}mm {{.Layout.MarginsMM.Left}}mm; }
{{if .Fronts}}@page front { size: A4 landscape; margin: 5mm; }
.front { page: front; position: relative; break-after: page; }
{{end}}* { box-sizing: border-box; }
body { margin: 0; font-family: "Arial Narrow", "Liberation Sans Narrow", Arial, Helvetica, sans-serif; font-size: {{.Layout.FontSize}}pt; color: #000; }
h1 { font-size: {{.Layout.FontSize}}pt; font-size: 1.8em; margin: 0 0 2mm; }
table { border-collapse: collapse; width: 100%; table-layout: fixed; }
th, td { border: 0.5pt solid #000; padding: 1pt 2pt; vertical-align: top; overflow-wrap: anywhere; white-space: pre-wrap; }
th { text-align: center; vertical-align: middle; font-weight: normal; }
.boldheads thead th { font-weight: bold; }
.sheet thead tr:last-child th, .sheet thead th[rowspan] { border-bottom: 1.4pt solid #000; }
thead { display: table-header-group; }
tr { break-inside: avoid; }
.head td.l { font-weight: bold; width: 14%; }
.slots td { text-align: center; }
.slots .sign { height: 12mm; font-style: italic; vertical-align: middle; }
.section td { font-weight: bold; background: #f2f2f2; }
.cover { page: cover; position: relative; overflow: hidden; break-after: page; }
.cover .cv { min-height: {{.CoverMM}}mm; padding-bottom: 5mm; }
.top { display: flex; justify-content: space-between; align-items: flex-start; }
.wm { position: absolute; top: 42%; left: 0; right: 0; text-align: center; font-size: 64pt; font-weight: bold; color: rgba(192, 0, 0, 0.14); transform: rotate(-18deg); pointer-events: none; }
.foot { position: absolute; bottom: 0; left: 0; right: 0; font-size: 7pt; display: flex; justify-content: space-between; }
.status { font-weight: bold; }
.customer { margin-top: 4mm; font-weight: bold; text-align: center; }
.approval { height: 22mm; }
.sheet { position: relative; overflow: hidden; break-after: page; }
.sheet:last-child { break-after: auto; }
.sheet .headbox { overflow: hidden; }
.sheet .tw { position: relative; }
.sheet td { padding: 0; }
.sheet td .c { overflow: hidden; padding: 1pt 2pt; }
.sheet th { padding: 0; }
.sheet th .h { overflow: hidden; padding: 1pt 2pt; display: flex; align-items: center; justify-content: center; }
.sheet td.flowcell { border-top: none; border-bottom: none; }
.sheet th .v { line-height: 1.15; }
.pageno { height: {{.PageNoMM}}mm; text-align: right; font-size: 7pt; line-height: 3.4mm; }
.frame { position: relative; }
.frame::after { content: ""; position: absolute; inset: 0; border: 2pt solid #000; pointer-events: none; }
.flowbox { position: absolute; }
.flowbox svg { display: block; }
{{.CSS}}
.legendbox svg, .diagrambox svg { display: block; }
</style></head><body>
{{if .Layout.Cover}}
<section class="cover">{{.Cover}}{{template "marks" .}}</section>
{{end}}
{{range .Fronts}}<section class="front">{{.}}</section>
{{end}}{{range .Sheets}}<section class="sheet" style="height:{{$.Plan.ContentH}}mm">{{.}}</section>
{{end}}{{range $pi, $pg := .Pages}}<section class="sheet" style="height:{{$.Plan.ContentH}}mm">
<div class="pageno">Page {{inc $pi}} of {{len $.Pages}}</div>
<div class="frame"{{if $pg.Diagram}} style="height:{{$.FrameMM}}mm"{{end}}>
<div class="headbox" style="height:{{$.Plan.HeadMM}}mm">
{{if $.Head}}{{$.Head}}{{else}}
<div class="top"><h1>{{$.Title}}</h1><b>{{$.Number}} {{$.RevisionLabel}}</b></div>
<table class="head"><tr>{{range $i, $p := $.Header}}{{if and $i (eq (mod3 $i) 0)}}</tr><tr>{{end}}<td class="l">{{$p.Label}}</td><td>{{$p.Value}}</td>{{end}}</tr></table>
{{if $.Slots}}<table class="slots" style="margin-top:2mm"><tr>{{range $.Slots}}<th>{{.Title}}</th>{{end}}</tr><tr>{{range $.Slots}}<td class="sign">{{if $.Layout.Cover}}Refer approval sheet{{else}}{{.Signed}}{{end}}</td>{{end}}</tr><tr>{{range $.Slots}}<td>{{.Name}}</td>{{end}}</tr></table>{{end}}
{{end}}</div>
{{if $pg.Diagram}}<div class="legendbox" style="height:{{$.Plan.LegendMM}}mm">{{$.Legend}}</div>
<div class="diagrambox">{{$pg.Diagram}}</div>
{{else}}<div class="tw">
<table{{if $.BoldHeads}} class="boldheads"{{end}}>
  <colgroup>{{range $.Plan.ColumnsMM}}<col style="width:{{.}}mm">{{end}}</colgroup>
  <thead>
    {{if $.Groups}}<tr>{{range $.Groups}}{{if .Title}}<th colspan="{{.Span}}"><div class="h" style="height:{{$.Plan.GroupRowMM}}mm">{{.Title}}</div></th>{{else}}<th rowspan="2">{{template "label" headcell (index $.Columns .First) $.Plan.TheadMM}}</th>{{end}}{{end}}</tr>
    <tr>{{range $.Columns}}{{if .Group}}<th>{{template "label" headcell . $.Plan.LabelRowMM}}</th>{{end}}{{end}}</tr>
    {{else}}<tr>{{range $.Columns}}<th>{{template "label" headcell . $.Plan.LabelRowMM}}</th>{{end}}</tr>{{end}}
  </thead>
  <tbody>
  {{range $pg.Rows}}{{if .Section}}<tr class="section" style="height:{{.HeightMM}}mm"><td colspan="{{$.ColumnCount}}"><div class="c">{{.Section}}</div></td></tr>{{else}}<tr style="height:{{.HeightMM}}mm">{{range .Cells}}{{if not .Skip}}<td{{if gt .Rowspan 1}} rowspan="{{.Rowspan}}"{{end}}{{if .Flow}} class="flowcell"{{end}}><div class="c" style="max-height:{{.HeightMM}}mm">{{if eq .Mark "beside"}}{{mark $.MarkLabel .Mark}}{{end}}{{.Text}}{{if eq .Mark "below"}}{{mark $.MarkLabel .Mark}}{{end}}</div></td>{{end}}{{end}}</tr>{{end}}{{end}}
  </tbody>
</table>
{{if $pg.Flow}}<div class="flowbox" style="left:{{$.FlowLeftMM}}mm;top:{{$.Plan.TheadMM}}mm">{{$pg.Flow}}</div>{{end}}
</div>{{end}}
</div>
{{template "marks" $}}</section>
{{end}}
</body></html>
{{define "label"}}<div class="h" style="height:{{.HeightMM}}mm">{{if .Vertical}}<span class="v">{{down .Label}}</span>{{else}}{{.Label}}{{end}}</div>{{end}}
{{define "marks"}}{{if .Watermark}}<div class="wm">{{.Watermark}}</div>{{end}}
<div class="foot"><span>{{.Number}} {{.RevisionLabel}} · <span class="status">{{.Status}}</span>{{if .ReleaseNote}} · {{.ReleaseNote}}{{end}}</span><span>SHA-256 {{short .ContentHash}}</span></div>
{{end}}`))

// headCell adalah satu judul kolom dengan tinggi kotaknya.
type headCell struct {
	Column
	HeightMM float64
}

// Span memberi jumlah kolom satu grup judul.
func (g headGroup) Span() int { return g.Last - g.First + 1 }

// boldHeads: judul kolom PFMEA tebal, seperti form asli.
func boldHeads(sh Sheet) bool { return sh.Snapshot.DocumentType == "pfmea" }

type htmlView struct {
	Sheet
	ColumnCount int
	Groups      []headGroup
	BoldHeads   bool
	PageNoMM    float64
	FrameMM     float64 // tinggi bingkai halaman diagram PFD; tabel setinggi isinya
	Plan        planView
	Pages       []htmlPage
	Fronts      []template.HTML // lembar depan QCPC (qcpcfronthtml.go); kosong untuk bentuk lain
	Sheets      []template.HTML // halaman tabel QCPC (qcpchtml.go); kosong untuk bentuk lain
	FlowLeftMM  float64
	Legend      template.HTML // legenda diagram PFD
	Head        template.HTML // kepala lembar bentuk TR-020; kosong untuk kepala umum
	Cover       template.HTML
	CoverMM     float64 // tinggi area isi cover A4 tegak
	CSS         template.CSS
}

// planView adalah rencana halaman ditambah tinggi area isi.
type planView struct {
	Plan
	ContentH float64
}

// htmlCell adalah satu sel isi. Skip: tertutup sel gabungan di atasnya.
type htmlCell = PageCell

// PageCell adalah satu sel isi halaman. Skip: tertutup sel gabungan di atasnya.
type PageCell struct {
	Text     string
	Rowspan  int
	Skip     bool
	Merged   bool
	Flow     bool
	Mark     string // letak segitiga tanda revisi: beside, below, atau "" tanpa tanda
	HeightMM float64
}

type htmlRow = PageRow

// PageRow adalah satu baris halaman.
type PageRow struct {
	Section  string
	HeightMM float64
	Cells    []htmlCell
}

type htmlPage = PageContent

// PageContent adalah isi satu halaman dan SVG alurnya.
type PageContent struct {
	Rows []htmlRow
	Flow template.HTML
	// Diagram: SVG satu halaman diagram PFD (bagian B); kosong untuk tabel.
	Diagram template.HTML
}

// pagesOf menyusun isi setiap halaman: sel nomor langkah digabung per
// langkah, sel proses per langkah dan proses (seperti CP Tokairika), kolom
// alur dikosongkan karena digambar, dan SVG alur halaman itu.
func pagesOf(sh Sheet, plan Plan) []htmlPage {
	var pages []htmlPage
	if len(plan.Diagram) > 0 {
		for _, d := range plan.Diagram {
			pages = append(pages, htmlPage{Diagram: template.HTML(DiagramSVG(d, plan.DiagramW, plan.DiagramH))})
		}
		return pages
	}
	for _, pg := range plan.Pages {
		page := htmlPage{}
		tops := make([]float64, len(pg.Rows))
		y := 0.0
		for i, r := range pg.Rows {
			tops[i] = y
			y += plan.RowsMM[r]
		}
		same := func(i, j, col int) bool {
			a, b := pg.Rows[i], pg.Rows[j]
			if sh.Ops[a] == "" || sh.Ops[a] != sh.Ops[b] || sh.Rows[a].Cells == nil || sh.Rows[b].Cells == nil {
				return false
			}
			return col == sh.OpColumn || sh.Processes[a] == sh.Processes[b]
		}
		for i, r := range pg.Rows {
			row := sh.Rows[r]
			hr := htmlRow{Section: row.Section, HeightMM: plan.RowsMM[r]}
			if row.Cells == nil {
				hr.Section = row.Section + " "
			}
			for c, text := range row.Cells {
				cell := htmlCell{Text: text, Rowspan: 1, HeightMM: plan.RowsMM[r]}
				if c == sh.FlowColumn {
					cell.Flow, cell.Text = true, ""
				}
				mark := row.marked(c)
				if c == sh.OpColumn || c == sh.ProcessColumn {
					cell.Merged = true
					if i > 0 && same(i-1, i, c) {
						cell.Skip = true
					} else {
						for j := i + 1; j < len(pg.Rows) && same(i, j, c); j++ {
							cell.Rowspan++
							cell.HeightMM += plan.RowsMM[pg.Rows[j]]
							mark = mark || sh.Rows[pg.Rows[j]].marked(c)
						}
					}
				}
				if mark && !cell.Skip && !cell.Flow {
					cell.Mark = markPlace(plan.ColumnsMM[c])
				}
				hr.Cells = append(hr.Cells, cell)
			}
			page.Rows = append(page.Rows, hr)
		}
		if sh.FlowColumn >= 0 {
			page.Flow = template.HTML(FlowSVG(pg, tops, y, plan.ColumnsMM[sh.FlowColumn]))
		}
		pages = append(pages, page)
	}
	return pages
}

// HTML menulis model cetak sebagai halaman HTML siap cetak.
func HTML(sh Sheet) ([]byte, error) {
	v := htmlView{Sheet: sh, ColumnCount: len(sh.Columns), Groups: headGroups(sh.Columns), BoldHeads: boldHeads(sh), PageNoMM: pageNoMM}
	plan := BuildPlan(sh)
	v.Plan = planView{Plan: plan, ContentH: plan.PaperH - sh.Layout.MarginsMM.Top - sh.Layout.MarginsMM.Bottom}
	v.FrameMM = v.Plan.ContentH - pageNoMM - footMM + 1
	if isQCPC(sh) {
		sheets, err := qcpcPageHTML(sh)
		if err != nil {
			return nil, err
		}
		v.Fronts, v.Sheets = frontPageHTML(sh), sheets
	} else {
		v.Pages = pagesOf(sh, plan)
	}
	// Setengah milimeter lebih pendek dari area isi A4 tegak, supaya pembulatan
	// browser tidak menambah halaman kosong.
	_, coverH := paperMM(Layout{Paper: "A4", Orientation: "portrait"})
	v.CoverMM = coverH - sh.Layout.MarginsMM.Top - sh.Layout.MarginsMM.Bottom - 0.5
	v.Head, v.Cover, v.CSS = HeadHTML(sh), CoverHTML(sh), template.CSS(headCSS)
	if isQCPC(sh) {
		v.CSS += template.CSS(qcpcCSS(sh))
	}
	if len(plan.Diagram) > 0 {
		v.Legend = template.HTML(DiagramLegendSVG(plan.DiagramW))
	}
	for i := 0; i < sh.FlowColumn && i < len(plan.ColumnsMM); i++ {
		v.FlowLeftMM += plan.ColumnsMM[i]
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
