package template

import (
	"slices"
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
	if other := f.template(t, "Control Plan v1"); other.RouteID != "" {
		t.Errorf("Control Plan v1 punya rute sendiri: %q", other.RouteName)
	}
}
