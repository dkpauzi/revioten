package printout

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Cover PFD, PFMEA, dan CP mengikuti cover form asli (D-241): bingkai yang
// memenuhi A4 tegak, nomor dokumen di kotak kanan atas, riwayat revisi paling
// sedikit sepuluh baris bernomor, dan dua pita abu-abu untuk persetujuan.

// TestCoverDates: tanggal riwayat ditulis seperti di form ("23-Oct-26").
// Teks dari tabel lama yang bukan tanggal dibiarkan.
func TestCoverDates(t *testing.T) {
	for in, want := range map[string]string{"2026-10-23": "23-Oct-26", "2024-02-05": "05-Feb-24", "": "", "Mar 2019": "Mar 2019"} {
		if got := formDate(in); got != want {
			t.Errorf("formDate(%q) = %q, ingin %q", in, got, want)
		}
	}
}

func TestCoverHTML(t *testing.T) {
	sh := sample(t, true)
	sh.Slots[0].Stage = "prepared"
	html := string(CoverHTML(sh))
	for _, want := range []string{"PCP No :", "SC-AB-001", "01-Nov-26", "INHOUSE APPROVAL", "CUSTOMER APPROVAL", `class="cv-frame"`} {
		if !strings.Contains(html, want) {
			t.Errorf("cover tanpa %q", want)
		}
	}
	if strings.Contains(html, "2026-11-01") {
		t.Error("tanggal riwayat masih ditulis 2026-11-01")
	}
	// Dua revisi dan delapan baris kosong yang tetap bernomor.
	if got := regexp.MustCompile(`<td class="cv-n">(\d+)</td>`).FindAllStringSubmatch(html, -1); len(got) != 10 || got[9][1] != "10" {
		t.Errorf("nomor baris riwayat: %v", got)
	}
	// Riwayat yang lebih panjang tidak dipotong.
	sh.History = nil
	for i := 1; i <= 12; i++ {
		sh.History = append(sh.History, HistoryRow{No: i, Date: "2026-11-01", Revision: fmt.Sprintf("%02d", i-1), Description: "Change"})
	}
	if got := strings.Count(string(CoverHTML(sh)), `class="cv-n"`); got != 12 {
		t.Errorf("riwayat 12 revisi tampil %d baris", got)
	}
	// Tanpa rute approval, pita INHOUSE APPROVAL tetap ada dan isinya kosong.
	sh.Slots = nil
	html = string(CoverHTML(sh))
	if !strings.Contains(html, "INHOUSE APPROVAL") || strings.Contains(html, "Prepared by") {
		t.Error("cover tanpa rute approval tidak punya pita INHOUSE APPROVAL yang kosong")
	}
	// Tanda tangan digital tetap tertulis di ruang tanda tangan (D-198).
	sh.Slots = []Slot{{Title: "Process. Eng", Stage: "prepared", Names: []string{"Ani"}, Signed: "Signed digitally 2026-11-20"}}
	if !strings.Contains(string(CoverHTML(sh)), "Signed digitally 2026-11-20") {
		t.Error("cover tanpa tanda tangan digital")
	}
}

func TestCoverXLSX(t *testing.T) {
	sh := sample(t, true)
	sh.Slots[0].Stage = "prepared"
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	// Satu halaman A4 tegak, walau printernya memakai Letter.
	pl, err := f.GetPageLayout("Cover")
	if err != nil || *pl.Size != 9 || *pl.Orientation != "portrait" || pl.FitToWidth == nil || *pl.FitToWidth != 1 || pl.FitToHeight == nil || *pl.FitToHeight != 1 {
		t.Errorf("halaman cover: %+v, %v", pl, err)
	}
	// Isinya memenuhi halaman: perbandingan tinggi dan lebar lembar sama
	// dengan area cetak A4, selisih paling banyak 3%.
	last := 0
	area := ""
	for _, n := range f.GetDefinedName() {
		if n.Name == "_xlnm.Print_Area" && n.Scope == "Cover" {
			area = n.RefersTo
		}
	}
	m := regexp.MustCompile(`\$A\$1:\$([A-Z]+)\$(\d+)`).FindStringSubmatch(area)
	if m == nil {
		t.Fatalf("area cetak cover: %q", area)
	}
	lastCol, _ := excelize.ColumnNameToNumber(m[1])
	fmt.Sscan(m[2], &last)
	height, width := 0.0, 0.0
	for r := 1; r <= last; r++ {
		h, _ := f.GetRowHeight("Cover", r)
		height += h
	}
	for c := 1; c <= lastCol; c++ {
		w, _ := f.GetColWidth("Cover", colName(c))
		width += excelColPx(w) * 0.75
	}
	margins, _ := f.GetPageMargins("Cover")
	want := (297/25.4 - *margins.Top - *margins.Bottom) / (210/25.4 - *margins.Left - *margins.Right)
	if got := height / width; got < want*0.97 || got > want*1.001 {
		t.Errorf("tinggi dibagi lebar cover %.3f, area cetak %.3f", got, want)
	}

	// Bingkai luar di setiap baris dan kolom tepi.
	border := func(col, row int, side string) bool {
		id, _ := f.GetCellStyle("Cover", cell(col, row))
		s, err := f.GetStyle(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range s.Border {
			if b.Type == side && b.Style == 2 {
				return true
			}
		}
		return false
	}
	for r := 1; r <= last; r++ {
		if !border(1, r, "left") || !border(lastCol, r, "right") {
			t.Errorf("baris %d tanpa bingkai", r)
		}
	}
	for c := 1; c <= lastCol; c++ {
		if !border(c, 1, "top") || !border(c, last, "bottom") {
			t.Errorf("kolom %d tanpa bingkai", c)
		}
	}

	rows, _ := f.GetRows("Cover")
	text := ""
	for _, r := range rows {
		text += strings.Join(r, "|") + "\n"
	}
	for _, want := range []string{"PCP No :", "SC-AB-001", "01-Nov-26", "||10\n", "INHOUSE APPROVAL", "CUSTOMER APPROVAL", "Prepared by"} {
		if !strings.Contains(text, want) {
			t.Errorf("cover tanpa %q:\n%s", want, text)
		}
	}
	// Dua pita abu-abu, dan huruf Arial Narrow di semua sel yang berisi.
	bands := 0
	for r := 1; r <= last; r++ {
		for c := 1; c <= lastCol; c++ {
			v, _ := f.GetCellValue("Cover", cell(c, r))
			if v == "" {
				continue
			}
			id, _ := f.GetCellStyle("Cover", cell(c, r))
			s, _ := f.GetStyle(id)
			if s.Font == nil || s.Font.Family != "Arial Narrow" {
				t.Errorf("%s (%q) tidak memakai Arial Narrow", cell(c, r), v)
			}
			if strings.HasSuffix(v, " APPROVAL") && len(s.Fill.Color) == 1 && s.Fill.Color[0] == "D9D9D9" {
				bands++
			}
			// Nilai yang sama terbaca di setiap sel gabungan; cukup sel pertama.
			if merged, _ := f.GetMergeCells("Cover"); merged != nil {
				for _, mc := range merged {
					if mc.GetStartAxis() == cell(c, r) {
						end, _, _ := excelize.CellNameToCoordinates(mc.GetEndAxis())
						c = end
					}
				}
			}
		}
	}
	if bands != 2 {
		t.Errorf("%d pita abu-abu, ingin 2", bands)
	}
}
