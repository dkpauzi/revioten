package change

// Tahap pelacakan permintaan perubahan (D-244): diajukan, draft dikerjakan,
// tanda tangan, terbit, atau ditolak. Tahap tidak disimpan dan tidak diketik;
// ia dihitung setiap kali dibaca dari catatan yang sudah ada: verifikasi (M5.3),
// draft revisi (M5.4), tanda Ready to print (D-202), scan bertanda tangan
// (M6.7), tanda tangan digital (D-198), dan rilis (M5.5).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
)

const (
	StageSubmitted = "submitted" // menunggu verifikasi
	StageRejected  = "rejected"  // ditolak verifikator; berhenti di sini
	StageDraft     = "draft"     // diterima, draft revisi sedang dikerjakan
	StageSigning   = "signing"   // menunggu tanda tangan atau pencatatan rilis
	StageReleased  = "released"  // revisi dengan perubahan ini sudah terbit
)

// documentProgress adalah catatan draft satu dokumen terdampak yang menentukan
// tahapnya. Waktu nil berarti belum terjadi.
type documentProgress struct {
	releasedAt *time.Time
	readyAt    *time.Time // Ready to print
	scanAt     *time.Time // scan bertanda tangan diunggah
	signature  string     // status permintaan tanda tangan digital terakhir; "" bila tidak ada
	sentAt     *time.Time
	closedAt   *time.Time
}

// stage memberi tahap satu dokumen dari perubahan yang sudah diterima, dan
// sejak kapan. Tanda tangan digital yang ditolak atau ditarik mengembalikan
// dokumen ke tahap draft sampai ditandai siap atau dikirim lagi.
func (p documentProgress) stage(accepted time.Time) (string, time.Time) {
	if p.releasedAt != nil {
		return StageReleased, p.releasedAt.UTC()
	}
	var since *time.Time
	earliest := func(at *time.Time) {
		if at != nil && (since == nil || at.Before(*since)) {
			since = at
		}
	}
	signing := p.signature == "waiting" || p.signature == "completed"
	if signing {
		earliest(p.sentAt)
	}
	if signing || p.closedAt == nil || (p.readyAt != nil && p.readyAt.After(*p.closedAt)) {
		earliest(p.readyAt)
	}
	earliest(p.scanAt)
	if since == nil {
		return StageDraft, accepted.UTC()
	}
	// Perubahan bisa masuk ke draft yang sudah ditandai siap (R-CHG-03).
	if since.Before(accepted) {
		return StageSigning, accepted.UTC()
	}
	return StageSigning, since.UTC()
}

// stages mengisi tahap setiap dokumen dan memberi tahap seluruh permintaan:
// tahap dokumen yang paling belakang, sejak dokumen terakhir sampai di sana.
func stages(status string, created time.Time, verified *time.Time, docs []AffectedDocument) (string, time.Time) {
	stage, since := StageSubmitted, created.UTC()
	if verified != nil {
		since = verified.UTC()
	}
	switch status {
	case StatusRejected:
		stage = StageRejected
	case StatusAccepted:
		return acceptedStages(since, docs)
	}
	for i := range docs {
		docs[i].Stage, docs[i].StageAt = stage, since
	}
	return stage, since
}

func acceptedStages(accepted time.Time, docs []AffectedDocument) (string, time.Time) {
	order := map[string]int{StageDraft: 1, StageSigning: 2, StageReleased: 3}
	stage, since := StageDraft, accepted
	for i := range docs {
		d := &docs[i]
		d.Stage, d.StageAt = d.progress.stage(accepted)
		switch {
		case i == 0 || order[d.Stage] < order[stage]:
			stage, since = d.Stage, d.StageAt
		case d.Stage == stage && d.StageAt.After(since):
			since = d.StageAt
		}
	}
	return stage, since
}

// OwnRequest adalah satu permintaan di daftar "Permintaan saya".
type OwnRequest struct {
	ID           string
	Ref          string
	CustomerCode string
	Reason       string
	Status       string
	Stage        string
	StageAt      time.Time
	CreatedAt    time.Time
	Documents    []AffectedDocument // tidak pernah nil
}

// Mine memberi permintaan perubahan yang diajukan actor sendiri untuk semua
// customer, yang terbaru dulu (D-244). Permintaan customer yang tidak lagi
// boleh dibacanya tidak ikut. Jumlah query tetap, berapa pun permintaannya.
func (s *RequestService) Mine(ctx context.Context, actor access.Actor) ([]OwnRequest, error) {
	rows, err := s.q.ListOwnChanges(ctx, actor.PersonID)
	if err != nil {
		return nil, fmt.Errorf("membaca permintaan sendiri: %w", err)
	}
	readable := map[string]bool{}
	ids := []string{}
	for _, r := range rows {
		if _, seen := readable[r.CustomerID]; !seen {
			_, err := s.readScope(ctx, actor, r.CustomerID)
			if err != nil && !errors.Is(err, access.ErrForbidden) {
				return nil, err
			}
			readable[r.CustomerID] = err == nil
		}
		if readable[r.CustomerID] {
			ids = append(ids, r.ID)
		}
	}
	documents, err := affectedDocuments(ctx, s.q, ids)
	if err != nil {
		return nil, err
	}
	out := make([]OwnRequest, 0, len(ids))
	for _, r := range rows {
		if !readable[r.CustomerID] {
			continue
		}
		own := OwnRequest{ID: r.ID, Ref: changeRef(r.Seq), CustomerCode: r.CustomerCode, Reason: r.Reason, Status: r.Status, CreatedAt: r.CreatedAt.UTC(), Documents: documents[r.ID]}
		if own.Documents == nil {
			own.Documents = []AffectedDocument{}
		}
		own.Stage, own.StageAt = stages(r.Status, r.CreatedAt, r.VerifiedAt, own.Documents)
		out = append(out, own)
	}
	return out, nil
}

// affectedDocuments membaca dokumen terdampak beberapa perubahan sekaligus,
// menurut ID perubahannya.
func affectedDocuments(ctx context.Context, q *db.Queries, changeIDs []string) (map[string][]AffectedDocument, error) {
	out := map[string][]AffectedDocument{}
	rows, err := q.ListChangeDocuments(ctx, changeIDs)
	if err != nil {
		return nil, fmt.Errorf("membaca dokumen terdampak: %w", err)
	}
	for _, d := range rows {
		out[d.ChangeID] = append(out[d.ChangeID], AffectedDocument{
			ID: d.ID, Number: d.Number, Revision: int(d.Revision), Status: d.Status, Merged: d.Merged,
			ReleasedRevision: intPtr(d.ReleasedRevision), DraftRevision: intPtr(d.DraftRevision),
			RowsUpdated: int32Ptr(d.RowsUpdated), RowsConflict: int32Ptr(d.RowsConflict), RowsRemoved: int32Ptr(d.RowsRemoved),
			DocumentType: Ref{ID: d.DocumentTypeID, Key: deref(d.DocumentTypeKey), Name: d.DocumentTypeName},
			progress: documentProgress{releasedAt: d.DraftReleasedAt, readyAt: d.DraftReadyAt, scanAt: d.DraftScanAt,
				signature: deref(d.SignatureStatus), sentAt: d.SignatureSentAt, closedAt: d.SignatureClosedAt},
		})
	}
	return out, nil
}
