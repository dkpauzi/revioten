package document

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/template"
)

// Sesi Q3 · Isi lembar depan QCPC (D-248): lambang per langkah PFD dan daftar
// part, dibekukan bersama revisi, ikut perbandingan, salinan, dan bagian per
// PCB. Data part di sini karangan.

// symbols memberi lambang setiap langkah, menurut urutan PFD: "nomor:lambang".
func symbols(d Document) []string {
	out := []string{}
	for _, s := range d.Flow {
		out = append(out, s.Operation+":"+s.QCPCSymbol)
	}
	return out
}

// front menyimpan isi lembar depan dan gagal bila ditolak.
func (f fixture) front(t *testing.T, id string, in FrontSheetInput) Document {
	t.Helper()
	if in.Version == 0 {
		in.Version = f.get(t, id).FrontSheet.Version
	}
	d, err := f.s.SetFrontSheet(t.Context(), f.author, id, in)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// releaseDraft mencatat rilis draft dengan scan palsu.
func (f fixture) releaseDraft(t *testing.T, recorder access.Actor, id string) Document {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `UPDATE document_revisions
		SET scan_file_name = 'signed.pdf', scan_content_type = 'application/pdf', scan_size_bytes = 10,
		    scan_sha256 = repeat('a', 64), scan_uploaded_by_person_id = created_by_person_id, scan_uploaded_at = now()
		WHERE document_id = $1 AND status = 'draft'`, id); err != nil {
		t.Fatal(err)
	}
	d, err := f.s.Release(t.Context(), recorder, id)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// openDraft membuka draft revisi berikutnya, seperti perubahan yang diterima.
func (f fixture) openDraft(t *testing.T, id string, revision int) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `INSERT INTO document_revisions (document_id, revision, created_by_person_id) VALUES ($1, $2, $3)`, id, revision, f.author.PersonID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(t.Context(), `UPDATE documents SET status = 'draft', revision = $2 WHERE id = $1`, id, revision); err != nil {
		t.Fatal(err)
	}
}

var threeSteps = [][4]string{{"10", "", "process", ""}, {"20", "", "decision", "scrap"}, {"30", "", "process", ""}}

func (f fixture) koitoWithSteps(t *testing.T) map[string]Document {
	t.Helper()
	koito, _ := f.publishKoito(t)
	docs := f.newKoitoSet(t, koito)
	f.fillPFD(t, docs["pfd"], threeSteps...)
	return docs
}

func TestFrontSheet(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	docs := f.koitoWithSteps(t)
	cp, pfd := docs["cp"], docs["pfd"]

	// Awalnya: Decision menjadi quality inspection, simbol lain proses.
	d := f.get(t, cp.ID)
	if got := symbols(d); !slices.Equal(got, []string{"10:process", "20:quality", "30:process"}) {
		t.Fatalf("lambang awal: %v", got)
	}
	if d.FrontSheet == nil || d.FrontSheet.Version != 1 || len(d.FrontSheet.Parts) != 0 {
		t.Fatalf("lembar depan awal: %+v", d.FrontSheet)
	}
	for _, m := range d.Set {
		if m.FrontSheet != (m.DocumentType.Key == "cp") {
			t.Errorf("tanda lembar depan %s: %v", m.DocumentType.Key, m.FrontSheet)
		}
	}
	// PFD dan PFMEA tidak punya lembar depan.
	if f.get(t, pfd.ID).FrontSheet != nil {
		t.Error("PFD punya lembar depan")
	}
	if _, err := f.s.SetFrontSheet(ctx, f.author, pfd.ID, FrontSheetInput{Version: 1}); !slices.Equal(codes(t, err), []string{"front_sheet:not_allowed"}) {
		t.Errorf("menyimpan di PFD: %v", err)
	}
	if _, err := f.s.SetFrontSheet(ctx, f.viewer, cp.ID, FrontSheetInput{Version: 1}); err != access.ErrForbidden {
		t.Errorf("tanpa hak E-2: %v", err)
	}

	// Isian yang salah menunjuk barisnya.
	rows := d.Flow
	_, err := f.s.SetFrontSheet(ctx, f.author, cp.ID, FrontSheetInput{Version: 1,
		Symbols: map[string]string{rows[0].RowID: "star"},
		Parts: []FrontPart{
			{Number: "PCB-0001", Sourcing: "both"},
			{Material: "FR-4"},
			{Number: strings.Repeat("9", 101), Supplier: "a\nb"},
			{Number: "PCB-0002", SectionKey: "tidak-ada"},
		}})
	if got := codes(t, err); !slices.Equal(got, []string{"parts[0].sourcing:invalid_format", "parts[1].number:required", "parts[2].number:too_long",
		"parts[2].supplier:invalid_format", "parts[3].section:not_allowed", "symbols:invalid_format"}) {
		t.Errorf("isian salah: %v", got)
	}
	if _, err := f.s.SetFrontSheet(ctx, f.author, cp.ID, FrontSheetInput{Version: 1, Parts: make301()}); !slices.Equal(codes(t, err), []string{"parts:not_allowed"}) {
		t.Errorf("lebih dari 300 part: %v", err)
	}

	// Baris kosong dilewati, spasi tepi dibuang, dan pilihan yang sama dengan
	// bawaan tidak disimpan, supaya tetap mengikuti PFD.
	d = f.front(t, cp.ID, FrontSheetInput{
		Symbols: map[string]string{rows[0].RowID: "storage", rows[1].RowID: "quality", rows[2].RowID: "shipment", "00000000-0000-7000-8000-000000000000": "wip"},
		Parts: []FrontPart{
			{Number: " PCB-0001 ", Name: "PCB 4 layer", Material: "FR-4", Sourcing: SourcingOut, Supplier: "PT. PCB CONTOH"},
			{},
			{Name: "Solder paste", Sourcing: SourcingOut},
		}})
	if got := symbols(d); !slices.Equal(got, []string{"10:storage", "20:quality", "30:shipment"}) {
		t.Errorf("lambang: %v", got)
	}
	if len(d.FrontSheet.Symbols) != 2 || d.FrontSheet.Version != 2 {
		t.Errorf("pilihan yang disimpan: %+v", d.FrontSheet)
	}
	want := []FrontPart{{Number: "PCB-0001", Name: "PCB 4 layer", Material: "FR-4", Sourcing: SourcingOut, Supplier: "PT. PCB CONTOH"}, {Name: "Solder paste", Sourcing: SourcingOut}}
	if !slices.Equal(d.FrontSheet.Parts, want) {
		t.Errorf("part: %+v", d.FrontSheet.Parts)
	}
	// Versi lama ditolak (penguncian optimistik).
	if _, err := f.s.SetFrontSheet(ctx, f.author, cp.ID, FrontSheetInput{Version: 1}); !slices.Equal(codes(t, err), []string{"front_sheet_version:changed"}) {
		t.Errorf("versi lama: %v", err)
	}

	// Lambang menempel pada baris PFD: penomoran ulang dan urutan baru tidak
	// menukarnya, dan langkah tanpa pilihan mengikuti simbol PFD.
	p := f.get(t, pfd.ID)
	if _, err := f.s.Reorder(ctx, f.author, pfd.ID, Order{RowIDs: []string{p.Rows[2].ID, p.Rows[0].ID, p.Rows[1].ID}, Renumber: false}); err != nil {
		t.Fatal(err)
	}
	p = f.get(t, pfd.ID)
	if _, err := f.s.UpdateRow(ctx, f.author, pfd.ID, p.Rows[0].ID, RowUpdate{OperationNumber: "5", Content: p.Rows[0].Content, Version: p.Rows[0].Version}); err != nil {
		t.Fatal(err)
	}
	if got := symbols(f.get(t, cp.ID)); !slices.Equal(got, []string{"5:shipment", "10:storage", "20:quality"}) {
		t.Errorf("sesudah PFD diubah: %v", got)
	}
}

func make301() []FrontPart {
	out := make([]FrontPart, 301)
	for i := range out {
		out[i].Number = "P"
	}
	return out
}

// TestFrontSheetRevision: revisi terbit membekukan lambang dan daftar part,
// dan perbandingan revisi menampilkan perubahannya.
func TestFrontSheetRevision(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	docs := f.koitoWithSteps(t)
	cp, pfd := docs["cp"], docs["pfd"]
	recorder := newActor(t, f.pool, "dcc.uji", access.AccountWork, all(access.RoleDocumentControl))
	rows := f.get(t, cp.ID).Flow
	f.front(t, cp.ID, FrontSheetInput{
		Symbols: map[string]string{rows[0].RowID: "storage"},
		Parts: []FrontPart{
			{Number: "PCB-0001", Name: "PCB 4 layer", Sourcing: SourcingOut, Supplier: "PT. PCB CONTOH"},
			{Number: "RES-0103", Name: "Resistor 10k", Sourcing: SourcingOut},
			{Number: "CAP-0104", Name: "Capacitor 100nF"},
		}})
	f.releaseDraft(t, recorder, cp.ID)

	// Perubahan sesudah rilis: PFD berubah, dan draft revisi 1 dibuka.
	p := f.get(t, pfd.ID)
	if _, err := f.s.DeleteRow(ctx, f.author, pfd.ID, p.Rows[2].ID); err != nil {
		t.Fatal(err)
	}
	// Selama belum ada draft, halaman dokumen menampilkan alur revisi terbit.
	if got := symbols(f.get(t, cp.ID)); !slices.Equal(got, []string{"10:storage", "20:quality", "30:process"}) {
		t.Errorf("tanpa draft: %v", got)
	}
	f.openDraft(t, cp.ID, 1)
	if got := symbols(f.get(t, cp.ID)); !slices.Equal(got, []string{"10:storage", "20:quality"}) {
		t.Errorf("draft mengikuti PFD: %v", got)
	}
	f.front(t, cp.ID, FrontSheetInput{
		Symbols: map[string]string{rows[0].RowID: "quantity"},
		Parts: []FrontPart{
			{Number: "CAP-0104", Name: "Capacitor 100nF"},
			{Number: "PCB-0001", Name: "PCB 4 layer", Sourcing: SourcingOut, Supplier: "CV. PCB LAIN"},
			{Number: "LED-0200", Name: "LED white"},
		}})

	released, err := f.s.Released(ctx, f.viewer, cp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := symbols(released); !slices.Equal(got, []string{"10:storage", "20:quality", "30:process"}) {
		t.Errorf("lambang revisi terbit: %v", got)
	}
	if ps := released.FrontSheet.Parts; len(ps) != 3 || ps[0].Supplier != "PT. PCB CONTOH" {
		t.Errorf("part revisi terbit: %+v", ps)
	}

	diff, err := f.s.Diff(ctx, f.author, cp.ID, 0, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Rows) != 0 {
		t.Errorf("baris tabel ikut berubah: %+v", diff.Rows)
	}
	got := map[string]string{}
	for _, r := range diff.FrontSheet {
		text := r.Status
		for _, c := range r.Cells {
			text += fmt.Sprintf(" %s: %v > %v", c.Label, c.Old, c.New)
		}
		got[r.Kind+" "+r.Number+" "+r.Name] = text
	}
	want := map[string]string{
		"symbol 10 ":                 "changed Symbol: STORAGE > QUANTITY INSPECTION",
		"symbol 30 ":                 "removed",
		"part PCB-0001 PCB 4 layer":  "changed SUPPLIER: PT. PCB CONTOH > CV. PCB LAIN",
		"part LED-0200 LED white":    "added",
		"part RES-0103 Resistor 10k": "removed",
	}
	delete(got, "part CAP-0104 Capacitor 100nF") // hanya dipindah, bila dianggap pindah
	if !maps.Equal(got, want) {
		t.Errorf("perubahan lembar depan: %v", got)
	}
	// Disaring per proses: daftar part tidak punya proses, jadi tidak tampil.
	diff, err = f.s.Diff(ctx, f.author, cp.ID, 0, nil, f.process)
	if err != nil || len(diff.FrontSheet) != 0 {
		t.Errorf("per proses: %+v, %v", diff, err)
	}
}

// TestFrontSheetSnapshot: dokumen tanpa lembar depan tidak mendapat field
// baru di snapshot, jadi hash-nya tidak berubah (R-REV-02).
func TestFrontSheetSnapshot(t *testing.T) {
	f := newFixture(t)
	set := f.newSet(t)
	f.fillPFD(t, set["pfd"], threeSteps...)
	for _, key := range []string{"pfd", "pfmea", "cp"} {
		text, err := json.Marshal(buildSnapshot(f.get(t, set[key].ID)))
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"parts\"", "qcpc_symbol", "pfd_row_id"} {
			if strings.Contains(string(text), `"`+field) {
				t.Errorf("snapshot %s memuat %s", key, field)
			}
		}
	}
	if d := f.get(t, set["cp"].ID); len(d.Flow) != 3 || d.FrontSheet != nil {
		t.Errorf("CP biasa: %d langkah, lembar depan %+v", len(d.Flow), d.FrontSheet)
	}
}

// TestFrontSheetCopy: salinan ke model lain membawa lambang ke baris PFD yang
// baru, tetapi tidak membawa daftar part (milik model asal).
func TestFrontSheetCopy(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	source := f.koitoWithSteps(t)
	rows := f.get(t, source["cp"].ID).Flow
	f.front(t, source["cp"].ID, FrontSheetInput{Symbols: map[string]string{rows[2].RowID: "shipment"}, Parts: []FrontPart{{Number: "PCB-0001"}}})

	target := map[string]Document{}
	setID := f.formSetID(t, "koito")
	for key, number := range f.setNumbers(t, "tujuan") {
		d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: number, ModelIDs: []string{f.k200}, FormSetID: setID})
		if err != nil {
			t.Fatal(err)
		}
		target[key] = d
	}
	if _, err := f.s.CopyFrom(ctx, f.author, target["pfd"].ID, source["pfd"].ID); err != nil {
		t.Fatal(err)
	}
	d := f.get(t, target["cp"].ID)
	if got := symbols(d); !slices.Equal(got, []string{"10:process", "20:quality", "30:shipment"}) {
		t.Errorf("lambang salinan: %v", got)
	}
	if len(d.FrontSheet.Parts) != 0 {
		t.Errorf("daftar part ikut disalin: %+v", d.FrontSheet.Parts)
	}
	// Mengubah salinan tidak mengubah sumbernya.
	f.front(t, d.ID, FrontSheetInput{Symbols: map[string]string{d.Flow[2].RowID: "storage"}})
	if got := symbols(f.get(t, source["cp"].ID)); got[2] != "30:shipment" {
		t.Errorf("sumber ikut berubah: %v", got)
	}
}

// TestFrontSheetSections: daftar part mengikuti bagian per PCB (D-155), dan
// bagian yang masih punya daftar part tidak bisa dihapus.
func TestFrontSheetSections(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	docs := f.koitoWithSteps(t)
	cp := docs["cp"]
	f.front(t, cp.ID, FrontSheetInput{Parts: []FrontPart{{Number: "PCB-0001"}}})
	if _, err := f.s.AddSection(ctx, f.author, docs["pfd"].ID, NewSection{Name: "Main board"}); err != nil {
		t.Fatal(err)
	}
	d, err := f.s.AddSection(ctx, f.author, cp.ID, NewSection{Name: "Sub board"})
	if err != nil {
		t.Fatal(err)
	}
	main, sub := d.Sections[0], d.Sections[1]
	if ps := d.FrontSheet.Parts; len(ps) != 1 || ps[0].SectionKey != main.Key {
		t.Fatalf("part sesudah dibagi: %+v", ps)
	}
	if _, err := f.s.SetFrontSheet(ctx, f.author, cp.ID, FrontSheetInput{Version: d.FrontSheet.Version, Parts: []FrontPart{{Number: "X"}}}); !slices.Equal(codes(t, err), []string{"parts[0].section:required"}) {
		t.Errorf("part tanpa bagian: %v", err)
	}
	parts := []FrontPart{{SectionKey: sub.Key, Number: "LED-0200"}, {SectionKey: main.Key, Number: "PCB-0001"}}
	d = f.front(t, cp.ID, FrontSheetInput{Parts: parts})
	if _, err := f.s.RemoveSection(ctx, f.author, cp.ID, sub.ID); !slices.Equal(codes(t, err), []string{"section:not_allowed"}) {
		t.Errorf("hapus bagian berisi part: %v", err)
	}
	f.front(t, cp.ID, FrontSheetInput{Parts: parts[1:]})
	if d, err = f.s.RemoveSection(ctx, f.author, cp.ID, sub.ID); err != nil || len(d.Sections) != 1 {
		t.Errorf("hapus bagian kosong: %v", err)
	}
}

// TestFlowSymbols: delapan lambang form, dan setiap simbol PFD punya bawaan.
func TestFlowSymbols(t *testing.T) {
	if len(FlowSymbols) != 8 {
		t.Errorf("lambang: %d", len(FlowSymbols))
	}
	for symbol, want := range map[string]string{"decision": "quality", "process": "process", "": "process", "alternate_process": "process"} {
		if got := DefaultFlowSymbol(symbol); got != want {
			t.Errorf("bawaan %q: %s, ingin %s", symbol, got, want)
		}
	}
	if template.PrintQCPC != "qcpc" {
		t.Error("bentuk cetak QCPC berganti nama; sesuaikan ListDocumentSet dan GetDocument")
	}
}
