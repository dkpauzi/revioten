package document

// Pemeriksaan dokumen lama sebelum verifikasi (Tahap D; D-231, D-232, D-233).
//
// Alurnya:
//  1. Petugas migrasi (E-10) mengisi dokumen, lalu menekan Ready for check.
//  2. Pemegang V-4 yang boleh memeriksa dokumen itu mendapat tugas di
//     Waiting for you dan email.
//  3. Pemeriksa mencocokkan isi dengan hardcopy, lalu Verify (VerifyMigration)
//     atau Return dengan catatan. Return mengirim tugas kembali ke orang yang
//     menandai siap.
//
// Tanda siap menyimpan cap ubahan dokumen (documents.updated_at) saat
// ditandai. Setiap ubahan baris, header, atau riwayat revisi teks memperbarui
// cap itu, jadi tanda yang lama tidak berlaku lagi dengan sendirinya.

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// maxReturnNote adalah panjang catatan Return paling banyak.
const maxReturnNote = 2000

// MarkMigrationReady menandai dokumen lama Ready for check (E-10, D-232).
// Dokumen harus sudah punya baris (D-229).
//
// ASUMSI E-160: tanda menyimpan waktu ubah dokumen ini saja, jadi perubahan
// PFD satu set tidak menghapus tanda CP walau kolom Process Flow CP diambil
// dari PFD. Pemeriksa tetap melihat alur terbaru saat memverifikasi.
func (s *Service) MarkMigrationReady(ctx context.Context, actor access.Actor, id string) (Document, error) {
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
		if len(d.Rows) == 0 {
			return problems(invalid("rows", problem.Required, "Enter the rows of the document before marking it ready for check."))
		}
		if d.Baseline.Ready {
			return problems(invalid("status", problem.NotAllowed, "The document is already marked ready for check."))
		}
		if err := q.AddBaselineReady(ctx, db.AddBaselineReadyParams{DocumentID: id, PersonID: actor.PersonID}); err != nil {
			return err
		}
		return audit.Record(ctx, q, actor, audit.Event{Action: audit.ActionDocumentMigrationReady, TargetType: audit.TargetDocument, TargetID: id,
			Details: map[string]string{"number": d.Number}})
	})
	if err != nil {
		return Document{}, result(err, "menandai siap diperiksa")
	}
	return s.load(ctx, id)
}

// ReturnMigration mengembalikan dokumen lama yang ditandai siap kepada
// orang yang menandainya, dengan catatan wajib (V-4, D-233). Yang boleh
// mengembalikan sama dengan yang boleh memverifikasi.
func (s *Service) ReturnMigration(ctx context.Context, actor access.Actor, id, note string) (Document, error) {
	d, err := s.load(ctx, id)
	if err != nil {
		return Document{}, err
	}
	if err := s.authz.Authorize(ctx, actor, access.VerifyLegacyDocuments, access.Resource{CustomerID: d.CustomerID}); err != nil {
		return Document{}, err
	}
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		d, err := s.lockBaseline(ctx, q, id)
		if err != nil {
			return err
		}
		if !d.Baseline.Ready {
			return problems(invalid("status", problem.NotAllowed, "Only a document marked ready for check can be returned."))
		}
		if err := requireOtherPerson(ctx, q, id, actor); err != nil {
			return err
		}
		text, p := problem.Text("note", note, true, maxReturnNote)
		if err := problems(p); err != nil {
			return err
		}
		if err := q.AddBaselineReturn(ctx, db.AddBaselineReturnParams{DocumentID: id, Note: text, PersonID: actor.PersonID}); err != nil {
			return err
		}
		return audit.Record(ctx, q, actor, audit.Event{Action: audit.ActionDocumentMigrationReturned, TargetType: audit.TargetDocument, TargetID: id,
			Details: map[string]string{"number": d.Number, "note": text}})
	})
	if err != nil {
		return Document{}, result(err, "mengembalikan dokumen lama")
	}
	return s.load(ctx, id)
}

// lockBaseline mengunci dokumen dan memberi isinya, bila dokumen itu baseline
// migrasi yang belum diverifikasi dan mode migrasi menyala.
func (s *Service) lockBaseline(ctx context.Context, q *db.Queries, id string) (Document, error) {
	if err := requireMigrationMode(ctx, q); err != nil {
		return Document{}, err
	}
	if err := q.LockDocument(ctx, id); err != nil {
		return Document{}, err
	}
	d, err := getDocument(ctx, q, id)
	if err != nil {
		return Document{}, err
	}
	if err := openBaseline(d); err != nil {
		return Document{}, err
	}
	return d, nil
}

// requireOtherPerson menolak pemeriksa yang ikut mengisi dokumen itu,
// termasuk yang menandainya siap (R-SEC-11, D-177).
func requireOtherPerson(ctx context.Context, q *db.Queries, id string, actor access.Actor) error {
	prepared, err := q.PreparedDraft(ctx, db.PreparedDraftParams{DocumentID: &id, PersonID: &actor.PersonID})
	if err != nil {
		return err
	}
	if prepared {
		return problems(invalid("migration_verifier", problem.NotAllowed, "The person who entered or changed the document cannot check it against the hard copy. Ask another person who verifies legacy documents."))
	}
	return nil
}
