-- Sesi Q3 · Isi lembar depan QCPC (D-247, D-248, D-251).
--
-- Lembar depan QCPC memuat alur proses dengan delapan lambang form dan daftar
-- part. Isinya milik dokumen Control Plan yang berformat QCPC:
--
--   documents.front_sheet          {"symbols": {"<id baris PFD>": "storage"},
--                                   "parts": [{"number": "...", ...}]}
--                                  Lambang menempel pada ID baris PFD, yang
--                                  tetap (R-DOC-02), jadi nomor langkah boleh
--                                  berubah. Langkah tanpa pilihan mengikuti
--                                  simbol PFD-nya.
--   documents.front_sheet_version  penguncian optimistik, seperti
--                                  header_version (M4.3).
--
-- Kolomnya di tabel documents, jadi kebijakan RLS (00042) langsung berlaku.
-- Selama tanda tangan digital berjalan isinya terkunci, seperti header dan
-- baris (R-REV-06, 00050).

-- +goose Up
ALTER TABLE documents
    ADD COLUMN front_sheet jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN front_sheet_version integer NOT NULL DEFAULT 1,
    ADD CONSTRAINT documents_front_sheet_check CHECK (jsonb_typeof(front_sheet) = 'object');
GRANT UPDATE (front_sheet, front_sheet_version) ON documents TO revioten_app;

DROP TRIGGER documents_signature_freeze ON documents;
CREATE TRIGGER documents_signature_freeze
    BEFORE UPDATE OF header, header_version, approval_route_id, route_reason, front_sheet, front_sheet_version ON documents
    FOR EACH ROW EXECUTE FUNCTION signature_freeze_guard();

-- +goose Down
DROP TRIGGER documents_signature_freeze ON documents;
CREATE TRIGGER documents_signature_freeze
    BEFORE UPDATE OF header, header_version, approval_route_id, route_reason ON documents
    FOR EACH ROW EXECUTE FUNCTION signature_freeze_guard();
REVOKE UPDATE (front_sheet, front_sheet_version) ON documents FROM revioten_app;
ALTER TABLE documents
    DROP CONSTRAINT documents_front_sheet_check,
    DROP COLUMN front_sheet_version,
    DROP COLUMN front_sheet;
