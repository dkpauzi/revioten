package inbox

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/change"
	"github.com/dkpauzi/revioten/internal/clock"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/document/doctest"
	"github.com/dkpauzi/revioten/internal/review"
	"github.com/dkpauzi/revioten/internal/signature"
	"github.com/dkpauzi/revioten/internal/storage"
)

// Tahap E · "Waiting for others" di Home (D-240): pekerjaan yang dikirim orang
// ini dan sekarang menunggu orang lain. Isinya kebalikan dari "Waiting for
// you": satu pekerjaan tampil di daftar pengirimnya dan di daftar orang yang
// bisa mengerjakannya, tidak pernah di kedua daftar orang yang sama.

// lists memberi jumlah tugas satu jenis di Waiting for you dan Waiting for
// others milik satu orang, dibaca dengan row-level security menyala.
type lists struct{ mine, others int }

func countOf(t *testing.T, s *Service, a access.Actor, kind string) lists {
	t.Helper()
	ctx := db.WithSubject(t.Context(), a.AccountID)
	mine, _, err := s.Tasks(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	others, _, err := s.Others(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	return lists{kinds(mine)[kind], kinds(others)[kind]}
}

// expectKind memeriksa satu jenis tugas untuk beberapa orang sekaligus.
func expectKind(t *testing.T, s *Service, step, kind string, want map[access.Actor]lists) {
	t.Helper()
	for a, w := range want {
		if got := countOf(t, s, a, kind); got != w {
			t.Errorf("%s (%s) %s: waiting for you %d, waiting for others %d; ingin %d dan %d", step, kind, a.Login, got.mine, got.others, w.mine, w.others)
		}
	}
}

// submitChange mengirim satu permintaan perubahan untuk dokumen customer AB.
func submitChange(t *testing.T, e doctest.Env, by access.Actor, reason, documentID string) change.Change {
	t.Helper()
	ctx := t.Context()
	var claim, content string
	if err := e.Pool.QueryRow(ctx, "SELECT id FROM change_sources WHERE name = 'Customer claim'").Scan(&claim); err != nil {
		t.Fatal(err)
	}
	if err := e.Pool.QueryRow(ctx, "SELECT id FROM change_types WHERE key = 'content'").Scan(&content); err != nil {
		t.Fatal(err)
	}
	c, err := change.NewRequestService(e.Pool, e.Checker).Create(ctx, by, change.NewChange{
		CustomerID: e.CustomerAB, TriggerID: claim, ChangeTypeID: content, Reason: reason, DocumentIDs: []string{documentID}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestOthersChangesAndReviews(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	set := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)
	dcc := doctest.NewActor(t, e.Pool, "dcc.uji", "work", doctest.All(access.RoleDocumentControl))
	for _, d := range set {
		doctest.AttachScan(t, e.Pool, d.ID)
		if _, err := e.Docs.Release(ctx, dcc, d.ID); err != nil {
			t.Fatal(err)
		}
	}
	// Verifikator memegang jabatan untuk customer-nya (D-51).
	verifier := doctest.NewActor(t, e.Pool, "verifier.uji", "work", doctest.All(access.RoleVerifier))
	if _, err := e.Pool.Exec(ctx, `INSERT INTO position_holders (position_id, per_project_group, person_id, project_group_id)
		SELECT id, per_project_group, $1, $2 FROM positions WHERE key = 'project_engineer'`, verifier.PersonID, e.GroupID); err != nil {
		t.Fatal(err)
	}
	s := NewService(e.Pool, e.Checker)

	// Permintaan perubahan.
	c := submitChange(t, e, e.Author, "Claim 7", set["pfmea"].ID)
	expectKind(t, s, "dikirim", KindVerify, map[access.Actor]lists{e.Author: {0, 1}, verifier: {1, 0}, dcc: {0, 0}, e.Viewer: {0, 0}})
	list, total, err := s.Others(db.WithSubject(ctx, e.Author.AccountID), e.Author)
	if err != nil || total != 1 || list[0].Title != "CHG-0001 · Claim 7" || list[0].Detail != "AB" || list[0].Link != "/changes/view?id="+c.ID || list[0].At.IsZero() {
		t.Errorf("isi tugas: %+v, total %d, %v", list, total, err)
	}
	doctest.AttachEvidence(t, e.Pool, c.ID)
	if _, err := change.NewRequestService(e.Pool, e.Checker).Verify(ctx, verifier, c.ID, true, "OK"); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "diterima", KindVerify, map[access.Actor]lists{e.Author: {0, 0}, verifier: {0, 0}})

	// D-244: pemohon tanpa L-4 melihat permintaannya sendiri di Waiting for
	// others, dan tidak mendapat tugas review berkala (E-4).
	requester := doctest.NewActor(t, e.Pool, "pemohon.uji", "work", doctest.All(access.RoleChangeRequester))
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	asked, err := change.NewRequestService(e.Pool, e.Checker).WithStorage(store).Create(ctx, requester, change.NewChange{
		CustomerID: e.CustomerAB, TriggerID: c.Trigger.ID, ChangeTypeID: c.ChangeType.ID, Reason: "Claim 8", DocumentIDs: []string{set["cp"].ID},
		Files: []change.NewFile{{Name: "8D.pdf", Content: strings.NewReader("%PDF-1.4")}}})
	if err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "dikirim pemohon", KindVerify, map[access.Actor]lists{requester: {0, 1}, e.Author: {0, 0}, verifier: {1, 0}})
	if _, err := change.NewRequestService(e.Pool, e.Checker).Verify(ctx, verifier, asked.ID, false, "No"); err != nil {
		t.Fatal(err)
	}
	due := NewService(e.Pool, e.Checker)
	due.now = func() time.Time { return time.Now().AddDate(4, 0, 0) }
	expectKind(t, due, "jatuh tempo review", KindReview, map[access.Actor]lists{requester: {0, 0}, e.Author: {1, 0}})

	// Review berkala tanpa perubahan menunggu konfirmasi orang kedua.
	later := func() time.Time { return time.Now().AddDate(0, 36, 1) }
	reviews := review.NewService(e.Pool, e.Checker).WithNow(later)
	var checklist []review.Answer
	for _, item := range review.ChecklistItems {
		checklist = append(checklist, review.Answer{Item: item, Answer: "ok"})
	}
	r, err := reviews.Record(ctx, e.Author, review.NewReview{DocumentID: set["cp"].ID, ReviewedOn: clock.Date(later()).Format(time.DateOnly),
		Participants: "Penyusun, QA", Conclusion: "No change needed.", Checklist: checklist})
	if err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "review dicatat", KindConfirmReview, map[access.Actor]lists{e.Author: {0, 1}, verifier: {1, 0}, e.Viewer: {0, 0}})
	if _, err := reviews.Confirm(ctx, verifier, r.ID); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "review dikonfirmasi", KindConfirmReview, map[access.Actor]lists{e.Author: {0, 0}, verifier: {0, 0}})

	// Paling banyak lima per jenis, tetapi jumlahnya tetap jumlah semuanya.
	for _, reason := range []string{"1", "2", "3", "4", "5", "6"} {
		submitChange(t, e, e.Author, "Claim "+reason, set["cp"].ID)
	}
	if list, total, err := s.Others(db.WithSubject(ctx, e.Author.AccountID), e.Author); err != nil || len(list) != maxPerKind || total != 6 {
		t.Errorf("batas: %d dari %d, %v", len(list), total, err)
	}
}

// Draft yang sudah ditandatangani menunggu orang lain mencatat rilisnya
// (R-SEC-11): penyusunnya melihatnya di Waiting for others, bukan sebagai
// tugas Release yang pasti ditolak server.
func TestOthersRelease(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	cp := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)["cp"]
	staff := doctest.NewActor(t, e.Pool, "ppap.staff", "work", doctest.All(access.RolePPAPEngineer))
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	if _, err := e.Docs.AddRow(ctx, staff, cp.ID, document.NewRow{Content: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	s := NewService(e.Pool, e.Checker)
	expectKind(t, s, "belum ada scan", KindRelease, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})
	doctest.AttachScan(t, e.Pool, cp.ID)
	expectKind(t, s, "scan diunggah", KindRelease, map[access.Actor]lists{staff: {0, 1}, other: {1, 0}, e.Viewer: {0, 0}})
	if _, err := e.Docs.Release(ctx, other, cp.ID); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "dirilis", KindRelease, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})
}

func TestOthersLegacy(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	mode := func(on bool) {
		t.Helper()
		if _, err := e.Pool.Exec(ctx, "UPDATE system_settings SET migration_mode = $1", on); err != nil {
			t.Fatal(err)
		}
	}
	mode(true)
	staff := doctest.NewActor(t, e.Pool, "ppap.staff", "work", doctest.All(access.RolePPAPEngineer))
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	cp := legacyCP(t, e, staff)
	s := NewService(e.Pool, e.Checker)

	// Scan hardcopy dokumen lama bukan tanda siap rilis: dokumennya terbit
	// lewat verifikasi (R-MIG-06), jadi tidak ada tugas Release.
	doctest.AttachScan(t, e.Pool, cp.ID)
	expectKind(t, s, "scan dokumen lama", KindRelease, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})

	if _, err := e.Docs.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "ditandai", KindLegacyVerify, map[access.Actor]lists{staff: {0, 1}, other: {1, 0}})
	mode(false)
	expectKind(t, s, "mode mati", KindLegacyVerify, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})
	mode(true)
	if _, err := e.Docs.ReturnMigration(ctx, other, cp.ID, "Row 1 differs."); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "dikembalikan", KindLegacyVerify, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})
	if _, err := e.Docs.MarkMigrationReady(ctx, staff, cp.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Docs.VerifyMigration(ctx, other, cp.ID, nil); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "diverifikasi", KindLegacyVerify, map[access.Actor]lists{staff: {0, 0}, other: {0, 0}})
}

// anyPassword menerima password apa pun: yang diuji di sini daftarnya.
type anyPassword struct{}

func (anyPassword) ConfirmPassword(context.Context, access.Actor, string) error { return nil }

func TestOthersSignatures(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	group := access.RoleGrant{Role: access.RoleProjectLeader, Scope: access.ScopeOwnProjectGroup}
	sender := doctest.NewActor(t, e.Pool, "ppap.engineer", "work", doctest.All(access.RolePPAPEngineer))
	leader := doctest.NewActor(t, e.Pool, "pl.gr1", "work", group)
	npi := doctest.NewActor(t, e.Pool, "npi.manager", "work", doctest.All(access.RoleManager))
	qa := doctest.NewActor(t, e.Pool, "qa.manager", "work", doctest.All(access.RoleManager))
	hold := func(person, key string, group *string) {
		t.Helper()
		if _, err := e.Pool.Exec(ctx, `INSERT INTO position_holders (position_id, per_project_group, person_id, project_group_id)
			SELECT id, per_project_group, $1, $3 FROM positions WHERE key = $2`, person, key, group); err != nil {
			t.Fatal(err)
		}
	}
	hold(sender.PersonID, "ppap_engineer", nil)
	hold(leader.PersonID, "project_leader", &e.GroupID)
	hold(npi.PersonID, "npi_manager", nil)
	hold(qa.PersonID, "qa_qc_manager", nil)
	if _, err := e.Pool.Exec(ctx, `UPDATE customers SET default_route_id = (SELECT id FROM approval_routes WHERE name = 'Up to QA QC Manager')`); err != nil {
		t.Fatal(err)
	}
	cp := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)["cp"]
	if _, err := e.Docs.AddRow(ctx, sender, cp.ID, document.NewRow{Content: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	signatures := signature.NewService(e.Pool, e.Checker, anyPassword{})
	r, err := signatures.Send(ctx, sender, cp.ID, signature.SendInput{Signers: map[int]string{1: sender.PersonID, 2: leader.PersonID}, Password: "x"})
	if err != nil {
		t.Fatal(err)
	}

	s := NewService(e.Pool, e.Checker)
	nextSigner := func(step, want string) {
		t.Helper()
		list, _, err := s.Others(db.WithSubject(ctx, sender.AccountID), sender)
		if err != nil || len(list) != 1 || list[0].Kind != KindSign || list[0].Detail != want || list[0].Title != cp.Number+" rev 00" || list[0].Link != "/documents/view?id="+cp.ID {
			t.Errorf("%s: %+v, %v", step, list, err)
		}
	}
	// Pengirim melihat siapa yang ditunggu sekarang; yang belum gilirannya tidak.
	expectKind(t, s, "dikirim", KindSign, map[access.Actor]lists{sender: {0, 1}, leader: {1, 0}, npi: {0, 0}, qa: {0, 0}})
	nextSigner("dikirim", "AB · Orang pl.gr1")
	signers := []access.Actor{leader, npi, qa}
	names := []string{"AB · Orang npi.manager", "AB · Orang qa.manager"}
	for i, a := range signers {
		if r, err = signatures.Sign(ctx, a, r.ID, "x"); err != nil {
			t.Fatal(err)
		}
		if i < len(names) {
			nextSigner("ditandatangani "+a.Login, names[i])
		}
	}
	// Lengkap: sekarang yang ditunggu orang lain adalah pencatatan rilisnya.
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	expectKind(t, s, "lengkap", KindSign, map[access.Actor]lists{sender: {0, 0}, qa: {0, 0}})
	expectKind(t, s, "lengkap", KindRelease, map[access.Actor]lists{sender: {0, 1}, other: {1, 0}})
}

// Orang yang tidak lagi memegang customer itu (D-71) tidak melihat
// pekerjaannya, walau dulu ia yang mengirim.
func TestOthersFollowScope(t *testing.T) {
	e := doctest.Setup(t)
	ctx := t.Context()
	cp := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)["cp"]
	leader := doctest.NewActor(t, e.Pool, "pl.gr1", "work", access.RoleGrant{Role: access.RoleProjectLeader, Scope: access.ScopeOwnProjectGroup})
	if _, err := e.Pool.Exec(ctx, `INSERT INTO position_holders (position_id, per_project_group, person_id, project_group_id)
		SELECT id, per_project_group, $1, $2 FROM positions WHERE key = 'project_leader'`, leader.PersonID, e.GroupID); err != nil {
		t.Fatal(err)
	}
	submitChange(t, e, leader, "Claim 9", cp.ID)
	s := NewService(e.Pool, e.Checker)
	expectKind(t, s, "Project Group sendiri", KindVerify, map[access.Actor]lists{leader: {0, 1}})
	if _, err := e.Pool.Exec(ctx, `WITH g AS (INSERT INTO project_groups (code, name) VALUES ('GR2', 'Project Group 2') RETURNING id)
		UPDATE customers SET project_group_id = (SELECT id FROM g) WHERE id = $1`, e.CustomerAB); err != nil {
		t.Fatal(err)
	}
	expectKind(t, s, "customer pindah Project Group", KindVerify, map[access.Actor]lists{leader: {0, 0}})
}
