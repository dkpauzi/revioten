package settings

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/db/dbtest"
	"github.com/dkpauzi/revioten/internal/problem"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Main(m))
}

// testPassword adalah password yang diterima fakePasswords.
const testPassword = "kata-sandi-admin"

// fakePasswords menggantikan auth.Service: hanya testPassword yang benar, dan
// setiap pemeriksaan dicatat supaya test bisa melihat kapan password dicek.
type fakePasswords struct{ checked []string }

func (f *fakePasswords) ConfirmPassword(_ context.Context, actor access.Actor, password string) error {
	f.checked = append(f.checked, actor.Login)
	if password == testPassword {
		return nil
	}
	return &problem.ValidationError{Problems: []problem.Problem{{Field: "password", Code: problem.Incorrect, Message: "The password is not correct."}}}
}

// newService membuat Service dengan pemeriksa password tiruan.
func newService(pool *pgxpool.Pool) (*Service, *fakePasswords) {
	f := &fakePasswords{}
	return NewService(pool, access.NewChecker(pool), f), f
}

// newActor membuat orang dan akun langsung lewat query, dengan peran tertentu.
func newActor(t *testing.T, pool *pgxpool.Pool, login, kind string, roles ...string) access.Actor {
	t.Helper()
	ctx := t.Context()
	q := db.New(pool)
	person, err := q.CreatePerson(ctx, db.CreatePersonParams{Name: "Orang " + login})
	if err != nil {
		t.Fatal(err)
	}
	acc, err := q.CreateAccount(ctx, db.CreateAccountParams{PersonID: person.ID, Kind: kind, Login: login, PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range roles {
		if err := q.AddAccountRole(ctx, db.AddAccountRoleParams{AccountID: acc.ID, RoleID: role, Scope: access.ScopeAll}); err != nil {
			t.Fatal(err)
		}
	}
	return access.Actor{Type: access.ActorHuman, AccountID: acc.ID, AccountKind: kind, Login: login, PersonID: person.ID}
}

// TestSignDates: tanggal tanda tangan per slot bisa dimatikan dan saat ini
// mati (D-52). Sejak D-209 saklar ini pengaturan dokumen yang diubah PPAP
// Engineer (E-11), bukan admin; semua akun bisa membacanya.
func TestSignDates(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	s, _ := newService(pool)
	admin := newActor(t, pool, "admin.uji", access.AccountAdmin, access.RoleAdmin)
	engineer := newActor(t, pool, "ppap.uji", access.AccountWork, access.RolePPAPEngineer)
	worker := newActor(t, pool, "penyusun.uji", access.AccountWork, access.RoleAuthor)

	got, err := s.Get(ctx, worker)
	if err != nil || got.SignDatesEnabled {
		t.Fatalf("isi awal: %+v, %v; ingin mati", got, err)
	}
	on := true
	for _, actor := range []access.Actor{worker, admin} {
		if _, err := s.Apply(ctx, actor, Update{SignDatesEnabled: &on}); !errors.Is(err, access.ErrForbidden) {
			t.Errorf("%s: %v, ingin ErrForbidden", actor.Login, err)
		}
	}
	// Tanpa saklar pun hak tetap diperiksa.
	if _, err := s.Apply(ctx, worker, Update{}); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("akun kerja tanpa saklar: %v, ingin ErrForbidden", err)
	}
	got, err = s.Apply(ctx, engineer, Update{SignDatesEnabled: &on})
	if err != nil || !got.SignDatesEnabled {
		t.Fatalf("Apply: %+v, %v", got, err)
	}
	rows, err := db.New(pool).ListAuditChain(ctx)
	if err != nil || len(rows) != 1 || rows[0].Action != audit.ActionSystemSettingsUpdated ||
		rows[0].Details != `{"sign_dates_enabled":"false → true"}` {
		t.Errorf("audit log: %+v, %v", rows, err)
	}
	// Simpan tanpa perubahan, atau tanpa saklar, tidak dicatat.
	if _, err := s.Apply(ctx, engineer, Update{SignDatesEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	if kept, err := s.Apply(ctx, engineer, Update{}); err != nil || !kept.SignDatesEnabled {
		t.Errorf("tanpa saklar: %+v, %v; ingin tetap menyala", kept, err)
	}
	if rows, _ := db.New(pool).ListAuditChain(ctx); len(rows) != 1 {
		t.Errorf("simpan tanpa perubahan menambah entri: %d", len(rows))
	}
}

// TestSettingsSplit: pengaturan terbagi dua (D-209). Pengaturan dokumen (tanggal
// di slot, QR, nomor form submission) milik PPAP Engineer (E-11); pengaman
// (mode migrasi, aturan penyetujuan form) tetap milik admin (A-3). Permintaan
// yang mencampur keduanya butuh kedua hak, jadi ditolak untuk siapa pun.
func TestSettingsSplit(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	s, _ := newService(pool)
	admin := newActor(t, pool, "admin.uji", access.AccountAdmin, access.RoleAdmin)
	engineer := newActor(t, pool, "ppap.uji", access.AccountWork, access.RolePPAPEngineer)
	on, number, anyMode := true, "QR-ENG-24-K015 (Rev.01)", ApprovalAny

	for name, in := range map[string]Update{
		"QR":         {QREnabled: &on},
		"nomor form": {SubmissionFormNumber: &number},
		"tanggal":    {SignDatesEnabled: &on},
	} {
		if _, err := s.Apply(ctx, admin, in); !errors.Is(err, access.ErrForbidden) {
			t.Errorf("admin mengubah %s: %v, ingin ErrForbidden", name, err)
		}
	}
	for name, in := range map[string]Update{
		"mode migrasi":       {MigrationMode: &on},
		"aturan penyetujuan": {FormApprovalMode: &anyMode},
		"campuran":           {MigrationMode: &on, QREnabled: &on},
	} {
		if _, err := s.Apply(ctx, engineer, in); !errors.Is(err, access.ErrForbidden) {
			t.Errorf("PPAP Engineer mengubah %s: %v, ingin ErrForbidden", name, err)
		}
	}
	if _, err := s.Apply(ctx, admin, Update{MigrationMode: &on, QREnabled: &on}); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("admin mengubah campuran: %v, ingin ErrForbidden", err)
	}

	got, err := s.Apply(ctx, engineer, Update{QREnabled: &on, SubmissionFormNumber: &number})
	if err != nil || !got.QREnabled || got.SubmissionFormNumber != number {
		t.Fatalf("PPAP Engineer: %+v, %v", got, err)
	}
	got, err = s.Apply(ctx, admin, Update{MigrationMode: &on, Password: testPassword})
	if err != nil || !got.MigrationMode || !got.QREnabled {
		t.Fatalf("admin: %+v, %v", got, err)
	}
}

// TestMigrationModePassword: menyalakan mode migrasi butuh password akun yang
// menyalakannya (D-255). Password kosong atau salah ditolak dan mode tetap
// mati; password tidak masuk audit log. Mematikan mode, atau menyimpan
// pengaturan lain saat mode sudah menyala, tidak butuh password.
func TestMigrationModePassword(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	s, passwords := newService(pool)
	admin := newActor(t, pool, "admin.uji", access.AccountAdmin, access.RoleAdmin)
	on, off, anyMode := true, false, ApprovalAny

	for name, c := range map[string]struct{ password, code string }{
		"tanpa password": {"", problem.Required},
		"password salah": {"salah", problem.Incorrect},
	} {
		var invalid *problem.ValidationError
		_, err := s.Apply(ctx, admin, Update{MigrationMode: &on, Password: c.password})
		if !errors.As(err, &invalid) || invalid.Problems[0].Field != "password" || invalid.Problems[0].Code != c.code {
			t.Errorf("%s: %v, ingin password:%s", name, err, c.code)
		}
	}
	if got, err := s.Get(ctx, admin); err != nil || got.MigrationMode {
		t.Fatalf("sesudah ditolak: %+v, %v; ingin tetap mati", got, err)
	}
	// Password kosong ditolak sebelum diperiksa, jadi tidak dihitung gagal.
	if len(passwords.checked) != 1 {
		t.Errorf("password diperiksa %d kali, ingin 1 (hanya yang salah)", len(passwords.checked))
	}

	got, err := s.Apply(ctx, admin, Update{MigrationMode: &on, Password: testPassword})
	if err != nil || !got.MigrationMode {
		t.Fatalf("password benar: %+v, %v", got, err)
	}
	// Mode sudah menyala: menyimpan lagi, atau mengubah saklar lain, tanpa password.
	before := len(passwords.checked)
	if _, err := s.Apply(ctx, admin, Update{MigrationMode: &on, FormApprovalMode: &anyMode}); err != nil {
		t.Errorf("simpan saat mode menyala: %v", err)
	}
	if got, err := s.Apply(ctx, admin, Update{MigrationMode: &off}); err != nil || got.MigrationMode {
		t.Errorf("mematikan: %+v, %v", got, err)
	}
	if len(passwords.checked) != before {
		t.Errorf("password diperiksa saat tidak menyalakan mode")
	}

	rows, err := db.New(pool).ListAuditChain(ctx)
	if err != nil || len(rows) != 3 || rows[0].Details != `{"migration_mode":"false → true"}` {
		t.Fatalf("audit log: %+v, %v", rows, err)
	}
	for _, r := range rows {
		if strings.Contains(r.Details, testPassword) {
			t.Errorf("password masuk audit log: %s", r.Details)
		}
	}
}

// TestFormApprovalMode: aturan persetujuan form set dan tabel AP (D-139)
// diatur admin; bawaannya semua penyetuju harus setuju.
func TestFormApprovalMode(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	s, _ := newService(pool)
	admin := newActor(t, pool, "admin.uji", access.AccountAdmin, access.RoleAdmin)
	worker := newActor(t, pool, "penyusun.uji", access.AccountWork, access.RoleAuthor)

	got, err := s.Get(ctx, worker)
	if err != nil || got.FormApprovalMode != ApprovalAll {
		t.Fatalf("isi awal: %+v, %v; ingin all", got, err)
	}
	anyMode, bad := ApprovalAny, "most"
	if _, err := s.Apply(ctx, worker, Update{FormApprovalMode: &anyMode}); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("akun kerja: %v, ingin ErrForbidden", err)
	}
	var invalid *problem.ValidationError
	if _, err := s.Apply(ctx, admin, Update{FormApprovalMode: &bad}); !errors.As(err, &invalid) || invalid.Problems[0].Field != "form_approval_mode" {
		t.Errorf("aturan tidak dikenal: %v", err)
	}
	got, err = s.Apply(ctx, admin, Update{FormApprovalMode: &anyMode})
	if err != nil || got.FormApprovalMode != ApprovalAny || got.SignDatesEnabled {
		t.Fatalf("Apply: %+v, %v", got, err)
	}
	rows, err := db.New(pool).ListAuditChain(ctx)
	if err != nil || len(rows) != 1 || rows[0].Details != `{"form_approval_mode":"all → any"}` {
		t.Errorf("audit log: %+v, %v", rows, err)
	}
}
