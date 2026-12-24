package change

// Lampiran perubahan (M5.2, R-CHG-01, R-SEC-04). Berkas pendukung, misalnya
// laporan 8D, foto NG, atau surat customer, disimpan di folder privat dengan
// nama SHA-256 isinya (internal/storage). Unduhan selalu lewat layanan ini,
// yang memeriksa hak akses. Pemindaian antivirus menyusul di Tahap 8.

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
	"github.com/dkpauzi/revioten/internal/storage"
)

// MaxAttachmentBytes adalah ukuran lampiran paling besar: 20 MB (ASUMSI E-99).
const MaxAttachmentBytes = 20 << 20

const maxFileName = 200

// allowedTypes adalah jenis berkas yang boleh dilampirkan, menurut akhiran,
// beserta jenis yang dipakai saat diunduh (ASUMSI E-99).
var allowedTypes = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xls":  "application/vnd.ms-excel",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".doc":  "application/msword",
	".msg":  "application/vnd.ms-outlook",
	".txt":  "text/plain",
	".csv":  "text/csv",
}

// Attachment adalah satu lampiran perubahan.
type Attachment struct {
	ID          string
	FileName    string
	ContentType string
	Size        int64
	SHA256      string
	UploadedBy  string // nama orang pengunggah
	UploadedAt  time.Time
}

// WithStorage memasang penyimpanan lampiran. Tanpa penyimpanan, unggahan ditolak.
func (s *RequestService) WithStorage(store *storage.Store) *RequestService {
	s.store = store
	return s
}

// AddAttachment menyimpan satu berkas dan menautkannya ke perubahan (E-3).
func (s *RequestService) AddAttachment(ctx context.Context, actor access.Actor, id, fileName string, r io.Reader) (Change, error) {
	c, err := s.load(ctx, id)
	if err != nil {
		return Change{}, err
	}
	if _, err := s.authorizeEdit(ctx, actor, c); err != nil {
		return Change{}, err
	}
	f, err := s.storeFile(ctx, fileName, r)
	if err != nil {
		return Change{}, err
	}
	return s.edit(ctx, actor, id, func(q *db.Queries, c Change, _ bool) (string, map[string]string, error) {
		details, err := f.attach(ctx, q, c.ID, actor.PersonID)
		return audit.ActionChangeAttachmentAdded, details, err
	})
}

// storedFile adalah berkas yang sudah diperiksa dan disimpan, tetapi belum
// tertaut ke perubahan mana pun.
type storedFile struct {
	name, contentType, sha256 string
	size                      int64
}

// attach mencatat berkas sebagai lampiran perubahan dan memberi rincian untuk
// audit log.
func (f storedFile) attach(ctx context.Context, q *db.Queries, changeID, personID string) (map[string]string, error) {
	_, err := q.AddChangeAttachment(ctx, db.AddChangeAttachmentParams{
		ChangeID: changeID, FileName: f.name, ContentType: f.contentType, SizeBytes: f.size, Sha256: f.sha256, UploadedByPersonID: personID,
	})
	return map[string]string{"file": f.name, "sha256": f.sha256}, err
}

// storeFile memeriksa jenis berkas lalu menyimpannya, di luar transaksi. Bila
// pencatatan sesudahnya gagal, berkas tanpa catatan tidak berbahaya: namanya
// hash, dan tidak bisa diunduh.
func (s *RequestService) storeFile(ctx context.Context, fileName string, r io.Reader) (storedFile, error) {
	if s.store == nil {
		return storedFile{}, errors.New("penyimpanan lampiran belum dipasang")
	}
	name := cleanFileName(fileName)
	contentType, ok := allowedTypes[strings.ToLower(filepath.Ext(name))]
	if name == "" || !ok {
		return storedFile{}, problems(invalid("file", problem.NotAllowed, "Attach a PDF, picture, Excel, Word, Outlook, text, or CSV file."))
	}
	sum, size, err := s.store.PutScanned(ctx, r, MaxAttachmentBytes)
	switch {
	case errors.Is(err, storage.ErrEmpty):
		return storedFile{}, problems(invalid("file", problem.Required, "The file is empty."))
	case errors.Is(err, storage.ErrTooLarge):
		return storedFile{}, problems(invalid("file", problem.TooLong, "A file can be at most 20 MB."))
	case errors.Is(err, storage.ErrInfected):
		// Nama temuan hanya masuk log server, bukan ke layar (R-API-13).
		return storedFile{}, problems(invalid("file", problem.NotAllowed, "The antivirus scanner found malware in this file. It was not stored."))
	case errors.Is(err, storage.ErrScanUnavailable):
		return storedFile{}, problems(invalid("file", problem.NotAllowed, "The antivirus scanner cannot be reached, so the file was not stored. Try again or tell the admin."))
	case err != nil:
		return storedFile{}, err
	}
	return storedFile{name: name, contentType: contentType, sha256: sum, size: size}, nil
}

// noEvidence: permintaan pemohon tanpa L-4 selalu punya dokumen pendukung
// (R-CHG-02, D-244), dan permintaan siapa pun harus punya sebelum diterima
// (D-245).
func noEvidence() *problem.Problem {
	return invalid("file", problem.Required, "Attach at least one supporting document.")
}

// RemoveAttachment melepas satu lampiran dari perubahan yang masih diajukan
// (E-3). Catatannya tetap ada; berkasnya tidak bisa diunduh lagi. Pemohon
// tanpa L-4 tidak bisa melepas lampiran terakhirnya.
func (s *RequestService) RemoveAttachment(ctx context.Context, actor access.Actor, id, attachmentID string) (Change, error) {
	return s.edit(ctx, actor, id, func(q *db.Queries, c Change, ownOnly bool) (string, map[string]string, error) {
		name := ""
		for _, a := range c.Attachments {
			if a.ID == attachmentID {
				name = a.FileName
			}
		}
		if name == "" {
			return "", nil, problem.ErrNotFound
		}
		if ownOnly && len(c.Attachments) == 1 {
			return "", nil, problems(noEvidence())
		}
		if _, err := q.RemoveChangeAttachment(ctx, db.RemoveChangeAttachmentParams{ID: attachmentID, ChangeID: c.ID}); err != nil {
			return "", nil, err
		}
		return audit.ActionChangeAttachmentRemoved, map[string]string{"file": name}, nil
	})
}

// OpenAttachment membuka berkas satu lampiran untuk diunduh (hak yang sama dengan Get).
// Pemanggil menutup berkasnya.
func (s *RequestService) OpenAttachment(ctx context.Context, actor access.Actor, id, attachmentID string) (Attachment, *os.File, error) {
	c, err := s.Get(ctx, actor, id)
	if err != nil {
		return Attachment{}, nil, err
	}
	for _, a := range c.Attachments {
		if a.ID != attachmentID {
			continue
		}
		if s.store == nil {
			return Attachment{}, nil, errors.New("penyimpanan lampiran belum dipasang")
		}
		f, err := s.store.Open(a.SHA256)
		if err != nil {
			return Attachment{}, nil, err
		}
		return a, f, nil
	}
	return Attachment{}, nil, problem.ErrNotFound
}

// cleanFileName membuang folder dari nama berkas (misalnya ../), karakter
// kendali, dan memotongnya sampai 200 karakter.
func cleanFileName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	name = filepath.Base("/" + name)
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "/" || name == "." {
		return ""
	}
	for utf8.RuneCountInString(name) > maxFileName {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	return name
}

// attachments membaca lampiran aktif satu perubahan.
func attachments(ctx context.Context, q *db.Queries, id string) ([]Attachment, error) {
	rows, err := q.ListChangeAttachments(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]Attachment, 0, len(rows))
	for _, r := range rows {
		out = append(out, Attachment{
			ID: r.ID, FileName: r.FileName, ContentType: r.ContentType, Size: r.SizeBytes, SHA256: r.Sha256,
			UploadedBy: r.UploadedBy, UploadedAt: r.UploadedAt.UTC(),
		})
	}
	return out, nil
}
