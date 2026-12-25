package printout

// Judul dan lebar kolom lembar isi, seperti form asli (D-241).

import (
	"strings"
	"unicode/utf8"

	"github.com/dkpauzi/revioten/internal/template"
)

// shortLabelMax: judul paling banyak sepanjang ini cukup pendek untuk ditulis
// ke bawah di kolom sempit PFMEA.
const shortLabelMax = 6

// ratingLabels: judul cetak kolom nilai PFMEA. Label di layar tetap Severity,
// Occurrence, dan Detection, karena label dalam satu versi harus unik.
var ratingLabels = map[string]string{template.ScaleSeverity: "SEV", template.ScaleOccurrence: "OCC", template.ScaleDetection: "DET"}

// printLabel memberi judul cetak satu kolom, dan apakah judul itu ditulis ke
// bawah. Label pendek yang dibuat sendiri di Format templates dipakai apa adanya.
func printLabel(documentType string, f template.Field) (string, bool) {
	label := f.Label
	// "Current Process Controls Prevention" di bawah grup "Current Process".
	if f.Group != "" {
		label = strings.TrimPrefix(label, f.Group+" ")
	}
	short := utf8.RuneCountInString(label) <= shortLabelMax
	switch f.Kind {
	case template.KindProductCharNo, template.KindProcessCharNo:
		// Tercetak "No" seperti SC-TR-020-04 (D-222).
		return "No", false
	case template.KindRating:
		if s := ratingLabels[f.RatingScale]; s != "" && !short {
			label = s
		}
		return label, true
	case template.KindRPN:
		if !short {
			label = "RPN"
		}
		return label, true
	case template.KindAP:
		if !short {
			label = "AP"
		}
		return label, true
	case template.KindSymbol:
		return label, short && documentType == "pfmea"
	}
	return label, false
}

// pfmeaWidths: lebar kolom PFMEA v1 menurut form asli, untuk A3 mendatar.
var pfmeaWidths = map[string]float64{
	"requirement": 2.25, "failure_mode": 2.25, "failure_effect": 2.5, "special_characteristic": 0.75, "failure_cause": 3.2,
	"prevention_control": 3.2, "detection_control": 3.7, "recommended_action": 1.8, "responsibility_target": 1.9, "action_taken": 1.7,
}

// columnWidth memberi lebar bawaan satu kolom. Format PFMEA lain (AIAG-VDA)
// punya jauh lebih banyak kolom, jadi memakai lebar menurut jenis kolomnya.
func columnWidth(in Input, f template.Field) float64 {
	if in.Format.PrintForm == template.PrintQCPC {
		return qcpcWidth(f)
	}
	if in.Snapshot.DocumentType == "pfmea" && in.Format.RiskMethod != template.RiskAP {
		if w := pfmeaWidths[f.Key]; w != 0 {
			return w
		}
		switch f.Kind {
		case template.KindOperationNumber:
			return 1.05
		case template.KindProcess:
			return 1.55
		case template.KindRPN:
			return 0.55
		}
	}
	return defaultWidth(f)
}

// printColumns menyusun kolom cetak dari field baris yang tampil.
func printColumns(in Input, fields []template.Field) []Column {
	var out []Column
	for _, f := range fields {
		label, vertical := printLabel(in.Snapshot.DocumentType, f)
		out = append(out, Column{Label: label, Group: f.Group, Vertical: vertical, Width: in.Layout.Width(f.Key, f.ID, columnWidth(in, f))})
	}
	return out
}

// headGroup adalah kolom berurutan dengan judul grup yang sama; tanpa grup,
// satu kolom yang judulnya setinggi dua baris.
type headGroup struct {
	Title       string
	First, Last int
}

// headGroups membagi kolom menjadi grup judul; nil bila tidak ada grup.
func headGroups(columns []Column) []headGroup {
	var out []headGroup
	has := false
	for i, c := range columns {
		has = has || c.Group != ""
		if n := len(out); n > 0 && c.Group != "" && out[n-1].Title == c.Group {
			out[n-1].Last = i
			continue
		}
		out = append(out, headGroup{Title: c.Group, First: i, Last: i})
	}
	if !has {
		return nil
	}
	return out
}

// headRowsMM memberi tinggi baris grup dan baris judul kolom.
func headRowsMM(columns []Column, widthsMM []float64, font float64) (group, label float64) {
	need := func(i int) float64 {
		c := columns[i]
		if c.Vertical {
			return float64(utf8.RuneCountInString(c.Label))*verticalMM(font) + cellPadMM
		}
		return heightOf([]string{c.Label}, []float64{widthsMM[i]}, font*1.1)
	}
	groups := headGroups(columns)
	if groups != nil {
		group = lineMM(font) + cellPadMM
	}
	for i, c := range columns {
		h := need(i)
		if groups != nil && c.Group == "" {
			h -= group
		}
		label = max(label, h)
	}
	return roundMM(group), roundMM(label)
}

// verticalMM: jarak antar huruf judul yang ditulis ke bawah.
func verticalMM(font float64) float64 { return font * ptMM * 1.2 }
