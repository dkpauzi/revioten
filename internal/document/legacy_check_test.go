package document

import (
	"errors"
	"testing"

	"github.com/dkpauzi/revioten/internal/access"
)

// Tahap D · Pemeriksaan dokumen lama (D-231, D-232, D-233). Petugas migrasi
// (E-10) menandai dokumen Ready for check. Pemegang V-4 di cakupannya
// memverifikasinya terhadap hardcopy, atau mengembalikannya dengan catatan.
// Mengubah isi sesudah ditandai menghapus tandanya.

// holdPosition mencatat orang sebagai pemegang jabatan Project Group (Positions).
func (f fixture) holdPosition(t *testing.T, person, position, groupID string) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `INSERT INTO position_holders (position_id, per_project_group, person_id, project_group_id)
		SELECT id, per_project_group, $1, $2 FROM positions WHERE key = $3`, person, groupID, position); err != nil {
		t.Fatal(err)
	}
}

// legacyState memberi keadaan dokumen di papan status menu migrasi.
func (f fixture) legacyState(t *testing.T, actor access.Actor, id string) string {
	t.Helper()
	o, err := f.s.MigrationOverview(t.Context(), actor, f.custAB)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range o.Documents {
		if l.ID == id {
			return l.State
		}
	}
	t.Fatalf("dokumen %s tidak ada di papan status", id)
	return ""
}

func TestLegacyCheck(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.migrationMode(t, true)
	numbers := f.reservedNumbers(t)

	var group1, group2 string
	if err := f.pool.QueryRow(ctx, "SELECT project_group_id FROM customers WHERE id = $1", f.custAB).Scan(&group1); err != nil {
		t.Fatal(err)
	}
	if err := f.pool.QueryRow(ctx, "INSERT INTO project_groups (code, name) VALUES ('GR2', 'Project Group 2') RETURNING id").Scan(&group2); err != nil {
		t.Fatal(err)
	}
	// PPAP Engineer memegang E-10 dan V-4 (D-231).
	staff := newActor(t, f.pool, "ppap.staff", access.AccountWork, all(access.RolePPAPEngineer))
	// Peran lama Petugas migrasi hanya memegang E-10: boleh memasukkan, tidak memverifikasi.
	entryOnly := newActor(t, f.pool, "petugas.migrasi", access.AccountWork, all(access.RoleMigration))
	ownGroup := access.RoleGrant{Role: access.RoleProjectLeader, Scope: access.ScopeOwnProjectGroup}
	leader := newActor(t, f.pool, "pl.gr1", access.AccountWork, ownGroup)
	f.holdPosition(t, leader.PersonID, "project_leader", group1)
	engineer := newActor(t, f.pool, "pe.gr1", access.AccountWork, ownGroup)
	f.holdPosition(t, engineer.PersonID, "project_engineer", group1)
	outsider := newActor(t, f.pool, "pl.gr2", access.AccountWork, ownGroup)
	f.holdPosition(t, outsider.PersonID, "project_leader", group2)

	d, err := f.s.Migrate(ctx, staff, LegacyDocument{
		NewDocument: NewDocument{NumberID: numbers["cp"], ModelIDs: []string{f.k125}},
		Revision:    4, EffectiveDate: "2025-03-10", PreparedBy: "Budi Santoso", ApprovedBy: "Siti Aminah",
	})
	if err != nil {
		t.Fatal(err)
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyEmpty {
		t.Errorf("dokumen tanpa baris: %s", s)
	}
	// Dokumen tanpa baris belum bisa ditandai siap (D-229).
	if _, err := f.s.MarkMigrationReady(ctx, staff, d.ID); code(t, err) != "rows:required" {
		t.Errorf("menandai dokumen kosong: %v", err)
	}
	for range 3 {
		if d, err = f.s.AddRow(ctx, staff, d.ID, NewRow{Content: map[string]any{}}); err != nil {
			t.Fatal(err)
		}
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyDraft {
		t.Errorf("dokumen berisi sebelum ditandai: %s", s)
	}

	// Belum ditandai: verifikasi dan Return ditolak (D-232).
	if _, err := f.s.VerifyMigration(ctx, leader, d.ID, nil); code(t, err) != "ready_for_check:required" {
		t.Errorf("verifikasi sebelum ditandai: %v", err)
	}
	if _, err := f.s.ReturnMigration(ctx, leader, d.ID, "Row 3 differs."); code(t, err) != "status:not_allowed" {
		t.Errorf("Return sebelum ditandai: %v", err)
	}

	// Menandai siap adalah pekerjaan petugas migrasi (E-10).
	if _, err := f.s.MarkMigrationReady(ctx, leader, d.ID); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("Project Leader menandai siap: %v", err)
	}
	if d, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil {
		t.Fatal(err)
	}
	if !d.Baseline.Ready || len(d.Baseline.Checks) != 1 || d.Baseline.Checks[0].Kind != CheckReady || d.Baseline.Checks[0].By != "Orang ppap.staff" {
		t.Fatalf("sesudah ditandai: %+v", d.Baseline)
	}
	if _, err := f.s.MarkMigrationReady(ctx, staff, d.ID); code(t, err) != "status:not_allowed" {
		t.Errorf("menandai dua kali: %v", err)
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyToVerify {
		t.Errorf("sesudah ditandai: %s", s)
	}

	// Pemeriksa adalah pemegang V-4 di cakupannya (D-231).
	if _, err := f.s.VerifyMigration(ctx, entryOnly, d.ID, nil); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("E-10 tanpa V-4 memverifikasi: %v", err)
	}
	if _, err := f.s.VerifyMigration(ctx, outsider, d.ID, nil); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("Project Leader Project Group lain memverifikasi: %v", err)
	}
	if _, err := f.s.ReturnMigration(ctx, outsider, d.ID, "Row 3 differs."); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("Project Leader Project Group lain mengembalikan: %v", err)
	}
	// Orang yang mengisi dokumen tidak memeriksanya sendiri (R-SEC-11).
	if _, err := f.s.ReturnMigration(ctx, staff, d.ID, "Row 3 differs."); code(t, err) != "migration_verifier:not_allowed" {
		t.Errorf("penyusun mengembalikan sendiri: %v", err)
	}
	if _, err := f.s.VerifyMigration(ctx, staff, d.ID, nil); code(t, err) != "migration_verifier:not_allowed" {
		t.Errorf("penyusun memverifikasi sendiri: %v", err)
	}

	// Return dengan catatan wajib (D-233).
	if _, err := f.s.ReturnMigration(ctx, leader, d.ID, "  "); code(t, err) != "note:required" {
		t.Errorf("Return tanpa catatan: %v", err)
	}
	if d, err = f.s.ReturnMigration(ctx, leader, d.ID, "Row 3 differs from the hard copy."); err != nil {
		t.Fatal(err)
	}
	last := d.Baseline.Checks[len(d.Baseline.Checks)-1]
	if d.Baseline.Ready || last.Kind != CheckReturned || last.Note != "Row 3 differs from the hard copy." || last.By != "Orang pl.gr1" {
		t.Fatalf("sesudah Return: %+v", d.Baseline)
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyReturned {
		t.Errorf("sesudah Return: %s", s)
	}
	if _, err := f.s.VerifyMigration(ctx, leader, d.ID, nil); code(t, err) != "ready_for_check:required" {
		t.Errorf("verifikasi sesudah Return: %v", err)
	}

	// Mengubah baris, header, atau riwayat revisi teks menghapus tanda siap (D-232).
	edits := []struct {
		name string
		do   func(Document) error
	}{
		{"tambah baris", func(d Document) error {
			_, err := f.s.AddRow(ctx, staff, d.ID, NewRow{Content: map[string]any{}})
			return err
		}},
		{"ubah baris", func(d Document) error {
			_, err := f.s.UpdateRow(ctx, staff, d.ID, d.Rows[0].ID, RowUpdate{Content: map[string]any{}, Version: d.Rows[0].Version})
			return err
		}},
		{"hapus baris", func(d Document) error {
			_, err := f.s.DeleteRow(ctx, staff, d.ID, d.Rows[0].ID)
			return err
		}},
		{"ubah header", func(d Document) error {
			_, err := f.s.SetHeader(ctx, staff, d.ID, map[string]any{}, d.HeaderVersion)
			return err
		}},
		{"riwayat revisi", func(d Document) error {
			_, err := f.s.SetHistory(ctx, staff, d.ID, []HistoryEntry{{Revision: "-03", Description: "Add ICT step"}})
			return err
		}},
	}
	for _, e := range edits {
		if d, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil || !d.Baseline.Ready {
			t.Fatalf("%s: menandai siap: %v", e.name, err)
		}
		if err := e.do(d); err != nil {
			t.Fatalf("%s: %v", e.name, err)
		}
		if d, err = f.s.Get(ctx, staff, d.ID); err != nil {
			t.Fatal(err)
		}
		if d.Baseline.Ready {
			t.Errorf("%s: tanda siap masih berlaku", e.name)
		}
		if s := f.legacyState(t, staff, d.ID); s != LegacyDraft {
			t.Errorf("%s: papan status %s", e.name, s)
		}
		if _, err := f.s.VerifyMigration(ctx, leader, d.ID, nil); code(t, err) != "ready_for_check:required" {
			t.Errorf("%s: verifikasi sesudah diubah: %v", e.name, err)
		}
	}

	// Ditandai lagi, lalu Project Engineer Project Group itu memverifikasinya.
	// Orang yang mengembalikan tidak dihitung ikut mengisi, jadi Project
	// Leader pun masih boleh; di sini Project Engineer yang memverifikasi.
	if _, err = f.s.MarkMigrationReady(ctx, staff, d.ID); err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.VerifyMigration(ctx, engineer, d.ID, nil); err != nil {
		t.Fatal(err)
	}
	if d.Status != StatusReleased || !d.ReleasedMigrated || d.Baseline.VerifiedBy != "Orang pe.gr1" {
		t.Fatalf("sesudah verifikasi: %+v %+v", d, d.Baseline)
	}
	if s := f.legacyState(t, staff, d.ID); s != LegacyCompleted {
		t.Errorf("sesudah verifikasi: %s", s)
	}
	// Riwayat lengkap tetap tersimpan, urut waktu: siap, kembali, lima kali siap, siap.
	if n := len(d.Baseline.Checks); n != 8 || d.Baseline.Checks[1].Kind != CheckReturned || d.Baseline.Checks[7].Kind != CheckReady {
		t.Errorf("riwayat pemeriksaan: %+v", d.Baseline.Checks)
	}
	// Sesudah verifikasi tidak ada tanda atau Return lagi.
	if _, err := f.s.MarkMigrationReady(ctx, staff, d.ID); code(t, err) != "status:not_allowed" {
		t.Errorf("menandai sesudah verifikasi: %v", err)
	}
	if _, err := f.s.ReturnMigration(ctx, leader, d.ID, "Late."); code(t, err) != "status:not_allowed" {
		t.Errorf("Return sesudah verifikasi: %v", err)
	}
	// Riwayat pemeriksaan hanya bisa ditambah.
	for _, sql := range []string{
		"UPDATE baseline_checks SET note = 'x' WHERE document_id = $1",
		"DELETE FROM baseline_checks WHERE document_id = $1",
	} {
		if _, err := f.pool.Exec(ctx, sql, d.ID); err == nil {
			t.Errorf("database menerima: %s", sql)
		}
	}
}
