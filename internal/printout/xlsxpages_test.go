package printout

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// TestExcelDiagramFits: setiap halaman diagram PFD muat di A4 dan di Letter.
// Excel mengganti A4 dengan Letter bila printernya memakai Letter, dan kertas
// itu 18 mm lebih pendek. Dulu halamannya terbelah menjadi dua (E-164).
func TestExcelDiagramFits(t *testing.T) {
	sh := tokairikaPFD()
	body, err := XLSX(sh)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Skala tetap, bukan "muat satu halaman": dengan muat halaman, Excel
	// mengabaikan pemisah halaman bila tingginya juga dibatasi, dan membelah
	// halaman bila tidak.
	props, err := f.GetSheetProps("PFD")
	if err != nil {
		t.Fatal(err)
	}
	layout, err := f.GetPageLayout("PFD")
	if err != nil {
		t.Fatal(err)
	}
	if (props.FitToPage != nil && *props.FitToPage) || layout.AdjustTo == nil {
		t.Fatalf("skala cetak: muat halaman %v, skala %v", props.FitToPage, layout.AdjustTo)
	}
	scale := float64(*layout.AdjustTo) / 100
	m, err := f.GetPageMargins("PFD")
	if err != nil {
		t.Fatal(err)
	}
	// Halaman pertama berisi kepala form dan blok diagram pertama. Halaman
	// berikutnya mengulang kepala yang sama, jadi tingginya juga sama.
	breaks := rowBreaks(t, body)
	if pages := len(BuildPlan(sh).Diagram); pages < 2 || len(breaks) != pages-1 {
		t.Fatalf("%d halaman diagram, pemisah %v", pages, breaks)
	}
	height := 0.0
	for r := 1; r <= breaks[0]; r++ {
		h, _ := f.GetRowHeight("PFD", r)
		height += h
	}
	if printable := (279.4/25.4 - *m.Top - *m.Bottom) * 72; height*scale > printable {
		t.Errorf("halaman setinggi %.0f pt tidak muat di %.0f pt", height*scale, printable)
	}
	// Kolom kisi melebar sampai 16,8 pt di layar berskala.
	if width := (210/25.4 - *m.Left - *m.Right) * 72; gridCols*16.8*scale > width {
		t.Errorf("lembar selebar %.0f pt tidak muat di %.0f pt", gridCols*16.8*scale, width)
	}
}

var (
	anchorRowRe = regexp.MustCompile(`(?s)<xdr:oneCellAnchor><xdr:from><xdr:col>(\d+)</xdr:col><xdr:colOff>\d+</xdr:colOff><xdr:row>(\d+)</xdr:row>.*?</xdr:oneCellAnchor>`)
	shapeTextRe = regexp.MustCompile(`<a:t>([^<]*)</a:t>`)
)

// TestExcelShapesFollowRows: shape diikat ke selnya, bukan ke jarak dari atas
// lembar. Excel membulatkan tinggi baris menurut skala layar dan saat mencetak,
// jadi jarak dari atas lembar makin meleset makin ke bawah (E-164).
func TestExcelShapesFollowRows(t *testing.T) {
	t.Run("CP", func(t *testing.T) {
		sh := tokairikaSheet()
		body, err := XLSX(sh)
		if err != nil {
			t.Fatal(err)
		}
		f, err := excelize.OpenReader(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		drawing := drawingXML(t, body)
		if strings.Contains(drawing, "absoluteAnchor") {
			t.Error("masih ada shape dengan jarak dari atas lembar")
		}
		// Kotak atau belah ketupat setiap langkah mulai di baris pertama
		// langkah itu, sampai halaman terakhir.
		found := map[string]bool{}
		for _, m := range anchorRowRe.FindAllStringSubmatch(drawing, -1) {
			text := shapeTextRe.FindStringSubmatch(m[0])
			if text == nil || !regexp.MustCompile(`^\d`).MatchString(text[1]) {
				continue
			}
			row, _ := strconv.Atoi(m[2])
			if got, _ := f.GetCellValue("CP", cell(sh.OpColumn+1, row+1)); got != text[1] || m[1] != "0" {
				t.Errorf("simbol langkah %s ada di baris langkah %s, kolom %s", text[1], got, m[1])
			}
			found[text[1]] = true
		}
		if len(found) != len(tokairikaFlow) {
			t.Errorf("%d simbol langkah di Excel, ingin %d", len(found), len(tokairikaFlow))
		}
	})
	t.Run("PFD", func(t *testing.T) {
		sh := tokairikaPFD()
		body, err := XLSX(sh)
		if err != nil {
			t.Fatal(err)
		}
		drawing := drawingXML(t, body)
		if strings.Contains(drawing, "absoluteAnchor") {
			t.Error("masih ada shape dengan jarak dari atas lembar")
		}
		// Satu grup per halaman, mulai di baris pertama halamannya, dan setiap
		// halaman memuat legendanya sendiri.
		breaks := rowBreaks(t, body)
		var starts []int
		for _, m := range anchorRowRe.FindAllStringSubmatch(drawing, -1) {
			if !strings.Contains(m[0], "<xdr:grpSp>") {
				continue
			}
			row, _ := strconv.Atoi(m[2])
			starts = append(starts, row)
			if strings.Count(m[0], ">Legend<") != 1 {
				t.Errorf("grup di baris %d memuat %d legenda", row, strings.Count(m[0], ">Legend<"))
			}
		}
		if len(starts) != len(breaks)+1 {
			t.Fatalf("grup mulai di baris %v, pemisah halaman %v", starts, breaks)
		}
		for i, b := range breaks {
			if starts[i+1] != b {
				t.Errorf("halaman %d mulai di baris %d, diagramnya di baris %d", i+2, b, starts[i+1])
			}
		}
	})
}

// rowBreaks membaca nomor baris terakhir setiap halaman dari XML lembar yang
// punya pemisah halaman manual.
func rowBreaks(t *testing.T, body []byte) []int {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	var out []int
	for _, file := range zr.File {
		if !strings.HasPrefix(file.Name, "xl/worksheets/sheet") {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`<brk id="(\d+)"`).FindAllSubmatch(data, -1) {
			n, _ := strconv.Atoi(string(m[1]))
			out = append(out, n)
		}
	}
	return out
}
