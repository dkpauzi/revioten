package document

// Membetulkan data dokumen lama sebelum dikunci (D-254).
//
// Data yang diketik dari hardcopy saat Enter one set (revisi saat ini,
// tanggal berlaku, penyusun, approver, model, dan part number) bisa salah
// ketik. Selama dokumen belum diverifikasi terhadap hardcopy, data itu bisa
// dibetulkan seperti isi dokumen. Aturannya sama dengan Enter one set,
// mengubahnya menghapus tanda Ready for check (D-232), dan orang yang
// mengubahnya ikut menyusun draft, jadi tidak bisa memeriksanya (D-177).
// Sesudah diverifikasi semuanya terkunci; trigger di database (migrasi
// 00069) menolak perubahan model, part number, dan nomor revisi di luar
// keadaan itu. Nomor dokumen tidak pernah berubah (R-NUM-02).
//
// ASUMSI E-192: perubahan berlaku untuk satu dokumen saja. Dokumen lain di
// set yang sama dibetulkan sendiri-sendiri, karena bisa saja sudah
// diverifikasi.

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// BaselineChange adalah isian Change the hard copy data: seluruh data yang
// diketik saat Enter one set, diganti sekaligus.
type BaselineChange struct {
	Revision      int
	EffectiveDate string // YYYY-MM-DD
	PreparedBy    string
	ApprovedBy    string
	ModelIDs      []string
	PartNumberIDs []string
}

// ChangeBaseline membetulkan data hardcopy satu dokumen lama yang belum
// diverifikasi (E-10, D-254). Isian yang sama dengan data sekarang tidak
// mengubah apa pun dan tidak dicatat.
func (s *Service) ChangeBaseline(ctx context.Context, actor access.Actor, id string, in BaselineChange) (Document, error) {
	d, err := s.load(ctx, id)
	if err != nil {
		return Document{}, err
	}
	if err := s.authz.Authorize(ctx, actor, access.MigrateDocuments, access.Resource{CustomerID: d.CustomerID}); err != nil {
		return Document{}, err
	}
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		d, err := s.lockBaseline(ctx, q, id)
		if err != nil {
			return err
		}
		models, parts := uniqueIDs(in.ModelIDs), uniqueIDs(in.PartNumberIDs)
		dateValue, prepared, approved, err := s.checkBaselineChange(ctx, q, d, in, models, parts)
		if err != nil {
			return err
		}
		date := dateValue.Time.Format(time.DateOnly)

		b := d.Baseline
		details := map[string]string{}
		if in.Revision != b.Revision {
			details["revision"] = audit.Change(strconv.Itoa(b.Revision), strconv.Itoa(in.Revision))
		}
		if date != b.EffectiveDate {
			details["effective_date"] = audit.Change(b.EffectiveDate, date)
		}
		if prepared != b.PreparedBy {
			details["prepared_by"] = audit.Change(b.PreparedBy, prepared)
		}
		if approved != b.ApprovedBy {
			details["approved_by"] = audit.Change(b.ApprovedBy, approved)
		}
		modelsChanged := !sameIDs(refIDs(d.Models), models)
		partsChanged := !sameIDs(partIDs(d.PartNumbers), parts)
		if len(details) == 0 && !modelsChanged && !partsChanged {
			return nil // tidak ada yang berubah, jadi tanda siap tetap berlaku
		}

		if in.Revision != b.Revision {
			n, err := q.SetDraftRevisionNumber(ctx, db.SetDraftRevisionNumberParams{DocumentID: id, Revision: int16(in.Revision)})
			if err != nil {
				return err
			}
			if n != 1 {
				return fmt.Errorf("dokumen lama %s punya %d revisi draft, ingin 1", d.Number, n)
			}
			if err := q.SetDocumentRevisionNumber(ctx, db.SetDocumentRevisionNumberParams{ID: id, Revision: int16(in.Revision)}); err != nil {
				return err
			}
		}
		if _, err := q.UpdateBaselineFacts(ctx, db.UpdateBaselineFactsParams{
			DocumentID: id, Revision: int16(in.Revision), EffectiveDate: dateValue, PreparedBy: prepared, ApprovedBy: approved,
		}); err != nil {
			return err
		}
		if modelsChanged {
			if err := q.RemoveDocumentModels(ctx, id); err != nil {
				return err
			}
			for _, m := range models {
				if err := q.AddDocumentModel(ctx, db.AddDocumentModelParams{DocumentID: id, ModelID: m}); err != nil {
					return err
				}
			}
		}
		if partsChanged {
			if err := q.RemoveDocumentPartNumbers(ctx, id); err != nil {
				return err
			}
			for _, p := range parts {
				if err := q.AddDocumentPartNumber(ctx, db.AddDocumentPartNumberParams{DocumentID: id, PartNumberID: p}); err != nil {
					return err
				}
			}
		}
		// Data hardcopy ikut dicocokkan pemeriksa, jadi mengubahnya menghapus
		// tanda Ready for check, sama seperti mengubah isi (D-232).
		if err := q.TouchDocument(ctx, id); err != nil {
			return err
		}
		if modelsChanged || partsChanged {
			after, err := getDocument(ctx, q, id)
			if err != nil {
				return err
			}
			if modelsChanged {
				details["models"] = audit.Change(modelList(d.Models), modelList(after.Models))
			}
			if partsChanged {
				details["part_numbers"] = audit.Change(partList(d.PartNumbers), partList(after.PartNumbers))
			}
		}
		details["number"] = d.Number
		return audit.Record(ctx, q, actor, audit.Event{Action: audit.ActionDocumentBaselineChanged, TargetType: audit.TargetDocument, TargetID: id, Details: details})
	})
	if err != nil {
		return Document{}, result(err, "membetulkan data dokumen lama")
	}
	return s.load(ctx, id)
}

// checkBaselineChange memeriksa isian dengan aturan Enter one set, lalu
// memastikan part number yang dipakai bagian per PCB (D-155) tidak dilepas.
// Hasilnya tanggal dan nama yang sudah dirapikan.
func (s *Service) checkBaselineChange(ctx context.Context, q *db.Queries, d Document, in BaselineChange, models, parts []string) (pgtype.Date, string, string, error) {
	var list []*problem.Problem
	if in.Revision < 0 || in.Revision > maxLegacyRevision {
		list = append(list, invalid("revision", problem.InvalidFormat, fmt.Sprintf("Enter the current revision as a number from 0 to %d.", maxLegacyRevision)))
	}
	date, p := parseDate("effective_date", in.EffectiveDate, true)
	list = append(list, p)
	prepared, p := problem.Text("prepared_by", in.PreparedBy, true, maxLegacyName)
	list = append(list, p)
	approved, p := problem.Text("approved_by", in.ApprovedBy, true, maxLegacyApprover)
	list = append(list, p)
	list = append(list, s.checkScope(ctx, q, d.CustomerID, NewDocument{ModelIDs: models, PartNumberIDs: parts})...)
	for _, section := range d.Sections {
		for _, part := range section.PartNumbers {
			if !slices.Contains(parts, part.ID) {
				list = append(list, invalid("part_number_ids", problem.NotAllowed,
					fmt.Sprintf("%s is used by the section %s. Change the section first.", part.Number, section.Name)))
			}
		}
	}
	if err := problems(list...); err != nil {
		return pgtype.Date{}, "", "", err
	}
	return date, prepared, approved, nil
}

// uniqueIDs membuang ID yang berulang tanpa mengubah urutan.
func uniqueIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// sameIDs: kedua daftar memuat ID yang sama, urutan bebas.
func sameIDs(a, b []string) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(id string) bool { return !slices.Contains(b, id) })
}

func refIDs(list []Ref) []string {
	out := make([]string, 0, len(list))
	for _, r := range list {
		out = append(out, r.ID)
	}
	return out
}

func partIDs(list []PartRef) []string {
	out := make([]string, 0, len(list))
	for _, p := range list {
		out = append(out, p.ID)
	}
	return out
}

// modelList dan partList menulis model dan part number untuk audit log.
func modelList(list []Ref) string {
	names := make([]string, 0, len(list))
	for _, r := range list {
		names = append(names, r.Name)
	}
	return strings.Join(names, ", ")
}

func partList(list []PartRef) string {
	numbers := make([]string, 0, len(list))
	for _, p := range list {
		numbers = append(numbers, p.Number)
	}
	return strings.Join(numbers, ", ")
}
