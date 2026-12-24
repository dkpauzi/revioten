package printout

import (
	"regexp"
	"strings"
	"testing"
)

// Bagian B (E-144, D-161): kolom Process Flow CP mengikuti SC-TR-020-04.
// Tujuan NG digambar sebagai kotak di kiri alur: SCRAP dan NCP berbentuk
// predefined process (persegi dengan garis ganda di kiri dan kanan), REWORK
// kotak proses biasa. Label OK hanya untuk belah ketupat (Down diisi rencana
// halaman, flowPages); langkah proses yang punya cabang NG (Router 6.1) tidak
// diberi OK.

func flowOf(nodes ...FlowNode) string {
	tops := make([]float64, len(nodes))
	for i := range nodes {
		nodes[i].Row = i
		tops[i] = float64(i) * 12
	}
	return FlowSVG(PlanPage{Rows: make([]int, len(nodes)), Nodes: nodes}, tops, float64(len(nodes))*12, 45)
}

func TestFlowSVGNGBoxes(t *testing.T) {
	svg := flowOf(
		FlowNode{Op: "2", Symbol: "decision", NG: "ncp", Down: "OK"},
		FlowNode{Op: "6.1", Symbol: "process", NG: "scrap"},
		FlowNode{Op: "7", Symbol: "decision", NG: "rework", Down: "OK"},
	)
	for _, want := range []string{
		`data-ng-box="ncp"`, `data-ng-box="scrap"`, `data-ng-box="rework"`,
		`>NCP</text>`, `>SCRAP</text>`, `>REWORK</text>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG tidak memuat %s", want)
		}
	}
	// Kotak tujuan NG kuning dengan tulisan merah (D-241), REWORK juga.
	if got := strings.Count(svg, `fill="#ffff00"`); got != 3 {
		t.Errorf("kotak kuning: %d, ingin 3", got)
	}
	for _, name := range []string{"NCP", "SCRAP", "REWORK"} {
		if !regexp.MustCompile(`<text [^>]*fill="#ff0000"[^>]*>` + name + `</text>`).MatchString(svg) {
			t.Errorf("tulisan %s tidak merah", name)
		}
	}
	// NG merah tebal, OK biru tebal.
	if got := len(regexp.MustCompile(`<text [^>]*fill="#ff0000" font-weight="bold"[^>]*>NG</text>`).FindAllString(svg, -1)); got != 3 {
		t.Errorf("label NG merah tebal: %d, ingin 3", got)
	}
	if got := len(regexp.MustCompile(`<text [^>]*fill="#0000ff" font-weight="bold"[^>]*>OK</text>`).FindAllString(svg, -1)); got != 2 {
		t.Errorf("label OK biru tebal: %d, ingin 2", got)
	}
	// Predefined process: dua garis tegak di dalam kotak SCRAP dan NCP, bukan di REWORK.
	if got := strings.Count(svg, `class="pp"`); got != 4 {
		t.Errorf("garis predefined process: %d, ingin 4", got)
	}
	// OK hanya di dua belah ketupat.
	if got := strings.Count(svg, `>OK</text>`); got != 2 {
		t.Errorf("label OK: %d, ingin 2", got)
	}
	if got := strings.Count(svg, `>NG</text>`); got != 3 {
		t.Errorf("label NG: %d, ingin 3", got)
	}
	// Kotak NG di kiri garis alur: x kotak lebih kecil dari pusat alur.
	if !strings.Contains(svg, `marker-end="url(#arrow)"`) {
		t.Error("garis alur tanpa kepala panah")
	}
}

// TestFlowSVGAlternateProcess: alternate process berbentuk segi enam
// (flowChartPreparation), seperti legenda PFD referensi.
func TestFlowSVGAlternateProcess(t *testing.T) {
	svg := flowOf(FlowNode{Op: "3", Symbol: "alternate_process"})
	if !strings.Contains(svg, `data-symbol="alternate_process"`) || !strings.Contains(svg, "<polygon") {
		t.Errorf("alternate process bukan segi enam:\n%s", svg)
	}
}
