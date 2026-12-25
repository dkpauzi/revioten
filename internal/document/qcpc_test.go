package document

import (
	"reflect"
	"slices"
	"testing"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/template"
)

// Sesi Q1 · Format per dokumen dan QCPC Koito (D-248, D-249).

// formSetID mencari form set menurut key-nya.
func (f fixture) formSetID(t *testing.T, key string) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(t.Context(), "SELECT id FROM form_sets WHERE key = $1", key).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// publishKoito menerbitkan format dan versi 1 Koito set, lalu memberi ID set
// dan format QCPC-nya. PFD v1 sudah terbit di fixture. PFMEA v2 memakai AP,
// jadi diterbitkan pemegang V-3 (D-139).
func (f fixture) publishKoito(t *testing.T) (string, template.FormatVersion) {
	t.Helper()
	ctx := t.Context()
	templates := template.NewService(f.pool, access.NewChecker(f.pool))
	setID := f.formSetID(t, "koito")
	list, err := templates.ListFormSets(ctx, f.master)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list.Sets, func(s template.FormSet) bool { return s.ID == setID })
	v := list.Sets[i].Versions[0]
	if _, err := templates.PublishFormatVersion(ctx, f.approver, v.PFMEA.FormatVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := templates.PublishFormatVersion(ctx, f.master, v.CP.FormatVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := templates.PublishFormSetVersion(ctx, f.approver, v.ID); err != nil {
		t.Fatal(err)
	}
	format, err := templates.GetFormatVersion(ctx, f.master, v.CP.FormatVersionID)
	if err != nil {
		t.Fatal(err)
	}
	return setID, format
}

// setNumbers mendaftarkan satu set nomor; hasilnya ID nomor menurut jenis.
func (f fixture) setNumbers(t *testing.T, key string) map[string]string {
	t.Helper()
	reg, err := f.numbers.RegisterSet(t.Context(), f.author, numbering.NewSet{CustomerID: f.custAB, IdempotencyKey: key + "-" + t.Name()})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, n := range reg.Numbers {
		if n.Status == "reserved" {
			out[n.DocumentTypeKey] = n.ID
		}
	}
	return out
}

// newKoitoSet membuat PFD, PFMEA, dan QCPC satu set. Hanya dokumen pertama
// yang menyebut form set-nya.
func (f fixture) newKoitoSet(t *testing.T, setID string) map[string]Document {
	t.Helper()
	numbers := f.setNumbers(t, "koito")
	out := map[string]Document{}
	for i, key := range []string{"cp", "pfd", "pfmea"} {
		in := NewDocument{NumberID: numbers[key], ModelIDs: []string{f.k125}}
		if i == 0 {
			in.FormSetID = setID
		}
		d, err := f.s.Create(t.Context(), f.author, in)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		out[key] = d
	}
	return out
}

// TestChooseFormSet: format dipilih per dokumen, dokumen lain di set yang
// sama mengikuti, dan QCPC Koito membawa rutenya sendiri tanpa alasan.
func TestChooseFormSet(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	var route string
	if err := f.pool.QueryRow(ctx, "SELECT id FROM approval_routes WHERE name = 'Up to GM'").Scan(&route); err != nil {
		t.Fatal(err)
	}
	if err := f.q.SetCustomerDefaultRoute(ctx, db.SetCustomerDefaultRouteParams{ID: f.custAB, DefaultRouteID: &route}); err != nil {
		t.Fatal(err)
	}
	setID, qcpc := f.publishKoito(t)
	docs := f.newKoitoSet(t, setID)
	if docs["cp"].FormatVersionID != qcpc.ID {
		t.Errorf("format CP: %s, ingin QCPC Koito", docs["cp"].FormatVersionID)
	}
	for key, want := range map[string]string{"pfd": "Up to GM", "pfmea": "Up to GM", "cp": "QCPC Koito"} {
		d := docs[key]
		if d.FormSetName != "Koito set" {
			t.Errorf("%s: form set %q", key, d.FormSetName)
		}
		if d.Route == nil || d.Route.Name != want || d.RouteReason != "" {
			t.Errorf("%s: rute %+v %q, ingin %s tanpa alasan", key, d.Route, d.RouteReason, want)
		}
	}
	// Rute lain untuk QCPC tetap butuh alasan, juga rute bawaan customer.
	single := f.register(t, "cp")
	other := NewDocument{NumberID: single.ID, ModelIDs: []string{f.k125}, FormSetID: setID, RouteID: route}
	if _, err := f.s.Create(ctx, f.author, other); !slices.Equal(codes(t, err), []string{"route_reason:required"}) {
		t.Errorf("rute customer untuk QCPC tanpa alasan: %v", err)
	}
	// Tanpa pilihan, dokumen memakai form set customer seperti sebelumnya.
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: f.cpNumber.ID, ModelIDs: []string{f.k125}})
	if err != nil || d.FormSetName != "AIAG 4th set" || d.Route.Name != "Up to GM" {
		t.Errorf("tanpa pilihan: %s %+v, %v", d.FormSetName, d.Route, err)
	}
	// Daftar dokumen memberi pendaftaran nomor dan form set-nya untuk layar.
	list, err := f.s.List(ctx, f.author, f.custAB)
	if err != nil {
		t.Fatal(err)
	}
	batches := map[string]int{}
	for _, s := range list {
		if s.BatchID == "" || s.FormSetVersionID == "" {
			t.Errorf("%s: batch %q, form set %q", s.Number, s.BatchID, s.FormSetVersionID)
		}
		batches[s.BatchID]++
	}
	if len(batches) != 2 {
		t.Errorf("pendaftaran: %v, ingin dua", batches)
	}
}

// TestChooseFormSetRules: form set yang belum terbit, tersembunyi, tidak ada,
// atau berbeda dari dokumen lain di set yang sama ditolak.
func TestChooseFormSetRules(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	numbers := f.setNumbers(t, "rules")
	in := NewDocument{NumberID: numbers["pfd"], ModelIDs: []string{f.k125}}
	refused := func(name, formSetID, want string) {
		t.Helper()
		in := in
		in.FormSetID = formSetID
		if _, err := f.s.Create(ctx, f.author, in); err == nil || !slices.Equal(codes(t, err), []string{want}) {
			t.Errorf("%s: %v", name, err)
		}
	}
	refused("bukan ID", "x", "form_set:invalid_format")
	refused("tidak ada", "01a180aa-a98b-7bf2-8e0d-b97a25ecc489", "form_set:invalid_format")
	refused("belum terbit", f.formSetID(t, "koito"), "form_set:not_allowed")

	koito, _ := f.publishKoito(t)
	if _, err := f.pool.Exec(ctx, "UPDATE form_sets SET hidden = true WHERE id = $1", koito); err != nil {
		t.Fatal(err)
	}
	refused("tersembunyi", koito, "form_set:not_allowed")
	if _, err := f.pool.Exec(ctx, "UPDATE form_sets SET hidden = false WHERE id = $1", koito); err != nil {
		t.Fatal(err)
	}

	in.FormSetID = f.formSetID(t, "aiag_4th")
	if _, err := f.s.Create(ctx, f.author, in); err != nil {
		t.Fatal(err)
	}
	in.NumberID = numbers["cp"]
	refused("set lain sudah AIAG 4th", koito, "form_set:not_allowed")
	in.FormSetID = f.formSetID(t, "aiag_4th")
	if _, err := f.s.Create(ctx, f.author, in); err != nil {
		t.Errorf("form set yang sama: %v", err)
	}
}

// TestChooseFormSetConcurrent: dua dokumen satu set dibuat bersamaan dengan
// form set berbeda; satu ditolak, jadi set tidak pernah memakai dua kombinasi.
func TestChooseFormSetConcurrent(t *testing.T) {
	f := newFixture(t)
	koito, _ := f.publishKoito(t)
	numbers := f.setNumbers(t, "bersamaan")
	done := make(chan error, 2)
	for key, set := range map[string]string{"pfd": f.formSetID(t, "aiag_4th"), "cp": koito} {
		go func() {
			_, err := f.s.Create(t.Context(), f.author, NewDocument{NumberID: numbers[key], ModelIDs: []string{f.k125}, FormSetID: set})
			done <- err
		}()
	}
	var failed []string
	for range 2 {
		if err := <-done; err != nil {
			failed = append(failed, codes(t, err)...)
		}
	}
	if !slices.Equal(failed, []string{"form_set:not_allowed"}) {
		t.Errorf("penolakan: %v, ingin tepat satu", failed)
	}
}

// TestMigrateSetFormSet: set dokumen lama juga bisa memilih formatnya.
func TestMigrateSetFormSet(t *testing.T) {
	f := newFixture(t)
	koito, qcpc := f.publishKoito(t)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RoleMigration))
	f.migrationMode(t, true)
	in := LegacySet{CustomerID: f.custAB, OneSet: true, ModelIDs: []string{f.k125}, FormSetID: "x", Documents: []LegacySetDocument{
		legacySetDoc("pfd", "SH-AB-020", 2), legacySetDoc("cp", "", 4),
	}}
	if _, err := f.s.MigrateSet(t.Context(), staff, in); code(t, err) != "form_set:invalid_format" {
		t.Errorf("form set salah: %v", err)
	}
	in.FormSetID = koito
	docs, err := f.s.MigrateSet(t.Context(), staff, in)
	if err != nil {
		t.Fatal(err)
	}
	if docs[0].FormSetName != "Koito set" || docs[1].FormatVersionID != qcpc.ID || docs[1].Route == nil || docs[1].Route.Name != "QCPC Koito" {
		t.Errorf("dokumen lama: %s, %+v", docs[0].FormSetName, docs[1].Route)
	}
}

// TestRowContents: POINT dan STANDARD diambil dari karakteristik yang ada, dan
// poin dengan dua karakteristik menjadi dua baris (D-248).
func TestRowContents(t *testing.T) {
	field := func(id, kind string) template.Field {
		return template.Field{ID: id, Key: id, Kind: kind, Area: template.AreaRow}
	}
	qcpc := template.FormatVersion{Fields: []template.Field{
		field("control_point", template.KindText), field("specification_tolerance", template.KindText), field("reaction_plan", template.KindText),
	}}
	plain := template.FormatVersion{Fields: []template.Field{field("product_characteristic", template.KindText), field("process_characteristic", template.KindText)}}
	for name, c := range map[string]struct {
		format template.FormatVersion
		point  map[string]any
		want   []rowPiece
	}{
		"kosong": {qcpc, nil, []rowPiece{{1, map[string]any{}}}},
		"kolom POINT sendiri menang": {qcpc,
			map[string]any{"control_point": "Volume", "specification_tolerance": "70 to 130 %", "product_characteristic": "lain", "process_characteristic": "lain"},
			[]rowPiece{{1, map[string]any{"control_point": "Volume", "specification_tolerance": "70 to 130 %"}}}},
		"produk, Control Plan v1": {qcpc,
			map[string]any{"product_characteristic": "Height", "product_specification": "1 mm", "reaction_plan": "Stop"},
			[]rowPiece{{1, map[string]any{"control_point": "Height", "specification_tolerance": "1 mm", "reaction_plan": "Stop"}}}},
		// Proses selalu bagian 2, juga bila poinnya tidak berisi produk.
		"proses, Control Plan v2": {qcpc,
			map[string]any{"product_characteristic": "", "process_characteristic": "Pressure", "specification_tolerance": "5 kg"},
			[]rowPiece{{2, map[string]any{"control_point": "Pressure", "specification_tolerance": "5 kg"}}}},
		"produk dan proses menjadi dua baris": {qcpc,
			map[string]any{"product_characteristic": "Height", "product_specification": "1 mm", "process_characteristic": "Pressure", "process_specification": "5 kg", "reaction_plan": "Stop"},
			[]rowPiece{
				{1, map[string]any{"control_point": "Height", "specification_tolerance": "1 mm", "reaction_plan": "Stop"}},
				{2, map[string]any{"control_point": "Pressure", "specification_tolerance": "5 kg", "reaction_plan": "Stop"}}}},
		"format lain tidak berubah": {plain,
			map[string]any{"product_characteristic": "Height", "process_characteristic": "Pressure"},
			[]rowPiece{{1, map[string]any{"product_characteristic": "Height", "process_characteristic": "Pressure"}}}},
	} {
		if got := rowContents(c.format, c.point); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n%v\ningin\n%v", name, got, c.want)
		}
	}
}

// dualPoint menambah proses Printing dengan satu poin Control Plan yang
// berisi karakteristik produk dan proses, lalu menerbitkannya.
func (f fixture) dualPoint(t *testing.T) (svc *template.ProcessService, maintainer access.Actor, version template.ProcessVersion, pointID string) {
	t.Helper()
	ctx := t.Context()
	maintainer = newActor(t, f.pool, "ppap.engineer", access.AccountWork, all(access.RoleTemplateMaintainer))
	svc = template.NewProcessService(f.pool, access.NewChecker(f.pool))
	tpl, err := svc.CreateProcessTemplate(ctx, maintainer, f.process)
	if err != nil {
		t.Fatal(err)
	}
	v, err := svc.AddSubprocess(ctx, maintainer, tpl.Versions[0].ID, "Printing")
	if err != nil {
		t.Fatal(err)
	}
	v, err = svc.AddPoint(ctx, maintainer, v.ID, template.NewPoint{SubprocessID: v.Subprocesses[0].ID, DocumentTypeID: f.numberTypeID(t, "cp"), Text: "Solder paste", Content: map[string]any{
		"product_characteristic": "Paste height", "product_specification": "0.12 mm",
		"process_characteristic": "Squeegee pressure", "process_specification": "5 to 7 kg", "machine_tool": "Printer",
	}})
	if err != nil {
		t.Fatal(err)
	}
	pointID = v.Subprocesses[0].Points[0].ID
	if v, err = svc.PublishProcessVersion(ctx, maintainer, v.ID); err != nil {
		t.Fatal(err)
	}
	return svc, maintainer, v, pointID
}

// pointTexts memberi isi POINT dan STANDARD setiap baris.
func pointTexts(d Document, format template.FormatVersion) []string {
	id := map[string]string{}
	for _, f := range format.Fields {
		id[f.Key] = f.ID
	}
	out := []string{}
	for _, r := range d.Rows {
		p, _ := r.Content[id["control_point"]].(string)
		s, _ := r.Content[id["specification_tolerance"]].(string)
		out = append(out, p+" | "+s)
	}
	return out
}

// TestComposeQCPC: poin dengan dua karakteristik menjadi dua baris tertaut,
// dan perbandingan, pencoretan, serta propagasi berlaku untuk keduanya.
func TestComposeQCPC(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	koito, format := f.publishKoito(t)
	docs := f.newKoitoSet(t, koito)
	svc, maintainer, v1, point := f.dualPoint(t)
	cp := docs["cp"]
	compose := func(in Compose) Document {
		t.Helper()
		in.VersionID = v1.ID
		if _, err := f.s.Compose(ctx, f.author, cp.ID, in); err != nil {
			t.Fatal(err)
		}
		return f.get(t, cp.ID)
	}
	two := []string{"Paste height | 0.12 mm", "Squeegee pressure | 5 to 7 kg"}
	d := compose(Compose{Include: []string{point}})
	if got := pointTexts(d, format); !slices.Equal(got, two) {
		t.Fatalf("baris: %v", got)
	}
	// Merakit lagi tidak menggandakan baris.
	if got := pointTexts(compose(Compose{Include: []string{point}}), format); !slices.Equal(got, two) {
		t.Errorf("rakit dua kali: %v", got)
	}
	diffs, err := f.s.Differences(ctx, f.author, cp.ID)
	if err != nil || len(diffs) != 2 || diffs[0].Status != LinkSame || diffs[1].Status != LinkSame {
		t.Errorf("perbedaan: %+v, %v", diffs, err)
	}
	// Dicoret: kedua baris hilang, lalu dipakai lagi.
	if d := compose(Compose{Exclude: []Exclusion{{PointID: point}}}); len(d.Rows) != 0 {
		t.Errorf("dicoret, masih %d baris", len(d.Rows))
	}
	if got := pointTexts(compose(Compose{Include: []string{point}}), format); !slices.Equal(got, two) {
		t.Errorf("dipakai lagi: %v", got)
	}

	// Versi 2 mengubah spesifikasi proses: hanya baris kedua yang berubah.
	v2, err := svc.NewProcessVersion(ctx, maintainer, v1.TemplateID)
	if err != nil {
		t.Fatal(err)
	}
	draft := v2.ID
	if _, err := svc.UpdatePoint(ctx, maintainer, draft, point, template.PointUpdate{Text: "Solder paste", Content: &map[string]any{
		"product_characteristic": "Paste height", "product_specification": "0.12 mm",
		"process_characteristic": "Squeegee pressure", "process_specification": "6 to 8 kg", "machine_tool": "Printer",
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishProcessVersion(ctx, maintainer, draft); err != nil {
		t.Fatal(err)
	}
	plan, err := PlanTemplate(ctx, f.q, cp.ID, draft)
	if err != nil || plan.Updates != 1 || plan.Conflicts != 0 || plan.Removed != 0 {
		t.Fatalf("rencana: %+v, %v", plan, err)
	}
	if _, _, _, err := ApplyTemplate(ctx, f.q, cp.ID, draft, false); err != nil {
		t.Fatal(err)
	}
	if got := pointTexts(f.get(t, cp.ID), format); !slices.Equal(got, []string{two[0], "Squeegee pressure | 6 to 8 kg"}) {
		t.Errorf("sesudah propagasi: %v", got)
	}
}

// TestComposeQCPCFromPFD: rakit dari PFD memakai aturan dua baris yang sama,
// dan salinan ke model lain membawa kedua baris.
func TestComposeQCPCFromPFD(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	koito, format := f.publishKoito(t)
	docs := f.newKoitoSet(t, koito)
	f.dualPoint(t)
	f.fillPFD(t, docs["pfd"], [4]string{"10", f.process, "process", ""})
	if _, err := f.s.ComposeFromPFD(ctx, f.author, docs["cp"].ID, []StepChoice{{Operation: "10", ProcessID: f.process}}); err != nil {
		t.Fatal(err)
	}
	d := f.get(t, docs["cp"].ID)
	if got := pointTexts(d, format); !slices.Equal(got, []string{"Paste height | 0.12 mm", "Squeegee pressure | 5 to 7 kg"}) {
		t.Errorf("baris: %v", got)
	}
	for _, r := range d.Rows {
		if r.TemplatePointID == "" || r.OperationNumber != "10" {
			t.Errorf("baris %d: poin %q, langkah %q", r.Position, r.TemplatePointID, r.OperationNumber)
		}
	}
}

// TestQCPCProcessPoint: baris dari karakteristik proses tetap baris proses,
// walau versi template berikutnya menambah karakteristik produk. Baris yang
// ditautkan dengan tangan ikut memakai karakteristik yang sama dengan isinya.
func TestQCPCProcessPoint(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	koito, format := f.publishKoito(t)
	cp := f.newKoitoSet(t, koito)["cp"]
	svc, maintainer, v1, point := f.dualPoint(t)
	id := map[string]string{}
	for _, fl := range format.Fields {
		id[fl.Key] = fl.ID
	}
	// Baris lama diketik apa adanya, lalu ditautkan (M7.4): isinya paling mirip
	// karakteristik proses.
	if _, err := f.s.AddRow(ctx, f.author, cp.ID, NewRow{ProcessID: f.process, Content: map[string]any{
		id["control_point"]: "Squeegee pressure", id["specification_tolerance"]: "5 to 7 kg", id["machine_tool"]: "Printer",
	}}); err != nil {
		t.Fatal(err)
	}
	row := f.get(t, cp.ID).Rows[0]
	if _, err := f.s.LinkRows(ctx, f.author, cp.ID, []RowLink{{RowID: row.ID, PointID: point, VersionID: v1.ID}}); err != nil {
		t.Fatal(err)
	}
	diffs, err := f.s.Differences(ctx, f.author, cp.ID)
	if err != nil || len(diffs) != 1 || diffs[0].Status != LinkSame {
		t.Fatalf("perbedaan baris yang ditautkan: %+v, %v", diffs, err)
	}

	// publish menerbitkan versi berikutnya dengan isi poin baru.
	publish := func(content map[string]any) string {
		t.Helper()
		v, err := svc.NewProcessVersion(ctx, maintainer, v1.TemplateID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.UpdatePoint(ctx, maintainer, v.ID, point, template.PointUpdate{Text: "Solder paste", Content: &content}); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.PublishProcessVersion(ctx, maintainer, v.ID); err != nil {
			t.Fatal(err)
		}
		return v.ID
	}
	apply := func(versionID string) {
		t.Helper()
		if _, _, _, err := ApplyTemplate(ctx, f.q, cp.ID, versionID, false); err != nil {
			t.Fatal(err)
		}
	}
	// Versi 2 hanya berisi proses, versi 3 menambah produk lagi.
	apply(publish(map[string]any{"process_characteristic": "Squeegee pressure", "process_specification": "6 to 8 kg", "machine_tool": "Printer"}))
	if got := pointTexts(f.get(t, cp.ID), format); !slices.Equal(got, []string{"Squeegee pressure | 6 to 8 kg"}) {
		t.Errorf("versi 2: %v", got)
	}
	apply(publish(map[string]any{
		"product_characteristic": "Paste height", "product_specification": "0.12 mm",
		"process_characteristic": "Squeegee pressure", "process_specification": "7 to 9 kg", "machine_tool": "Printer",
	}))
	if got := pointTexts(f.get(t, cp.ID), format); !slices.Equal(got, []string{"Squeegee pressure | 7 to 9 kg"}) {
		t.Errorf("versi 3: %v", got)
	}
	// Versi 4 tanpa karakteristik proses: barisnya ditandai, bukan diisi produk.
	v4 := publish(map[string]any{"product_characteristic": "Paste height", "product_specification": "0.12 mm", "machine_tool": "Printer"})
	plan, err := PlanTemplate(ctx, f.q, cp.ID, v4)
	if err != nil || plan.Removed != 1 || plan.Updates != 0 {
		t.Errorf("versi 4: %+v, %v", plan, err)
	}
}
