package printout

// HTML lembar QCPC (sesi Q2): satu bagian per halaman, dipakai PDF dan
// pratinjau, jadi keduanya selalu sama. Susunannya dari qcpcLayout.

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
)

// Gambar simbol QCPC, dalam kotak 20 x 20. Bentuknya sama dengan mockup yang
// disetujui (docs/rencana/mockup-qcpc.html).
var qcpcSymbolSVG = map[string]string{
	"important_character": `<path d="M10 1.500l2.600 5.700 6.200.7-4.600 4.200 1.300 6.100L10 15.100l-5.500 3.100 1.300-6.100L1.200 7.900l6.200-.7z" fill="#ffe600" stroke="#e00000" stroke-width="1.700"/>`,
	"regulation":          `<path d="M1.500 2.500h17L10 18z" fill="#fff" stroke="#000" stroke-width="1.600"/><text x="10" y="8" font-size="7.500" text-anchor="middle" dominant-baseline="central">R</text>`,
}

// qcpcSymbol menggambar satu simbol; "" bila simbol itu tidak punya gambar.
func qcpcSymbol(key string) template.HTML {
	drawing := qcpcSymbolSVG[key]
	if drawing == "" {
		return ""
	}
	return template.HTML(`<svg class="qc-sy" data-symbol="` + key + `" viewBox="0 0 20 20">` + drawing + `</svg>`)
}

// qcpcMark menggambar segitiga merah tanda revisi bertulisan label.
func qcpcMark(label string) template.HTML {
	return template.HTML(qcpcMarkSVG(label, `class="qc-mk"`))
}

// qcpcMarkSVG menggambar segitiga itu; attrs menentukan letak dan ukurannya.
func qcpcMarkSVG(label, attrs string) string {
	return `<svg ` + attrs + ` viewBox="0 0 20 18"><path d="M10 1L19 17H1z" fill="#fff" stroke="#e00000" stroke-width="1.500"/>` +
		`<text x="10" y="12.500" font-size="8.500" fill="#e00000" text-anchor="middle" dominant-baseline="central">` + template.HTMLEscapeString(label) + `</text></svg>`
}

// qcpcHead adalah satu sel judul kolom.
type qcpcHead struct {
	Text              string
	Colspan, Rowspan  int
	HeightMM          float64
	Wide, Small, Last bool // Wide: huruf renggang (judul grup); Last: tepat di atas isi tabel
}

// heads menyusun judul tiga tingkat: grup, judul kolom, dan INITIAL atau
// REGULAR di bawah FREQUENCY. Kolom tanpa grup setinggi tiga baris.
func (q qcpcSheet) heads() [3][]qcpcHead {
	var out [3][]qcpcHead
	h := q.HeadRows
	for _, g := range q.Groups {
		if g.Title != "" {
			out[0] = append(out[0], qcpcHead{Text: g.Title, Colspan: g.Span(), Rowspan: 1, HeightMM: h[0], Wide: true})
		} else {
			out[0] = append(out[0], qcpcHead{Text: q.Columns[g.First].Label, Colspan: 1, Rowspan: 3, HeightMM: q.TheadMM(), Last: true})
			continue
		}
		for i := g.First; i <= g.Last; i++ {
			c := q.Columns[i]
			if c.Sub == "" {
				out[1] = append(out[1], qcpcHead{Text: c.Label, Colspan: 1, Rowspan: 2, HeightMM: h[1] + h[2], Last: true})
				continue
			}
			if i == g.First || q.Columns[i-1].Sub != c.Sub {
				n := 1
				for i+n <= g.Last && q.Columns[i+n].Sub == c.Sub {
					n++
				}
				out[1] = append(out[1], qcpcHead{Text: c.Sub, Colspan: n, Rowspan: 1, HeightMM: h[1]})
			}
			out[2] = append(out[2], qcpcHead{Text: c.Label, Colspan: 1, Rowspan: 1, HeightMM: h[2], Small: true, Last: true})
		}
	}
	return out
}

// qcpcStageTitle: judul kotak persetujuan menurut tahap slot.
func qcpcStageTitle(stage string) string {
	switch stage {
	case "prepared":
		return "PREPARED"
	case "checked":
		return "CHECKED"
	}
	return "APPROVED"
}

// qcpcView adalah bahan satu halaman untuk template.
type qcpcView struct {
	qcpcSheet
	Page      qcpcPage
	No, Count int
	Heads     [3][]qcpcHead
	RecordPct [5]float64
	SignMM    float64
	MarkText  string
}

func (v qcpcView) Left() []Pair {
	return []Pair{{"CUSTOMER", v.CustomerName}, {"PART NO.", v.Page.PartNo}, {"PART NAME", v.Page.PartName}}
}

// ColumnPct memberi lebar satu kolom dalam persen lebar isi.
func (v qcpcView) ColumnPct(i int) float64 { return v.Columns[i].WidthMM / v.InnerW * 100 }

// Clip memberi tinggi tulisan paling besar di sel setinggi mm.
func (v qcpcView) Clip(mm float64) float64 { return mm - 0.6 }

var qcpcTemplate = template.Must(template.New("qcpc").Funcs(template.FuncMap{
	"mm":     func(v float64) template.CSS { return template.CSS(strconv.FormatFloat(v, 'f', 2, 64) + "mm") },
	"symbol": qcpcSymbol,
	"mark":   qcpcMark,
	"stage":  qcpcStageTitle,
	"stages": func() []string { return qcpcStages },
	"short": func(s string) string {
		if len(s) > 16 {
			return s[:16]
		}
		return s
	},
}).Parse(`<div class="qc" style="font-size:{{.Font}}pt"><div class="qc-o" style="height:{{mm .OuterH}}"><div class="qc-i"><div class="qc-in">
<div class="qc-top" style="height:{{mm .TopMM}}">{{if .Logo}}<span class="qc-logo" role="img" aria-label="logo" style="height:{{mm (.High 10)}};top:{{mm (.High 1)}}"></span>{{end}}
<p class="qc-title" style="top:{{mm (.High 6)}}">{{.Title}}</p>
<table class="qc-b" style="left:0;top:{{mm (.High 14)}};width:{{mm (.Wide 126)}}"><colgroup><col style="width:{{mm (.Wide 38)}}"><col></colgroup>{{range $i, $p := .Left}}<tr style="height:{{mm (index $.BoxRows $i)}}"><td class="qc-l"><div class="qc-c" style="max-height:{{mm ($.Clip (index $.BoxRows $i))}}">{{$p.Label}}</div></td><td><div class="qc-c" style="max-height:{{mm ($.Clip (index $.BoxRows $i))}}">: {{$p.Value}}</div></td></tr>{{end}}</table>
<p class="qc-no" style="left:{{mm (.Wide 158)}};width:{{mm (.Wide 78)}};top:{{mm (.High 22)}};line-height:{{mm (.High 6)}}">NUMBER : {{.Number}}{{.RevisionLabel}}</p>
{{if .Right}}<table class="qc-b" style="right:0;top:{{mm (.High 14)}};width:{{mm (.Wide 136)}}"><colgroup><col style="width:{{mm (.Wide 46)}}"><col></colgroup>{{range $i, $p := .Right}}<tr style="height:{{mm (index $.BoxRows $i)}}"><td class="qc-l"><div class="qc-c" style="max-height:{{mm ($.Clip (index $.BoxRows $i))}}">{{$p.Label}}</div></td><td><div class="qc-c" style="max-height:{{mm ($.Clip (index $.BoxRows $i))}}">: {{$p.Value}}</div></td></tr>{{end}}</table>{{end}}
</div>
{{if .Page.First}}<div class="qc-mid" style="height:{{mm .MidMM}}">
<div class="qc-rr" style="top:{{mm (.High 2)}};width:{{mm (.Wide 176.4)}}"><p style="height:{{mm (index .MidRows 0)}}">REVISION RECORD :</p>
<table class="qc-g"><colgroup>{{range .RecordPct}}<col style="width:{{.}}%">{{end}}</colgroup>{{range $i, $r := .Records}}<tr style="height:{{mm (index $.MidRows ($.Add $i 1))}}"><td>{{$r.Revision}}</td><td>{{$r.Date}}</td><td>{{$r.Items}}</td><td class="qc-s"><div class="qc-c" style="max-height:{{mm ($.Clip (index $.MidRows ($.Add $i 1)))}}">{{$r.Description}}</div></td><td>{{$r.Approval}}</td></tr>{{end}}<tr style="height:{{mm (index .MidRows 5)}}"><th>NO</th><th>DATE</th><th>TOT ITEM</th><th>REASON</th><th>APPROVAL</th></tr></table></div>
<table class="qc-g qc-ap" style="top:{{mm (.High 2)}};width:{{mm (.Wide 199.9)}}"><tr style="height:{{mm (index .MidRows 0)}}"><td colspan="{{len stages}}"><b>{{.ApprovedBy}}</b></td><td colspan="{{len .Signers}}"><b>{{.Supplier}}</b></td></tr>
<tr style="height:{{mm (index .MidRows 1)}}">{{range stages}}<th>{{stage .}}</th>{{end}}{{range .Signers}}<th>{{stage .Stage}}</th>{{end}}</tr>
<tr style="height:{{mm .SignMM}}">{{range stages}}<td></td>{{end}}{{range .Signers}}<td class="qc-sg">{{.Signed}}</td>{{end}}</tr>
<tr style="height:{{mm (index .MidRows 5)}}">{{range stages}}<td></td>{{end}}{{range .Signers}}<td>{{.Name}}</td>{{end}}</tr></table></div>{{end}}
<table class="qc-t"><colgroup>{{range $i, $c := .Columns}}<col style="width:{{$.ColumnPct $i}}%">{{end}}</colgroup>
<thead>{{range $i, $row := .Heads}}<tr style="height:{{mm (index $.HeadRows $i)}}">{{range $row}}<th{{if gt .Colspan 1}} colspan="{{.Colspan}}"{{end}}{{if gt .Rowspan 1}} rowspan="{{.Rowspan}}"{{end}} class="{{if .Wide}}qc-w{{end}}{{if .Small}}qc-x{{end}}{{if .Last}} qc-d{{end}}">{{.Text}}</th>{{end}}</tr>{{end}}</thead>
<tbody>{{range .Page.Rows}}<tr style="height:{{mm .HeightMM}}">{{range $c, $cell := .Cells}}{{if not .Skip}}{{$col := index $.Columns $c}}<td{{if gt .Rows 1}} rowspan="{{.Rows}}"{{end}}{{if $col.Center}} class="qc-m"{{end}}>{{if or .Symbol .Other .Mark}}<div class="qc-pt" style="max-height:{{mm ($.Clip .HeightMM)}}"><span class="qc-tx">{{.Text}}{{if .Other}}<b>{{.Other}}</b>{{end}}</span>{{if .Symbol}}{{symbol .Symbol}}{{end}}{{if .Mark}}{{mark $.MarkText}}{{end}}</div>{{else if .Text}}<div class="qc-c" style="max-height:{{mm ($.Clip .HeightMM)}}">{{.Text}}</div>{{end}}</td>{{end}}{{end}}</tr>{{end}}</tbody></table>
<p class="qc-fn">{{.FormNumber}}</p>
{{if .Legend}}<div class="qc-lg"><span>SYMBOL OF LEGEND :</span>{{range .Legend}}<span>{{symbol .Key}}<i>: {{.Name}}</i></span>{{end}}</div>{{end}}
</div></div></div>
{{if .Watermark}}<div class="wm">{{.Watermark}}</div>{{end}}
<div class="qc-ft"><span>{{.Number}}{{.RevisionLabel}} · <b>{{.Status}}</b>{{if .ReleaseNote}} · {{.ReleaseNote}}{{end}}{{if .ContentHash}} · SHA-256 {{short .ContentHash}}{{end}}</span><span>Page {{.No}} of {{.Count}}</span></div></div>`))

// High dan Wide mengubah ukuran form asli ke lembar ini; Add untuk hitungan
// kecil di template.
func (v qcpcView) High(mm float64) float64 { return mm * v.K }
func (v qcpcView) Wide(mm float64) float64 { return v.wide(mm) }
func (v qcpcView) Add(a, b int) int        { return a + b }

func (v qcpcView) FormNumber() string { return v.Format.FormNumber }
func (v qcpcView) ApprovedBy() string { return v.approvedBy() }
func (v qcpcView) Supplier() string   { return v.supplier() }

// qcpcPageHTML menulis setiap halaman tabel QCPC, tanpa gayanya (qcpcCSS).
// Lembar depannya ditulis frontPageHTML.
func qcpcPageHTML(sh Sheet) ([]template.HTML, error) {
	q := qcpcLayout(sh)
	v := qcpcView{qcpcSheet: q, Count: q.Count(), Heads: q.heads(), RecordPct: qcpcRecordPct,
		SignMM: q.MidRows[2] + q.MidRows[3] + q.MidRows[4], MarkText: qcpcNumber(sh.MarkLabel)}
	var out []template.HTML
	for i, p := range q.Pages {
		v.No, v.Page = len(q.Front)+i+1, p
		var buf bytes.Buffer
		if err := qcpcTemplate.Execute(&buf, v); err != nil {
			return nil, fmt.Errorf("menulis halaman QCPC: %w", err)
		}
		out = append(out, template.HTML(buf.String()))
	}
	return out, nil
}

// qcpcCSS memberi gaya lembar QCPC. Logo ditulis sekali di sini, bukan di
// setiap halaman. Gayanya juga mengalahkan gaya tabel aplikasi (app.css) di
// pratinjau dan gaya tabel form lain di PDF.
func qcpcCSS(sh Sheet) string {
	return fmt.Sprintf(".qc-logo { content: url(%q); }\n", string(pngURL(sh.Logo))) + qcpcStyle + frontStyle
}

const qcpcStyle = `
.qc { position: relative; height: 100%; color: #000; font-family: "Arial Narrow", "Liberation Sans Narrow", Arial, sans-serif; line-height: 1.2; }
.qc * { box-sizing: border-box; }
.qc p { margin: 0; }
.qc .qc-o { border: 2pt solid #000; padding: 1mm; }
.qc .qc-i { border: 0.8pt solid #000; height: 100%; padding: 3mm 5mm; }
.qc .qc-in { position: relative; height: 100%; overflow: hidden; }
.qc .qc-top, .qc .qc-mid { position: relative; }
.qc .qc-logo { position: absolute; left: 0; }
.qc .qc-title { position: absolute; left: 0; right: 0; text-align: center; font: bold 1.79em/1.2 Arial, sans-serif; text-decoration: underline; }
.qc .qc-no { position: absolute; border-bottom: 0.8pt solid #000; font-family: Arial, sans-serif; font-weight: bold; font-size: 1.158em; white-space: nowrap; }
.qc table { border-collapse: collapse; table-layout: fixed; margin: 0; border: none; border-radius: 0; background: none; font-size: 1em; }
.qc table tr td, .qc table tr th { background: none; border: 0.8pt solid #000; border-radius: 0; color: #000; font-weight: normal; font-size: 1em; letter-spacing: normal; line-height: 1.2; overflow: hidden; overflow-wrap: anywhere; padding: 0 1mm; text-align: center; text-transform: none; vertical-align: middle; white-space: pre-wrap; }
.qc .qc-c { overflow: hidden; }
.qc .qc-b { position: absolute; font-size: 1.053em; }
.qc .qc-b tr td { font-weight: bold; text-align: left; padding: 0 1mm; }
.qc .qc-b tr td.qc-l { border-right: none; padding-left: 2mm; }
.qc .qc-b tr td.qc-l + td { border-left: none; }
.qc .qc-rr { position: absolute; left: 0; }
.qc .qc-rr p { font-weight: bold; }
.qc .qc-g { width: 100%; font-size: 0.947em; }
.qc .qc-g tr th, .qc .qc-g tr td b { font-weight: bold; }
.qc .qc-g tr td.qc-s { text-align: left; }
.qc .qc-ap { position: absolute; right: 0; }
.qc .qc-g tr td.qc-sg { font-style: italic; font-size: 0.9em; }
.qc .qc-t { width: 100%; }
.qc .qc-t thead tr th { font-weight: bold; font-size: 0.947em; padding: 0 0.7mm; border: 0.8pt solid #000; }
.qc .qc-t thead tr th.qc-w { letter-spacing: 0.18em; }
.qc .qc-t thead tr th.qc-x { font-size: 0.842em; }
.qc .qc-t thead tr th.qc-d { border-bottom: 2.4pt double #000; }
.qc .qc-t tbody tr td { border-top: 0.6pt dotted #000; border-bottom: 0.6pt dotted #000; padding: 0 1.4mm; text-align: left; }
.qc .qc-t tbody tr:first-child td { border-top: 2.4pt double #000; }
.qc .qc-t tbody tr td.qc-m { text-align: center; }
.qc .qc-t { border-bottom: 0.8pt solid #000; }
.qc .qc-pt { display: flex; align-items: center; justify-content: space-between; gap: 1mm; overflow: hidden; }
.qc .qc-tx { flex: 1; min-width: 0; }
.qc .qc-tx b { display: block; font-weight: bold; }
.qc .qc-sy { width: 5mm; height: 5mm; flex: none; font-family: Arial, sans-serif; }
.qc .qc-mk { width: 5.4mm; height: 4.9mm; flex: none; font-family: Arial, sans-serif; }
.qc .qc-fn { font: 0.842em/5mm Arial, sans-serif; }
.qc .qc-lg { position: absolute; left: 0; bottom: 0; display: flex; gap: 18mm; align-items: center; height: 6mm; font-size: 1.053em; }
.qc .qc-lg span { display: flex; align-items: center; gap: 3mm; }
.qc .qc-lg span:first-child { font-weight: bold; }
.qc .qc-lg i { font-style: normal; }
.qc .qc-ft { display: flex; justify-content: space-between; gap: 6mm; font: 7.5pt/5mm Arial, sans-serif; white-space: nowrap; }
.qc .qc-ft span:first-child { overflow: hidden; text-overflow: ellipsis; }
`
