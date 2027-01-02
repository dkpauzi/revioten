-- +goose Up
-- D-259: nomor dokumen lama yang hanya lahir dari salah ketik bebas lagi.
--
-- Register tidak pernah menghapus nomor (R-NUM-04), dan role aplikasi tetap
-- tanpa DELETE di document_numbers. Satu-satunya pengecualian ada di fungsi
-- ini: nomor yang didaftarkan bersama dokumennya di Enter one set atau import
-- set (transaksi yang sama, jadi created_at-nya sama), lalu ditinggalkan
-- karena dokumennya dipindah ke nomor yang benar. Nomor yang sudah ada di
-- register sebelumnya, misalnya dari impor nomor lama, selalu ditolak.

-- +goose StatementBegin
CREATE FUNCTION free_mistyped_number(mistyped_id uuid, moved_document_id uuid) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public AS $$
BEGIN
    DELETE FROM document_numbers n
    USING number_batches b, documents d, document_baselines base
    WHERE n.id = mistyped_id
      AND n.status = 'released'
      AND b.id = n.batch_id AND b.kind = 'import'
      AND d.id = moved_document_id
      AND d.customer_id = n.customer_id
      AND d.document_type_id = n.document_type_id
      AND d.created_at = n.created_at
      AND d.document_number_id <> n.id
      AND base.document_id = d.id AND base.verified_at IS NULL;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'nomor % tidak bisa dihapus dari register: hanya nomor salah ketik yang didaftarkan bersama dokumen lama ini dan sudah ditinggalkan (R-NUM-04, D-259)', mistyped_id
            USING ERRCODE = '55000';
    END IF;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION free_mistyped_number(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION free_mistyped_number(uuid, uuid) TO revioten_app;

-- +goose Down
DROP FUNCTION free_mistyped_number(uuid, uuid);
