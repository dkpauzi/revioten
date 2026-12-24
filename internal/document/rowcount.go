package document

// Jumlah baris (D-243). Penyusun mengisi perkiraan jumlah baris yang
// dibutuhkan, dan server menjadikan jumlahnya tepat sebanyak itu:
//
//   - kurang: baris kosong ditambah di akhir;
//   - lebih: baris kosong paling bawah dibuang. Baris yang berisi tidak pernah
//     dibuang; permintaannya ditolak.
//
// Yang dikirim adalah jumlah yang diinginkan, bukan banyaknya tambahan. Jadi
// permintaan yang terkirim dua kali tidak menggandakan baris.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
	"github.com/dkpauzi/revioten/internal/template"
)

// RowCount adalah jumlah baris yang diinginkan.
type RowCount struct {
	// SectionID adalah bagian yang dihitung (D-155); wajib bila dokumen punya bagian.
	SectionID string
	Count     int
}

// errUnchanged membatalkan transaksi tanpa kesalahan: tidak ada yang berubah,
// jadi tidak ada yang dicatat di audit log.
var errUnchanged = errors.New("tidak ada yang berubah")

// empty melaporkan apakah baris belum diisi penyusun: tanpa proses, tanpa
// nomor yang diketik, tanpa tautan template, dan semua kolomnya kosong. Nomor
// operasi otomatis tidak dihitung sebagai isi, karena bukan ketikan penyusun.
func (r Row) empty() bool {
	if r.ProcessID != "" || r.OperationManual || r.TemplatePointID != "" {
		return false
	}
	for _, v := range r.Content {
		if text, isText := v.(string); v != nil && (!isText || strings.TrimSpace(text) != "") {
			return false
		}
	}
	return true
}

// SetRowCount menjadikan dokumen, atau satu bagiannya, berisi tepat in.Count
// baris (E-2).
func (s *Service) SetRowCount(ctx context.Context, actor access.Actor, id string, in RowCount) (Document, error) {
	d, err := s.edit(ctx, actor, id, func(q *db.Queries, d Document, _ template.FormatVersion) (string, map[string]string, error) {
		section, p := rowSection(d, in.SectionID)
		var limit *problem.Problem
		if in.Count < 0 || in.Count > maxRows {
			limit = invalid("count", problem.InvalidFormat, "Enter a whole number from 0 to 1000.")
		}
		if err := problems(p, limit); err != nil {
			return "", nil, err
		}
		rows := rowsIn(d, in.SectionID)
		added := in.Count - len(rows)
		switch {
		case added == 0:
			return "", nil, errUnchanged
		case added > 0:
			if len(d.Rows)+added > maxRows {
				return "", nil, problems(invalid("count", problem.NotAllowed, "A document has at most 1000 rows."))
			}
			if err := q.AddEmptyDocumentRows(ctx, db.AddEmptyDocumentRowsParams{DocumentID: d.ID, SectionID: section, Count: int32(added)}); err != nil {
				return "", nil, err
			}
		default:
			ids := make([]string, 0, -added)
			// Dari bawah, supaya pesannya menyebut baris berisi yang terakhir.
			for i := len(rows) - 1; i >= in.Count; i-- {
				if !rows[i].empty() {
					return "", nil, problems(invalid("count", problem.NotAllowed,
						fmt.Sprintf("Row %d still has content. Only empty rows at the bottom are removed.", i+1)))
				}
				ids = append(ids, rows[i].ID)
			}
			if err := q.DeleteDocumentRows(ctx, db.DeleteDocumentRowsParams{DocumentID: d.ID, RowIds: ids}); err != nil {
				return "", nil, err
			}
			if err := q.CloseRowGaps(ctx, d.ID); err != nil {
				return "", nil, err
			}
		}
		return audit.ActionDocumentRowCountSet, map[string]string{
			"from": strconv.Itoa(len(rows)), "to": strconv.Itoa(in.Count),
		}, nil
	})
	if errors.Is(err, errUnchanged) {
		return s.load(ctx, id)
	}
	return d, err
}
