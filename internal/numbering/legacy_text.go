package numbering

import (
	"context"
	"fmt"
	"strings"
)

// LegacyText adalah teks nomor lama yang dibaca menurut pola nomor yang
// berlaku: nomornya, dan revisi di belakangnya bila ada (I4, I6).
type LegacyText struct {
	Number      string // nomor tanpa revisi, huruf besar
	Revision    int    // revisi di belakang nomor, misalnya 2 untuk -02
	HasRevision bool   // false bila teksnya nomor tanpa revisi
	Valid       bool   // false bila teksnya bukan nomor menurut pola
}

// LegacyTextReader memberi pembaca teks nomor lama menurut pola nomor dan
// jumlah digit revisi yang berlaku. Pengaturannya dibaca sekali, jadi satu
// pembaca dipakai untuk seluruh berkas import.
func (s *Service) LegacyTextReader(ctx context.Context) (func(text string) LegacyText, error) {
	settings, err := s.q.GetNumberSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("membaca pengaturan nomor: %w", err)
	}
	pattern, err := ParsePattern(settings.Pattern)
	if err != nil {
		return nil, fmt.Errorf("pola nomor di database tidak sah: %w", err)
	}
	digits := int(settings.RevisionDigits)
	return func(text string) LegacyText {
		text = strings.ToUpper(strings.TrimSpace(text))
		if _, whole := pattern.Parse(text); whole {
			return LegacyText{Number: text, Valid: true}
		}
		if number, revision, ok := pattern.SplitRevision(text, digits); ok {
			return LegacyText{Number: number, Revision: revision, HasRevision: true, Valid: true}
		}
		return LegacyText{Number: text}
	}, nil
}
