package change

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/document/doctest"
	"github.com/dkpauzi/revioten/internal/problem"
	"github.com/dkpauzi/revioten/internal/storage"
)

// D-244 · Akun pemohon perubahan: melihat dokumen terbit, mengajukan
// permintaan perubahan dengan dokumen pendukung, dan melacak permintaannya
// sendiri. Tanpa L-4 ia tidak pernah melihat draft atau permintaan orang lain.

// requesterEnv: customer AB dengan PFMEA dan CP terbit di revisi 0 dan PFD
// yang masih draft, dua pemohon, seorang verifikator, dan dokumen kontrol.
type requesterEnv struct {
	doctest.Env
	s                                *RequestService
	m                                masters
	pfd, pfmea, cp                   string // ID dokumen
	budi, sari, controller, recorder access.Actor
}

func setupRequester(t *testing.T) requesterEnv {
	t.Helper()
	e := doctest.Setup(t)
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	set := e.NewSet(t, "ab", e.CustomerAB, e.ModelK125)
	r := requesterEnv{Env: e, s: NewRequestService(e.Pool, e.Checker).WithStorage(store), m: readMasters(t, e),
		pfd: set["pfd"].ID, pfmea: set["pfmea"].ID, cp: set["cp"].ID,
		budi:       doctest.NewActor(t, e.Pool, "pemohon.satu", "work", doctest.All(access.RoleChangeRequester)),
		sari:       doctest.NewActor(t, e.Pool, "pemohon.dua", "work", doctest.All(access.RoleChangeRequester)),
		controller: doctest.NewActor(t, e.Pool, "apqp.controller", "work", doctest.All(access.RoleVerifier)),
		recorder:   doctest.NewActor(t, e.Pool, "dcc.uji", "work", doctest.All(access.RoleDocumentControl)),
	}
	hold(t, e.Pool, r.controller, "apqp_ppap_controller", "")
	r.release(t, r.pfmea)
	r.release(t, r.cp)
	return r
}

// release mencatat rilis draft yang terbuka.
func (r requesterEnv) release(t *testing.T, id string) {
	t.Helper()
	doctest.AttachScan(t, r.Pool, id)
	if _, err := r.Docs.Release(t.Context(), r.recorder, id); err != nil {
		t.Fatal(err)
	}
}

// as memberi context dengan row-level security menyala untuk actor.
func as(t *testing.T, a access.Actor) context.Context {
	t.Helper()
	return db.WithSubject(t.Context(), a.AccountID)
}

func evidence() []NewFile {
	return []NewFile{{Name: "hasil ukur.pdf", Content: strings.NewReader("%PDF-1.4 hasil ukur")}}
}

func (r requesterEnv) input(documents ...string) NewChange {
	return NewChange{CustomerID: r.CustomerAB, TriggerID: r.m.trigger, ChangeTypeID: r.m.content, Reason: "Check solder temperature", DocumentIDs: documents, Files: evidence()}
}

func (r requesterEnv) submit(t *testing.T, by access.Actor, documents ...string) Change {
	t.Helper()
	c, err := r.s.Create(as(t, by), by, r.input(documents...))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRequesterSubmits(t *testing.T) {
	r := setupRequester(t)
	ctx := as(t, r.budi)
	codes := func(err error) []string { t.Helper(); return problemCodes(t, err) }

	// Dokumen pendukung wajib (R-CHG-02), dan hanya dokumen terbit yang bisa dipilih.
	noFile := r.input(r.cp)
	noFile.Files = nil
	if _, err := r.s.Create(ctx, r.budi, noFile); !slices.Contains(codes(err), "file:required") {
		t.Errorf("tanpa lampiran: %v", err)
	}
	if _, err := r.s.Create(ctx, r.budi, r.input(r.cp, r.pfd)); !slices.Contains(codes(err), "document_ids:invalid_format") {
		t.Errorf("dokumen draft: %v", err)
	}
	// Aturan yang sama berlaku tanpa row-level security (pertahanan kedua).
	if _, err := r.s.Create(t.Context(), r.budi, r.input(r.pfd)); !slices.Contains(codes(err), "document_ids:invalid_format") {
		t.Errorf("dokumen draft tanpa RLS: %v", err)
	}
	// Berkas yang ditolak membatalkan seluruh permintaan.
	bad := r.input(r.cp)
	bad.Files = []NewFile{{Name: "setup.exe", Content: strings.NewReader("MZ")}}
	if _, err := r.s.Create(ctx, r.budi, bad); !slices.Contains(codes(err), "file:not_allowed") {
		t.Errorf("berkas exe: %v", err)
	}
	var n int
	if err := r.Pool.QueryRow(t.Context(), "SELECT count(*) FROM changes").Scan(&n); err != nil || n != 0 {
		t.Fatalf("permintaan yang ditolak tersimpan: %d, %v", n, err)
	}

	c := r.submit(t, r.budi, r.pfmea, r.cp)
	if len(c.Documents) != 2 || len(c.Attachments) != 1 || c.Attachments[0].FileName != "hasil ukur.pdf" || c.RequestedByID != r.budi.PersonID || c.Stage != StageSubmitted {
		t.Errorf("permintaan: %+v", c)
	}

	// Lampiran boleh ditambah dan diganti, tetapi yang terakhir tidak bisa dilepas.
	first := c.Attachments[0].ID
	if _, err := r.s.RemoveAttachment(ctx, r.budi, c.ID, first); !slices.Contains(codes(err), "file:required") {
		t.Errorf("lepas lampiran terakhir: %v", err)
	}
	if _, err := r.s.AddAttachment(ctx, r.budi, c.ID, "foto.png", strings.NewReader("png")); err != nil {
		t.Fatal(err)
	}
	if c, err := r.s.RemoveAttachment(ctx, r.budi, c.ID, first); err != nil || len(c.Attachments) != 1 {
		t.Errorf("ganti lampiran: %+v, %v", c.Attachments, err)
	}
	if _, err := r.s.AddDocument(ctx, r.budi, c.ID, r.pfd); !slices.Contains(codes(err), "document_ids:invalid_format") {
		t.Errorf("tambah dokumen draft: %v", err)
	}

	// PPAP Engineer (L-4) tetap boleh mengajukan tanpa lampiran (E-173).
	free := r.input(r.cp)
	free.Files = nil
	if _, err := r.s.Create(as(t, r.Author), r.Author, free); err != nil {
		t.Errorf("penyusun tanpa lampiran: %v", err)
	}
}

func TestRequesterSeesOnlyOwnRequests(t *testing.T) {
	r := setupRequester(t)
	mine := r.submit(t, r.budi, r.cp)
	other := r.submit(t, r.sari, r.pfmea)
	ctx := as(t, r.budi)

	if c, err := r.s.Get(ctx, r.budi, mine.ID); err != nil || c.ID != mine.ID {
		t.Errorf("permintaan sendiri: %v", err)
	}
	if _, f, err := r.s.OpenAttachment(ctx, r.budi, mine.ID, mine.Attachments[0].ID); err != nil {
		t.Errorf("lampiran sendiri: %v", err)
	} else {
		f.Close()
	}
	list, err := r.s.List(ctx, r.budi, r.CustomerAB)
	if err != nil || len(list) != 1 || list[0].ID != mine.ID {
		t.Errorf("daftar customer: %+v, %v", list, err)
	}
	own, err := r.s.Mine(ctx, r.budi)
	if err != nil || len(own) != 1 || own[0].Ref != mine.Ref || own[0].CustomerCode != "AB" || len(own[0].Documents) != 1 || own[0].Documents[0].Stage != StageSubmitted {
		t.Errorf("permintaan saya: %+v, %v", own, err)
	}

	// Permintaan orang lain tidak ada bagi pemohon ini, apa pun operasinya.
	for name, err := range map[string]error{
		"baca":           second(r.s.Get(ctx, r.budi, other.ID)),
		"tambah dokumen": second(r.s.AddDocument(ctx, r.budi, other.ID, r.cp)),
		"unggah":         second(r.s.AddAttachment(ctx, r.budi, other.ID, "x.pdf", strings.NewReader("x"))),
		"lepas lampiran": second(r.s.RemoveAttachment(ctx, r.budi, other.ID, other.Attachments[0].ID)),
		"daftar periksa": second(r.s.SaveImpacts(ctx, r.budi, other.ID, nil)),
	} {
		if !errors.Is(err, problem.ErrNotFound) {
			t.Errorf("%s permintaan orang lain: %v, ingin tidak ditemukan", name, err)
		}
	}
	if _, _, err := r.s.OpenAttachment(ctx, r.budi, other.ID, other.Attachments[0].ID); !errors.Is(err, problem.ErrNotFound) {
		t.Errorf("unduh lampiran orang lain: %v", err)
	}

	// Draft dan pekerjaan penyusun tetap tertutup.
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for name, err := range map[string]error{
		"isi draft":         second(r.Docs.Get(ctx, r.budi, r.cp)),
		"daftar dokumen":    second(r.Docs.List(ctx, r.budi, r.CustomerAB)),
		"riwayat dokumen":   second(r.s.ForDocument(ctx, r.budi, r.cp)),
		"perubahan SQAM":    second(r.s.SubmitSQAM(ctx, r.budi, SQAMChange{CustomerID: r.CustomerAB, ChangeTypeID: r.m.content, Reason: "x", SQAMReference: "x", EffectiveDate: &date})),
		"perubahan logo":    second(r.s.SubmitLogoChange(ctx, r.budi, LogoChange{CustomerID: r.CustomerAB, ChangeTypeID: r.m.content, Reason: "x"})),
		"yokoten":           second(r.s.CreateYokoten(ctx, r.budi, NewYokoten{SourceChangeID: mine.ID, Reason: "x"})),
		"verifikasi":        second(r.s.Verify(ctx, r.budi, other.ID, true, "OK")),
		"viewer mengajukan": second(r.s.Create(as(t, r.Viewer), r.Viewer, r.input(r.cp))),
	} {
		if !errors.Is(err, access.ErrForbidden) {
			t.Errorf("%s: %v, ingin ErrForbidden", name, err)
		}
	}
	// Viewer tidak punya permintaan; penyusun melihat semua permintaan customer.
	if own, err := r.s.Mine(as(t, r.Viewer), r.Viewer); err != nil || len(own) != 0 {
		t.Errorf("permintaan viewer: %+v, %v", own, err)
	}
	if list, err := r.s.List(as(t, r.Author), r.Author, r.CustomerAB); err != nil || len(list) != 2 {
		t.Errorf("daftar penyusun: %d, %v", len(list), err)
	}
}

// TestStages: tahap satu permintaan dihitung dari data yang sudah ada, per
// dokumen; tahap permintaan adalah tahap dokumen yang paling belakang.
func TestStages(t *testing.T) {
	r := setupRequester(t)
	ctx := as(t, r.budi)
	c := r.submit(t, r.budi, r.pfmea, r.cp)
	expect := func(step, whole, pfmea, cp string) Change {
		t.Helper()
		got, err := r.s.Get(ctx, r.budi, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Stage != whole || got.Documents[0].Stage != pfmea || got.Documents[1].Stage != cp || got.StageAt.IsZero() || got.Documents[0].StageAt.IsZero() {
			t.Errorf("%s: %s (%s, %s), ingin %s (%s, %s); sejak %v", step, got.Stage, got.Documents[0].Stage, got.Documents[1].Stage, whole, pfmea, cp, got.StageAt)
		}
		own, err := r.s.Mine(ctx, r.budi)
		if err != nil || own[0].Stage != whole || own[0].Documents[1].Stage != cp || !own[0].StageAt.Equal(got.StageAt) {
			t.Errorf("%s: daftar berbeda dari rincian: %+v, %v", step, own, err)
		}
		return got
	}
	expect("diajukan", StageSubmitted, StageSubmitted, StageSubmitted)

	if _, err := r.s.Verify(t.Context(), r.controller, c.ID, true, "OK, also the PFMEA"); err != nil {
		t.Fatal(err)
	}
	got := expect("diterima", StageDraft, StageDraft, StageDraft)
	if got.Verification == nil || got.Verification.Note != "OK, also the PFMEA" || !got.StageAt.Equal(got.Verification.VerifiedAt) {
		t.Errorf("catatan verifikator: %+v", got.Verification)
	}

	// Ready to print berarti menunggu tanda tangan basah.
	if _, err := r.Docs.MarkReady(t.Context(), r.Author, r.pfmea); err != nil {
		t.Fatal(err)
	}
	expect("PFMEA siap cetak", StageDraft, StageSigning, StageDraft)
	r.release(t, r.pfmea)
	expect("PFMEA terbit", StageDraft, StageReleased, StageDraft)
	doctest.AttachScan(t, r.Pool, r.cp)
	expect("CP bertanda tangan", StageSigning, StageReleased, StageSigning)
	r.release(t, r.cp)
	expect("semua terbit", StageReleased, StageReleased, StageReleased)

	// Ditolak: berhenti di sana.
	c = r.submit(t, r.budi, r.pfmea, r.cp)
	if _, err := r.s.Verify(t.Context(), r.controller, c.ID, false, "No evidence"); err != nil {
		t.Fatal(err)
	}
	if got, err := r.s.Get(ctx, r.budi, c.ID); err != nil || got.Stage != StageRejected || got.Documents[0].Stage != StageRejected || !got.StageAt.Equal(got.Verification.VerifiedAt) {
		t.Errorf("ditolak: %+v, %v", got, err)
	}
	if own, err := r.s.Mine(ctx, r.budi); err != nil || len(own) != 2 || own[0].Ref != c.Ref {
		t.Errorf("urutan permintaan saya: %+v, %v", own, err)
	}
}

// TestStageOfSignature: permintaan tanda tangan digital yang ditolak atau
// ditarik mengembalikan dokumen ke tahap draft, walau pernah ditandai siap.
func TestStageOfSignature(t *testing.T) {
	at := func(h int) *time.Time { v := time.Date(2026, 12, 1, h, 0, 0, 0, time.UTC); return &v }
	verified := *at(8)
	for name, x := range map[string]struct {
		p    documentProgress
		want string
		at   time.Time
	}{
		"belum ada apa-apa":            {documentProgress{}, StageDraft, verified},
		"ditandatangani digital":       {documentProgress{signature: "waiting", sentAt: at(10)}, StageSigning, *at(10)},
		"tanda tangan lengkap":         {documentProgress{signature: "completed", sentAt: at(10), closedAt: at(11)}, StageSigning, *at(10)},
		"ditolak penanda tangan":       {documentProgress{signature: "rejected", readyAt: at(9), sentAt: at(10), closedAt: at(11)}, StageDraft, verified},
		"siap lagi sesudah ditolak":    {documentProgress{signature: "rejected", readyAt: at(12), sentAt: at(10), closedAt: at(11)}, StageSigning, *at(12)},
		"siap sebelum perubahan masuk": {documentProgress{readyAt: at(7)}, StageSigning, verified},
		"terbit":                       {documentProgress{releasedAt: at(15), readyAt: at(9)}, StageReleased, *at(15)},
	} {
		if stage, since := x.p.stage(verified); stage != x.want || !since.Equal(x.at) {
			t.Errorf("%s: %s sejak %v, ingin %s sejak %v", name, stage, since, x.want, x.at)
		}
	}
}
