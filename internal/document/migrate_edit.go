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
// keadaan itu.
//
// ChangeBaseline membetulkan satu dokumen tanpa menyentuh nomornya. Satu set
// sekaligus, termasuk nomor dokumen, lewat CorrectSet (D-258,
// migrate_correct.go). Keduanya memakai pemeriksaan dan penyimpanan yang sama:
// checkBaselineChange dan saveBaselineEdit.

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
		edit, err := s.checkBaselineChange(ctx, q, d, in)
		if err != nil {
			return err
		}
		details, changed, err := saveBaselineEdit(ctx, q, edit)
		if err != nil {
			return err
		}
		if !changed {
			return nil // tidak ada yang berubah, jadi tanda siap tetap berlaku
		}
		// Data hardcopy ikut dicocokkan pemeriksa, jadi mengubahnya menghapus
		// tanda Ready for check, sama seperti mengubah isi (D-232).
		if err := q.TouchDocument(ctx, id); err != nil {
			return err
		}
		details["number"] = d.Number
		return audit.Record(ctx, q, actor, baselineChanged(id, details))
	})
	if err != nil {
		return Document{}, result(err, "membetulkan data dokumen lama")
	}
	return s.load(ctx, id)
}

// baselineChanged adalah entri audit pembetulan data satu dokumen lama. Aksi
// berawalan "document." ini juga membuat pengubahnya dihitung sebagai
// penyusun draft, jadi tidak bisa memeriksanya (D-177).
func baselineChanged(id string, details map[string]string) audit.Event {
	return audit.Event{Action: audit.ActionDocumentBaselineChanged, TargetType: audit.TargetDocument, TargetID: id, Details: details}
}

// baselineEdit adalah data hardcopy satu dokumen yang sudah diperiksa.
type baselineEdit struct {
	doc                Document
	revision           int
	date               pgtype.Date
	prepared, approved string
	models, parts      []string
}

// checkBaselineChange memeriksa isian dengan aturan Enter one set, lalu
// memastikan part number yang dipakai bagian per PCB (D-155) tidak dilepas.
func (s *Service) checkBaselineChange(ctx context.Context, q *db.Queries, d Document, in BaselineChange) (baselineEdit, error) {
	e := baselineEdit{doc: d, revision: in.Revision, models: uniqueIDs(in.ModelIDs), parts: uniqueIDs(in.PartNumberIDs)}
	var list []*problem.Problem
	if in.Revision < 0 || in.Revision > maxLegacyRevision {
		list = append(list, invalid("revision", problem.InvalidFormat, fmt.Sprintf("Enter the current revision as a number from 0 to %d.", maxLegacyRevision)))
	}
	var p *problem.Problem
	e.date, p = parseDate("effective_date", in.EffectiveDate, true)
	list = append(list, p)
	e.prepared, p = problem.Text("prepared_by", in.PreparedBy, true, maxLegacyName)
	list = append(list, p)
	e.approved, p = problem.Text("approved_by", in.ApprovedBy, true, maxLegacyApprover)
	list = append(list, p)
	list = append(list, s.checkScope(ctx, q, d.CustomerID, NewDocument{ModelIDs: e.models, PartNumberIDs: e.parts})...)
	for _, section := range d.Sections {
		for _, part := range section.PartNumbers {
			if !slices.Contains(e.parts, part.ID) {
				list = append(list, invalid("part_number_ids", problem.NotAllowed,
					fmt.Sprintf("%s is used by the section %s. Change the section first.", part.Number, section.Name)))
			}
		}
	}
	return e, problems(list...)
}

// saveBaselineEdit menyimpan data yang berbeda dari data sekarang. Hasilnya
// rincian untuk audit log, dan false bila tidak ada yang berubah. Menghapus
// tanda siap dan mencatat audit adalah tugas pemanggil.
func saveBaselineEdit(ctx context.Context, q *db.Queries, e baselineEdit) (map[string]string, bool, error) {
	id, b := e.doc.ID, e.doc.Baseline
	date := e.date.Time.Format(time.DateOnly)
	details := map[string]string{}
	if e.revision != b.Revision {
		details["revision"] = audit.Change(strconv.Itoa(b.Revision), strconv.Itoa(e.revision))
	}
	if date != b.EffectiveDate {
		details["effective_date"] = audit.Change(b.EffectiveDate, date)
	}
	if e.prepared != b.PreparedBy {
		details["prepared_by"] = audit.Change(b.PreparedBy, e.prepared)
	}
	if e.approved != b.ApprovedBy {
		details["approved_by"] = audit.Change(b.ApprovedBy, e.approved)
	}
	factsChanged := len(details) > 0
	modelsChanged := !sameIDs(refIDs(e.doc.Models), e.models)
	partsChanged := !sameIDs(partIDs(e.doc.PartNumbers), e.parts)

	if e.revision != b.Revision {
		n, err := q.SetDraftRevisionNumber(ctx, db.SetDraftRevisionNumberParams{DocumentID: id, Revision: int16(e.revision)})
		if err != nil {
			return nil, false, err
		}
		if n != 1 {
			return nil, false, fmt.Errorf("dokumen lama %s punya %d revisi draft, ingin 1", e.doc.Number, n)
		}
		if err := q.SetDocumentRevisionNumber(ctx, db.SetDocumentRevisionNumberParams{ID: id, Revision: int16(e.revision)}); err != nil {
			return nil, false, err
		}
	}
	if factsChanged {
		if _, err := q.UpdateBaselineFacts(ctx, db.UpdateBaselineFactsParams{
			DocumentID: id, Revision: int16(e.revision), EffectiveDate: e.date, PreparedBy: e.prepared, ApprovedBy: e.approved,
		}); err != nil {
			return nil, false, err
		}
	}
	if modelsChanged {
		if err := q.RemoveDocumentModels(ctx, id); err != nil {
			return nil, false, err
		}
		for _, m := range e.models {
			if err := q.AddDocumentModel(ctx, db.AddDocumentModelParams{DocumentID: id, ModelID: m}); err != nil {
				return nil, false, err
			}
		}
	}
	if partsChanged {
		if err := q.RemoveDocumentPartNumbers(ctx, id); err != nil {
			return nil, false, err
		}
		for _, p := range e.parts {
			if err := q.AddDocumentPartNumber(ctx, db.AddDocumentPartNumberParams{DocumentID: id, PartNumberID: p}); err != nil {
				return nil, false, err
			}
		}
	}
	if modelsChanged || partsChanged {
		after, err := getDocument(ctx, q, id)
		if err != nil {
			return nil, false, err
		}
		if modelsChanged {
			details["models"] = audit.Change(modelList(e.doc.Models), modelList(after.Models))
		}
		if partsChanged {
			details["part_numbers"] = audit.Change(partList(e.doc.PartNumbers), partList(after.PartNumbers))
		}
	}
	return details, len(details) > 0, nil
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
