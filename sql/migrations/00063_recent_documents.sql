-- Tahap E · Opened recently per akun (K-9, D-240).
--
-- Dulu daftar ini disimpan di browser, jadi hilang di komputer lain dan
-- tercampur bila satu browser dipakai dua orang. Sekarang satu baris per akun
-- dan dokumen. Yang disimpan hanya dokumennya dan halaman yang dibuka; nomor,
-- revisi, dan statusnya selalu dibaca dari dokumen itu saat daftar tampil.
--
-- Ini kemudahan pribadi, bukan catatan pengawasan: hanya pemilik akun yang
-- bisa membacanya, dan aplikasi menghapus yang lebih lama dari lima terakhir.

-- +goose Up
CREATE TABLE recent_documents (
    account_id uuid NOT NULL REFERENCES accounts (id),
    document_id uuid NOT NULL REFERENCES documents (id),
    -- Halaman yang dibuka: draft (workbook) atau released (dokumen terbit).
    view text NOT NULL CHECK (view IN ('draft', 'released')),
    opened_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, document_id)
);
GRANT SELECT, INSERT, UPDATE, DELETE ON recent_documents TO revioten_app;

-- Baris hanya terlihat dan hanya bisa ditulis oleh akunnya sendiri. Berbeda
-- dengan app_sees_document, tanpa akun di app.account_id tidak ada baris yang
-- terlihat, karena tidak ada pekerjaan sistem yang memerlukannya.
ALTER TABLE recent_documents ENABLE ROW LEVEL SECURITY;
CREATE POLICY recent_documents_own ON recent_documents TO revioten_app
    USING (account_id = nullif(current_setting('app.account_id', true), '')::uuid);

-- +goose Down
DROP TABLE recent_documents;
