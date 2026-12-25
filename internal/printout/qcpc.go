package printout

// Lembar tabel QCPC (sesi Q2, D-247 sampai D-249): Quality Control Process
// Chart bentuk F-PIK-QA-022. Susunannya dihitung sekali di sini, dalam
// milimeter, lalu ditulis sebagai HTML untuk PDF dan pratinjau (qcpchtml.go)
// dan sebagai Excel (xlsxqcpc.go).
//
// Lembar depannya ada di qcpcfront.go. Halaman tabel pertama memuat REVISION RECORD dan kotak persetujuan. Kepala atas,
// judul kolom, nomor form, dan legenda ada di setiap halaman. Setiap PCB
// (D-155) mulai di halaman baru dengan nomor dan nama part-nya, dan halaman
// terakhirnya diisi baris kosong sampai bawah.

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/template"
)

// isQCPC melaporkan apakah lembar ini dicetak sebagai QCPC.
func isQCPC(sh Sheet) bool { return sh.Format.PrintForm == template.PrintQCPC }

// qcpcTitle: judul lembar QCPC.
const qcpcTitle = "QUALITY CONTROL PROCESS CHART"

// qcpcFontPt: ukuran huruf isi di form asli. Ukuran tegak lembar ikut membesar
// atau mengecil bila huruf layout diganti.
const qcpcFontPt = 9.5

// Ukuran lembar (mm) pada huruf 9,5 pt dan A3 mendatar bermargin 7 mm.
const (
	qcpcOuterPt   = 2.0 // tebal bingkai luar
	qcpcInnerPt   = 0.8 // tebal bingkai dalam
	qcpcGapMM     = 1.0 // jarak antara kedua bingkai
	qcpcPadXMM    = 5.0 // jarak bingkai dalam ke isi, kiri dan kanan
	qcpcPadYMM    = 3.0 // jarak bingkai dalam ke isi, atas dan bawah
	qcpcFootMM    = 6.0 // kaki halaman di bawah bingkai luar
	qcpcRefW      = 392.0
	qcpcBoxTopMM  = 14.0 // logo dan judul di atas kedua kotak kepala
	qcpcBoxRowMM  = 5.6
	qcpcTopGapMM  = 2.2
	qcpcMidRowMM  = 5.4
	qcpcMidTopMM  = 2.0
	qcpcMidEndMM  = 4.0
	qcpcRowMM     = 9.0 // baris isi paling pendek, dan tinggi baris kosong
	qcpcFormNoMM  = 5.0
	qcpcLegendMM  = 6.0
	qcpcLegendGap = 3.0
	qcpcSymbolMM  = 6.0   // ruang simbol di samping tulisan
	qcpcMarkMM    = 6.4   // ruang segitiga tanda revisi di samping tulisan
	qcpcMaxRowMM  = 144.0 // baris Excel paling tinggi 409 pt
	qcpcRecords   = 4     // jumlah revisi di REVISION RECORD
	qcpcMaxLines  = 6     // isian kepala paling banyak sekian baris
	qcpcCellPadMM = 2.8   // jarak tulisan ke garis sel, kiri ditambah kanan
)

// Letak mendatar blok kepala, sebagai bagian dari lebar isi 392 mm.
const (
	qcpcLeftW    = 126.0 // kotak kiri: CUSTOMER, PART NO., PART NAME
	qcpcLeftLbl  = 38.0
	qcpcNumberX  = 158.0
	qcpcNumberW  = 78.0
	qcpcRightW   = 136.0 // kotak kanan: isian header format
	qcpcRightLbl = 46.0
	qcpcRecordW  = 176.4 // REVISION RECORD
	qcpcApproveW = 199.9 // kotak persetujuan, rata kanan
)

// qcpcRecordPct: lebar kolom NO, DATE, TOT ITEM, REASON, dan APPROVAL (%).
var qcpcRecordPct = [5]float64{5, 16, 16, 45, 18}

// qcpcWidths: lebar bawaan kolom QCPC dalam persen lebar isi. Kolom simbol
// tidak dihitung, karena simbolnya digambar di kolom POINT.
var qcpcWidths = map[string]float64{
	"machine_tool": 8.62, "relevant_document": 8.74, "control_point": 12, "specification_tolerance": 12.82,
	"evaluation_technique": 8.28, "initial_frequency": 5.65, "sample_frequency": 5.24, "data_record": 6.53,
	"reaction_plan": 8.86, "row_remarks": 8.51,
}

// qcpcWidth memberi lebar bawaan satu kolom QCPC. Kolom yang ditambah sendiri
// di Format templates mendapat lebar yang sebanding.
func qcpcWidth(f template.Field) float64 {
	if w := qcpcWidths[f.Key]; w != 0 {
		return w
	}
	switch f.Kind {
	case template.KindOperationNumber:
		return 2.21
	case template.KindProcess:
		return 12.53
	}
	return defaultWidth(f) * 6
}

// qcpcJoined: kolom yang selnya digabung di dalam satu langkah, karena satu
// mesin atau satu WI biasanya berlaku untuk beberapa titik kontrol.
var qcpcJoined = []string{"machine_tool", "relevant_document"}

// qcpcCentered: kolom yang isinya rata tengah.
var qcpcCentered = []string{"evaluation_technique", "initial_frequency", "sample_frequency"}

// qcpcSymbols: simbol yang punya gambar, menurut key-nya. Simbol lain dicetak
// namanya.
var qcpcSymbols = []string{"important_character", "regulation"}

// Cara menggabung sel satu kolom.
const (
	joinNone    = iota
	joinRun     // isi sama atau kosong di bawahnya, di dalam satu langkah dan proses
	joinProcess // per langkah dan proses
	joinStep    // per nomor langkah
)

// qcpcColumn adalah satu kolom tabel QCPC. Sub: judul di atas beberapa kolom
// (FREQUENCY di atas INITIAL dan REGULAR). Source: nomor kolom di Sheet.
type qcpcColumn struct {
	Label, Group, Sub string
	WidthMM           float64
	Center            bool
	Join              int
	Source            int
	Point             bool // kolom tempat simbol digambar
}

// qcpcCell adalah satu sel. Rows: jumlah baris gabungannya; Skip: tertutup sel
// gabungan di atasnya. Symbol: key simbol yang digambar; Other: nama simbol
// tanpa gambar.
type qcpcCell struct {
	Text, Symbol, Other string
	Rows                int
	Skip, Mark          bool
	HeightMM            float64
}

// qcpcRow adalah satu baris tabel; Blank: baris kosong pengisi halaman.
type qcpcRow struct {
	HeightMM float64
	Blank    bool
	Cells    []qcpcCell
}

// qcpcPage adalah satu halaman. First: halaman pertama dokumen; Last: halaman
// terakhir satu PCB.
type qcpcPage struct {
	First, Last      bool
	PartNo, PartName string
	Rows             []qcpcRow
}

// qcpcSheet adalah lembar QCPC siap gambar. Semua ukuran dalam milimeter.
type qcpcSheet struct {
	Sheet
	Font                   float64 // ukuran huruf isi (pt)
	K                      float64 // pengali ukuran tegak dari huruf 9,5 pt
	WidthMM, HeightMM      float64 // area di dalam margin
	OuterH, InnerW, InnerH float64 // tinggi bingkai luar, dan ruang di dalam kedua bingkai
	Columns                []qcpcColumn
	Groups                 []headGroup
	Right                  []Pair    // isian header format, di kotak kanan
	BoxRows                []float64 // tinggi baris kedua kotak kepala
	Records                []HistoryRow
	MidRows                [6]float64 // tinggi baris REVISION RECORD dan kotak persetujuan
	HeadRows               [3]float64 // tinggi tiga baris judul kolom
	Signers                []Slot     // kotak SUPPLIER dari kiri: penyetuju dulu, penyusun terakhir
	Legend                 []template.Symbol
	TopMM, BottomMM        float64
	RowMinMM               float64
	Front                  []frontSheet // lembar depan, sebelum tabel (sesi Q4)
	Pages                  []qcpcPage
}

// Count memberi jumlah halaman: lembar depan ditambah halaman tabel. Cover
// internal tidak dihitung (D-241).
func (q qcpcSheet) Count() int { return len(q.Front) + len(q.Pages) }

// MidMM memberi tinggi REVISION RECORD dan kotak persetujuan beserta jaraknya.
func (q qcpcSheet) MidMM() float64 {
	h := (qcpcMidTopMM + qcpcMidEndMM) * q.K
	for _, r := range q.MidRows {
		h += r
	}
	return h
}

// TheadMM memberi tinggi judul kolom.
func (q qcpcSheet) TheadMM() float64 { return q.HeadRows[0] + q.HeadRows[1] + q.HeadRows[2] }

// roomMM memberi ruang baris isi satu halaman.
func (q qcpcSheet) roomMM(first bool) float64 {
	room := q.InnerH - q.TopMM - q.TheadMM() - q.BottomMM
	if first {
		room -= q.MidMM()
	}
	return math.Max(room, q.RowMinMM)
}

// textMM memberi tinggi tulisan di sel selebar widthMM, dengan jarak atas dan
// bawahnya.
func (q qcpcSheet) textMM(text string, widthMM float64) float64 {
	return narrowHeight(text, widthMM-qcpcCellPadMM, q.Font, 0) + cellPadMM
}

// boldMM memberi tinggi tulisan tebal atau huruf besar seukuran font, paling
// banyak qcpcMaxLines baris.
func boldMM(text string, widthMM, font float64) float64 {
	return narrowHeight(text, widthMM, font*boldWider, qcpcMaxLines) + 1
}

// qcpcNumber menulis nomor revisi tanpa tanda hubung dan nol di depan, seperti
// di form asli: "-02" menjadi "2". Teks dari tabel riwayat lama dibiarkan.
func qcpcNumber(s string) string {
	s = strings.TrimPrefix(s, "-")
	if n, err := strconv.Atoi(s); err == nil && n >= 0 {
		return strconv.Itoa(n)
	}
	return s
}

// qcpcLayout menghitung lembar QCPC dari model cetak.
func qcpcLayout(sh Sheet) qcpcSheet {
	q := qcpcSheet{Sheet: sh, Font: sh.Layout.FontSize}
	if q.Font <= 0 {
		q.Font = qcpcFontPt
	}
	q.K = q.Font / qcpcFontPt
	w, h := paperMM(sh.Layout)
	m := sh.Layout.MarginsMM
	q.WidthMM, q.HeightMM = w-m.Left-m.Right, h-m.Top-m.Bottom
	q.OuterH = q.HeightMM - qcpcFootMM
	line := 2 * (qcpcOuterPt + qcpcInnerPt) * ptMM
	q.InnerW = q.WidthMM - line - 2*(qcpcGapMM+qcpcPadXMM)
	q.InnerH = q.OuterH - line - 2*(qcpcGapMM+qcpcPadYMM)
	q.RowMinMM = roundMM(qcpcRowMM * q.K)

	q.setColumns()
	q.setHead()
	q.setMiddle()
	for _, s := range sh.Format.Symbols {
		if slices.Contains(qcpcSymbols, s.Key) {
			q.Legend = append(q.Legend, s)
		}
	}
	q.BottomMM = (qcpcFormNoMM + qcpcLegendGap + qcpcLegendMM) * q.K
	q.setPages()
	q.Front = q.frontSheets()
	return q
}

// setColumns memilih kolom yang tampil dan lebarnya, dan tinggi judulnya.
func (q *qcpcSheet) setColumns() {
	var fields []template.Field
	for _, f := range q.Format.Fields {
		if f.Area == template.AreaRow && !f.Hidden {
			fields = append(fields, f)
		}
	}
	point := slices.ContainsFunc(fields, func(f template.Field) bool { return f.Key == "control_point" })
	total := 0.0
	for i, f := range fields {
		if point && f.Kind == template.KindSymbol {
			continue // digambar di kolom POINT
		}
		c := qcpcColumn{Label: f.Label, Group: f.Group, WidthMM: q.Sheet.Columns[i].Width, Source: i, Point: f.Key == "control_point",
			Center: f.Kind == template.KindOperationNumber || slices.Contains(qcpcCentered, f.Key)}
		switch {
		case f.Kind == template.KindOperationNumber:
			c.Join = joinStep
		case f.Kind == template.KindProcess:
			c.Join = joinProcess
		case slices.Contains(qcpcJoined, f.Key):
			c.Join = joinRun
		}
		total += c.WidthMM
		q.Columns = append(q.Columns, c)
	}
	for i := range q.Columns {
		q.Columns[i].WidthMM *= q.InnerW / math.Max(total, 0.001)
	}
	// Judul bersama dua kolom bersebelahan yang kata pertamanya sama, misalnya
	// "FREQUENCY INITIAL" dan "FREQUENCY REGULAR".
	for i := 0; i+1 < len(q.Columns); i++ {
		a, b := &q.Columns[i], &q.Columns[i+1]
		word, rest, ok := strings.Cut(a.Label, " ")
		if a.Sub != "" {
			word, rest, ok = a.Sub, a.Label, true
		}
		next, nextRest, ok2 := strings.Cut(b.Label, " ")
		if ok && ok2 && a.Group != "" && a.Group == b.Group && word == next && rest != "" && nextRest != "" {
			a.Sub, a.Label, b.Sub, b.Label = word, rest, word, nextRest
		}
	}
	var columns []Column
	for _, c := range q.Columns {
		columns = append(columns, Column{Label: c.Label, Group: c.Group})
	}
	if q.Groups = headGroups(columns); q.Groups == nil {
		for i := range q.Columns {
			q.Groups = append(q.Groups, headGroup{First: i, Last: i})
		}
	}

	font, one := q.Font*9/qcpcFontPt, 5.2*q.K
	q.HeadRows = [3]float64{one, one, one}
	for _, c := range q.Columns {
		if c.Sub != "" {
			q.HeadRows[2] = math.Max(q.HeadRows[2], boldMM(c.Label, c.WidthMM, font*8/9))
			continue
		}
		have := q.HeadRows[1] + q.HeadRows[2]
		if c.Group == "" {
			have += q.HeadRows[0]
		}
		q.HeadRows[1] += math.Max(0, boldMM(c.Label, c.WidthMM, font)-have)
	}
}

// wide mengubah ukuran mendatar form asli ke lebar isi lembar ini.
func (q qcpcSheet) wide(mm float64) float64 { return mm * q.InnerW / qcpcRefW }

// setHead menyusun kotak kanan kepala dan tinggi baris kedua kotak. Tingginya
// sama di setiap halaman, juga bila nomor part setiap PCB berbeda.
func (q *qcpcSheet) setHead() {
	s := q.Snapshot
	for _, f := range q.Format.Fields {
		if f.Area == template.AreaHeader && !f.Hidden {
			q.Right = append(q.Right, Pair{f.Label, cellText(q.Format, f, s.Header[f.ID], s.Header, document.SnapshotRow{}, s)})
		}
	}
	font := q.Font * 10 / qcpcFontPt
	q.BoxRows = make([]float64, max(3, len(q.Right)))
	grow := func(i int, text string, widthMM float64) {
		q.BoxRows[i] = math.Max(q.BoxRows[i], math.Max(qcpcBoxRowMM*q.K, boldMM(text, widthMM-2, font)))
	}
	for i := range q.BoxRows {
		grow(i, "", 100)
	}
	for _, key := range q.boards() {
		no, name := q.partOf(key)
		for i, v := range []string{q.CustomerName, no, name} {
			grow(i, ": "+v, q.wide(qcpcLeftW-qcpcLeftLbl))
		}
	}
	for i, p := range q.Right {
		grow(i, p.Label, q.wide(qcpcRightLbl))
		grow(i, ": "+p.Value, q.wide(qcpcRightW-qcpcRightLbl))
	}
	q.TopMM = (qcpcBoxTopMM + qcpcTopGapMM) * q.K
	for _, r := range q.BoxRows {
		q.TopMM += r
	}
}

// qcpcStages: judul kotak persetujuan customer, dan bawaan kotak SUPPLIER.
var qcpcStages = []string{"approved", "checked", "prepared"}

// setMiddle menyusun REVISION RECORD (empat revisi terakhir, yang terbaru
// paling bawah) dan kotak persetujuan, dengan baris yang sejajar.
func (q *qcpcSheet) setMiddle() {
	history := q.History
	if n := len(history); n > qcpcRecords {
		history = history[n-qcpcRecords:]
	}
	q.Records = make([]HistoryRow, qcpcRecords-len(history))
	for _, h := range history {
		h.Revision, h.Date = qcpcNumber(h.Revision), formDate(h.Date)
		q.Records = append(q.Records, h)
	}
	for i := len(q.Slots) - 1; i >= 0; i-- {
		q.Signers = append(q.Signers, q.Slots[i])
	}
	if len(q.Signers) == 0 {
		for _, stage := range qcpcStages {
			q.Signers = append(q.Signers, Slot{Stage: stage})
		}
	}
	font := q.Font * 9 / qcpcFontPt
	for i := range q.MidRows {
		q.MidRows[i] = qcpcMidRowMM * q.K
	}
	for i, r := range q.Records {
		for c, v := range []string{r.Revision, r.Date, r.Items, r.Description, r.Approval} {
			q.MidRows[i+1] = math.Max(q.MidRows[i+1], boldMM(v, q.wide(qcpcRecordW)*qcpcRecordPct[c]/100-1, font))
		}
	}
	slot := q.wide(qcpcApproveW) / float64(len(qcpcStages)+len(q.Signers))
	q.MidRows[0] = math.Max(q.MidRows[0], math.Max(boldMM(q.approvedBy(), slot*3, font), boldMM(q.supplier(), slot*float64(len(q.Signers)), font)))
	for _, s := range q.Signers {
		q.MidRows[5] = math.Max(q.MidRows[5], boldMM(s.Name(), slot, font))
	}
}

func (q qcpcSheet) approvedBy() string { return "APPROVED BY " + q.CustomerName }
func (q qcpcSheet) supplier() string   { return "SUPPLIER : " + q.CompanyName }

// boards memberi kunci bagian per PCB yang punya baris, menurut urutannya;
// satu kunci kosong untuk dokumen tanpa bagian.
func (q qcpcSheet) boards() []string {
	var out []string
	for i, r := range q.Sheet.Rows {
		if key := sectionAt(q.Sections, i); r.Cells != nil && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// partOf memberi nomor dan nama part satu PCB. Bagian tanpa nomor part memakai
// semua nomor part dokumen, dan bagian tanpa nama part memakai nama bagiannya.
func (q qcpcSheet) partOf(key string) (string, string) {
	numbers, fallback := q.Snapshot.PartNumbers, ""
	for _, s := range q.Snapshot.Sections {
		if key != "" && sectionKey(q.SectionKeys, s.ID) == key {
			fallback = s.Name
			if len(s.PartNumbers) > 0 {
				numbers = s.PartNumbers
			}
		}
	}
	var names []string
	for i, no := range q.Snapshot.PartNumbers {
		if i < len(q.Snapshot.PartNames) && slices.Contains(numbers, no) {
			if name := q.Snapshot.PartNames[i]; name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	if len(names) == 0 && fallback != "" {
		names = []string{fallback}
	}
	return strings.Join(numbers, ", "), strings.Join(names, ", ")
}

// qcpcBoard adalah baris isi satu PCB sebelum dibagi ke halaman.
type qcpcBoard struct {
	cells [][]qcpcCell // isi setiap baris menurut Columns, belum digabung
	base  []float64    // tinggi baris tanpa kolom yang digabung
	start [][]int      // start[kolom][baris]: baris pertama gabungannya
}

// setPages membagi baris setiap PCB ke halaman dan mengisi halaman terakhirnya
// dengan baris kosong.
func (q *qcpcSheet) setPages() {
	for _, key := range q.boards() {
		b := q.board(key)
		no, name := q.partOf(key)
		for i := 0; ; {
			page := qcpcPage{First: len(q.Pages) == 0, PartNo: no, PartName: name}
			room := q.roomMM(page.First)
			j := i
			for j < len(b.cells) {
				if _, h := q.rowsOf(b, i, j); j > i && h > room {
					break
				}
				j++
			}
			// Baris pertama satu langkah tidak menjadi baris terakhir halaman
			// bila langkahnya berlanjut (seperti D-226).
			if step := b.stepStart(q.Columns); j < len(b.cells) && j-1 > i && step[j-1] == j-1 && step[j] == j-1 {
				j--
			}
			used := 0.0
			if j > i {
				page.Rows, used = q.rowsOf(b, i, j-1)
			}
			if page.Last = j >= len(b.cells); page.Last {
				for ; used+q.RowMinMM <= room; used += q.RowMinMM {
					page.Rows = append(page.Rows, q.blankRow())
				}
			}
			q.Pages = append(q.Pages, page)
			if page.Last {
				break
			}
			i = j
		}
	}
}

func (q qcpcSheet) blankRow() qcpcRow {
	r := qcpcRow{HeightMM: q.RowMinMM, Blank: true, Cells: make([]qcpcCell, len(q.Columns))}
	for c := range r.Cells {
		r.Cells[c] = qcpcCell{Rows: 1, HeightMM: q.RowMinMM}
	}
	return r
}

// board menyiapkan baris satu PCB: isi, simbol, tanda revisi, dan awal setiap
// gabungan sel.
func (q qcpcSheet) board(key string) qcpcBoard {
	b := qcpcBoard{start: make([][]int, len(q.Columns))}
	symbols := []int{} // kolom simbol yang digambar di kolom POINT
	i := 0
	for _, f := range q.Format.Fields {
		if f.Area != template.AreaRow || f.Hidden {
			continue
		}
		if f.Kind == template.KindSymbol && !slices.ContainsFunc(q.Columns, func(c qcpcColumn) bool { return c.Source == i }) {
			symbols = append(symbols, i)
		}
		i++
	}
	var ops, processes []string
	limit := math.Min(qcpcMaxRowMM, q.roomMM(true))
	for i, r := range q.Sheet.Rows {
		if r.Cells == nil || sectionAt(q.Sections, i) != key {
			continue
		}
		n := len(b.cells)
		ops, processes = append(ops, q.Ops[i]), append(processes, q.Processes[i])
		cells, base := make([]qcpcCell, len(q.Columns)), q.RowMinMM
		for c, col := range q.Columns {
			cell := qcpcCell{Text: r.Cells[col.Source], Rows: 1, Mark: r.marked(col.Source)}
			if col.Point {
				for _, s := range symbols {
					cell.setSymbol(q.Format.Symbols, r.Cells[s])
					cell.Mark = cell.Mark || r.marked(s)
				}
			}
			// Awal gabungan: baris sebelumnya bila sel ini melanjutkannya.
			start := n
			if n > 0 && ops[n] != "" && ops[n] == ops[n-1] {
				from := b.start[c][n-1]
				same := processes[n] == processes[n-1]
				if col.Join == joinStep || col.Join == joinProcess && same ||
					col.Join == joinRun && same && (cell.Text == "" || cell.Text == b.cells[from][c].Text) {
					start = from
				}
			}
			b.start[c] = append(b.start[c], start)
			if col.Join == joinNone {
				base = math.Max(base, q.cellMM(col, cell))
			}
			cells[c] = cell
		}
		b.cells, b.base = append(b.cells, cells), append(b.base, math.Min(base, limit))
	}
	return b
}

// stepStart memberi baris pertama langkah setiap baris; tanpa kolom nomor
// langkah, setiap baris berdiri sendiri.
func (b qcpcBoard) stepStart(columns []qcpcColumn) []int {
	for c, col := range columns {
		if col.Join == joinStep {
			return b.start[c]
		}
	}
	out := make([]int, len(b.cells))
	for i := range out {
		out[i] = i
	}
	return out
}

// setSymbol mengisi simbol dari nama yang tercetak di kolom simbol.
func (c *qcpcCell) setSymbol(symbols []template.Symbol, name string) {
	if name == "" {
		return
	}
	for _, s := range symbols {
		if s.Name == name && slices.Contains(qcpcSymbols, s.Key) {
			c.Symbol = s.Key
			return
		}
	}
	c.Other = name
}

// cellMM memberi tinggi satu sel dengan ruang simbol dan tanda revisinya.
func (q qcpcSheet) cellMM(col qcpcColumn, c qcpcCell) float64 {
	h := q.textMM(c.printed(), q.textWidth(col, c))
	if c.Symbol != "" || c.Mark {
		h = math.Max(h, qcpcSymbolMM+cellPadMM/2)
	}
	return h
}

// textWidth memberi lebar sel untuk tulisan, dikurangi simbol dan segitiga.
func (q qcpcSheet) textWidth(col qcpcColumn, c qcpcCell) float64 {
	w := col.WidthMM
	if c.Symbol != "" {
		w -= qcpcSymbolMM
	}
	if c.Mark {
		w -= qcpcMarkMM
	}
	return w
}

// printed memberi tulisan sel; simbol tanpa gambar ditulis di bawahnya.
func (c qcpcCell) printed() string {
	if c.Other == "" {
		return c.Text
	}
	return strings.TrimPrefix(c.Text+"\n"+c.Other, "\n")
}

// rowsOf menyusun baris from sampai to sebagai isi satu halaman, dan memberi
// tinggi seluruhnya. Sel gabungan yang terbelah halaman ditulis lagi, dan
// baris terakhirnya dipertinggi bila tulisannya tidak muat.
func (q qcpcSheet) rowsOf(b qcpcBoard, from, to int) ([]qcpcRow, float64) {
	rows := make([]qcpcRow, 0, to-from+1)
	for r := from; r <= to; r++ {
		rows = append(rows, qcpcRow{HeightMM: b.base[r], Cells: slices.Clone(b.cells[r])})
	}
	limit := math.Min(qcpcMaxRowMM, q.roomMM(true))
	// Gabungan paling pendek dulu, supaya tinggi yang ditambahkan untuknya
	// ikut dihitung oleh gabungan yang memuatnya.
	for _, join := range []int{joinRun, joinProcess, joinStep} {
		for c, col := range q.Columns {
			if col.Join != join {
				continue
			}
			for r := from; r <= to; {
				end := r
				for end < to && b.start[c][end+1] == b.start[c][r] {
					end++
				}
				first := &rows[r-from].Cells[c]
				first.Text, first.Rows = b.cells[b.start[c][r]][c].Text, end-r+1
				have := 0.0
				for i := r; i <= end; i++ {
					first.Mark = first.Mark || rows[i-from].Cells[c].Mark
					rows[i-from].Cells[c].Skip = i > r
					have += rows[i-from].HeightMM
				}
				if need := math.Min(limit, q.cellMM(col, *first)); need > have {
					rows[end-from].HeightMM += need - have
				}
				r = end + 1
			}
		}
	}
	total := 0.0
	for i := range rows {
		rows[i].HeightMM = math.Ceil(rows[i].HeightMM*10) / 10
		total += rows[i].HeightMM
	}
	for i := range rows {
		for c := range rows[i].Cells {
			cell := &rows[i].Cells[c]
			cell.HeightMM = 0
			for k := range cell.Rows {
				cell.HeightMM += rows[i+k].HeightMM
			}
		}
	}
	return rows, total
}

// qcpcPlan memberi rencana halaman lembar QCPC untuk pratinjau: ukuran kertas
// dan jumlah halaman. Isinya digambar qcpcPageHTML.
func qcpcPlan(sh Sheet) Plan {
	q := qcpcLayout(sh)
	w, h := paperMM(sh.Layout)
	p := Plan{PaperW: w, PaperH: h, ContentW: q.WidthMM, HeadMM: q.TopMM, TheadMM: q.TheadMM(), AvailableMM: q.roomMM(false), Pages: make([]PlanPage, q.Count())}
	for _, c := range q.Columns {
		p.ColumnsMM = append(p.ColumnsMM, c.WidthMM)
	}
	return p
}

// wrapCell memecah tulisan sel menjadi baris seperti hitungan tingginya. Dipakai
// Excel, supaya tulisan tidak masuk ke bawah simbol di kanannya; tulisan yang
// muat satu baris tidak berubah.
func (q qcpcSheet) wrapCell(col qcpcColumn, c qcpcCell) string {
	return strings.Join(narrowLines(c.printed(), q.textWidth(col, c)-qcpcCellPadMM, q.Font), "\n")
}
