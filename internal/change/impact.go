package change

// Daftar periksa dampak (M5.7, R-CHG-05). Untuk setiap perubahan dicatat
// dokumen terkait mana yang terdampak (PFD, PFMEA, CP, WI, standar inspeksi),
// keputusannya, dan alasannya. Tidak setiap perubahan PFMEA butuh revisi CP,
// dan daftar ini mencatat keputusan itu, terdampak maupun tidak.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// Jenis dokumen terkait di daftar periksa.
var impactKinds = []string{"pfd", "pfmea", "cp", "wi", "inspection_standard", "other"}

// Keputusan per dokumen terkait.
const (
	ImpactAffected    = "affected"
	ImpactNotAffected = "not_affected"
)

const (
	maxImpacts         = 50
	maxImpactReference = 200
	maxImpactReason    = 500
)

// Impact adalah satu baris daftar periksa dampak.
type Impact struct {
	ID                string
	Kind              string
	DocumentReference string // nomor atau nama dokumen; "" bila tidak diisi
	// ReferencedDocumentID adalah dokumen di master dokumen terkait (D-168);
	// "" untuk dokumen yang ditulis bebas.
	ReferencedDocumentID string
	Decision             string
	Reason               string
	UpdatedBy            string
	UpdatedAt            time.Time
}

// ImpactInput adalah isian satu baris daftar periksa.
type ImpactInput struct {
	Kind                 string
	ReferencedDocumentID string // dari master dokumen terkait (D-168); bila diisi, nomornya diambil dari master
	DocumentReference    string
	Decision             string
	Reason               string
}

// SaveImpacts menyimpan daftar periksa dampak satu perubahan secara utuh (E-3).
// Daftar bisa diisi selama perubahan diajukan atau sudah diterima; perubahan
// yang ditolak tidak diubah lagi (ASUMSI E-104).
func (s *RequestService) SaveImpacts(ctx context.Context, actor access.Actor, id string, items []ImpactInput) (Change, error) {
	clean, err := checkImpacts(items)
	if err != nil {
		return Change{}, err
	}
	// Dokumen dari master: nomor, revisi, dan judulnya disalin dari master
	// supaya sama persis dengan sumbernya (R-DOC-11, D-168).
	for i, x := range clean {
		if x.ReferencedDocumentID == "" {
			continue
		}
		field := fmt.Sprintf("items.%d.referenced_document_id", i)
		if !db.IsUUID(x.ReferencedDocumentID) {
			return Change{}, problems(invalid(field, problem.InvalidFormat, "Choose a document from the list."))
		}
		doc, err := s.q.GetReferencedDocumentForImpact(ctx, x.ReferencedDocumentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return Change{}, problems(invalid(field, problem.InvalidFormat, "Choose a document from the list."))
		}
		if err != nil {
			return Change{}, err
		}
		text := doc.Number
		if doc.Revision != nil {
			text += " rev " + *doc.Revision
		}
		clean[i].DocumentReference = truncate(text+" · "+doc.Title, maxImpactReference)
	}
	return s.update(ctx, actor, id, []string{StatusSubmitted, StatusAccepted}, func(q *db.Queries, c Change, _ bool) (string, map[string]string, error) {
		if err := q.ClearChangeImpacts(ctx, c.ID); err != nil {
			return "", nil, err
		}
		affected := 0
		for i, x := range clean {
			if err := q.AddChangeImpact(ctx, db.AddChangeImpactParams{
				ChangeID: c.ID, Position: int32(i + 1), Kind: x.Kind, DocumentReference: optional(x.DocumentReference),
				Decision: x.Decision, Reason: optional(x.Reason), UpdatedByPersonID: actor.PersonID,
				ReferencedDocumentID: optional(x.ReferencedDocumentID),
			}); err != nil {
				return "", nil, err
			}
			if x.Decision == ImpactAffected {
				affected++
			}
		}
		return audit.ActionChangeImpactsSaved, map[string]string{"items": strconv.Itoa(len(clean)), "affected": strconv.Itoa(affected)}, nil
	})
}

// checkImpacts memeriksa dan merapikan isian daftar periksa.
func checkImpacts(items []ImpactInput) ([]ImpactInput, error) {
	if len(items) > maxImpacts {
		return nil, problems(invalid("items", problem.TooLong, fmt.Sprintf("A checklist can have at most %d lines.", maxImpacts)))
	}
	out := make([]ImpactInput, 0, len(items))
	for i, x := range items {
		field := fmt.Sprintf("items.%d", i)
		x.Kind, x.Decision = strings.TrimSpace(x.Kind), strings.TrimSpace(x.Decision)
		x.DocumentReference, x.Reason = strings.TrimSpace(x.DocumentReference), strings.TrimSpace(x.Reason)
		x.ReferencedDocumentID = strings.TrimSpace(x.ReferencedDocumentID)
		switch {
		case !contains(impactKinds, x.Kind):
			return nil, problems(invalid(field+".kind", problem.InvalidFormat, "Choose the kind of document."))
		case x.Decision != ImpactAffected && x.Decision != ImpactNotAffected:
			return nil, problems(invalid(field+".decision", problem.Required, "Choose affected or not affected."))
		case x.Decision == ImpactNotAffected && x.Reason == "":
			return nil, problems(invalid(field+".reason", problem.Required, "Write why the document is not affected."))
		case utf8.RuneCountInString(x.DocumentReference) > maxImpactReference:
			return nil, problems(invalid(field+".document_reference", problem.TooLong, "A document number can be at most 200 characters."))
		case utf8.RuneCountInString(x.Reason) > maxImpactReason:
			return nil, problems(invalid(field+".reason", problem.TooLong, "A reason can be at most 500 characters."))
		}
		out = append(out, x)
	}
	return out, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// impacts membaca daftar periksa dampak satu perubahan.
func impacts(ctx context.Context, q *db.Queries, id string) ([]Impact, error) {
	rows, err := q.ListChangeImpacts(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]Impact, 0, len(rows))
	for _, r := range rows {
		out = append(out, Impact{
			ID: r.ID, Kind: r.Kind, DocumentReference: deref(r.DocumentReference), ReferencedDocumentID: deref(r.ReferencedDocumentID),
			Decision: r.Decision, Reason: deref(r.Reason),
			UpdatedBy: r.UpdatedBy, UpdatedAt: r.UpdatedAt.UTC(),
		})
	}
	return out, nil
}
