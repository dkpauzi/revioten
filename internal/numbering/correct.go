package numbering

// Membetulkan nomor dokumen lama (D-258).
//
// Nomor terdaftar tidak pernah diubah (R-NUM-02). Pengecualiannya hanya nomor
// dokumen lama yang belum diverifikasi terhadap hardcopy, karena salah ketik
// di sana bukan nomor yang pernah diberikan. Ada dua keadaan:
//
//   - Nomor yang benar belum terdaftar: teks nomornya dibetulkan di tempat.
//     Nomor yang salah bebas lagi, dan penghitungnya kembali ke nomor
//     terbesar di register.
//   - Nomor yang benar sudah terdaftar tanpa dokumen: dokumennya pindah ke
//     nomor itu. Nomor yang ditinggalkan bebas lagi bila baru didaftarkan
//     bersama dokumen ini (D-259). Bila nomor itu sudah ada di register
//     sebelumnya, misalnya dari impor nomor lama, nomor itu tetap di sana
//     (R-NUM-04) dan menunggu dokumennya sendiri.
//
// Urutan kunci sama dengan pendaftaran: customer, lalu penghitung menurut
// kode dan ID jenis, lalu dokumen (dikunci pemanggil), lalu nomor, lalu audit
// log paling akhir.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// NumberCorrection adalah isian nomor satu dokumen.
type NumberCorrection struct {
	TypeKey    string // KeyPFD, KeyPFMEA, atau KeyCP
	DocumentID string
	NumberID   string // nomor yang dipakai dokumen itu sekarang
	Text       string // nomor yang benar; sama dengan sekarang berarti tidak diubah
}

// CorrectionInput adalah nomor satu set yang dibetulkan.
type CorrectionInput struct {
	Codes []string // semua kode customer, dari LockLegacyNumbers
	// Field adalah awalan nama field di pesan penolakan, misalnya "documents".
	Field string
	Items []NumberCorrection
}

// CorrectedNumber adalah rencana untuk satu dokumen.
type CorrectedNumber struct {
	ID       string // nomor yang dipakai dokumen sesudah dibetulkan
	Number   string
	BatchID  string // menentukan set dokumennya
	Previous string // teks nomor sebelumnya
	Moved    bool   // dokumen pindah ke nomor yang sudah terdaftar

	documentID  string
	mistyped    bool // nomor sebelumnya baru didaftarkan bersama dokumen ini
	key         numberKey
	status      string // status nomor tujuan (Moved)
	previousID  string
	previousKey numberKey
	previousWas string // status nomor sebelumnya
}

// Changed: nomor dokumen ini berubah.
func (c CorrectedNumber) Changed() bool { return c.Number != c.Previous }

// usableStatuses adalah status nomor yang boleh dipakai dokumen lama.
var usableStatuses = []string{StatusReserved, StatusInUse, StatusReleased}

// LockLegacyNumbers mengunci customer dan semua penghitungnya, lalu memberi
// semua kode customer itu. Harus menjadi langkah penomoran pertama di
// transaksi: selama kunci ini dipegang, tidak ada nomor baru untuk customer
// itu, jadi nomor yang dicari tetap ada atau tetap tidak ada.
func (s *Service) LockLegacyNumbers(ctx context.Context, q *db.Queries, customerID string) ([]string, error) {
	types, err := s.setTypes(ctx)
	if err != nil {
		return nil, err
	}
	codes, err := lockCustomerCodes(ctx, q, customerID)
	if err != nil {
		return nil, err
	}
	// Urutan kode lalu ID jenis, sama dengan pendaftaran lain. setTypes sudah
	// urut menurut ID.
	for _, code := range slices.Sorted(slices.Values(codes)) {
		for _, d := range types {
			if _, err := q.LockCounter(ctx, db.LockCounterParams{CustomerCode: code, DocumentTypeID: d.ID, FirstValue: FirstSequence - 1}); err != nil {
				return nil, err
			}
		}
	}
	return codes, nil
}

// PlanCorrections memeriksa nomor isian tanpa mengubah apa pun. Hasilnya
// rencana per key jenis dokumen, atau semua masalahnya sekaligus. Customer,
// penghitung, dan dokumen sudah dikunci pemanggil.
func (s *Service) PlanCorrections(ctx context.Context, q *db.Queries, in CorrectionInput) (map[string]CorrectedNumber, error) {
	settings, err := q.GetNumberSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("membaca pengaturan nomor: %w", err)
	}
	pattern, err := ParsePattern(settings.Pattern)
	if err != nil {
		return nil, fmt.Errorf("pola nomor di database tidak sah: %w", err)
	}
	types, err := s.setTypes(ctx)
	if err != nil {
		return nil, err
	}

	var list []*problem.Problem
	plan := map[string]CorrectedNumber{}
	var ids []string
	for _, item := range in.Items {
		i := slices.IndexFunc(types, func(d DocumentType) bool { return d.Key == item.TypeKey })
		if i < 0 {
			return nil, fmt.Errorf("jenis dokumen %q tidak punya nomor set", item.TypeKey)
		}
		now, err := q.GetDocumentNumber(ctx, item.NumberID)
		if err != nil {
			return nil, fmt.Errorf("membaca nomor: %w", err)
		}
		key := numberKey{code: now.CustomerCode, typeID: now.DocumentTypeID, sequence: int(now.Sequence)}
		c := CorrectedNumber{ID: now.ID, Number: now.Number, BatchID: now.BatchID, Previous: now.Number,
			documentID: item.DocumentID, key: key, previousID: now.ID, previousKey: key}
		field, text := in.Field+"."+item.TypeKey+".number", strings.TrimSpace(item.Text)
		switch {
		case text == "":
			list = append(list, &problem.Problem{Field: field, Code: problem.Required, Message: "Enter the " + types[i].Name + " number."})
		case text != now.Number:
			key, p := parseLegacyNumber(pattern, types[i], in.Codes, field, text)
			if p != nil {
				list = append(list, p)
				break
			}
			c.Number, c.key = text, key
			other, err := q.FindOtherNumber(ctx, db.FindOtherNumberParams{
				ID: now.ID, CustomerCode: key.code, DocumentTypeID: key.typeID, Sequence: int32(key.sequence), Number: text,
			})
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("mencari nomor di register: %w", err)
			}
			if err == nil {
				c.ID, c.Moved = other, true
			}
			ids = append(ids, c.ID)
		}
		ids = append(ids, now.ID)
		plan[item.TypeKey] = c
	}

	// Status dibaca sesudah nomornya dikunci, supaya tidak berubah lagi oleh
	// Void atau dokumen baru yang berjalan bersamaan.
	if err := q.LockDocumentNumbers(ctx, ids); err != nil {
		return nil, err
	}
	for _, item := range in.Items {
		c := plan[item.TypeKey]
		if !c.Changed() {
			continue
		}
		field := in.Field + "." + item.TypeKey + ".number"
		before, err := q.GetDocumentNumber(ctx, c.previousID)
		if err != nil {
			return nil, fmt.Errorf("membaca nomor: %w", err)
		}
		c.previousWas = before.Status
		if !slices.Contains(usableStatuses, before.Status) {
			list = append(list, &problem.Problem{Field: field, Code: problem.NotAllowed,
				Message: fmt.Sprintf("%s is Void or Obsolete in the register, so it cannot be corrected.", before.Number)})
			continue
		}
		if c.Moved {
			target, err := q.GetDocumentNumber(ctx, c.ID)
			if err != nil {
				return nil, fmt.Errorf("membaca nomor: %w", err)
			}
			if target.HasDocument || !slices.Contains(usableStatuses, target.Status) ||
				target.DocumentTypeID != before.DocumentTypeID || target.CustomerID != before.CustomerID {
				list = append(list, &problem.Problem{Field: field, Code: problem.NotAllowed,
					Message: fmt.Sprintf("%s already has a document, or is Void, Obsolete, or Skipped.", target.Number)})
				continue
			}
			c.Number, c.BatchID, c.status = target.Number, target.BatchID, target.Status
			if c.mistyped, err = q.NumberCameWithDocument(ctx, c.previousID); err != nil {
				return nil, fmt.Errorf("memeriksa asal nomor: %w", err)
			}
		}
		plan[item.TypeKey] = c
	}
	if err := problems(list...); err != nil {
		return nil, err
	}
	return plan, nil
}

// ApplyCorrections menjalankan rencana di register: teks nomor, status nomor
// yang bertukar tempat, nomor salah ketik yang bebas lagi, dan penghitung.
// Pemanggil memindah dokumennya (Moved) lebih dulu, karena nomor yang masih
// dipakai dokumen tidak bisa dibebaskan. Entri audit dikembalikan, supaya
// pemanggil mencatatnya paling akhir sesudah semua kunci lain diambil.
func (s *Service) ApplyCorrections(ctx context.Context, q *db.Queries, plan []CorrectedNumber) ([]audit.Event, error) {
	var events []audit.Event
	var freed []CorrectedNumber // nomor sebelumnya tidak ada lagi di register
	now := time.Now().UTC()
	setStatus := func(id, status string) error {
		return q.SetDocumentNumberStatus(ctx, db.SetDocumentNumberStatusParams{ID: id, Status: status, StatusChangedAt: &now})
	}
	for _, c := range plan {
		if !c.Changed() {
			continue
		}
		details := map[string]string{"number": audit.Change(c.Previous, c.Number)}
		if c.Moved {
			// Nomor Reserved yang dipakai dokumen menjadi In use, dan nomor In use
			// yang ditinggalkan kembali Reserved. Status lain tetap.
			if c.status == StatusReserved {
				if err := setStatus(c.ID, StatusInUse); err != nil {
					return nil, err
				}
			}
			if c.previousWas == StatusInUse {
				if err := setStatus(c.previousID, StatusReserved); err != nil {
					return nil, err
				}
				details["status"] = audit.Change(StatusInUse, StatusReserved)
			}
			if c.mistyped {
				if err := q.FreeMistypedNumber(ctx, db.FreeMistypedNumberParams{NumberID: c.previousID, DocumentID: c.documentID}); err != nil {
					return nil, err
				}
				details["freed"] = c.Previous
				freed = append(freed, c)
			}
		} else {
			if err := q.CorrectDocumentNumber(ctx, db.CorrectDocumentNumberParams{
				ID: c.ID, Number: c.Number, CustomerCode: c.key.code, Sequence: int32(c.key.sequence),
			}); err != nil {
				return nil, err
			}
			freed = append(freed, c)
		}
		events = append(events, audit.Event{Action: audit.ActionDocumentNumberCorrected, TargetType: audit.TargetDocumentNumber, TargetID: c.previousID, Details: details})
	}
	// Penghitung yang ditinggalkan dihitung ulang dulu, lalu penghitung
	// tujuannya dinaikkan bila perlu. Keduanya sudah dikunci.
	for _, c := range freed {
		if err := q.RecountCounter(ctx, db.RecountCounterParams{CustomerCode: c.previousKey.code, DocumentTypeID: c.previousKey.typeID, EmptyValue: FirstSequence - 1}); err != nil {
			return nil, err
		}
		if err := q.SetCounter(ctx, db.SetCounterParams{CustomerCode: c.key.code, DocumentTypeID: c.key.typeID, LastValue: int32(c.key.sequence)}); err != nil {
			return nil, err
		}
	}
	return events, nil
}
