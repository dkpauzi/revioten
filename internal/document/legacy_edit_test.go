package document

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
)

// D-254 · Data dokumen lama bisa dibetulkan sebelum dikunci. Revisi saat
// ini, tanggal berlaku, penyusun, approver, model, dan part number yang
// diketik saat Enter one set bisa diubah selama dokumen belum diverifikasi
// terhadap hardcopy. Mengubahnya menghapus tanda Ready for check, dan orang
// yang mengubahnya tidak bisa memeriksa dokumen itu. Sesudah diverifikasi
// semuanya terkunci, juga di database.

// modelNames memberi nama model dokumen, urut seperti di dokumen.
func modelNames(d Document) []string {
	out := make([]string, 0, len(d.Models))
	for _, m := range d.Models {
		out = append(out, m.Name)
	}
	return out
}

// auditCount menghitung entri audit log satu aksi untuk satu dokumen.
func (f fixture) auditCount(t *testing.T, id, action string) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM audit_log WHERE target_id = $1 AND action = $2", id, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestChangeBaseline(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	numbers := f.reservedNumbers(t)
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	other := newActor(t, f.pool, "ppap.lain", access.AccountWork, all(access.RolePPAPEngineer))
	checker := newActor(t, f.pool, "ppap.pemeriksa", access.AccountWork, all(access.RolePPAPEngineer))

	d, err := f.s.Migrate(ctx, staff, LegacyDocument{
		NewDocument: NewDocument{NumberID: numbers["cp"], ModelIDs: []string{f.k125}, PartNumberIDs: []string{f.pn1}},
		Revision:    4, EffectiveDate: "2025-03-10", PreparedBy: "Budi Santoso", ApprovedBy: "Siti Aminah",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Salah ketik dibetulkan: revisi, tanggal, nama, model, dan part number.
	fixed := BaselineChange{
		Revision: 5, EffectiveDate: "2025-04-01", PreparedBy: "Budi Santosa", ApprovedBy: "Siti Aminah, Joko",
		ModelIDs: []string{f.k200, f.k125, f.k200},
	}
	d, err = f.s.ChangeBaseline(ctx, staff, d.ID, fixed)
	if err != nil {
		t.Fatal(err)
	}
	b := d.Baseline
	if d.Revision != 5 || b.Revision != 5 || b.EffectiveDate != "2025-04-01" || b.PreparedBy != "Budi Santosa" || b.ApprovedBy != "Siti Aminah, Joko" {
		t.Errorf("sesudah dibetulkan: revisi %d, baseline %+v", d.Revision, b)
	}
	if got := modelNames(d); !slices.Equal(got, []string{"K-125", "K-200"}) || len(d.PartNumbers) != 0 {
		t.Errorf("model %v, part number %v; ingin K-125 dan K-200 tanpa part number", got, d.PartNumbers)
	}
	var draftRevision int
	if err := f.pool.QueryRow(ctx, "SELECT revision FROM document_revisions WHERE document_id = $1 AND status = 'draft'", d.ID).Scan(&draftRevision); err != nil || draftRevision != 5 {
		t.Errorf("revisi draft %d, %v; ingin 5", draftRevision, err)
	}
	var details string
	if err := f.pool.QueryRow(ctx, "SELECT details FROM audit_log WHERE target_id = $1 AND action = $2", d.ID, audit.ActionDocumentBaselineChanged).Scan(&details); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"revision":"4 → 5"`, `"effective_date":"2025-03-10 → 2025-04-01"`, `"models":"K-125 → K-125, K-200"`, `"part_numbers":"PN-1 → -"`} {
		if !contains(details, want) {
			t.Errorf("audit log %s tidak memuat %s", details, want)
		}
	}

	// Simpan tanpa perubahan tidak dicatat dan tidak menghapus tanda siap.
	if d, err = f.s.AddRow(ctx, staff, d.ID, NewRow{Content: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil {
		t.Fatal(err)
	}
	same := fixed
	same.ModelIDs = []string{f.k125, f.k200}
	if d, err = f.s.ChangeBaseline(ctx, staff, d.ID, same); err != nil || !d.Baseline.Ready {
		t.Errorf("tanpa perubahan: ready %v, %v; ingin tetap siap", d.Baseline.Ready, err)
	}
	if n := f.auditCount(t, d.ID, audit.ActionDocumentBaselineChanged); n != 1 {
		t.Errorf("entri audit %d, ingin 1", n)
	}

	// Mengubah sesudah ditandai menghapus tandanya, dan pengubah ikut
	// menyusun draft, jadi tidak bisa memeriksanya (D-177, D-232).
	moved := same
	moved.EffectiveDate = "2025-04-02"
	if d, err = f.s.ChangeBaseline(ctx, other, d.ID, moved); err != nil || d.Baseline.Ready {
		t.Fatalf("sesudah ditandai: ready %v, %v; ingin tanda hilang", d.Baseline.Ready, err)
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyDraft {
		t.Errorf("papan status %s, ingin draft", s)
	}
	if d, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.VerifyMigration(ctx, other, d.ID, nil); code(t, err) != "migration_verifier:not_allowed" {
		t.Errorf("pengubah memeriksa: %v", err)
	}

	// Isian yang salah ditolak dengan aturan yang sama seperti Enter one set.
	for name, c := range map[string]struct {
		in   BaselineChange
		want string
	}{
		"revisi negatif":         {BaselineChange{Revision: -1, EffectiveDate: "2025-04-01", PreparedBy: "A", ApprovedBy: "B", ModelIDs: []string{f.k125}}, "revision:invalid_format"},
		"tanpa tanggal":          {BaselineChange{Revision: 5, PreparedBy: "A", ApprovedBy: "B", ModelIDs: []string{f.k125}}, "effective_date:required"},
		"tanpa penyusun":         {BaselineChange{Revision: 5, EffectiveDate: "2025-04-01", ApprovedBy: "B", ModelIDs: []string{f.k125}}, "prepared_by:required"},
		"tanpa model":            {BaselineChange{Revision: 5, EffectiveDate: "2025-04-01", PreparedBy: "A", ApprovedBy: "B"}, "model_ids:required"},
		"model customer lain":    {BaselineChange{Revision: 5, EffectiveDate: "2025-04-01", PreparedBy: "A", ApprovedBy: "B", ModelIDs: []string{f.b1}}, "model_ids:not_allowed"},
		"part bukan milik model": {BaselineChange{Revision: 5, EffectiveDate: "2025-04-01", PreparedBy: "A", ApprovedBy: "B", ModelIDs: []string{f.k200}, PartNumberIDs: []string{f.pn1}}, "part_number_ids:not_allowed"},
	} {
		if _, err := f.s.ChangeBaseline(ctx, staff, d.ID, c.in); code(t, err) != c.want {
			t.Errorf("%s: %v, ingin %s", name, err, c.want)
		}
	}
	if _, err := f.s.ChangeBaseline(ctx, f.viewer, d.ID, moved); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("akun tanpa E-10: %v, ingin ErrForbidden", err)
	}
	f.migrationMode(t, false)
	if _, err := f.s.ChangeBaseline(ctx, staff, d.ID, moved); code(t, err) != "migration_mode:not_allowed" {
		t.Errorf("mode migrasi mati: %v", err)
	}
	f.migrationMode(t, true)

	// Part number yang dipakai bagian per PCB tidak bisa dilepas.
	withPart := moved
	withPart.PartNumberIDs = []string{f.pn1}
	if d, err = f.s.ChangeBaseline(ctx, staff, d.ID, withPart); err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.AddSection(ctx, staff, d.ID, NewSection{Name: "PCB utama", PartNumberIDs: []string{f.pn1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ChangeBaseline(ctx, staff, d.ID, moved); code(t, err) != "part_number_ids:not_allowed" {
		t.Errorf("melepas part number bagian: %v", err)
	}

	// Sesudah diverifikasi semuanya terkunci.
	if d, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.VerifyMigration(ctx, checker, d.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ChangeBaseline(ctx, staff, d.ID, withPart); code(t, err) != "status:not_allowed" {
		t.Errorf("sesudah diverifikasi: %v", err)
	}
	// Database juga menolak, walau lewat SQL langsung.
	for name, sql := range map[string]string{
		"lepas model":   "DELETE FROM document_models WHERE document_id = $1",
		"lepas part":    "DELETE FROM document_part_numbers WHERE document_id = $1",
		"ganti revisi":  "UPDATE document_revisions SET revision = revision + 1 WHERE document_id = $1",
		"ganti tanggal": "UPDATE document_baselines SET effective_date = effective_date + 1 WHERE document_id = $1",
	} {
		_, err := f.pool.Exec(ctx, sql, d.ID)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55000" {
			t.Errorf("%s sesudah diverifikasi: %v, ingin SQLSTATE 55000", name, err)
		}
	}
}

// TestModelsOfNewDocumentLocked: dokumen baru (bukan dokumen lama) tidak
// pernah kehilangan model atau part number, dan nomor revisinya tidak
// diganti di luar alur revisi (D-254).
func TestModelsOfNewDocumentLocked(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: f.cpNumber.ID, ModelIDs: []string{f.k125}, PartNumberIDs: []string{f.pn1}})
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(f.pool)
	for name, run := range map[string]func() error{
		"lepas model": func() error { return q.RemoveDocumentModels(ctx, d.ID) },
		"lepas part":  func() error { return q.RemoveDocumentPartNumbers(ctx, d.ID) },
		"ganti revisi": func() error {
			_, err := q.SetDraftRevisionNumber(ctx, db.SetDraftRevisionNumberParams{DocumentID: d.ID, Revision: 7})
			return err
		},
	} {
		var pgErr *pgconn.PgError
		if err := run(); !errors.As(err, &pgErr) || pgErr.Code != "55000" {
			t.Errorf("%s: %v, ingin SQLSTATE 55000", name, err)
		}
	}
}
