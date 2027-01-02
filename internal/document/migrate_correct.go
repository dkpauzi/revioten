package document

// Betulkan set ini (D-258).
//
// Nomor, data hardcopy, model, dan part number satu set dokumen lama yang
// belum diverifikasi dibetulkan dalam satu formulir dan satu transaksi: semua
// atau tidak sama sekali. Dokumen set itu yang sudah diverifikasi terkunci dan
// tidak ikut dikirim. Aturan datanya sama dengan ChangeBaseline (D-254), dan
// aturan nomornya ada di internal/numbering/correct.go.

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/problem"
)

// SetCorrection adalah isian Betulkan set ini.
type SetCorrection struct {
	Documents []DocumentCorrection // dokumen set itu yang dibetulkan; yang lain tetap
	// Scope mengganti model dan part number semua dokumen di Documents. nil
	// berarti setiap dokumen mempertahankan model dan part number-nya.
	Scope *SetScope
}

// DocumentCorrection adalah data satu dokumen, diganti seluruhnya. Nomor yang
// sama dengan sekarang berarti nomornya tidak berubah.
type DocumentCorrection struct {
	DocumentID    string
	Number        string // tanpa revisi
	Revision      int
	EffectiveDate string // YYYY-MM-DD
	PreparedBy    string
	ApprovedBy    string
}

// SetScope adalah model dan part number yang dicakup satu set.
type SetScope struct {
	ModelIDs      []string
	PartNumberIDs []string
}

// CorrectSet membetulkan satu set dokumen lama (E-10, D-258). id adalah
// dokumen mana pun di set itu. Hasilnya semua dokumen set sesudahnya, urut
// PFD, PFMEA, CP. Dokumen yang isiannya sama dengan data sekarang tidak
// disentuh: tidak dicatat, dan tanda Ready for check-nya tetap.
func (s *Service) CorrectSet(ctx context.Context, actor access.Actor, id string, in SetCorrection) ([]Document, error) {
	d, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authz.Authorize(ctx, actor, access.MigrateDocuments, access.Resource{CustomerID: d.CustomerID}); err != nil {
		return nil, err
	}
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		return s.correctSet(ctx, s.q.WithTx(tx), actor, d, in)
	})
	if err != nil {
		return nil, result(err, "membetulkan set dokumen lama")
	}
	if d, err = s.load(ctx, id); err != nil {
		return nil, err
	}
	out := make([]Document, 0, len(d.Set))
	for _, m := range d.Set {
		member, err := getDocument(ctx, s.q, m.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, member)
	}
	return out, nil
}

// correctSet menjalankan pembetulan di dalam transaksi pemanggil. Urutan
// kuncinya: customer dan penghitung, dokumen, nomor, lalu audit log.
func (s *Service) correctSet(ctx context.Context, q *db.Queries, actor access.Actor, d Document, in SetCorrection) error {
	if err := requireMigrationMode(ctx, q); err != nil {
		return err
	}
	codes, err := s.numbers.LockLegacyNumbers(ctx, q, d.CustomerID)
	if err != nil {
		return err
	}
	// Anggota set dibaca sesudah penghitung dikunci: pembetulan lain untuk
	// customer ini sudah selesai, jadi setnya tidak berubah lagi.
	set, err := q.ListDocumentSet(ctx, d.ID)
	if err != nil {
		return err
	}
	items, err := chosenMembers(set, in.Documents)
	if err != nil {
		return err
	}
	docs := map[string]Document{}
	for _, documentID := range sortedIDs(items) {
		member, err := s.lockBaseline(ctx, q, documentID)
		if err != nil {
			return prefixFields(err, typeKeyOf(set, documentID), "")
		}
		docs[documentID] = member
	}

	// Semua isian diperiksa sebelum ada yang disimpan, supaya semua masalahnya
	// tampil sekaligus.
	var found problemList
	edits := make([]baselineEdit, 0, len(items))
	numbers := numbering.CorrectionInput{Codes: codes, Field: "documents"}
	for _, item := range items {
		member := docs[item.DocumentID]
		change := BaselineChange{Revision: item.Revision, EffectiveDate: item.EffectiveDate, PreparedBy: item.PreparedBy, ApprovedBy: item.ApprovedBy,
			ModelIDs: refIDs(member.Models), PartNumberIDs: partIDs(member.PartNumbers)}
		if in.Scope != nil {
			change.ModelIDs, change.PartNumberIDs = in.Scope.ModelIDs, in.Scope.PartNumberIDs
		}
		edit, err := s.checkBaselineChange(ctx, q, member, change)
		if err := found.add(prefixFields(err, member.DocumentType.Key, member.Number)); err != nil {
			return err
		}
		edits = append(edits, edit)
		numbers.Items = append(numbers.Items, numbering.NumberCorrection{TypeKey: member.DocumentType.Key, DocumentID: member.ID, NumberID: member.NumberID, Text: item.Number})
	}
	plan, err := s.numbers.PlanCorrections(ctx, q, numbers)
	if err := found.add(err); err != nil {
		return err
	}
	if err := found.err(); err != nil {
		return err
	}
	if err := checkOneSet(ctx, q, set, edits, plan); err != nil {
		return err
	}

	corrections := make([]numbering.CorrectedNumber, 0, len(edits))
	for _, e := range edits {
		n := plan[e.doc.DocumentType.Key]
		if n.Moved {
			if err := q.MoveDocumentToNumber(ctx, db.MoveDocumentToNumberParams{ID: e.doc.ID, DocumentNumberID: n.ID}); err != nil {
				return err
			}
		}
		corrections = append(corrections, n)
	}
	events, err := s.numbers.ApplyCorrections(ctx, q, corrections)
	if err != nil {
		return err
	}
	for i, e := range edits {
		details, changed, err := saveBaselineEdit(ctx, q, e)
		if err != nil {
			return err
		}
		n := corrections[i]
		details["number"] = n.Number
		if n.Changed() {
			details["number"] = audit.Change(n.Previous, n.Number)
		} else if !changed {
			continue
		}
		// Nomor dan data hardcopy ikut dicocokkan pemeriksa, jadi tanda Ready
		// for check hilang (D-232).
		if err := q.TouchDocument(ctx, e.doc.ID); err != nil {
			return err
		}
		events = append(events, baselineChanged(e.doc.ID, details))
	}
	for _, event := range events {
		if err := audit.Record(ctx, q, actor, event); err != nil {
			return err
		}
	}
	return nil
}

// chosenMembers memastikan setiap dokumen isian adalah anggota set itu, dan
// disebut paling banyak sekali. Hasilnya urut PFD, PFMEA, CP.
func chosenMembers(set []db.ListDocumentSetRow, in []DocumentCorrection) ([]DocumentCorrection, error) {
	if len(in) == 0 {
		return nil, problems(invalid("documents", problem.Required, "Add at least one document of the set."))
	}
	var out []DocumentCorrection
	for _, m := range set {
		for _, item := range in {
			if item.DocumentID == m.ID {
				out = append(out, item)
			}
		}
	}
	unique := map[string]bool{}
	for _, item := range out {
		unique[item.DocumentID] = true
	}
	if len(out) != len(in) || len(unique) != len(in) {
		return nil, problems(invalid("documents", problem.InvalidFormat, "Each document must belong to this set, and appear at most once. Reload the page."))
	}
	return out, nil
}

func sortedIDs(items []DocumentCorrection) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.DocumentID)
	}
	slices.Sort(ids)
	return ids
}

func typeKeyOf(set []db.ListDocumentSetRow, id string) string {
	for _, m := range set {
		if m.ID == id {
			return deref(m.DocumentTypeKey)
		}
	}
	return ""
}

// checkOneSet memastikan semua dokumen set itu tetap satu set sesudah
// dibetulkan. Set dikenali dari pendaftaran nomornya (batch), jadi bila satu
// dokumen pindah ke nomor yang sudah terdaftar, semuanya harus pindah ke
// pendaftaran yang sama (D-217). Set tujuan yang sudah berisi dokumen juga
// harus memakai form set yang sama (D-248).
func checkOneSet(ctx context.Context, q *db.Queries, set []db.ListDocumentSetRow, edits []baselineEdit, plan map[string]numbering.CorrectedNumber) error {
	var target *numbering.CorrectedNumber
	for _, e := range edits {
		if n := plan[e.doc.DocumentType.Key]; n.Moved {
			target = &n
			break
		}
	}
	if target == nil {
		return nil // semua nomor dibetulkan di tempat, jadi setnya tetap
	}
	var list []*problem.Problem
	for _, e := range edits {
		n := plan[e.doc.DocumentType.Key]
		if !n.Moved {
			continue
		}
		field := "documents." + e.doc.DocumentType.Key + ".number"
		if len(edits) != len(set) || slices.ContainsFunc(edits, func(other baselineEdit) bool {
			return plan[other.doc.DocumentType.Key].BatchID != n.BatchID
		}) {
			list = append(list, invalid(field, problem.NotAllowed,
				fmt.Sprintf("%s is already registered in another set. Enter it together with the numbers of its own set.", n.Number)))
			continue
		}
		used, err := q.FormSetOfNumberSet(ctx, n.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("membaca form set nomor tujuan: %w", err)
		}
		if used.ID != e.doc.FormSetVersionID {
			list = append(list, invalid(field, problem.NotAllowed,
				fmt.Sprintf("%s belongs to a set that uses the form set %s. This document uses %s.", n.Number, used.Name, e.doc.FormSetName)))
		}
	}
	return problems(list...)
}

// problemList mengumpulkan masalah dari beberapa pemeriksaan. Masalah yang
// sama persis, misalnya model yang salah untuk seluruh set, dicatat sekali.
type problemList struct{ items []problem.Problem }

// add menyimpan masalah input; error lain dikembalikan apa adanya.
func (l *problemList) add(err error) error {
	var v *problem.ValidationError
	if err == nil || !errors.As(err, &v) {
		return err
	}
	for _, p := range v.Problems {
		if !slices.Contains(l.items, p) {
			l.items = append(l.items, p)
		}
	}
	return nil
}

func (l *problemList) err() error {
	if len(l.items) == 0 {
		return nil
	}
	return &problem.ValidationError{Problems: l.items}
}
