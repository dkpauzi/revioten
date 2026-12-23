package template

import (
	"slices"
	"testing"
)

// TestFieldKindsPerDocumentType: server hanya menerima jenis field yang cocok
// dengan jenis dokumen, area, dan metode risikonya (D-239, E-162). Tabelnya
// sama dengan fieldKinds di web/src/lib/formats.ts, yang menyusun pilihan
// Kind di layar; bila satu berubah, yang lain ikut diubah.
func TestFieldKindsPerDocumentType(t *testing.T) {
	typed := []string{KindText, KindDate, KindSelect}
	header := append(slices.Clone(typed), KindDocumentNumber)
	row := func(more ...string) []string {
		return append(append(slices.Clone(typed), KindOperationNumber, KindProcess), more...)
	}
	tests := []struct {
		typeKey, area, risk string
		want                []string
	}{
		{"pfd", AreaHeader, RiskNone, header},
		{"pfmea", AreaHeader, RiskRPN, header},
		{"cp", AreaHeader, RiskNone, header},
		{"pfd", AreaRow, RiskNone, row()},
		{"pfmea", AreaRow, RiskNone, row(KindSymbol)},
		{"pfmea", AreaRow, RiskRPN, row(KindSymbol, KindRating, KindRPN)},
		{"pfmea", AreaRow, RiskAP, row(KindSymbol, KindRating, KindAP)},
		{"cp", AreaRow, RiskNone, row(KindSymbol, KindProcessFlow, KindProductCharNo, KindProcessCharNo)},
	}
	for _, tt := range tests {
		t.Run(tt.typeKey+" "+tt.area+" "+tt.risk, func(t *testing.T) {
			v := FormatVersion{DocumentTypeKey: tt.typeKey, RiskMethod: tt.risk}
			for _, kind := range kinds {
				in := NewField{Area: tt.area, Kind: kind, Label: "Uji"}
				switch kind {
				case KindSelect:
					in.Options = []Option{{Label: "Satu"}}
				case KindRating:
					in.RatingScale, in.RatingSet = ScaleSeverity, 1
				case KindRPN, KindAP:
					in.RatingSet = 1
				}
				_, list := cleanNewField(v, in)
				var got, want []string
				for _, p := range list {
					if p != nil {
						got = append(got, p.Field+":"+p.Code)
					}
				}
				if !slices.Contains(tt.want, kind) {
					want = []string{"kind:not_allowed"}
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s: %v, ingin %v", kind, got, want)
				}
			}
		})
	}
}
