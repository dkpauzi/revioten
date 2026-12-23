package inbox

import (
	"os"
	"testing"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/change"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/db/dbtest"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/document/doctest"
	"github.com/dkpauzi/revioten/internal/notify"
)

func TestMain(m *testing.M) {
	audit.SetListener(notify.NewNotifier("http://contoh.test").Strict().Listener())
	os.Exit(dbtest.Main(m))
}

func kinds(tasks []Task) map[string]int {
	out := map[string]int{}
	for _, t := range tasks {
		out[t.Kind]++
	}
	return out
}

// D-202 · "Waiting for you" di Home hanya memuat pekerjaan yang boleh
// dikerjakan orang yang login.
func TestTasks(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	set := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)
	dcc := doctest.NewActor(t, e.Pool, "dcc.uji", "work", doctest.All(access.RoleDocumentControl))
	doctest.AttachScan(t, e.Pool, set["cp"].ID)
	if _, err := e.Docs.Release(ctx, dcc, set["cp"].ID); err != nil {
		t.Fatal(err)
	}
	var claim, content string
	if err := e.Pool.QueryRow(ctx, "SELECT id FROM change_sources WHERE name = 'Customer claim'").Scan(&claim); err != nil {
		t.Fatal(err)
	}
	if err := e.Pool.QueryRow(ctx, "SELECT id FROM change_types WHERE key = 'content'").Scan(&content); err != nil {
		t.Fatal(err)
	}
	if _, err := change.NewRequestService(e.Pool, e.Checker).Create(ctx, e.Author, change.NewChange{
		CustomerID: e.CustomerAB, TriggerID: claim, ChangeTypeID: content, Reason: "Claim 7", DocumentIDs: []string{set["pfmea"].ID}}); err != nil {
		t.Fatal(err)
	}
	verifier := doctest.NewActor(t, e.Pool, "verifier.uji", "work", doctest.All(access.RoleVerifier))

	s := NewService(e.Pool, e.Checker)
	s.now = func() time.Time { return time.Now().AddDate(0, 37, 0) }
	withSubject := func(a access.Actor) []Task {
		t.Helper()
		tasks, _, err := s.Tasks(db.WithSubject(ctx, a.AccountID), a)
		if err != nil {
			t.Fatal(err)
		}
		return tasks
	}

	// Penyusun: review jatuh tempo, bukan verifikasi permintaannya sendiri.
	if k := kinds(withSubject(e.Author)); k[KindReview] != 1 || k[KindVerify] != 0 {
		t.Errorf("penyusun: %v", k)
	}
	// Verifikator: permintaan perubahan yang menunggu.
	if k := kinds(withSubject(verifier)); k[KindVerify] != 1 || k[KindReview] != 0 {
		t.Errorf("verifikator: %v", k)
	}
	// Viewer: tidak ada pekerjaan.
	if tasks := withSubject(e.Viewer); len(tasks) != 0 {
		t.Errorf("viewer: %+v", tasks)
	}
}

// legacyCP memasukkan satu set dokumen lama customer AB dan memberi CP-nya,
// sudah berisi satu baris.
func legacyCP(t *testing.T, e doctest.Env, staff access.Actor) document.Document {
	t.Helper()
	ctx := t.Context()
	doc := func(key, number string) document.LegacySetDocument {
		return document.LegacySetDocument{TypeKey: key, Number: number, Revision: 2, EffectiveDate: "2025-03-10", PreparedBy: "Budi Santoso", ApprovedBy: "Siti Aminah"}
	}
	docs, err := e.Docs.MigrateSet(ctx, staff, document.LegacySet{CustomerID: e.CustomerAB, OneSet: true, ModelIDs: []string{e.ModelK125},
		Documents: []document.LegacySetDocument{doc("pfd", "SH-AB-030"), doc("pfmea", ""), doc("cp", "")}})
	if err != nil {
		t.Fatal(err)
	}
	cp := docs[2]
	if _, err := e.Docs.AddRow(ctx, staff, cp.ID, document.NewRow{Content: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	return cp
}

// Tahap D · Dokumen lama yang ditandai Ready for check muncul di Waiting for
// you milik pemegang V-4 yang boleh memverifikasinya, dan dokumen yang
// dikembalikan muncul untuk orang yang menandainya (D-233).
func TestLegacyCheckTasks(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	mode := func(on bool) {
		t.Helper()
		if _, err := e.Pool.Exec(ctx, "UPDATE system_settings SET migration_mode = $1", on); err != nil {
			t.Fatal(err)
		}
	}
	mode(true)
	var group2 string
	if err := e.Pool.QueryRow(ctx, "INSERT INTO project_groups (code, name) VALUES ('GR2', 'Project Group 2') RETURNING id").Scan(&group2); err != nil {
		t.Fatal(err)
	}
	hold := func(a access.Actor, group string) {
		t.Helper()
		if _, err := e.Pool.Exec(ctx, `INSERT INTO position_holders (position_id, per_project_group, person_id, project_group_id)
			SELECT id, per_project_group, $1, $2 FROM positions WHERE key = 'project_leader'`, a.PersonID, group); err != nil {
			t.Fatal(err)
		}
	}
	staff := doctest.NewActor(t, e.Pool, "ppap.staff", "work", doctest.All(access.RolePPAPEngineer))
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	ownGroup := access.RoleGrant{Role: access.RoleProjectLeader, Scope: access.ScopeOwnProjectGroup}
	leader := doctest.NewActor(t, e.Pool, "pl.gr1", "work", ownGroup)
	hold(leader, e.GroupID)
	outsider := doctest.NewActor(t, e.Pool, "pl.gr2", "work", ownGroup)
	hold(outsider, group2)

	s := NewService(e.Pool, e.Checker)
	tasks := func(a access.Actor) []Task {
		t.Helper()
		list, _, err := s.Tasks(db.WithSubject(ctx, a.AccountID), a)
		if err != nil {
			t.Fatal(err)
		}
		var out []Task
		for _, task := range list {
			if task.Kind == KindLegacyVerify || task.Kind == KindLegacyReturned {
				out = append(out, task)
			}
		}
		return out
	}
	expect := func(step string, want map[access.Actor]string) {
		t.Helper()
		for a, kind := range want {
			got := tasks(a)
			switch {
			case kind == "" && len(got) != 0:
				t.Errorf("%s: %s mendapat %+v", step, a.Login, got)
			case kind != "" && (len(got) != 1 || got[0].Kind != kind):
				t.Errorf("%s: %s ingin %s, dapat %+v", step, a.Login, kind, got)
			}
		}
	}

	cp := legacyCP(t, e, staff)
	expect("belum ditandai", map[access.Actor]string{staff: "", other: "", leader: "", outsider: ""})

	if _, err := e.Docs.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}
	// Penanda tidak memeriksa sendiri; Project Leader Project Group lain tidak berhak.
	expect("ditandai", map[access.Actor]string{staff: "", other: KindLegacyVerify, leader: KindLegacyVerify, outsider: ""})
	if got := tasks(leader); len(got) == 1 && (got[0].Link != "/documents/view?id="+cp.ID || got[0].Title != cp.Number+" rev 02") {
		t.Errorf("isi tugas: %+v", got[0])
	}
	// Selama mode migrasi mati, verifikasi tidak bisa dikerjakan, jadi tugasnya tidak tampil.
	mode(false)
	expect("mode mati", map[access.Actor]string{other: "", leader: ""})
	mode(true)

	if _, err := e.Docs.ReturnMigration(ctx, leader, cp.ID, "Row 1 differs from the hard copy."); err != nil {
		t.Fatal(err)
	}
	expect("dikembalikan", map[access.Actor]string{staff: KindLegacyReturned, other: "", leader: ""})
	if got := tasks(staff); len(got) == 1 && got[0].Detail != "Row 1 differs from the hard copy." {
		t.Errorf("catatan Return: %+v", got[0])
	}

	if _, err := e.Docs.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}
	expect("ditandai lagi", map[access.Actor]string{staff: "", other: KindLegacyVerify, leader: KindLegacyVerify})

	// Begitu satu orang memverifikasi, tugas hilang dari yang lain.
	if _, err := e.Docs.VerifyMigration(ctx, other, cp.ID, nil); err != nil {
		t.Fatal(err)
	}
	expect("diverifikasi", map[access.Actor]string{staff: "", other: "", leader: ""})
}
