package printout

// Kepala lembar dan cover seperti dokumen Tokairika TR-020 (bagian C, E-144):
//
//   - CP (SC-TR-020-04): logo dan nama perusahaan, judul CONTROL PLAN, tabel
//     persetujuan Department / Name / Signature / Date di kanan; Control Plan
//     No., Product, Core Team di kiri; nomor dan nama part besar di tengah;
//     Remark, Customer Name, dan Rev. Description di bawah.
//   - PFMEA (SF-TR-020-03): nama customer besar, judul tiga baris, lalu Part
//     Name, Part No., Model, Process, Process Responsibility, Key Date,
//     Revision, FMEA NO., Prepared by, Core Team, dan Remark.
//   - PFD (SH-TR-020-02): DOC. NO, judul "Process Flow Chart for <model>
//     Unit", lalu CUSTOMER, MODEL, PART NAME, PART NUMBER, PROCESS LINE.
//   - Cover ketiganya, selalu A4 tegak (D-241): bingkai yang memenuhi halaman,
//     logo, "<jenis> No :" di kotak kanan atas, judul, isian customer sampai
//     Process or Line, Document Revision History, pita INHOUSE APPROVAL
//     (Prepared by, Checked by, Approved by dengan nama dan jabatan), pita
//     CUSTOMER APPROVAL, dan nama customer.
//
// HTML kepala dipakai PDF dan pratinjau (head_html), jadi keduanya sama.
// Excel menulis susunan yang sama dengan sel gabungan (xlsxhead.go).

import (
	"bytes"
	"encoding/base64"
	"html/template"
	"math"
	"strings"
	"time"
)

// formFont: huruf form asli. Server atau komputer tanpa huruf ini memakai
// Arial, yang lebih lebar.
const formFont = "Arial Narrow"

// coverHistoryRows: tabel riwayat di cover paling sedikit sepanjang ini.
const coverHistoryRows = 10

// formDate menulis tanggal seperti di form, "23-Oct-26". Teks yang bukan
// tanggal, misalnya dari tabel riwayat dokumen lama, dibiarkan.
func formDate(s string) string {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return d.Format("02-Jan-06")
}

// coverHistory memberi baris tabel riwayat di cover: tanggal bentuk form, dan
// baris kosong yang tetap bernomor sampai coverHistoryRows.
func coverHistory(sh Sheet) []HistoryRow {
	var out []HistoryRow
	for _, h := range sh.History {
		h.Date = formDate(h.Date)
		out = append(out, h)
	}
	for len(out) < coverHistoryRows {
		out = append(out, HistoryRow{No: len(out) + 1})
	}
	return out
}

// FormHead adalah isian kepala lembar dan cover.
type FormHead struct {
	Kind           string // pfd, pfmea, cp
	Company        string
	Customer       string
	Models         string
	PartNames      string
	PartNumbers    string
	ProcessLine    string
	CoreTeam       string
	Remark         string
	Responsibility string
	KeyDate        string
	Revision       string // tanpa tanda hubung, misalnya 04
	PreparedBy     string // nama di slot Prepared
}

// formHead menyusun isian kepala dari bahan cetakan. Field header dibaca
// lewat key tetapnya (migrasi 00056), bukan labelnya.
func formHead(sh Sheet) FormHead {
	h := FormHead{
		Kind: sh.Snapshot.DocumentType, Company: sh.CompanyName, Customer: sh.CustomerName,
		Models: strings.Join(sh.Snapshot.Models, ", "), PartNumbers: strings.Join(sh.Snapshot.PartNumbers, ", "),
		Revision: strings.TrimPrefix(sh.RevisionLabel, "-"),
	}
	var names []string
	for _, n := range sh.Snapshot.PartNames {
		if n != "" {
			names = append(names, n)
		}
	}
	h.PartNames = strings.Join(names, ", ")
	for _, f := range sh.Format.Fields {
		if f.Area != "header" || f.Key == "" {
			continue
		}
		v := text(sh.Snapshot.Header[f.ID])
		switch f.Key {
		case "process_line":
			h.ProcessLine = v
		case "core_team":
			h.CoreTeam = v
		case "remark":
			h.Remark = v
		case "process_responsibility":
			h.Responsibility = v
		case "key_date":
			h.KeyDate = v
		}
	}
	for _, s := range sh.Slots {
		if s.Stage == "prepared" {
			h.PreparedBy = s.Name()
		}
	}
	return h
}

// coverTitles: judul cover dan label nomor per jenis dokumen.
var coverTitles = map[string][2]string{
	"cp":    {"Process Control Plan (PCP)", "PCP No :"},
	"pfmea": {"Process Failure Mode and Effects Analysis (P-FMEA)", "PFMEA No :"},
	"pfd":   {"Process Flow Diagram (PFD)", "PFD No :"},
}

// stageLabel: judul kolom slot di INHOUSE APPROVAL.
func stageLabel(stage string) string {
	switch stage {
	case "prepared":
		return "Prepared by"
	case "checked":
		return "Checked by"
	}
	return "Approved by"
}

// department: isi kolom Department di tabel persetujuan kepala CP.
func department(s Slot) string {
	switch s.Stage {
	case "prepared":
		return "Prepared by"
	case "checked":
		return "Checked by"
	}
	return s.Title
}

// cpSlotRows: jumlah baris tabel persetujuan kepala CP.
func cpSlotRows(sh Sheet) int { return max(5, len(sh.Slots)) }

// Kepala PFD: nomor dokumen dan judul setinggi pfdTitleMM, lalu lima isian
// setinggi pfdRowMM, seperti SH-TR-020-02.
const (
	pfdTitleMM = 14.4
	pfdRowMM   = 4.2
)

// headMM memberi tinggi kepala lembar menurut jenis dokumen.
func headMM(sh Sheet) float64 {
	switch sh.Snapshot.DocumentType {
	case "cp":
		return 12 + 5*float64(cpSlotRows(sh)) + 10
	case "pfmea":
		return 16 + 6*5 + 2
	case "pfd":
		return pfdTitleMM + 5*pfdRowMM + 3.6
	}
	h := 9 + math.Ceil(float64(len(sh.Header))/3)*6
	if len(sh.Slots) > 0 {
		h += 20
	}
	return h
}

// headSlot adalah satu baris tabel persetujuan kepala CP.
type headSlot struct {
	Department, Name, Signature, Date string
}

type headView struct {
	FormHead
	Number    string
	Title     string
	CoverNo   string
	Logo      template.URL
	Slots     []headSlot // CP: dari atas (penyetuju terakhir) ke bawah (Prepared)
	CoreSpan  int
	Cover     []Slot
	History   []HistoryRow
	QR        template.URL
	VerifyURL string
	Release   string
}

func pngURL(b []byte) template.URL {
	if len(b) == 0 {
		return ""
	}
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(b))
}

func newHeadView(sh Sheet) headView {
	v := headView{FormHead: formHead(sh), Number: sh.Number, Logo: pngURL(sh.Logo), Cover: sh.Slots, History: coverHistory(sh),
		QR: pngURL(sh.QRPNG), VerifyURL: sh.VerifyURL, Release: sh.ReleaseNote}
	t := coverTitles[sh.Snapshot.DocumentType]
	v.Title, v.CoverNo = t[0], t[1]
	if v.Title == "" {
		v.Title = sh.Title
	}
	n := cpSlotRows(sh)
	v.CoreSpan = n - 2
	v.Slots = make([]headSlot, n)
	for i := range sh.Slots {
		s := sh.Slots[len(sh.Slots)-1-i]
		row := headSlot{Department: department(s), Name: s.Name(), Signature: s.Signed}
		if sh.Layout.Cover {
			row.Signature, row.Date = "Refer approval sheet", "Refer approval sheet"
		}
		v.Slots[i] = row
	}
	return v
}

var headTemplates = template.Must(template.New("heads").Funcs(template.FuncMap{"stage": stageLabel}).Parse(`
{{define "cp"}}<table class="fh fh-cp">
<colgroup><col style="width:11%"><col style="width:20%"><col style="width:33%"><col style="width:10%"><col style="width:14%"><col style="width:6%"><col style="width:6%"></colgroup>
<tr style="height:6mm"><td colspan="2" rowspan="2" class="company">{{if .Logo}}<img src="{{.Logo}}" alt="logo">{{end}}<span>{{.Company}}</span></td><td rowspan="2" class="ftitle">CONTROL PLAN</td><th rowspan="2">Department</th><th rowspan="2">Name</th><th colspan="2">Signature</th></tr>
<tr style="height:6mm"><th>Date</th><th>Signature</th></tr>
{{range $i, $s := .Slots}}<tr style="height:5mm">
{{if eq $i 0}}<td class="l">Control Plan No.</td><td>{{$.Number}}</td><td rowspan="{{len $.Slots}}" class="big">{{$.PartNumbers}} {{$.PartNames}}</td>
{{else if eq $i 1}}<td class="l">Product</td><td>{{$.PartNames}}</td>
{{else if eq $i 2}}<td class="l" rowspan="{{$.CoreSpan}}">Core Team</td><td rowspan="{{$.CoreSpan}}" class="core">{{$.CoreTeam}}</td>{{end}}
<td class="l">{{$s.Department}}</td><td>{{$s.Name}}</td><td class="small">{{$s.Date}}</td><td class="small">{{$s.Signature}}</td></tr>
{{end}}<tr style="height:5mm"><td class="l">Customer Name</td><td>{{.Customer}}</td><td rowspan="2" class="remark"><b>Remark :</b> {{.Remark}}</td><td colspan="4" class="nob"></td></tr>
<tr style="height:5mm"><td class="l">Rev. Description</td><td>{{.Revision}}</td><td colspan="4" class="nob"></td></tr>
</table>{{end}}
{{define "pfmea"}}<table class="fh fh-pfmea plain">
<colgroup><col style="width:12%"><col style="width:22%"><col style="width:16%"><col style="width:20%"><col style="width:12%"><col style="width:18%"></colgroup>
<tr style="height:16mm"><td colspan="2" class="cust">{{.Customer}}</td><td colspan="3" class="ftitle3">POTENTIAL<br>PROCESS FAILURE MODE AND EFFECTS ANALYSIS<br>( PROCESS FMEA )</td><td></td></tr>
<tr style="height:5mm"><td>Part Name</td><td>{{.PartNames}}</td><td>Process Responsibility</td><td>{{.Responsibility}}</td><td>FMEA NO.</td><td>{{.Number}}</td></tr>
<tr style="height:5mm"><td>Part No.</td><td>{{.PartNumbers}}</td><td>Key Date</td><td>{{.KeyDate}}</td><td>Prepared by :</td><td>{{.PreparedBy}}</td></tr>
<tr style="height:5mm"><td>Model</td><td>{{.Models}}</td><td>Revision</td><td>{{.Revision}}</td><td></td><td></td></tr>
<tr style="height:5mm"><td>Process</td><td colspan="5">{{.ProcessLine}}</td></tr>
<tr style="height:5mm"><td>Core Team</td><td colspan="5">: {{.CoreTeam}}</td></tr>
<tr style="height:5mm"><td>Remark</td><td colspan="5">: {{.Remark}}</td></tr>
</table>{{end}}
{{define "pfd"}}<div class="fp"><div class="fp-no"><span>DOC. NO</span><span>{{.Number}}</span></div>
<div class="fp-title">Process Flow Chart for {{.Models}} Unit</div>
<table class="fp-id"><colgroup><col style="width:26%"><col></colgroup>
<tr><td class="fp-l">CUSTOMER</td><td>{{.Customer}}</td></tr>
<tr><td class="fp-l">MODEL</td><td>{{.Models}}</td></tr>
<tr><td class="fp-l">PART NAME</td><td>{{.PartNames}}</td></tr>
<tr><td class="fp-l">PART NUMBER</td><td>{{.PartNumbers}}</td></tr>
<tr><td class="fp-l">PROCESS LINE</td><td>{{.ProcessLine}}</td></tr>
</table></div>{{end}}
{{define "cover"}}<div class="cv"><div class="cv-frame">
<div class="cv-top">{{if .Logo}}<img class="cv-logo" src="{{.Logo}}" alt="logo">{{end}}<div class="cv-no"><span>{{.CoverNo}}</span><span>{{.Number}}</span></div></div>
<h1 class="cv-title">{{.Title}}</h1>
<div class="cv-id"><table class="cv-fields">
<tr><td class="cv-l">Customer</td><td class="cv-c">:</td><td>{{.Customer}}</td></tr>
<tr><td class="cv-l">Model Name</td><td class="cv-c">:</td><td>{{.Models}}</td></tr>
<tr><td class="cv-l">Part Name</td><td class="cv-c">:</td><td>{{.PartNames}}</td></tr>
<tr><td class="cv-l">Part Number</td><td class="cv-c">:</td><td>{{.PartNumbers}}</td></tr>
<tr><td class="cv-l">Process or Line</td><td class="cv-c">:</td><td>{{.ProcessLine}}</td></tr>
</table>{{if .QR}}<div class="cv-qr"><img alt="QR" src="{{.QR}}">{{.VerifyURL}}</div>{{end}}</div>
<p class="cv-h">Document Revision History</p>
<table class="cv-grid"><colgroup><col style="width:5%"><col style="width:15%"><col style="width:10%"><col></colgroup>
<tr><th>No</th><th>Date</th><th>Revision</th><th>Description of Change</th></tr>
{{range .History}}<tr><td class="cv-n">{{.No}}</td><td>{{.Date}}</td><td>{{.Revision}}</td><td class="cv-desc">{{.Description}}</td></tr>{{end}}
</table>
<p class="cv-band cv-in"><u>INHOUSE APPROVAL</u></p>
<div class="cv-sign">{{range .Cover}}<div><b>{{.Stage | stage}}</b><i>{{.Signed}}</i><span>{{.Name}}</span><b>{{.Title}}</b></div>{{end}}</div>
<p class="cv-band">CUSTOMER APPROVAL</p>
<div class="cv-box"></div>
<p class="cv-customer">{{.Customer}}</p>
{{if .Release}}<p class="cv-release">{{.Release}}</p>{{end}}
</div></div>{{end}}
`))

// HeadHTML menulis kepala lembar satu cetakan. Jenis lain memakai kepala
// umum di template halaman (string kosong).
func HeadHTML(sh Sheet) template.HTML {
	kind := sh.Snapshot.DocumentType
	if _, ok := coverTitles[kind]; !ok || isQCPC(sh) {
		return ""
	}
	var buf bytes.Buffer
	if err := headTemplates.ExecuteTemplate(&buf, kind, newHeadView(sh)); err != nil {
		return ""
	}
	return template.HTML(buf.String())
}

// CoverHTML menulis cover satu cetakan.
func CoverHTML(sh Sheet) template.HTML {
	var buf bytes.Buffer
	if err := headTemplates.ExecuteTemplate(&buf, "cover", newHeadView(sh)); err != nil {
		return ""
	}
	return template.HTML(buf.String())
}

// headCSS: gaya kepala dan cover, dipakai PDF dan pratinjau.
const headCSS = `
.fh { width: 100%; border-collapse: collapse; table-layout: fixed; font-size: 1.08em; }
.fh td, .fh th { border: 0.5pt solid #000; padding: 0 2pt; vertical-align: middle; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; background: none; color: #000; font-size: 1em; font-weight: normal; text-align: left; }
.fh th { text-align: center; font-weight: bold; }
.fh .l { font-weight: bold; }
.fh .company { white-space: nowrap; font-weight: bold; font-size: 1.6em; text-align: right; }
.fh .company img { height: 9mm; vertical-align: middle; float: left; }
.fh .company span { line-height: 11mm; }
.fh .ftitle { text-align: center; font-weight: bold; font-size: 2em; }
.fh .big { text-align: center; font-weight: bold; font-size: 2.2em; white-space: normal; }
.fh .core, .fh .remark { white-space: normal; vertical-align: top; }
.fh .small { font-size: 0.8em; text-align: center; }
.fh .nob { border: none; }
.fh.plain td { border: none; }
.fh .cust { font-family: Arial, sans-serif; color: #44546a; font-weight: bold; font-size: 2em; vertical-align: top; white-space: normal; }
.fh .ftitle3 { text-align: center; font-weight: bold; font-size: 1.5em; white-space: normal; }
.fh-pfmea td { padding: 0 1mm; }
.fh-pfmea tr:nth-child(n+2) td:nth-child(even) { border-bottom: 0.7pt solid #000; }
.fh-pfmea tr:nth-child(4) td:nth-child(6) { border-bottom: none; }
.fp { position: relative; height: 100%; }
.fp-no { position: absolute; right: 1.2mm; top: 0.9mm; display: flex; border: 0.7pt solid #000; font-size: 8.5pt; line-height: 4.6mm; white-space: nowrap; }
.fp-no span { padding: 0 1.6mm; }
.fp-no span + span { border-left: 0.7pt solid #000; }
.fp-title { position: absolute; top: 6mm; left: 2mm; right: 2mm; text-align: center; font-weight: bold; font-size: 17pt; line-height: 7.5mm; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.fp-id { position: absolute; top: 14.4mm; left: 0; width: 52%; border-collapse: collapse; table-layout: fixed; font-size: 9pt; line-height: 1; }
.fp-id td { border: 0.7pt solid #000; height: 4.2mm; padding: 0 1mm; background: none; text-align: left; vertical-align: middle; font-weight: normal; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.fp-id td.fp-l { font-weight: bold; }
.rv { float: left; width: 6.4mm; height: 4.8mm; margin: 0 0.6mm 0 0; }
.rn { display: block; width: 5.4mm; height: 4.05mm; margin: 0.3mm 0 0 -0.4mm; }
.cv { font-family: "Arial Narrow", "Liberation Sans Narrow", Arial, sans-serif; font-size: 10pt; display: flex; }
.cv p { margin: 0; }
.cv-frame { flex: 1; min-width: 0; border: 1.6pt solid #000; display: flex; flex-direction: column; }
.cv-top { position: relative; flex: none; height: 14mm; margin: 0 0.6mm; border-bottom: 1.8pt solid #000; }
.cv-logo { position: absolute; left: 2mm; top: 1.6mm; height: 10.4mm; }
.cv-no { position: absolute; right: -0.6mm; top: 0; min-width: 44mm; height: 5mm; display: flex; gap: 2.5mm; padding: 0 2mm 0 2.5mm; border-left: 1.2pt solid #000; border-bottom: 1.2pt solid #000; font-style: italic; font-weight: bold; line-height: 4.4mm; white-space: nowrap; }
.cv-title { font-size: 20pt; line-height: 1.2; text-align: center; text-decoration: underline; text-underline-offset: 1mm; margin: 5mm 0 5.5mm; }
.cv-id { position: relative; }
.cv-fields { width: 73%; margin: 0 0 0 13.5%; border-collapse: collapse; table-layout: fixed; font-size: 14pt; font-weight: bold; line-height: 1; }
.cv-fields td { border: none; border-bottom: 1.1pt solid #000; height: 6.4mm; padding: 0 1mm; vertical-align: middle; }
.cv-fields .cv-l { width: 47mm; }
.cv-fields .cv-c { width: 6mm; }
.cv-qr { position: absolute; right: 1.5mm; top: 0; width: 22mm; text-align: center; font-size: 4.5pt; line-height: 1.1; overflow-wrap: anywhere; }
.cv-qr img { display: block; width: 20mm; margin: 0 auto; }
.cv .cv-h { margin: 8mm 0 1mm; text-align: center; font-size: 10.5pt; font-style: italic; font-weight: bold; }
.cv-grid { width: 92%; margin: 0 auto; border-collapse: collapse; table-layout: fixed; border: 1.4pt solid #000; line-height: 1.2; }
.cv-grid td, .cv-grid th { border: 0.9pt solid #000; border-left-width: 1.2pt; border-right-width: 1.2pt; height: 6.4mm; padding: 0.4mm 1mm; background: none; text-align: center; vertical-align: middle; font-weight: normal; }
.cv-grid td.cv-desc { text-align: left; white-space: pre-wrap; }
.cv .cv-band { flex: none; background: #d9d9d9; text-align: center; font-weight: bold; font-size: 13pt; line-height: 6.6mm; height: 6.6mm; }
.cv .cv-in { margin-top: 7mm; }
.cv-sign { flex: none; display: flex; width: 94%; min-height: 42mm; margin: 0 auto 6mm; text-align: center; }
.cv-sign > div { flex: 1 1 0; min-width: 0; display: flex; flex-direction: column; align-items: center; }
.cv-sign b { font-size: 12pt; line-height: 6.4mm; }
.cv-sign i { height: 19mm; display: flex; align-items: flex-end; padding-bottom: 1mm; font-size: 8pt; }
.cv-sign span { width: 80%; min-height: 5.6mm; border-bottom: 0.9pt solid #000; line-height: 5.6mm; }
.cv-sign b:last-child { margin-top: 4mm; line-height: 1.2; }
.cv-box { flex: 1 0 20mm; }
.cv .cv-customer { width: 92%; margin: 0 auto; border-top: 1.2pt solid #000; text-align: center; font-style: italic; font-weight: bold; line-height: 6mm; }
.cv .cv-release { text-align: center; font-size: 7.5pt; line-height: 4mm; }
`
