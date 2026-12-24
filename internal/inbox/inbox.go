// Package inbox menyusun dua daftar di Home. "Waiting for you" (D-202) berisi
// pekerjaan yang menunggu orang yang login, menurut haknya. "Waiting for
// others" (D-240) kebalikannya: pekerjaan yang ia kirim dan sekarang menunggu
// orang lain. Keduanya hanya bacaan; setiap tugas menautkan ke halaman tempat
// pekerjaannya dilakukan, dan halaman itu tetap memeriksa hak sendiri.
package inbox

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/review"
)

// Jenis tugas. Di Waiting for others, jenisnya adalah pekerjaan yang ditunggu
// dari orang lain, misalnya KindSign berarti menunggu tanda tangan orang lain.
const (
	KindVerify        = "verify"         // permintaan perubahan menunggu verifikasi (V-1)
	KindRelease       = "release"        // scan bertanda tangan menunggu rilis (E-7)
	KindReview        = "review"         // set dokumen jatuh tempo review berkala (E-4, D-244)
	KindConfirmReview = "confirm_review" // catatan review menunggu konfirmasi (V-1)
	KindYokoten       = "yokoten"        // target yokoten belum diputuskan (E-4)
	KindSign          = "sign"           // dokumen menunggu tanda tangan digital orang ini (S-1, D-198)
	// Dokumen lama (D-233): ditandai Ready for check dan menunggu pemeriksa
	// (V-4), atau dikembalikan dengan catatan ke orang yang menandainya (E-10).
	KindLegacyVerify   = "legacy_verify"
	KindLegacyReturned = "legacy_returned"
)

// Task adalah satu pekerjaan yang menunggu.
type Task struct {
	Kind   string
	Title  string // teks dari data (nomor, model, alasan); label jenisnya diterjemahkan layar
	Detail string
	Link   string
	// Days adalah hari lewat jatuh tempo (positif) untuk review; 0 untuk lainnya.
	Days int
	At   time.Time
}

// maxPerKind membatasi jumlah tugas sejenis, supaya Home tetap pendek.
const maxPerKind = 5

// Service menyusun daftar tugas.
type Service struct {
	pool  *pgxpool.Pool
	q     *db.Queries
	authz access.Authorizer
	now   func() time.Time
}

// NewService membuat Service.
func NewService(pool *pgxpool.Pool, authz access.Authorizer) *Service {
	return &Service{pool: pool, q: db.New(pool), authz: authz, now: time.Now}
}

// permissions memberi pemeriksa hak actor per customer yang mengingat
// jawabannya, supaya daftar panjang tidak bertanya ulang untuk customer sama.
func (s *Service) permissions(ctx context.Context, actor access.Actor) func(access.Permission, string) bool {
	allowed := map[string]bool{}
	return func(perm access.Permission, customerID string) bool {
		key := string(perm) + "/" + customerID
		ok, seen := allowed[key]
		if !seen {
			ok = s.authz.Authorize(ctx, actor, perm, access.Resource{CustomerID: customerID}) == nil
			allowed[key] = ok
		}
		return ok
	}
}

// Tasks memberi pekerjaan yang menunggu actor. Tugas yang tidak boleh
// dikerjakan actor tidak ikut. Total adalah jumlah sebelum dibatasi.
func (s *Service) Tasks(ctx context.Context, actor access.Actor) ([]Task, int, error) {
	can := s.permissions(ctx, actor)
	var out []Task
	total := 0
	add := func(t Task, count *int) {
		total++
		if *count < maxPerKind {
			out = append(out, t)
			*count++
		}
	}

	// Tanda tangan digital yang menunggu orang ini: paling atas, karena
	// orang berikutnya di rute menunggunya (D-49).
	signs, err := s.q.InboxSignaturesWaiting(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca tanda tangan: %w", err)
	}
	signCount := 0
	for _, r := range signs {
		add(Task{Kind: KindSign, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
			Detail: fmt.Sprintf("%s · %s", strings.ToUpper(r.CustomerCode), r.PrintTitle), Link: "/signatures/sign?id=" + r.ID, At: r.SentAt}, &signCount)
	}

	// Review berkala yang jatuh tempo: yang paling mendesak dulu.
	sets, err := review.Compute(ctx, s.q, review.Filter{}, s.now())
	if err != nil {
		return nil, 0, err
	}
	n := 0
	for _, set := range sets.Sets {
		if !can(access.WorkRevisions, set.CustomerID) || set.OpenReviewID != "" {
			continue
		}
		models := strings.Join(set.Models, ", ")
		add(Task{Kind: KindReview, Title: fmt.Sprintf("%s · %s", strings.ToUpper(set.CustomerCode), models),
			Detail: set.Documents[0].Number, Link: "/periodic-reviews", Days: -set.DaysLeft, At: set.DueOn}, &n)
	}

	changes, err := s.q.InboxChangesToVerify(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca perubahan: %w", err)
	}
	n = 0
	for _, c := range changes {
		if c.RequestedByPersonID != nil && *c.RequestedByPersonID == actor.PersonID {
			continue // pemohon tidak memverifikasi sendiri (R-SEC-11)
		}
		if !can(access.VerifyChanges, c.CustomerID) {
			continue
		}
		add(Task{Kind: KindVerify, Title: fmt.Sprintf("%s · %s", changeRef(c.Seq), c.Reason), Detail: fmt.Sprintf("%s · %s", strings.ToUpper(c.CustomerCode), c.RequestedBy),
			Link: "/changes/view?id=" + c.ID, At: c.CreatedAt}, &n)
	}

	reviews, err := s.q.ListPeriodicReviews(ctx, db.ListPeriodicReviewsParams{OpenOnly: true})
	if err != nil {
		return nil, 0, fmt.Errorf("membaca catatan review: %w", err)
	}
	n = 0
	for _, r := range reviews {
		if r.RecordedByPersonID == actor.PersonID || !can(access.VerifyChanges, r.CustomerID) {
			continue
		}
		add(Task{Kind: KindConfirmReview, Title: fmt.Sprintf("%s · %04d", strings.ToUpper(r.CustomerCode), r.Sequence),
			Detail: r.RecordedBy, Link: "/periodic-reviews", At: r.RecordedAt}, &n)
	}

	scans, err := s.q.InboxScansReady(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca scan: %w", err)
	}
	n = 0
	for _, r := range scans {
		if !can(access.RecordRelease, r.CustomerID) {
			continue
		}
		at := time.Time{}
		if r.ScanUploadedAt != nil {
			at = *r.ScanUploadedAt
		}
		add(Task{Kind: KindRelease, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision), Link: "/documents/view?id=" + r.DocumentID, At: at}, &n)
	}
	// Draft yang lengkap ditandatangani digital juga menunggu rilis (D-198).
	signed, err := s.q.InboxSignaturesCompleted(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca tanda tangan lengkap: %w", err)
	}
	for _, r := range signed {
		if !can(access.RecordRelease, r.CustomerID) {
			continue
		}
		at := time.Time{}
		if r.ClosedAt != nil {
			at = *r.ClosedAt
		}
		add(Task{Kind: KindRelease, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision), Link: "/documents/view?id=" + r.DocumentID, At: at}, &n)
	}

	if err := s.legacyTasks(ctx, actor, can, add); err != nil {
		return nil, 0, err
	}

	yokotens, err := s.q.InboxYokotenPending(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca yokoten: %w", err)
	}
	n = 0
	for _, y := range yokotens {
		if !can(access.WorkRevisions, y.CustomerID) {
			continue
		}
		add(Task{Kind: KindYokoten, Title: y.Reason, Detail: fmt.Sprintf("%d/%d", y.Decided, y.Targets), Link: "/yokoten?id=" + y.ID}, &n)
	}
	if out == nil {
		out = []Task{}
	}
	return out, total, nil
}

// legacyTasks menambah tugas dokumen lama (D-233). Selama mode migrasi mati,
// pemeriksaan dan perbaikan tidak bisa dikerjakan, jadi tidak ada tugas.
func (s *Service) legacyTasks(ctx context.Context, actor access.Actor, can func(access.Permission, string) bool, add func(Task, *int)) error {
	on, err := s.q.GetMigrationMode(ctx)
	if err != nil {
		return fmt.Errorf("membaca mode migrasi: %w", err)
	}
	if !on {
		return nil
	}
	// Yang ikut mengisi dokumen sudah disaring query (R-SEC-11).
	ready, err := s.q.InboxLegacyReady(ctx, actor.PersonID)
	if err != nil {
		return fmt.Errorf("membaca dokumen lama siap diperiksa: %w", err)
	}
	n := 0
	for _, r := range ready {
		if !can(access.VerifyLegacyDocuments, r.CustomerID) {
			continue
		}
		add(Task{Kind: KindLegacyVerify, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
			Detail: fmt.Sprintf("%s · %s", strings.ToUpper(r.CustomerCode), r.MarkedBy), Link: "/documents/view?id=" + r.DocumentID, At: r.MarkedAt}, &n)
	}
	returned, err := s.q.InboxLegacyReturned(ctx, actor.PersonID)
	if err != nil {
		return fmt.Errorf("membaca dokumen lama yang dikembalikan: %w", err)
	}
	n = 0
	for _, r := range returned {
		if !can(access.MigrateDocuments, r.CustomerID) {
			continue
		}
		// Detail memuat catatan pemeriksa, karena itulah yang perlu diperbaiki.
		add(Task{Kind: KindLegacyReturned, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
			Detail: derefNote(r.Note), Link: "/documents/view?id=" + r.DocumentID, At: r.ReturnedAt}, &n)
	}
	return nil
}

func derefNote(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// Others memberi pekerjaan yang dikirim actor dan sekarang menunggu orang lain
// (D-240). Pekerjaan customer yang draftnya tidak lagi boleh dilihat actor
// tidak ikut (L-4, D-71). Total adalah jumlah sebelum dibatasi.
func (s *Service) Others(ctx context.Context, actor access.Actor) ([]Task, int, error) {
	can := s.permissions(ctx, actor)
	out := []Task{}
	total := 0
	count := map[string]int{}
	add := func(customerID string, t Task) {
		// Permintaan perubahan sendiri tetap tampil tanpa L-4 (D-244).
		if !can(access.ViewDrafts, customerID) && (t.Kind != KindVerify || !can(access.ProposeChanges, customerID)) {
			return
		}
		total++
		if count[t.Kind] < maxPerKind {
			out = append(out, t)
			count[t.Kind]++
		}
	}

	signs, err := s.q.OthersSignatures(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca tanda tangan yang ditunggu: %w", err)
	}
	for _, r := range signs {
		add(r.CustomerID, Task{Kind: KindSign, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
			Detail: fmt.Sprintf("%s · %s", strings.ToUpper(r.CustomerCode), r.WaitsFor), Link: "/documents/view?id=" + r.DocumentID, At: r.SentAt})
	}

	changes, err := s.q.OthersChanges(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca perubahan yang dikirim: %w", err)
	}
	for _, c := range changes {
		add(c.CustomerID, Task{Kind: KindVerify, Title: fmt.Sprintf("%s · %s", changeRef(c.Seq), c.Reason),
			Detail: strings.ToUpper(c.CustomerCode), Link: "/changes/view?id=" + c.ID, At: c.CreatedAt})
	}

	reviews, err := s.q.OthersReviews(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca review yang dicatat: %w", err)
	}
	for _, r := range reviews {
		add(r.CustomerID, Task{Kind: KindConfirmReview, Title: fmt.Sprintf("%s · %04d", strings.ToUpper(r.CustomerCode), r.Sequence),
			Detail: strings.ToUpper(r.CustomerCode), Link: "/periodic-reviews", At: r.RecordedAt})
	}

	releases, err := s.q.OthersReleases(ctx, actor.PersonID)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca draft yang menunggu rilis: %w", err)
	}
	for _, r := range releases {
		at := time.Time{}
		if r.SignedAt != nil {
			at = *r.SignedAt
		}
		add(r.CustomerID, Task{Kind: KindRelease, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
			Detail: strings.ToUpper(r.CustomerCode), Link: "/documents/view?id=" + r.DocumentID, At: at})
	}

	// Selama mode migrasi mati tidak ada yang bisa memeriksa dokumen lama.
	on, err := s.q.GetMigrationMode(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("membaca mode migrasi: %w", err)
	}
	if on {
		legacy, err := s.q.OthersLegacyReady(ctx, actor.PersonID)
		if err != nil {
			return nil, 0, fmt.Errorf("membaca dokumen lama yang ditandai: %w", err)
		}
		for _, r := range legacy {
			add(r.CustomerID, Task{Kind: KindLegacyVerify, Title: fmt.Sprintf("%s rev %02d", r.Number, r.Revision),
				Detail: strings.ToUpper(r.CustomerCode), Link: "/documents/view?id=" + r.DocumentID, At: r.MarkedAt})
		}
	}
	return out, total, nil
}

// changeRef memberi nomor perubahan, misalnya CHG-0001.
func changeRef(seq *int64) string {
	if seq == nil {
		return "CHG"
	}
	return fmt.Sprintf("CHG-%04d", *seq)
}
