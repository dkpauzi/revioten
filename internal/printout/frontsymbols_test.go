package printout

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/dkpauzi/revioten/internal/document"
)

// TestFrontSymbolSVG: setiap lambang form punya gambar sendiri yang berupa
// XML sah, dan tidak ada gambar tanpa lambang.
func TestFrontSymbolSVG(t *testing.T) {
	seen := map[string]string{}
	for _, s := range document.FlowSymbols {
		svg := FrontSymbolSVG(s.Key)
		if svg == "" {
			t.Errorf("%s tidak punya gambar", s.Key)
			continue
		}
		if other, ok := seen[svg]; ok {
			t.Errorf("%s dan %s bergambar sama", s.Key, other)
		}
		seen[svg] = s.Key
		dec := xml.NewDecoder(strings.NewReader(svg))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Errorf("%s: %v", s.Key, err)
				break
			}
		}
	}
	if len(frontSymbolSVG) != len(document.FlowSymbols) {
		t.Errorf("%d gambar untuk %d lambang", len(frontSymbolSVG), len(document.FlowSymbols))
	}
	if FrontSymbolSVG("star") != "" {
		t.Error("lambang tak dikenal punya gambar")
	}
}
