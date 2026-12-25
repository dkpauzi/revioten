package printout

// Lembar depan QCPC (sesi Q4, D-252): A4 mendatar dengan alur proses, daftar
// part, catatan pengendalian dokumen, dan kotak tanda tangan, menurut bagian 4
// docs/rencana/mockup-qcpc.html. Isinya dari sesi Q3 (document/frontsheet.go).
//
// Lembar dihitung sekali di sini sebagai daftar kotak bertulisan (frontCell)
// dan daftar gambar (frontPart), dalam milimeter dari sudut kiri atas bingkai.
// HTML (qcpcfronthtml.go) dan Excel (xlsxqcpcfront.go) menggambar daftar yang
// sama, jadi keduanya tidak bisa berbeda isi.
//
// Setiap PCB (D-155) punya lembar depan sendiri. Langkah atau part yang tidak
// muat pindah ke lembar depan berikutnya. Semua lembar depan ada di depan
// tabel, supaya nomor halaman PDF dan Excel sama.

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/dkpauzi/revioten/internal/document"
)

// Ukuran lembar depan (mm).
const (
	frontPaperW   = 297.0
	frontPaperH   = 210.0
	frontMarginMM = 5.0
	frontW        = frontPaperW - 2*frontMarginMM // bingkai
	frontH        = 196.0
	frontHeadMM   = 12.0  // logo dan judul
	frontInfoY    = 14.0  // CUSTOMER, PART NO, PART NAME
	frontPanelY   = 27.0  // kedua panel
	frontLeftW    = 158.6 // panel DIAGRAM FLOW PROCESS
	frontTitleMM  = 6.6
	frontHead1MM  = 3.8 // judul kolom daftar part, dua tingkat
	frontHead2MM  = 5.6
	frontNotesW   = 71.0 // CATATAN PENGENDALIAN DOKUMEN
	frontBlockMM  = 3.25 // baris catatan dan tanda tangan
	frontPartRows = 39   // baris daftar part satu lembar
	frontNoteRows = 11   // baris catatan satu lembar
	frontQRMM     = 12.0
	// Tinggi satu baris daftar part: sisa panel dibagi rata.
	frontPartMM = (frontH - frontPanelY - frontTitleMM - frontHead1MM - frontHead2MM - (frontNoteRows+1)*frontBlockMM) / frontPartRows
	// Gambar mulai di bawah judul legenda. Legenda setinggi judul kolom kedua
	// ditambah empat baris part, jadi batasnya jatuh di garis baris Excel.
	frontDrawY    = frontPanelY + frontTitleMM + frontHead1MM
	frontLegendMM = frontHead2MM + 4*frontPartMM
	frontPartFont = 5.8
	frontMarkW    = 3.6 // segitiga tanda revisi di daftar part
	frontMarkH    = 2.7
	colorPartHead = "f79646"
)

// frontPartPct: lebar kolom NO, NOMOR PART, NAMA PART, MATERIAL, IN PLANT, OUT
// PLANT, dan SUPPLIER (%).
var frontPartPct = [7]float64{6, 18, 20, 18, 6.5, 6.5, 25}

// Sisi kotak yang bergaris.
const (
	sideTop = 1 << iota
	sideRight
	sideBottom
	sideLeft
	sideAll = sideTop | sideRight | sideBottom | sideLeft
)

// frontCell adalah satu kotak bertulisan. Tulisannya sudah dibagi per baris.
type frontCell struct {
	X, Y, W, H float64
	Text       string
	Pt         float64 // ukuran huruf
	Bold       bool
	Italic     bool
	Arial      bool // huruf Arial; bawaannya Arial Narrow
	Left       bool // rata kiri; bawaannya rata tengah
	Fill       string
	Sides      int
	Mark       bool // segitiga tanda revisi di kanan tulisan
}

// Jenis gambar.
const (
	drawLine   = "line"
	drawArrow  = "arrow"  // garis berujung panah di (X2, Y2)
	drawSymbol = "symbol" // lambang alur berpusat di (X, Y), sebesar K kali
	drawText   = "text"
	drawMark   = "mark" // segitiga tanda revisi, sudut kiri atasnya (X, Y)
)

// frontPart adalah satu gambar di panel alur, dalam mm dari sudut panelnya.
type frontPart struct {
	Kind         string
	X, Y, X2, Y2 float64
	Symbol       string
	K            float64
	Text         string
	Size         float64 // tinggi huruf (mm)
	Center       bool    // tulisan rata tengah di X; bawaannya mulai di X
}

// frontSheet adalah satu lembar depan siap gambar.
type frontSheet struct {
	Cells   []frontCell
	Drawing []frontPart
	QR      bool // gambar QR di kanan atas
}

// frontStep adalah satu langkah alur lembar depan.
type frontStep struct {
	document.FlowStep
	Mark bool // berubah sejak revisi terbit sebelumnya
}

// frontRow adalah satu part. Cells menurut frontPartPct, sudah dibagi per
// baris; Lines: jumlah barisnya.
type frontRow struct {
	Cells [7]string
	Marks [7]bool
	Lines int
}

// frontBoards memberi kunci bagian per PCB yang punya lembar depan, menurut
// urutan bagian dokumen: yang punya langkah, part, atau baris tabel.
func (q qcpcSheet) frontBoards() []string {
	used := q.boards()
	if len(q.Snapshot.Sections) == 0 {
		return []string{""}
	}
	for _, s := range q.Snapshot.Flow {
		used = append(used, s.SectionKey)
	}
	for _, p := range q.Snapshot.Parts {
		used = append(used, p.SectionKey)
	}
	var out []string
	for _, s := range q.Snapshot.Sections {
		if key := sectionKey(q.SectionKeys, s.ID); slices.Contains(used, key) && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// frontSheets menyusun semua lembar depan.
func (q qcpcSheet) frontSheets() []frontSheet {
	var out []frontSheet
	alone := len(q.Snapshot.Sections) == 0
	base := q.frontBase()
	for _, key := range q.frontBoards() {
		var steps []frontStep
		for _, s := range q.frontSteps() {
			if alone || s.SectionKey == key {
				steps = append(steps, s)
			}
		}
		var parts []frontRow
		for _, p := range q.frontParts() {
			if alone || p.key == key {
				p.row.Cells[0] = strconv.Itoa(len(parts) + 1)
				parts = append(parts, p.row)
			}
		}
		flows, tables := frontFlow(steps), partSheets(parts)
		first := len(out) + 1
		for i := range max(1, len(flows), len(tables)) {
			sheet := frontSheet{Cells: slices.Clone(base), QR: len(q.QRPNG) > 0 && !q.Layout.Cover}
			no, name := q.partOf(key)
			sheet.Cells = append(sheet.Cells, frontInfo(q.CustomerName, no, name)...)
			var table []frontRow
			if i < len(tables) {
				table = tables[i]
			}
			sheet.Cells = append(sheet.Cells, partCells(table)...)
			sheet.Drawing = frontLegend()
			switch {
			case i < len(flows):
				sheet.Drawing = append(sheet.Drawing, flows[i]...)
			case len(flows) > 0:
				// Lembar tambahan untuk daftar part saja.
				sheet.Drawing = append(sheet.Drawing, frontPart{Kind: drawText, X: frontLeftW / 2, Y: frontLegendMM + 8, Size: 3, Center: true,
					Text: fmt.Sprintf("See page %d", first)})
			}
			out = append(out, sheet)
		}
	}
	return out
}

// fitPt mengecilkan huruf sampai tulisan muat satu baris di widthMM, paling
// kecil smallest.
func fitPt(text string, widthMM, pt, smallest float64) float64 {
	if w := narrowMM(text, pt); w > widthMM {
		pt = math.Max(smallest, math.Floor(pt*widthMM/w*10)/10)
	}
	return pt
}

// wrapped membagi tulisan menjadi paling banyak most baris selebar widthMM.
func wrapped(text string, widthMM, pt float64, most int) []string {
	lines := narrowLines(text, widthMM, pt)
	if len(lines) > most {
		lines = lines[:most]
		lines[most-1] += "…"
	}
	return lines
}

// frontBase memberi kotak yang sama di setiap lembar depan.
func (q qcpcSheet) frontBase() []frontCell {
	company := strings.Join(wrapped(q.CompanyName, 24, 7.5, 3), "\n")
	out := []frontCell{
		{X: 0, Y: 0, W: 18, H: frontHeadMM, Sides: sideBottom},
		{X: 18, Y: 0, W: 26, H: frontHeadMM, Text: company, Pt: 7.5, Sides: sideBottom | sideRight},
		{X: 44, Y: 0, W: frontW - 44, H: frontHeadMM, Text: qcpcTitle, Pt: 21, Bold: true, Arial: true, Sides: sideBottom},
		{X: 0, Y: frontPanelY, W: frontLeftW, H: frontTitleMM, Text: "DIAGRAM FLOW PROCESS", Pt: 9, Bold: true, Arial: true, Sides: sideTop | sideRight | sideBottom},
		{X: 0, Y: frontPanelY + frontTitleMM, W: frontLeftW, H: frontHead1MM, Text: "LAMBANG dan SIMBOL FLOW PROCESS", Pt: 6.5, Bold: true, Arial: true, Sides: sideRight | sideBottom},
		{X: 0, Y: frontDrawY, W: frontLeftW, H: frontLegendMM, Sides: sideRight | sideBottom},
		{X: 0, Y: frontDrawY + frontLegendMM, W: frontLeftW, H: frontH - frontDrawY - frontLegendMM, Sides: sideRight},
	}
	out = append(out, q.frontNotes()...)
	return append(out, q.frontSigns()...)
}

// frontInfo menulis CUSTOMER, PART NO, dan PART NAME. Kotaknya melebar bila
// tulisannya panjang, karena ruang di kanannya kosong.
func frontInfo(customer, no, name string) []frontCell {
	const label, row, pt = 20.0, 3.6, 7.5
	values := []string{customer, no, name}
	width := 68.0
	for _, v := range values {
		width = math.Max(width, narrowMM(v, pt)+3)
	}
	width = math.Min(width, frontW-label-frontQRMM-8)
	var out []frontCell
	for i, l := range []string{"CUSTOMER", "PART NO", "PART NAME"} {
		y, sides := frontInfoY+row*float64(i), sideRight|sideBottom
		if i == 0 {
			sides |= sideTop
		}
		out = append(out, frontCell{X: 0, Y: y, W: label, H: row, Text: l, Pt: pt, Bold: true, Left: true, Sides: sides},
			frontCell{X: label, Y: y, W: width, H: row, Text: values[i], Pt: fitPt(values[i], width-2, pt, 4), Left: true, Sides: sides})
	}
	return out
}

// frontNotes menulis catatan pengendalian dokumen: revisi terbaru paling
// bawah, seperti di form. Keterangan panjang memakai lebih dari satu baris;
// bila revisi lama tidak muat, baris pertama menunjuk ke cover internal, yang
// memuat riwayat lengkapnya (D-253).
func (q qcpcSheet) frontNotes() []frontCell {
	const pt, no, date = 6.0, 10.0, 13.0
	top := frontH - (frontNoteRows+1)*frontBlockMM
	out := []frontCell{{X: frontLeftW, Y: top, W: frontNotesW, H: frontBlockMM, Text: "CATATAN PENGENDALIAN DOKUMEN", Pt: 6.5, Bold: true, Arial: true, Sides: sideAll}}
	type note struct {
		no, date string
		lines    []string
	}
	// fit memilih revisi terbaru yang muat di rows baris: catatannya, revisi
	// tertua yang masih ikut, dan baris yang tersisa.
	fit := func(rows int) (notes []note, first, left int) {
		first, left = len(q.History), rows
		for ; first > 0; first-- {
			h := q.History[first-1]
			lines := wrapped(h.Description, frontNotesW-no-date-1.6, pt, 3)
			if len(lines) > left {
				break
			}
			left -= len(lines)
			notes = append(notes, note{qcpcNumber(h.Revision), formDate(h.Date), lines})
		}
		slices.Reverse(notes)
		return notes, first, left
	}
	notes, first, left := fit(frontNoteRows)
	if first > 0 {
		notes, first, left = fit(frontNoteRows - 1)
		which := "Revision " + qcpcNumber(q.History[0].Revision)
		if first > 1 {
			which = "Revisions " + qcpcNumber(q.History[0].Revision) + " to " + qcpcNumber(q.History[first-1].Revision)
		}
		notes = slices.Insert(notes, 0, note{lines: wrapped(which+": see the internal cover", frontNotesW-no-date-1.6, pt, 1)})
	}
	for range left {
		notes = append(notes, note{lines: []string{""}})
	}
	y := top + frontBlockMM
	for _, n := range notes {
		h := frontBlockMM * float64(len(n.lines))
		out = append(out,
			frontCell{X: frontLeftW, Y: y, W: no, H: h, Text: n.no, Pt: pt, Sides: sideAll},
			frontCell{X: frontLeftW + no, Y: y, W: date, H: h, Text: n.date, Pt: fitPt(n.date, date-1, pt, 4), Sides: sideAll},
			frontCell{X: frontLeftW + no + date, Y: y, W: frontNotesW - no - date, H: h, Text: strings.Join(n.lines, "\n"), Pt: pt, Left: true, Sides: sideAll})
		y += h
	}
	return out
}

// frontStage: judul kotak tanda tangan menurut tahap slot, seperti di form.
func frontStage(stage string) string {
	switch stage {
	case "prepared":
		return "Dibuat"
	case "checked":
		return "Diperiksa"
	}
	return "Disetujui"
}

// frontSigns menulis kotak SUPPLIER, dibagi rata menurut jumlah penanda tangan
// rute, dan kotak customer yang dibiarkan kosong.
func (q qcpcSheet) frontSigns() []frontCell {
	const pt = 6.5
	x0, w := frontLeftW+frontNotesW, frontW-frontLeftW-frontNotesW
	y := frontH - (frontNoteRows+1)*frontBlockMM
	var out []frontCell
	// add menulis satu baris kotak setinggi rows baris.
	add := func(rows int, bold bool, texts ...string) {
		h, each := frontBlockMM*float64(rows), w/float64(len(texts))
		for i, t := range texts {
			size, text := fitPt(t, each-0.8, pt, 5), t
			if rows == 1 && narrowMM(t, size) > each-0.8 {
				text = wrapped(t, each-0.8, size, 1)[0]
			} else if rows > 1 {
				size, text = pt-0.5, strings.Join(wrapped(t, each-0.8, pt-0.5, rows), "\n")
			}
			out = append(out, frontCell{X: x0 + each*float64(i), Y: y, W: each, H: h, Text: text, Pt: size, Bold: bold, Arial: bold, Italic: rows > 1, Sides: sideAll})
		}
		y += h
	}
	slots := q.Slots
	if len(slots) == 0 {
		slots = []Slot{{Stage: "prepared"}, {Stage: "checked"}, {Stage: "approved"}}
	}
	var signed, stages, names, titles []string
	for _, s := range slots {
		signed, stages = append(signed, s.Signed), append(stages, frontStage(s.Stage))
		names, titles = append(names, s.Name()), append(titles, s.Title)
	}
	add(1, true, "SUPPLIER")
	add(3, false, signed...)
	add(1, false, stages...)
	add(1, false, names...)
	add(1, false, titles...)
	add(1, true, q.CustomerName)
	add(3, false, "", "")
	add(1, false, frontStage("checked"), frontStage("approved"))
	return out
}

// keyedRow adalah satu part dengan bagian per PCB-nya.
type keyedRow struct {
	key string
	row frontRow
}

// frontParts menyiapkan daftar part dan menandai yang berubah sejak revisi
// sebelumnya. Part dicocokkan lewat bagian dan nomornya; part baru ditandai
// sekali, di nomornya.
func (q qcpcSheet) frontParts() []keyedRow {
	id := func(p document.FrontPart) string {
		if p.Number == "" {
			return p.SectionKey + "\x00\x00" + p.Name
		}
		return p.SectionKey + "\x00" + p.Number
	}
	texts := func(p document.FrontPart) [7]string {
		out := [7]string{"", p.Number, p.Name, p.Material, "", "", p.Supplier}
		switch p.Sourcing {
		case document.SourcingIn:
			out[4] = "O"
		case document.SourcingOut:
			out[5] = "O"
		}
		return out
	}
	compare := q.Layout.RevisionMarks && q.Previous != nil
	// Nomor yang sama bisa muncul lebih dari sekali; dicocokkan menurut urutan.
	before := map[string][][7]string{}
	if compare {
		for _, p := range q.Previous.Parts {
			before[id(p)] = append(before[id(p)], texts(p))
		}
	}
	var out []keyedRow
	for _, p := range q.Snapshot.Parts {
		r := frontRow{Cells: texts(p), Lines: 1}
		if compare {
			old := before[id(p)]
			if len(old) == 0 {
				r.Marks[1] = true
			} else {
				before[id(p)] = old[1:]
				for c := range r.Cells {
					r.Marks[c] = r.Cells[c] != old[0][c]
				}
			}
		}
		for c, text := range r.Cells {
			width := frontPartPct[c]/100*(frontW-frontLeftW) - 1.6
			if r.Marks[c] {
				width -= frontMarkW + 0.4
			}
			lines := wrapped(text, width, frontPartFont, 4)
			r.Cells[c], r.Lines = strings.Join(lines, "\n"), max(r.Lines, len(lines))
		}
		out = append(out, keyedRow{p.SectionKey, r})
	}
	return out
}

// partSheets membagi daftar part ke lembar berisi frontPartRows baris.
func partSheets(parts []frontRow) [][]frontRow {
	var out [][]frontRow
	left := 0
	for _, p := range parts {
		if left < p.Lines {
			out, left = append(out, nil), frontPartRows
		}
		out[len(out)-1] = append(out[len(out)-1], p)
		left -= p.Lines
	}
	return out
}

// partCells menulis panel IDENTIFIKASI INPUT PROSES: judul, dua tingkat judul
// kolom, dan daftar part yang diisi baris kosong sampai bawah.
func partCells(parts []frontRow) []frontCell {
	width := frontW - frontLeftW
	var x [8]float64
	x[0] = frontLeftW
	for i, p := range frontPartPct {
		x[i+1] = x[i] + p/100*width
	}
	y := frontPanelY
	out := []frontCell{{X: frontLeftW, Y: y, W: width, H: frontTitleMM, Text: "IDENTIFIKASI INPUT PROSES", Pt: 9, Bold: true, Arial: true, Sides: sideTop | sideBottom}}
	y += frontTitleMM
	head := func(from, to int, top, h float64, text, fill string) {
		pt := 6.0
		if h == frontHead2MM {
			pt = 5.6
		}
		out = append(out, frontCell{X: x[from], Y: top, W: x[to] - x[from], H: h, Text: text, Pt: pt, Bold: true, Fill: fill, Sides: sideAll})
	}
	head(0, 1, y, frontHead1MM+frontHead2MM, "NO", "")
	head(1, 4, y, frontHead1MM, "PART LIST", colorPartHead)
	head(4, 6, y, frontHead1MM, "SOURCING", colorPartHead)
	head(6, 7, y, frontHead1MM+frontHead2MM, "SUPPLIER", colorPartHead)
	y += frontHead1MM
	for i, l := range []string{"NOMOR PART", "NAMA PART", "MATERIAL\n(Base on Dwg)", "IN\nPLANT", "OUT\nPLANT"} {
		head(i+1, i+2, y, frontHead2MM, l, colorPartHead)
	}
	y += frontHead2MM
	left := frontPartRows
	for _, p := range parts {
		left -= p.Lines
	}
	for range left {
		parts = append(slices.Clip(parts), frontRow{Lines: 1})
	}
	for _, p := range parts {
		h := frontPartMM * float64(p.Lines)
		for c := range p.Cells {
			out = append(out, frontCell{X: x[c], Y: y, W: x[c+1] - x[c], H: h, Text: p.Cells[c], Pt: frontPartFont, Left: c != 0 && c != 4 && c != 5, Sides: sideAll, Mark: p.Marks[c]})
		}
		y += h
	}
	return out
}
