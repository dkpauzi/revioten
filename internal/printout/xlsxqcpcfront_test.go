package printout

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/dkpauzi/revioten/internal/document"
)

// sheetXML memberi XML satu lembar menurut namanya.
func sheetXML(t *testing.T, body []byte, name string) string {
	t.Helper()
	return xlsxParts(t, body)["xl/"+sheetPath(t, body, name)]
}

// sheetDrawing memberi XML gambar satu lembar.
func sheetDrawing(t *testing.T, body []byte, name string) string {
	t.Helper()
	parts := xlsxParts(t, body)
	file := strings.TrimPrefix(sheetPath(t, body, name), "worksheets/")
	m := regexp.MustCompile(`Target="\.\./(drawings/drawing\d+\.xml)"`).FindStringSubmatch(parts["xl/worksheets/_rels/"+file+".rels"])
	if m == nil {
		t.Fatalf("lembar %s tanpa gambar", name)
	}
	return parts["xl/"+m[1]]
}

func sheetPath(t *testing.T, body []byte, name string) string {
	t.Helper()
	parts := xlsxParts(t, body)
	m := regexp.MustCompile(`<sheet name="` + regexp.QuoteMeta(name) + `"[^>]*r:id="(\w+)"`).FindStringSubmatch(parts["xl/workbook.xml"])
	if m == nil {
		t.Fatalf("lembar %s tidak ada", name)
	}
	for _, rel := range regexp.MustCompile(`<Relationship [^>]*>`).FindAllString(parts["xl/_rels/workbook.xml.rels"], -1) {
		if strings.Contains(rel, `Id="`+m[1]+`"`) {
			target := regexp.MustCompile(`Target="/?(?:xl/)?([^"]+)"`).FindStringSubmatch(rel)
			return target[1]
		}
	}
	t.Fatalf("berkas lembar %s tidak ditemukan", name)
	return ""
}

// breaksIn memberi baris terakhir setiap halaman yang diakhiri pemisah manual.
func breaksIn(sheet string) []int {
	var out []int
	for _, m := range regexp.MustCompile(`<brk id="(\d+)"`).FindAllStringSubmatch(sheet, -1) {
		n, _ := strconv.Atoi(m[1])
		out = append(out, n)
	}
	return out
}

// TestFrontXLSX: lembar depan di Excel memuat tulisan dan lambang yang sama
// dengan PDF, setiap halaman muat di kertasnya, dan tidak ada sel gabungan yang
// bertabrakan (Excel menolak berkas seperti itu).
func TestFrontXLSX(t *testing.T) {
	long := frontInput()
	long.Previous, long.Snapshot.Flow = nil, longFlow(38)
	for i := range 60 {
		long.Snapshot.Parts = append(long.Snapshot.Parts, document.FrontPart{Number: fmt.Sprintf("PN-%03d", i), Name: "Chip capacitor 100 nF 50 V X7R 0603 automotive grade", Supplier: "PT. PABRIK CONTOH"})
	}
	signers := frontInput()
	for range 6 {
		signers.Slots = append(signers.Slots, Slot{Title: "QA / QC Mgr.", Stage: "approved", Names: []string{"Dewi"}, Signed: "Signed digitally 2026-10-23"})
	}
	marked := frontInput()
	marked.Snapshot.Flow[2].QCPCSymbol, marked.Snapshot.Parts[1].Supplier = "process", "PT. PCB BARU"
	wide := frontInput()
	wide.CustomerName = "PT. CUSTOMER DENGAN NAMA YANG SANGAT PANJANG SEKALI UNTUK DICETAK DI SATU BARIS LEMBAR"
	for name, in := range map[string]Input{"mockup": frontInput(), "panjang": long, "penanda tangan": signers, "tanda revisi": marked, "nama panjang": wide, "dua PCB": boardsInput(), "tanpa isi": qcpcInput()} {
		t.Run(name, func(t *testing.T) {
			sh := Build(in)
			q := qcpcLayout(sh)
			body, err := XLSX(sh)
			if err != nil {
				t.Fatal(err)
			}
			f, err := excelize.OpenReader(bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sheet, drawing := sheetXML(t, body, frontSheetName), sheetDrawing(t, body, frontSheetName)

			// Tulisan setiap kotak ada, sebanyak di PDF.
			want, got := map[string]int{}, map[string]int{}
			for _, s := range q.Front {
				for _, c := range s.Cells {
					if c.Text != "" {
						want[c.Text]++
					}
				}
			}
			rows, err := f.GetRows(frontSheetName)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				for _, v := range r {
					if v != "" {
						got[v]++
					}
				}
			}
			for text, n := range want {
				if got[text] != n {
					t.Errorf("%q %d kali, ingin %d", text, got[text], n)
				}
			}

			// Sel gabungan tidak bertabrakan.
			merged, err := f.GetMergeCells(frontSheetName)
			if err != nil {
				t.Fatal(err)
			}
			owner := map[[2]int]string{}
			for _, m := range merged {
				c1, r1, _ := excelize.CellNameToCoordinates(m.GetStartAxis())
				c2, r2, _ := excelize.CellNameToCoordinates(m.GetEndAxis())
				for c := c1; c <= c2; c++ {
					for r := r1; r <= r2; r++ {
						if was := owner[[2]int{c, r}]; was != "" {
							t.Fatalf("%s:%s bertabrakan dengan %s", m.GetStartAxis(), m.GetEndAxis(), was)
						}
						owner[[2]int{c, r}] = m.GetStartAxis()
					}
				}
			}

			// Satu grup gambar per lembar, mulai di sudut selnya.
			wantCount(t, "grup", drawing, "<xdr:grpSp>", len(q.Front))
			wantCount(t, "grup di sudut sel", drawing, `<xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff>`, len(q.Front))
			shapes := map[string]int{}
			for _, s := range q.Front {
				for _, p := range s.Drawing {
					if p.Kind == drawMark {
						shapes["triangle"]++
					}
					if p.Kind != drawSymbol {
						continue
					}
					if len(frontShapes[p.Symbol]) == 0 {
						t.Errorf("lambang %q tidak punya bentuk Excel", p.Symbol)
					}
					for _, sp := range frontShapes[p.Symbol] {
						shapes[sp.typ]++
					}
				}
				for _, c := range s.Cells {
					if c.Mark {
						shapes["triangle"]++
					}
				}
			}
			for _, typ := range []string{"ellipse", "flowChartDecision", "flowChartMerge", "triangle"} {
				wantCount(t, typ, drawing, `prst="`+typ+`"`, shapes[typ])
			}

			// Halaman: satu per lembar depan, bernomor mulai 1, dan muat di A4
			// maupun Letter mendatar.
			if n := len(breaksIn(sheet)) + 1; n != len(q.Front) {
				t.Errorf("%d halaman, ingin %d", n, len(q.Front))
			}
			if !strings.Contains(sheet, fmt.Sprintf("Page &amp;P of %d", q.Count())) || !strings.Contains(sheet, "F-PIK-QA-022") || !strings.Contains(sheet, `firstPageNumber="1"`) || !strings.Contains(sheet, `scale="100"`) || !strings.Contains(sheet, `paperSize="9"`) {
				t.Error("pengaturan halaman lembar depan salah")
			}
			margins, err := f.GetPageMargins(frontSheetName)
			if err != nil {
				t.Fatal(err)
			}
			area := ""
			for _, d := range f.GetDefinedName() {
				if d.Name == "_xlnm.Print_Area" && d.Scope == frontSheetName {
					area = strings.ReplaceAll(d.RefersTo[strings.LastIndex(d.RefersTo, ":")+1:], "$", "")
				}
			}
			cols, last, err := excelize.CellNameToCoordinates(area)
			if err != nil {
				t.Fatal(err)
			}
			from := 1
			for _, to := range append(breaksIn(sheet), last) {
				used := 0.0
				for r := from; r <= to; r++ {
					h, _ := f.GetRowHeight(frontSheetName, r)
					used += h
				}
				if room := (210/25.4 - *margins.Top - *margins.Bottom) * 72; used > room || used < 510 {
					t.Errorf("halaman setinggi %.0f pt, ruangnya %.0f pt", used, room)
				}
				from = to + 1
			}
			px := 0.0
			for c := 1; c <= cols; c++ {
				w, _ := f.GetColWidth(frontSheetName, colName(c))
				px += excelColPx(w)
			}
			// Kolom melebar sampai 6,7% saat dicetak (E-188).
			if room := (279.4 - 10) * 96 / 25.4 / 1.067; px > room || px < room-25 {
				t.Errorf("lebar lembar %.0f px, ruangnya %.0f px", px, room)
			}
		})
	}
}
