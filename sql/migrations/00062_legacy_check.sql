-- Tahap D · Pemeriksaan dokumen lama (D-231, D-232, D-233).
--
-- D-231: hak baru V-4 "Verify legacy documents" (level Verifikasi), terpisah
-- dari E-10. Memasukkan dokumen lama tetap E-10; memverifikasinya terhadap
-- hardcopy butuh V-4. V-4 dipegang PPAP Engineer, PPAP Engineer Supervisor,
-- dan Project Leader (juga dipakai Project Engineer, D-199). Cakupan Project
-- Group tetap berlaku (D-71): Project Leader hanya untuk customer di Project
-- Group tempat ia memegang jabatan di Positions. Admin bisa mengubah isinya
-- di Roles.
--
-- D-232 dan D-233: petugas migrasi menandai dokumen Ready for check, lalu
-- pemegang V-4 memverifikasinya atau mengembalikannya (Return) dengan catatan.
-- Setiap kejadian ditulis sebagai satu baris baru di baseline_checks, yang
-- hanya bisa ditambah. Tanda siap menyimpan cap ubahan dokumen
-- (documents.updated_at) saat ditandai; tanda itu berlaku selama cap dokumen
-- masih sama. Jadi setiap ubahan baris, header, atau riwayat revisi teks
-- menghapus tandanya tanpa kode tambahan di setiap tempat yang mengubah isi.

-- +goose Up
-- V-4 masuk sesudah V-3; hak sesudahnya bergeser satu.
UPDATE permissions SET sort_order = sort_order + 1
WHERE sort_order > (SELECT sort_order FROM permissions WHERE code = 'V-3');
INSERT INTO permissions (code, level, sort_order)
SELECT 'V-4', 'verify', sort_order + 1 FROM permissions WHERE code = 'V-3';
INSERT INTO role_permissions (role_id, permission_code)
VALUES ('ppap_engineer', 'V-4'), ('ppap_engineer_supervisor', 'V-4'), ('project_leader', 'V-4');

CREATE TABLE baseline_checks (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    document_id uuid NOT NULL REFERENCES document_baselines (document_id),
    -- ready: ditandai Ready for check (E-10); returned: dikembalikan dengan catatan (V-4).
    kind text NOT NULL CHECK (kind IN ('ready', 'returned')),
    -- Cap ubahan dokumen saat ditandai siap; hanya untuk kind ready.
    content_at timestamptz,
    -- Catatan Return; wajib untuk kind returned.
    note text CHECK (note IS NULL OR (note <> '' AND note = btrim(note) AND char_length(note) <= 2000)),
    person_id uuid NOT NULL REFERENCES people (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT baseline_checks_ready_stamp CHECK ((kind = 'ready') = (content_at IS NOT NULL)),
    CONSTRAINT baseline_checks_return_note CHECK ((kind = 'returned') = (note IS NOT NULL))
);
CREATE INDEX baseline_checks_document ON baseline_checks (document_id, created_at, id);
-- Hanya bisa ditambah: role aplikasi tidak punya UPDATE dan DELETE.
GRANT SELECT, INSERT ON baseline_checks TO revioten_app;
-- Riwayat pemeriksaan mengikuti dokumennya (RLS, M8.1).
ALTER TABLE baseline_checks ENABLE ROW LEVEL SECURITY;
CREATE POLICY baseline_checks_customer_scope ON baseline_checks TO revioten_app
    USING (EXISTS (SELECT 1 FROM documents d WHERE d.id = baseline_checks.document_id));

-- Kejadian pemeriksaan terakhir per dokumen: dasar papan status dan Waiting
-- for you. security_invoker supaya RLS baseline_checks tetap berlaku untuk
-- pembaca view.
CREATE VIEW baseline_latest_checks WITH (security_invoker = true) AS
SELECT DISTINCT ON (c.document_id) c.document_id, c.kind, c.note, c.person_id, c.content_at, c.created_at
FROM baseline_checks c
ORDER BY c.document_id, c.created_at DESC, c.id DESC;
GRANT SELECT ON baseline_latest_checks TO revioten_app;

-- +goose StatementBegin
-- draft_prepared_by: apakah orang itu ikut menyusun draft dokumen yang
-- terbuka, yaitu ada entri audit perubahan isi dokumen olehnya sesudah rilis
-- terakhir (R-APR-02, D-166). Satu aturan di satu tempat, dipakai query
-- PreparedDraft dan daftar Waiting for you. Membuka draft, rilis, cetak,
-- unggah scan, mode tautan template, verifikasi, dan Return tidak dihitung
-- sebagai menyusun: orang yang mengembalikan dokumen lama tetap boleh
-- memverifikasinya sesudah diperbaiki (D-233). Menandai Ready for check
-- dihitung, karena penanda berada di pihak yang mengisi.
CREATE FUNCTION draft_prepared_by(doc uuid, person uuid) RETURNS boolean
LANGUAGE sql STABLE AS $$
    SELECT EXISTS (
        SELECT 1 FROM audit_log a
        WHERE a.target_id = doc AND a.actor_person_id = person
          AND a.action LIKE 'document.%'
          AND a.action NOT IN ('document.draft_opened', 'document.released', 'document.printed', 'document.scan_uploaded',
                               'document.template_mode_changed', 'document.migration_verified', 'document.migration_returned')
          AND a.seq > coalesce((SELECT max(r.seq) FROM audit_log r WHERE r.target_id = doc AND r.action IN ('document.released', 'document.migration_verified')), 0)
    )
$$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION draft_prepared_by(uuid, uuid) TO revioten_app;

-- +goose Down
DROP FUNCTION draft_prepared_by(uuid, uuid);
DROP VIEW baseline_latest_checks;
DROP TABLE baseline_checks;
DELETE FROM role_permissions WHERE permission_code = 'V-4';
DELETE FROM permissions WHERE code = 'V-4';
UPDATE permissions SET sort_order = sort_order - 1
WHERE sort_order > (SELECT sort_order FROM permissions WHERE code = 'V-3');
