package document

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/numbering"
)

// D-258 · Betulkan set ini. Satu set dokumen lama yang belum diverifikasi
// dibetulkan sekaligus: nomor, data hardcopy, model, dan part number.

// legacySet memasukkan satu set dokumen lama PFD, PFMEA, dan CP.
func (f fixture) legacySet(t *testing.T, actor access.Actor, pfdNumber string) []Document {
	t.Helper()
	docs, err := f.s.MigrateSet(t.Context(), actor, LegacySet{CustomerID: f.custAB, OneSet: true, ModelIDs: []string{f.k125}, Documents: []LegacySetDocument{
		legacySetDoc("pfd", pfdNumber, 2), legacySetDoc("pfmea", "", 3), legacySetDoc("cp", "", 4),
	}})
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

// correctionOf menyusun isian pembetulan dengan data dokumen yang sekarang,
// dan nomor baru per dokumen bila diberikan.
func correctionOf(docs []Document, numbers ...string) SetCorrection {
	var in SetCorrection
	for i, d := range docs {
		c := DocumentCorrection{
			DocumentID: d.ID, Number: d.Number, Revision: d.Baseline.Revision, EffectiveDate: d.Baseline.EffectiveDate,
			PreparedBy: d.Baseline.PreparedBy, ApprovedBy: d.Baseline.ApprovedBy,
		}
		if i < len(numbers) {
			c.Number = numbers[i]
		}
		in.Documents = append(in.Documents, c)
	}
	return in
}

func (f fixture) nextNumber(t *testing.T, key string) string {
	t.Helper()
	next, err := f.numbers.NextNumber(t.Context(), f.author, f.custAB, f.numberTypeID(t, key))
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func (f fixture) numberStatus(t *testing.T, number string) string {
	t.Helper()
	var status string
	if err := f.pool.QueryRow(t.Context(), "SELECT status FROM document_numbers WHERE number = $1", number).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func (f fixture) numberID(t *testing.T, number string) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(t.Context(), "SELECT id FROM document_numbers WHERE number = $1", number).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// wantRefusedByDatabase memastikan penjaga di database menolak (SQLSTATE 55000).
func wantRefusedByDatabase(t *testing.T, name string, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55000" {
		t.Errorf("%s: %v, ingin SQLSTATE 55000", name, err)
	}
}

// TestCorrectSetNumbers: nomor yang benar belum terdaftar, jadi nomornya
// dibetulkan di tempat. Nomor yang salah bebas lagi dan penghitung kembali.
func TestCorrectSetNumbers(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	other := newActor(t, f.pool, "ppap.lain", access.AccountWork, all(access.RolePPAPEngineer))

	f.legacySet(t, staff, "SH-AB-030")
	docs := f.legacySet(t, staff, "SH-AB-260")
	if next := f.nextNumber(t, "pfd"); next != "SH-AB-261" {
		t.Fatalf("nomor berikutnya sebelum dibetulkan: %s", next)
	}
	cp, err := f.s.AddRow(ctx, staff, docs[2].ID, NewRow{Content: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}

	// Simpan tanpa perubahan: tidak dicatat, dan tanda siap tetap berlaku.
	if _, err := f.s.CorrectSet(ctx, staff, docs[0].ID, correctionOf(docs)); err != nil {
		t.Fatal(err)
	}
	if n := f.auditCount(t, cp.ID, audit.ActionDocumentBaselineChanged); n != 0 {
		t.Errorf("tanpa perubahan dicatat %d kali", n)
	}
	if s := f.legacyState(t, staff, cp.ID); s != LegacyToVerify {
		t.Errorf("tanpa perubahan: papan %s, ingin to_verify", s)
	}

	// Dibuka dari dokumen mana pun di set itu, di sini PFMEA. Spasi dibuang.
	fixed, err := f.s.CorrectSet(ctx, other, docs[1].ID, correctionOf(docs, " SH-AB-026 ", "SF-AB-026", "SC-AB-026"))
	if err != nil {
		t.Fatal(err)
	}
	if got := numbersOf(fixed); !slices.Equal(got, []string{"SH-AB-026", "SF-AB-026", "SC-AB-026"}) {
		t.Fatalf("nomor sesudah dibetulkan: %v", got)
	}
	for i, d := range fixed {
		if d.ID != docs[i].ID || d.NumberID != docs[i].NumberID || len(d.Set) != 3 || d.Revision != docs[i].Revision {
			t.Errorf("dokumen %s: id atau set berubah", d.Number)
		}
	}
	if pfdOf(fixed[2]) != fixed[0].ID {
		t.Error("CP harus tetap menemukan PFD set yang sama")
	}
	if f.registered(t, "SH-AB-260") || f.registered(t, "SC-AB-260") {
		t.Error("nomor yang salah harus bebas lagi")
	}
	// Penghitung kembali ke nomor terbesar di register, yaitu 030.
	for key, want := range map[string]string{"pfd": "SH-AB-031", "pfmea": "SF-AB-031", "cp": "SC-AB-031"} {
		if next := f.nextNumber(t, key); next != want {
			t.Errorf("nomor %s berikutnya %s, ingin %s", key, next, want)
		}
	}

	// Jejaknya di audit log, pada nomor dan pada dokumennya.
	var details string
	if err := f.pool.QueryRow(ctx, "SELECT details FROM audit_log WHERE target_id = $1 AND action = $2", docs[2].NumberID, audit.ActionDocumentNumberCorrected).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if !contains(details, `"number":"SC-AB-260 → SC-AB-026"`) {
		t.Errorf("audit nomor: %s", details)
	}
	if n := f.auditCount(t, cp.ID, audit.ActionDocumentBaselineChanged); n != 1 {
		t.Errorf("audit dokumen %d entri, ingin 1", n)
	}

	// Tanda siap hilang, dan orang yang membetulkan tidak bisa memeriksa.
	if s := f.legacyState(t, staff, cp.ID); s != LegacyDraft {
		t.Errorf("papan sesudah dibetulkan: %s, ingin draft", s)
	}
	if _, err := f.s.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.VerifyMigration(ctx, other, cp.ID, nil); code(t, err) != "migration_verifier:not_allowed" {
		t.Errorf("pembetul memeriksa: %v", err)
	}

	// Nomor yang bebas bisa didaftarkan lagi.
	if again := f.legacySet(t, staff, "SH-AB-260"); again[0].Number != "SH-AB-260" {
		t.Errorf("nomor bebas didaftarkan lagi: %v", numbersOf(again))
	}
}

// TestCorrectSetData: data hardcopy, model, dan part number satu set
// dibetulkan sekaligus (E-192 opsi b). Semua atau tidak sama sekali.
func TestCorrectSetData(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	docs := f.legacySet(t, staff, "SH-AB-020")

	in := correctionOf(docs)
	in.Documents[0].Revision = 7
	in.Documents[1].PreparedBy = "Budi Santosa"
	in.Documents[2].EffectiveDate = "2025-11-02"
	in.Scope = &SetScope{ModelIDs: []string{f.k125, f.k200}, PartNumberIDs: []string{f.pn1}}
	fixed, err := f.s.CorrectSet(ctx, staff, docs[0].ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if fixed[0].Revision != 7 || fixed[1].Baseline.PreparedBy != "Budi Santosa" || fixed[2].Baseline.EffectiveDate != "2025-11-02" {
		t.Errorf("data: revisi %d, penyusun %s, tanggal %s", fixed[0].Revision, fixed[1].Baseline.PreparedBy, fixed[2].Baseline.EffectiveDate)
	}
	for _, d := range fixed {
		if !slices.Equal(modelNames(d), []string{"K-125", "K-200"}) || len(d.PartNumbers) != 1 {
			t.Errorf("%s: model %v, part number %v", d.Number, modelNames(d), d.PartNumbers)
		}
	}

	// Tanpa Scope, model dan part number setiap dokumen tetap.
	in = correctionOf(fixed)
	in.Documents[0].Revision = 8
	if fixed, err = f.s.CorrectSet(ctx, staff, docs[0].ID, in); err != nil || fixed[0].Revision != 8 || len(fixed[0].Models) != 2 || len(fixed[0].PartNumbers) != 1 {
		t.Errorf("tanpa scope: %+v, %v", fixed, err)
	}

	// Semua masalah dilaporkan sekaligus, dan tidak ada yang tersimpan.
	bad := correctionOf(fixed, "SH-AB-021", "SF-AB", "SC-AB-021")
	bad.Documents[0].Revision = -1
	bad.Documents[2].ApprovedBy = " "
	bad.Scope = &SetScope{}
	want := []string{"documents.cp.approved_by:required", "documents.pfd.revision:invalid_format", "documents.pfmea.number:invalid_format", "model_ids:required"}
	_, err = f.s.CorrectSet(ctx, staff, docs[0].ID, bad)
	got := codes(t, err)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("masalah %v, ingin %v", got, want)
	}
	if f.registered(t, "SH-AB-021") || !f.registered(t, "SH-AB-020") {
		t.Error("penolakan mengubah nomor")
	}
}

// TestCorrectSetMoves: nomor yang benar sudah terdaftar tanpa dokumen, jadi
// dokumennya pindah ke nomor itu. Nomor salah yang baru ada di register karena
// salah ketik itu bebas lagi, dan penghitungnya kembali (D-259).
func TestCorrectSetMoves(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	if _, err := f.numbers.Import(ctx, staff, numbering.ImportInput{CustomerID: f.custAB, Status: numbering.StatusReleased, Text: "SH-AB-026", OneSet: true}); err != nil {
		t.Fatal(err)
	}
	docs := f.legacySet(t, staff, "SH-AB-260")

	fixed, err := f.s.CorrectSet(ctx, staff, docs[0].ID, correctionOf(docs, "SH-AB-026", "SF-AB-026", "SC-AB-026"))
	if err != nil {
		t.Fatal(err)
	}
	if got := numbersOf(fixed); !slices.Equal(got, []string{"SH-AB-026", "SF-AB-026", "SC-AB-026"}) || len(fixed[0].Set) != 3 {
		t.Fatalf("sesudah pindah: %v", got)
	}
	if fixed[0].ID != docs[0].ID || fixed[0].NumberID == docs[0].NumberID {
		t.Error("dokumen harus tetap, nomornya yang berganti")
	}
	for key, want := range map[string]string{"pfd": "SH-AB-027", "pfmea": "SF-AB-027", "cp": "SC-AB-027"} {
		if next := f.nextNumber(t, key); next != want {
			t.Errorf("nomor %s berikutnya %s, ingin %s", key, next, want)
		}
	}
	for _, d := range docs {
		if f.registered(t, d.Number) {
			t.Errorf("%s hanya lahir dari salah ketik, tetapi masih di register", d.Number)
		}
	}
	// Jejak nomor yang hilang dari register tetap ada di audit log.
	var details string
	if err := f.pool.QueryRow(ctx, "SELECT details FROM audit_log WHERE target_id = $1 AND action = $2", docs[2].NumberID, audit.ActionDocumentNumberCorrected).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if !contains(details, `"number":"SC-AB-260 → SC-AB-026"`) || !contains(details, `"freed":"SC-AB-260"`) {
		t.Errorf("audit nomor: %s", details)
	}
	// Nomor rilis yang dipakai dokumen tetap tidak bisa di-Void.
	if _, err := f.numbers.Void(ctx, staff, fixed[2].NumberID, "coba"); err == nil {
		t.Error("nomor yang dipakai dokumen lama bisa di-Void")
	}

	// Dokumen di nomor Reserved (In use) pindah ke nomor Reserved lain: nomor
	// lama kembali Reserved, nomor baru menjadi In use.
	first := f.reservedNumbers(t)
	second, err := f.numbers.Register(ctx, staff, numbering.NewNumber{CustomerID: f.custAB, DocumentTypeID: f.numberTypeID(t, "cp"), IdempotencyKey: "cp-lain"})
	if err != nil {
		t.Fatal(err)
	}
	d, err := f.s.Migrate(ctx, staff, LegacyDocument{NewDocument: NewDocument{NumberID: first["cp"], ModelIDs: []string{f.k125}},
		Revision: 1, EffectiveDate: "2025-03-10", PreparedBy: "Budi Santoso", ApprovedBy: "Siti Aminah"})
	if err != nil {
		t.Fatal(err)
	}
	old, target := d.Number, second.Numbers[0].Number
	if _, err := f.s.CorrectSet(ctx, staff, d.ID, correctionOf([]Document{d}, target)); err != nil {
		t.Fatal(err)
	}
	if f.numberStatus(t, old) != numbering.StatusReserved || f.numberStatus(t, target) != numbering.StatusInUse {
		t.Errorf("status: %s %s, %s %s", old, f.numberStatus(t, old), target, f.numberStatus(t, target))
	}
}

// TestCorrectSetKeepsRegistered: nomor yang sudah ada di register sebelum
// set-nya dimasukkan, misalnya dari impor nomor lama, tetap di sana saat
// ditinggalkan dan menunggu dokumennya sendiri (D-259).
func TestCorrectSetKeepsRegistered(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	for _, number := range []string{"SH-AB-026", "SH-AB-062"} {
		if _, err := f.numbers.Import(ctx, staff, numbering.ImportInput{CustomerID: f.custAB, Status: numbering.StatusReleased, Text: number, OneSet: true}); err != nil {
			t.Fatal(err)
		}
	}
	docs := f.legacySet(t, staff, "SH-AB-062")
	if _, err := f.s.CorrectSet(ctx, staff, docs[0].ID, correctionOf(docs, "SH-AB-026", "SF-AB-026", "SC-AB-026")); err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		if s := f.numberStatus(t, d.Number); s != numbering.StatusReleased {
			t.Errorf("%s: status %s, ingin tetap released", d.Number, s)
		}
	}
	if next := f.nextNumber(t, "cp"); next != "SC-AB-063" {
		t.Errorf("nomor berikutnya %s, ingin SC-AB-063", next)
	}
	// Dokumennya yang sebenarnya masuk ke nomor itu.
	if own := f.legacySet(t, staff, "SH-AB-062"); own[0].NumberID != docs[0].NumberID {
		t.Error("nomor yang ditinggalkan harus bisa dipakai dokumennya sendiri")
	}

	// Database menolak menghapus nomor yang tidak lahir dari salah ketik, juga
	// lewat fungsi yang dipakai aplikasi.
	mine := f.legacySet(t, staff, "SH-AB-090")
	for name, args := range map[string][2]string{
		"nomor hasil impor":        {f.numberID(t, "SC-AB-026"), docs[2].ID},
		"nomor yang masih dipakai": {mine[0].NumberID, mine[0].ID},
		"nomor milik dokumen lain": {mine[0].NumberID, docs[0].ID},
		"nomor pendaftaran biasa":  {f.cpNumber.ID, docs[2].ID},
	} {
		_, err := f.pool.Exec(ctx, "SELECT free_mistyped_number($1, $2)", args[0], args[1])
		wantRefusedByDatabase(t, name, err)
	}
}

// TestCorrectSetRefusals: pembetulan yang tidak boleh ditolak tanpa mengubah
// apa pun.
func TestCorrectSetRefusals(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	checker := newActor(t, f.pool, "ppap.pemeriksa", access.AccountWork, all(access.RolePPAPEngineer))
	docs := f.legacySet(t, staff, "SH-AB-040")
	f.legacySet(t, staff, "SH-AB-050")
	// Nomor CP 001 dari fixture di-Void; CP 060 terdaftar sendiri tanpa dokumen.
	if _, err := f.numbers.Void(ctx, staff, f.cpNumber.ID, "Tidak dipakai"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.numbers.Import(ctx, staff, numbering.ImportInput{CustomerID: f.custAB, Status: numbering.StatusReleased, Text: "SC-AB-060"}); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		change func(*SetCorrection)
		want   string
	}{
		"nomor dipakai dokumen lain": {func(in *SetCorrection) { in.Documents[2].Number = "SC-AB-050" }, "documents.cp.number:not_allowed"},
		"nomor Void":                 {func(in *SetCorrection) { in.Documents[2].Number = f.cpNumber.Number }, "documents.cp.number:not_allowed"},
		"campuran dua set":           {func(in *SetCorrection) { in.Documents[2].Number = "SC-AB-060" }, "documents.cp.number:not_allowed"},
		"kode customer lain":         {func(in *SetCorrection) { in.Documents[0].Number = "SH-CD-041" }, "documents.pfd.number:not_allowed"},
		"awalan jenis lain":          {func(in *SetCorrection) { in.Documents[0].Number = "SC-AB-041" }, "documents.pfd.number:invalid_format"},
		"dengan akhiran revisi":      {func(in *SetCorrection) { in.Documents[0].Number = "SH-AB-041-02" }, "documents.pfd.number:invalid_format"},
		"nomor kosong":               {func(in *SetCorrection) { in.Documents[0].Number = " " }, "documents.pfd.number:required"},
		"tanpa dokumen":              {func(in *SetCorrection) { in.Documents = nil }, "documents:required"},
		"dokumen dua kali":           {func(in *SetCorrection) { in.Documents[1] = in.Documents[0] }, "documents:invalid_format"},
		"dokumen bukan anggota set":  {func(in *SetCorrection) { in.Documents[0].DocumentID = f.cpNumber.ID }, "documents:invalid_format"},
		"part number model lain": {func(in *SetCorrection) {
			in.Scope = &SetScope{ModelIDs: []string{f.k200}, PartNumberIDs: []string{f.pn1}}
		}, "part_number_ids:not_allowed"},
	} {
		in := correctionOf(docs)
		c.change(&in)
		_, err := f.s.CorrectSet(ctx, staff, docs[0].ID, in)
		if got := codes(t, err); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: %v, ingin %s", name, got, c.want)
		}
	}
	moved := correctionOf(docs, "SH-AB-041", "SF-AB-041", "SC-AB-041")
	if _, err := f.s.CorrectSet(ctx, f.viewer, docs[0].ID, moved); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("tanpa E-10: %v", err)
	}
	f.migrationMode(t, false)
	if _, err := f.s.CorrectSet(ctx, staff, docs[0].ID, moved); code(t, err) != "migration_mode:not_allowed" {
		t.Errorf("mode mati: %v", err)
	}
	f.migrationMode(t, true)

	// PFD sudah diverifikasi: terkunci. PFMEA dan CP masih bisa dibetulkan.
	if _, err := f.s.AddRow(ctx, staff, docs[0].ID, NewRow{Content: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.MarkMigrationReady(ctx, staff, docs[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.VerifyMigration(ctx, checker, docs[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CorrectSet(ctx, staff, docs[0].ID, moved); code(t, err) != "documents.pfd.status:not_allowed" {
		t.Errorf("PFD terverifikasi: %v", err)
	}
	fixed, err := f.s.CorrectSet(ctx, staff, docs[0].ID, correctionOf(docs[1:], "SF-AB-041", "SC-AB-041"))
	if err != nil {
		t.Fatal(err)
	}
	if got := numbersOf(fixed); !slices.Equal(got, []string{"SH-AB-040", "SF-AB-041", "SC-AB-041"}) {
		t.Errorf("PFD terkunci, dua lainnya dibetulkan: %v", got)
	}

	// Database menolak perubahan yang sama lewat SQL langsung.
	fresh, err := f.numbers.Register(ctx, staff, numbering.NewNumber{CustomerID: f.custAB, DocumentTypeID: f.numberTypeID(t, "cp"), IdempotencyKey: "cp-baru"})
	if err != nil {
		t.Fatal(err)
	}
	rename := "UPDATE document_numbers SET number = number || 'X' WHERE id = $1"
	_, err = f.pool.Exec(ctx, rename, docs[0].NumberID)
	wantRefusedByDatabase(t, "nomor dokumen terverifikasi", err)
	_, err = f.pool.Exec(ctx, rename, fresh.Numbers[0].ID)
	wantRefusedByDatabase(t, "nomor tanpa dokumen", err)
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: fresh.Numbers[0].ID, ModelIDs: []string{f.k125}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.pool.Exec(ctx, rename, d.NumberID)
	wantRefusedByDatabase(t, "nomor dokumen baru", err)
	spare, err := f.numbers.Register(ctx, staff, numbering.NewNumber{CustomerID: f.custAB, DocumentTypeID: f.numberTypeID(t, "pfd"), IdempotencyKey: "pfd-baru"})
	if err != nil {
		t.Fatal(err)
	}
	move := "UPDATE documents SET document_number_id = $2 WHERE id = $1"
	_, err = f.pool.Exec(ctx, move, d.ID, spare.Numbers[0].ID)
	wantRefusedByDatabase(t, "dokumen baru pindah nomor", err)
	_, err = f.pool.Exec(ctx, move, fixed[2].ID, spare.Numbers[0].ID)
	wantRefusedByDatabase(t, "CP pindah ke nomor PFD", err)
}

// TestCorrectSetFormSet: nomor yang benar milik set yang sudah punya dokumen
// dengan form set lain ditolak, karena satu set memakai satu form set (D-248).
func TestCorrectSetFormSet(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	koito, _ := f.publishKoito(t)
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	if _, err := f.numbers.Import(ctx, staff, numbering.ImportInput{CustomerID: f.custAB, Status: numbering.StatusReleased, Text: "SH-AB-070", OneSet: true}); err != nil {
		t.Fatal(err)
	}
	enter := func(key, number, formSet string) Document {
		docs, err := f.s.MigrateSet(ctx, staff, LegacySet{CustomerID: f.custAB, ModelIDs: []string{f.k125}, FormSetID: formSet,
			Documents: []LegacySetDocument{legacySetDoc(key, number, 1)}})
		if err != nil {
			t.Fatal(err)
		}
		return docs[0]
	}
	enter("pfd", "SH-AB-070", koito)
	plain := enter("cp", "SC-AB-700", "")
	if _, err := f.s.CorrectSet(ctx, staff, plain.ID, correctionOf([]Document{plain}, "SC-AB-070")); code(t, err) != "documents.cp.number:not_allowed" {
		t.Errorf("form set berbeda: %v", err)
	}
	same := enter("cp", "SC-AB-701", koito)
	fixed, err := f.s.CorrectSet(ctx, staff, same.ID, correctionOf([]Document{same}, "SC-AB-070"))
	if err != nil || !slices.Equal(numbersOf(fixed), []string{"SH-AB-070", "SC-AB-070"}) {
		t.Errorf("form set sama harus bergabung dengan setnya: %v, %v", numbersOf(fixed), err)
	}
}

// TestCorrectSetConcurrent: pembetulan nomor bersamaan dengan pendaftaran
// nomor baru tidak menimbulkan nomor kembar, deadlock, atau penghitung yang
// tertinggal di bawah nomor terbesar (R-NUM-03).
func TestCorrectSetConcurrent(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	sets := [][]Document{f.legacySet(t, staff, "SH-AB-300"), f.legacySet(t, staff, "SH-AB-400"), f.legacySet(t, staff, "SH-AB-500")}

	const singles, aligned = 20, 10
	errs := make(chan error, len(sets)+singles+aligned)
	var wg sync.WaitGroup
	for i, docs := range sets {
		wg.Go(func() {
			_, err := f.s.CorrectSet(ctx, staff, docs[0].ID, correctionOf(docs,
				fmt.Sprintf("SH-AB-%03d", 101+i), fmt.Sprintf("SF-AB-%03d", 101+i), fmt.Sprintf("SC-AB-%03d", 101+i)))
			errs <- err
		})
	}
	cpType := f.numberTypeID(t, "cp")
	for i := range singles {
		wg.Go(func() {
			_, err := f.numbers.Register(ctx, f.author, numbering.NewNumber{CustomerID: f.custAB, DocumentTypeID: cpType, IdempotencyKey: fmt.Sprintf("satu-%d", i)})
			errs <- err
		})
	}
	for i := range aligned {
		wg.Go(func() {
			_, err := f.numbers.RegisterSet(ctx, f.author, numbering.NewSet{CustomerID: f.custAB, IdempotencyKey: fmt.Sprintf("set-%d", i)})
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("berjalan bersamaan: %v", err)
		}
	}
	for i, docs := range sets {
		d, err := getDocument(ctx, f.q, docs[2].ID)
		if want := fmt.Sprintf("SC-AB-%03d", 101+i); err != nil || d.Number != want {
			t.Errorf("set %d: %s, %v; ingin %s", i, d.Number, err, want)
		}
	}
	rows, err := f.pool.Query(ctx, `SELECT c.customer_code, c.last_value, max(n.sequence)
		FROM number_counters c JOIN document_numbers n ON n.customer_code = c.customer_code AND n.document_type_id = c.document_type_id
		GROUP BY c.customer_code, c.document_type_id, c.last_value`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	checked := 0
	for rows.Next() {
		var customerCode string
		var counter, highest int
		if err := rows.Scan(&customerCode, &counter, &highest); err != nil {
			t.Fatal(err)
		}
		if counter != highest {
			t.Errorf("penghitung %s %d, nomor terbesar %d", customerCode, counter, highest)
		}
		checked++
	}
	if err := rows.Err(); err != nil || checked != 3 {
		t.Errorf("penghitung diperiksa %d, ingin 3: %v", checked, err)
	}
}
