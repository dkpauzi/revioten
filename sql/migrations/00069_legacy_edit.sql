-- +goose Up
-- D-254: data dokumen lama yang diketik dari hardcopy saat Enter one set
-- (revisi saat ini, tanggal berlaku, penyusun, approver, model, dan part
-- number) bisa dibetulkan selama dokumen itu belum diverifikasi terhadap
-- hardcopy. Sesudah diverifikasi semuanya terkunci. Penjaga di bawah
-- menegakkannya di database, juga untuk pemilik database.

GRANT UPDATE (revision, effective_date, prepared_by, approved_by) ON document_baselines TO revioten_app;
GRANT UPDATE (revision) ON document_revisions TO revioten_app;
GRANT DELETE ON document_models, document_part_numbers TO revioten_app;

-- +goose StatementBegin
-- legacy_scope_guard: model dan part number hanya boleh dilepas dari
-- dokumen, dan nomor revisi draft hanya boleh diganti, bila dokumen itu
-- dokumen lama yang belum diverifikasi (D-254). Dokumen baru dan dokumen
-- lama yang sudah terverifikasi tidak pernah kehilangan model atau part
-- number, dan nomor revisinya tidak pernah diganti.
CREATE FUNCTION legacy_scope_guard() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM document_baselines b
        WHERE b.document_id = OLD.document_id AND b.verified_at IS NULL
    ) THEN
        RAISE EXCEPTION '% hanya bisa diubah pada dokumen lama yang belum diverifikasi: % ditolak (D-254)', TG_TABLE_NAME, TG_OP
            USING ERRCODE = '55000';
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER document_models_legacy_guard BEFORE DELETE ON document_models
    FOR EACH ROW EXECUTE FUNCTION legacy_scope_guard();
CREATE TRIGGER document_part_numbers_legacy_guard BEFORE DELETE ON document_part_numbers
    FOR EACH ROW EXECUTE FUNCTION legacy_scope_guard();
CREATE TRIGGER document_revisions_legacy_guard BEFORE UPDATE OF revision ON document_revisions
    FOR EACH ROW WHEN (NEW.revision IS DISTINCT FROM OLD.revision) EXECUTE FUNCTION legacy_scope_guard();

-- +goose Down
DROP TRIGGER document_revisions_legacy_guard ON document_revisions;
DROP TRIGGER document_part_numbers_legacy_guard ON document_part_numbers;
DROP TRIGGER document_models_legacy_guard ON document_models;
DROP FUNCTION legacy_scope_guard();
REVOKE DELETE ON document_models, document_part_numbers FROM revioten_app;
REVOKE UPDATE (revision) ON document_revisions FROM revioten_app;
REVOKE UPDATE (revision, effective_date, prepared_by, approved_by) ON document_baselines FROM revioten_app;
