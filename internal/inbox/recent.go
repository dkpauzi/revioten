package inbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// Opened recently di Home (K-9, D-240): lima dokumen yang terakhir dibuka satu
// akun. Daftarnya milik akun itu sendiri; akun lain, juga admin, tidak bisa
// membacanya (row-level security, migrasi 00063).

// Halaman tempat dokumen dibuka.
const (
	ViewDraft    = "draft"    // workbook dokumen (L-4)
	ViewReleased = "released" // revisi yang berlaku (L-1)
)

// maxRecent adalah jumlah dokumen yang diingat per akun.
const maxRecent = 5

// RecentDocument adalah satu dokumen yang terakhir dibuka.
type RecentDocument struct {
	ID       string
	Number   string
	Models   []string
	Revision int
	Released bool   // revisi itu yang berlaku; false berarti masih draft
	View     string // halaman yang dibuka: ViewDraft atau ViewReleased
}

// Remember mencatat dokumen yang baru dibuka actor dan melupakan yang lebih
// lama dari lima terakhir. Haknya sama dengan hak membuka halamannya.
func (s *Service) Remember(ctx context.Context, actor access.Actor, documentID, view string) error {
	if view != ViewDraft && view != ViewReleased {
		return &problem.ValidationError{Problems: []problem.Problem{{Field: "view", Code: problem.InvalidFormat, Message: "Use draft or released."}}}
	}
	d, err := s.q.GetDocumentCustomer(ctx, documentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("membaca dokumen yang dibuka: %w", err)
	}
	perm := access.ViewDrafts
	if view == ViewReleased {
		perm = access.ViewReleased
	}
	if err := s.authz.Authorize(ctx, actor, perm, access.Resource{CustomerID: d.CustomerID}); err != nil {
		return err
	}
	if view == ViewReleased && d.ReleasedRevision == nil {
		return problem.ErrNotFound
	}
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.RememberDocument(ctx, db.RememberDocumentParams{AccountID: actor.AccountID, DocumentID: documentID, View: view}); err != nil {
			return err
		}
		return q.ForgetOlderDocuments(ctx, db.ForgetOlderDocumentsParams{AccountID: actor.AccountID, Keep: maxRecent})
	})
	if err != nil {
		return fmt.Errorf("mencatat dokumen yang dibuka: %w", err)
	}
	return nil
}

// Recent memberi dokumen yang terakhir dibuka actor, yang terbaru dulu.
// Dokumen yang tidak boleh lagi dibukanya tidak ikut.
func (s *Service) Recent(ctx context.Context, actor access.Actor) ([]RecentDocument, error) {
	rows, err := s.q.RecentDocuments(ctx, actor.AccountID)
	if err != nil {
		return nil, fmt.Errorf("membaca dokumen yang terakhir dibuka: %w", err)
	}
	can := s.permissions(ctx, actor)
	out := []RecentDocument{}
	for _, r := range rows {
		item := RecentDocument{ID: r.DocumentID, Number: r.Number, Models: r.ModelNames, View: r.View}
		switch {
		case r.View == ViewReleased && r.ReleasedRevision != nil && can(access.ViewReleased, r.CustomerID):
			item.Revision, item.Released = int(*r.ReleasedRevision), true
		case r.View == ViewDraft && can(access.ViewDrafts, r.CustomerID):
			item.Revision, item.Released = int(r.Revision), r.Status == "released"
		default:
			continue
		}
		out = append(out, item)
	}
	return out, nil
}
