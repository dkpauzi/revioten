-- +goose Up
-- D-258: nomor dokumen lama yang salah ketik bisa dibetulkan selama dokumennya
-- belum diverifikasi terhadap hardcopy. Ini pengecualian dari R-NUM-02 (nomor
-- terdaftar tidak pernah diubah), hanya untuk dokumen lama. Dua caranya:
--
--   1. Nomor yang benar belum terdaftar: teks nomornya diganti di tempat
--      (number, customer_code, sequence). Nomor yang salah bebas lagi.
--   2. Nomor yang benar sudah terdaftar tanpa dokumen: dokumennya pindah ke
--      nomor itu (documents.document_number_id).
--
-- Penjaga di bawah menolak perubahan yang sama untuk dokumen lain, juga bila
-- SQL-nya dijalankan pemilik database.

GRANT UPDATE (number, customer_code, sequence) ON document_numbers TO revioten_app;
GRANT UPDATE (document_number_id) ON documents TO revioten_app;

-- +goose StatementBegin
-- legacy_number_guard: teks nomor hanya boleh diganti bila nomor itu dipakai
-- dokumen lama yang belum diverifikasi.
CREATE FUNCTION legacy_number_guard() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM documents d
        JOIN document_baselines b ON b.document_id = d.id
        WHERE d.document_number_id = OLD.id AND b.verified_at IS NULL
    ) THEN
        RAISE EXCEPTION 'nomor % tidak bisa diubah: hanya nomor dokumen lama yang belum diverifikasi yang bisa dibetulkan (R-NUM-02, D-258)', OLD.number
            USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER document_numbers_legacy_guard
    BEFORE UPDATE OF number, customer_code, sequence ON document_numbers
    FOR EACH ROW WHEN (
        NEW.number IS DISTINCT FROM OLD.number
        OR NEW.customer_code IS DISTINCT FROM OLD.customer_code
        OR NEW.sequence IS DISTINCT FROM OLD.sequence
    ) EXECUTE FUNCTION legacy_number_guard();

-- +goose StatementBegin
-- legacy_document_number_guard: dokumen hanya boleh pindah nomor bila dokumen
-- itu dokumen lama yang belum diverifikasi, dan nomor barunya milik customer
-- dan jenis dokumen yang sama serta masih bisa dipakai.
CREATE FUNCTION legacy_document_number_guard() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM document_baselines b
        WHERE b.document_id = OLD.id AND b.verified_at IS NULL
    ) THEN
        RAISE EXCEPTION 'dokumen % tidak bisa pindah nomor: hanya dokumen lama yang belum diverifikasi yang bisa dibetulkan (D-258)', OLD.id
            USING ERRCODE = '55000';
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM document_numbers n
        WHERE n.id = NEW.document_number_id
          AND n.customer_id = NEW.customer_id
          AND n.document_type_id = NEW.document_type_id
          AND n.status IN ('reserved', 'in_use', 'released')
    ) THEN
        RAISE EXCEPTION 'nomor baru dokumen % harus milik customer dan jenis dokumen yang sama, dan bukan Void, Obsolete, atau Skipped (D-258)', OLD.id
            USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER documents_legacy_number_guard
    BEFORE UPDATE OF document_number_id ON documents
    FOR EACH ROW WHEN (NEW.document_number_id IS DISTINCT FROM OLD.document_number_id)
    EXECUTE FUNCTION legacy_document_number_guard();

-- number_has_document: apakah nomor ini dipakai dokumen. SECURITY DEFINER,
-- supaya jawabannya tidak bergantung pada dokumen yang boleh dilihat akun
-- (row-level security, M8.1). Register sendiri terbuka untuk semua akun
-- (D-103), dan fungsi ini hanya menjawab ya atau tidak.
CREATE FUNCTION number_has_document(number_id uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public AS $$
    SELECT EXISTS (SELECT 1 FROM documents d WHERE d.document_number_id = number_id)
$$;
REVOKE ALL ON FUNCTION number_has_document(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION number_has_document(uuid) TO revioten_app;

-- +goose Down
DROP FUNCTION number_has_document(uuid);
DROP TRIGGER documents_legacy_number_guard ON documents;
DROP FUNCTION legacy_document_number_guard();
DROP TRIGGER document_numbers_legacy_guard ON document_numbers;
DROP FUNCTION legacy_number_guard();
REVOKE UPDATE (document_number_id) ON documents FROM revioten_app;
REVOKE UPDATE (number, customer_code, sequence) ON document_numbers FROM revioten_app;
