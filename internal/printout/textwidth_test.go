package printout

import (
	"slices"
	"testing"
)

// TestNarrowLines: tulisan dibungkus per kata, baris baru dipertahankan, dan
// kata yang terlalu panjang dipotong.
func TestNarrowLines(t *testing.T) {
	for _, c := range []struct {
		text  string
		width float64
		want  []string
	}{
		{"Visual", 30, []string{"Visual"}},
		{"", 30, []string{""}},
		{"WI-002\nWI-003", 30, []string{"WI-002", "WI-003"}},
		{"Hold the lot and inform the supplier", 31, []string{"Hold the lot and inform", "the supplier"}},
		{"AAAAAAAAAA", 10, []string{"AAAAA", "AAAAA"}},
		{"°°", 0.1, []string{"°", "°"}},
	} {
		if got := narrowLines(c.text, c.width, 9.5); !slices.Equal(got, c.want) {
			t.Errorf("%q selebar %.0f mm: %q, ingin %q", c.text, c.width, got, c.want)
		}
	}
	// 1000 huruf m 9,5 pt: 0,82 x 0,833 em, ditambah ruang lebih.
	if w := narrowMM("m", 1000/ptMM); w < 683 || w > 730 {
		t.Errorf("lebar m: %.0f", w)
	}
}
