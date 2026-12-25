package template

import (
	"slices"
	"strings"
	"testing"
)

// Sesi Q1 · Format QCPC Koito (D-248, D-249), migrasi 00065.

// TestSeededQCPC: isi awal format QCPC Koito, rutenya, dan Koito set.
func TestSeededQCPC(t *testing.T) {
	f := newFormSetFixture(t)
	ctx := t.Context()
	ft := f.template(t, "QCPC Koito")
	v := f.version(t, "QCPC Koito")
	if ft.DocumentTypeKey != "cp" || ft.Methodology != MethodSQAM || v.RiskMethod != RiskNone || v.Status != StatusDraft || ft.Hidden {
		t.Errorf("template: %s %s %s %s hidden %v", ft.DocumentTypeKey, ft.Methodology, v.RiskMethod, v.Status, ft.Hidden)
	}
	if ft.RouteName != "QCPC Koito" || ft.RouteID == "" {
		t.Errorf("rute format: %q", ft.RouteName)
	}
	if got := keysOf(v, AreaHeader); !slices.Equal(got, []string{"phase", "packaging", "marking"}) {
		t.Errorf("field header: %v", got)
	}
	wantRow := []string{"", "", "machine_tool", "relevant_document", "control_point", "special_char_class", "specification_tolerance",
		"evaluation_technique", "initial_frequency", "sample_frequency", "data_record", "reaction_plan", "row_remarks"}
	if got := keysOf(v, AreaRow); !slices.Equal(got, wantRow) {
		t.Errorf("kolom:\n%v\ningin\n%v", got, wantRow)
	}
	if got := optionKeys(byKey(t, v, "phase")); !slices.Equal(got, []string{"pre_launch", "production"}) {
		t.Errorf("production code: %v", got)
	}
	var symbols []string
	for _, s := range v.Symbols {
		symbols = append(symbols, s.Key)
	}
	if !slices.Equal(symbols, []string{"important_character", "regulation"}) {
		t.Errorf("simbol: %v", symbols)
	}

	set := f.set(t, "koito")
	if set.Name != "Koito set" || set.Default || set.Hidden || len(set.Versions) != 1 || set.Versions[0].Status != StatusDraft {
		t.Errorf("form set: %+v", set)
	}
	if got := sheetNames(set.Versions[0]); !slices.Equal(got, []string{"PFD v1", "PFMEA v2", "QCPC Koito"}) {
		t.Errorf("isi Koito set: %v", got)
	}

	// Rute: tepat tiga penanda tangan, sesuai kotak SUPPLIER di form.
	rows, err := f.pool.Query(ctx, `SELECT s.stage || ' ' || s.print_title || ' ' || string_agg(p.key, ',' ORDER BY p.sort_order)
		FROM route_slots s JOIN route_slot_positions sp ON sp.slot_id = s.id JOIN positions p ON p.id = sp.position_id
		WHERE s.route_id = $1 GROUP BY s.id ORDER BY s.slot_order`, ft.RouteID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var slots []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		slots = append(slots, s)
	}
	want := []string{
		"prepared Process. Eng ppap_engineer,ppap_staff,project_engineer,project_leader",
		"checked Engineer project_engineer,project_leader",
		"approved NPI Manager npi_manager",
	}
	if !slices.Equal(slots, want) {
		t.Errorf("slot rute:\n%v\ningin\n%v", slots, want)
	}
}

// TestCopyKeepsRoute: salinan format membawa rutenya; format lain tanpa rute.
func TestCopyKeepsRoute(t *testing.T) {
	f := newFixture(t)
	source := f.template(t, "QCPC Koito")
	got, err := f.s.CreateFormatTemplate(t.Context(), f.master, NewTemplate{
		Name: "QCPC salinan", DocumentTypeID: source.DocumentTypeID, Methodology: MethodSQAM, CopyFromVersionID: source.Versions[0].ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.RouteID != source.RouteID || got.RouteName != "QCPC Koito" {
		t.Errorf("rute salinan: %q", got.RouteName)
	}
	if got.LayoutID != source.LayoutID || got.LayoutName != "QCPC Koito" {
		t.Errorf("layout salinan: %q", got.LayoutName)
	}
	v, err := f.s.GetFormatVersion(t.Context(), f.master, got.Versions[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if v.PrintForm != PrintQCPC || v.FormNumber != "F-PIK-QA-022" {
		t.Errorf("bentuk cetak salinan: %q, nomor form %q", v.PrintForm, v.FormNumber)
	}
	if other := f.template(t, "Control Plan v1"); other.RouteID != "" || other.LayoutID != "" {
		t.Errorf("Control Plan v1 punya rute atau layout sendiri: %q %q", other.RouteName, other.LayoutName)
	}
}

// TestFormNumber (sesi Q2): nomor form QCPC diganti selama draft, ikut ke
// versi berikutnya, dan tidak bisa diganti sesudah terbit. Bentuk cetak
// standar tidak punya nomor form.
func TestFormNumber(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	draft := f.version(t, "QCPC Koito")
	if draft.PrintForm != PrintQCPC || draft.FormNumber != "F-PIK-QA-022" {
		t.Fatalf("isi awal: %q %q", draft.PrintForm, draft.FormNumber)
	}
	v, err := f.s.SetFormNumber(ctx, f.master, draft.ID, "  F-UJI-001 ")
	if err != nil || v.FormNumber != "F-UJI-001" {
		t.Fatalf("mengganti nomor form: %q %v", v.FormNumber, err)
	}
	if v, err = f.s.SetFormNumber(ctx, f.master, draft.ID, ""); err != nil || v.FormNumber != "" {
		t.Errorf("mengosongkan nomor form: %q %v", v.FormNumber, err)
	}
	if _, err := f.s.SetFormNumber(ctx, f.master, draft.ID, strings.Repeat("F", 51)); err == nil {
		t.Error("nomor form 51 huruf diterima")
	}
	if _, err := f.s.SetFormNumber(ctx, f.master, draft.ID, "F-UJI-002"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.PublishFormatVersion(ctx, f.master, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SetFormNumber(ctx, f.master, draft.ID, "F-UJI-003"); err == nil {
		t.Error("nomor form versi terbit bisa diganti")
	}
	next, err := f.s.NewFormatVersion(ctx, f.master, draft.TemplateID)
	if err != nil {
		t.Fatal(err)
	}
	if next.PrintForm != PrintQCPC || next.FormNumber != "F-UJI-002" {
		t.Errorf("versi berikutnya: %q %q", next.PrintForm, next.FormNumber)
	}
	if standard := f.version(t, "Control Plan v1"); standard.PrintForm != PrintStandard || standard.FormNumber != "" {
		t.Errorf("Control Plan v1: %q %q", standard.PrintForm, standard.FormNumber)
	} else if _, err := f.s.SetFormNumber(ctx, f.master, standard.ID, "F-01"); err == nil {
		t.Error("bentuk standar menerima nomor form")
	}
}
