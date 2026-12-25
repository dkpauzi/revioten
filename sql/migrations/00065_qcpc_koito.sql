-- Sesi Q1 · Format QCPC Koito (D-247, D-248, D-249).
--
-- QCPC (Quality Control Process Chart, F-PIK-QA-022) adalah bentuk Control
-- Plan yang diminta PT Indonesia Koito. Migrasi ini menambah:
--
--   rute QCPC Koito           satu Prepared, satu Checked, satu Approved,
--                             sesuai kotak SUPPLIER di form (D-249).
--   format_templates.approval_route_id
--                             rute milik format. Dokumen dengan format ini
--                             memakai rute itu, bukan rute bawaan customer.
--                             Kosong berarti rute bawaan customer (D-47).
--   format QCPC Koito         versi 1, draft. Kolom yang artinya sama memakai
--                             key yang sama dengan Control Plan v1 dan v2, jadi
--                             isi process template terpakai ulang (D-146). Key
--                             baru: control_point, initial_frequency,
--                             data_record, dan row_remarks.
--   form set Koito set        PFD v1, PFMEA v2, dan QCPC Koito; versi 1, draft.
--   document_rows.template_part
--                             satu poin Control Plan bisa berisi karakteristik
--                             produk dan proses sekaligus. QCPC hanya punya satu
--                             kolom POINT, jadi poin itu menjadi dua baris:
--                             bagian 1 (produk) dan 2 (proses). Kedua baris tetap tertaut ke
--                             poinnya, supaya propagasi menjangkau keduanya.
--
-- Bentuk form kosong, nama customer, dan nomor form boleh ada di repo (D-247).

-- +goose Up
ALTER TABLE format_templates ADD COLUMN approval_route_id uuid REFERENCES approval_routes (id);

ALTER TABLE document_rows ADD COLUMN template_part smallint NOT NULL DEFAULT 1,
    ADD CONSTRAINT document_rows_part_check CHECK (template_part IN (1, 2));
DROP INDEX document_rows_point_key;
CREATE UNIQUE INDEX document_rows_point_key
    ON document_rows (document_id, section_id, template_point_id, template_part) NULLS NOT DISTINCT
    WHERE template_point_id IS NOT NULL;

INSERT INTO approval_routes (name) VALUES ('QCPC Koito');
INSERT INTO route_slots (route_id, slot_order, stage, print_title)
SELECT r.id, s.slot_order, s.stage, s.print_title
FROM approval_routes r
CROSS JOIN (VALUES
    (1, 'prepared', 'Process. Eng'),
    (2, 'checked', 'Engineer'),
    (3, 'approved', 'NPI Manager')
) AS s (slot_order, stage, print_title)
WHERE r.name = 'QCPC Koito';
INSERT INTO route_slot_positions (slot_id, position_id)
SELECT s.id, p.id
FROM approval_routes r
JOIN route_slots s ON s.route_id = r.id
JOIN positions p ON
    (s.slot_order = 1 AND p.key IN ('ppap_engineer', 'ppap_staff', 'project_leader', 'project_engineer'))
    OR (s.slot_order = 2 AND p.key IN ('project_engineer', 'project_leader'))
    OR (s.slot_order = 3 AND p.key = 'npi_manager')
WHERE r.name = 'QCPC Koito';

-- +goose StatementBegin
DO $$
DECLARE
    t_id uuid;
    v_id uuid;
    f_id uuid;
    s_id uuid;
    f record;
BEGIN
    INSERT INTO format_templates (name, document_type_id, methodology, approval_route_id)
    SELECT 'QCPC Koito', d.id, 'sqam', r.id
    FROM document_types d, approval_routes r
    WHERE d.key = 'cp' AND r.name = 'QCPC Koito'
    RETURNING id INTO t_id;
    INSERT INTO format_template_versions (template_id, version, risk_method)
    VALUES (t_id, 1, 'none')
    RETURNING id INTO v_id;
    FOR f IN
        SELECT * FROM (VALUES
            ('header', 1, 'phase', 'select', 'PRODUCTION CODE', NULL::text,
                '[{"key": "pre_launch", "label": "PRE LAUNCH"}, {"key": "production", "label": "MASS PRODUCTION"}]'::jsonb),
            ('header', 2, 'packaging', 'text', 'PACKAGING', NULL, NULL::jsonb),
            ('header', 3, 'marking', 'text', 'MARKING', NULL, NULL),
            ('row', 1, NULL, 'operation_number', 'NO', 'PROCESS', NULL),
            ('row', 2, NULL, 'process', 'PROCESS NAME', 'PROCESS', NULL),
            ('row', 3, 'machine_tool', 'text', 'FACILITIES / Machinaries', 'PROCESS', NULL),
            ('row', 4, 'relevant_document', 'text', 'STANDARD OPERATION', 'PROCESS', NULL),
            ('row', 5, 'control_point', 'text', 'POINT', 'CONTROL POINT', NULL),
            ('row', 6, 'special_char_class', 'symbol', 'SYMBOL', 'CONTROL POINT', NULL),
            ('row', 7, 'specification_tolerance', 'text', 'STANDARD', 'CONTROL POINT', NULL),
            ('row', 8, 'evaluation_technique', 'text', 'TOOLS / METHOD', 'CONTROL POINT', NULL),
            ('row', 9, 'initial_frequency', 'text', 'FREQUENCY INITIAL', 'CHECK POINT', NULL),
            ('row', 10, 'sample_frequency', 'text', 'FREQUENCY REGULAR', 'CHECK POINT', NULL),
            ('row', 11, 'data_record', 'text', 'DATA RECORD', 'CHECK POINT', NULL),
            ('row', 12, 'reaction_plan', 'text', 'RE-ACTION PLAN', NULL, NULL),
            ('row', 13, 'row_remarks', 'text', 'REMARKS', NULL, NULL)
        ) AS v (area, position, key, kind, label, group_label, options)
        ORDER BY area, position
    LOOP
        INSERT INTO format_fields (template_id, area, kind, key)
        VALUES (t_id, f.area, f.kind, f.key)
        RETURNING id INTO f_id;
        INSERT INTO format_version_fields (version_id, field_id, template_id, area, label, position, options, group_label)
        VALUES (v_id, f_id, t_id, f.area, f.label, f.position, f.options, f.group_label);
    END LOOP;
    INSERT INTO format_symbols (version_id, key, name, position, automatic) VALUES
        (v_id, 'important_character', 'Important Point', 1, false),
        (v_id, 'regulation', 'Customer Regulation', 2, false);

    -- Koito set. Format PFD diambil dari set AIAG 4th dan format PFMEA dari set
    -- AIAG-VDA, bukan dari namanya, karena nama format bisa diganti pengguna.
    -- Versinya: versi terbit terakhir, atau draft bila belum ada yang terbit.
    INSERT INTO form_sets (key, name) VALUES ('koito', 'Koito set') RETURNING id INTO s_id;
    INSERT INTO form_set_versions (form_set_id, version, pfd_format_version_id, pfmea_format_version_id, cp_format_version_id)
    SELECT s_id, 1,
           (SELECT v.id
            FROM form_sets s
            JOIN form_set_versions fv ON fv.form_set_id = s.id
            JOIN format_template_versions used ON used.id = fv.pfd_format_version_id
            JOIN format_template_versions v ON v.template_id = used.template_id
            WHERE s.key = 'aiag_4th'
            ORDER BY fv.version DESC, (v.status = 'published') DESC, v.version DESC
            LIMIT 1),
           (SELECT v.id
            FROM form_sets s
            JOIN form_set_versions fv ON fv.form_set_id = s.id
            JOIN format_template_versions used ON used.id = fv.pfmea_format_version_id
            JOIN format_template_versions v ON v.template_id = used.template_id
            WHERE s.key = 'aiag_vda'
            ORDER BY fv.version DESC, (v.status = 'published') DESC, v.version DESC
            LIMIT 1),
           v_id;
END
$$;
-- +goose StatementEnd

-- Hak role aplikasi: SELECT dan INSERT tingkat tabel sudah mencakup kolom baru.
-- UPDATE diberikan per kolom; bagian dipilih saat baris ditautkan (M7.4).
GRANT UPDATE (template_part) ON document_rows TO revioten_app;

-- +goose Down
-- Hanya untuk pengembangan, selama belum ada dokumen berformat QCPC Koito.
ALTER TABLE format_version_fields DISABLE TRIGGER format_version_fields_published;
ALTER TABLE format_symbols DISABLE TRIGGER format_symbols_published;
ALTER TABLE format_template_versions DISABLE TRIGGER format_template_versions_published;
ALTER TABLE form_set_versions DISABLE TRIGGER form_set_versions_published;
DELETE FROM form_set_versions WHERE form_set_id IN (SELECT id FROM form_sets WHERE key = 'koito');
DELETE FROM form_sets WHERE key = 'koito';
DELETE FROM format_version_fields WHERE template_id IN (SELECT id FROM format_templates WHERE name = 'QCPC Koito');
DELETE FROM format_symbols WHERE version_id IN (SELECT v.id FROM format_template_versions v JOIN format_templates t ON t.id = v.template_id WHERE t.name = 'QCPC Koito');
DELETE FROM format_fields WHERE template_id IN (SELECT id FROM format_templates WHERE name = 'QCPC Koito');
DELETE FROM format_template_versions WHERE template_id IN (SELECT id FROM format_templates WHERE name = 'QCPC Koito');
DELETE FROM format_templates WHERE name = 'QCPC Koito';
ALTER TABLE form_set_versions ENABLE TRIGGER form_set_versions_published;
ALTER TABLE format_template_versions ENABLE TRIGGER format_template_versions_published;
ALTER TABLE format_symbols ENABLE TRIGGER format_symbols_published;
ALTER TABLE format_version_fields ENABLE TRIGGER format_version_fields_published;
ALTER TABLE format_templates DROP COLUMN approval_route_id;
DELETE FROM route_slot_positions WHERE slot_id IN (SELECT s.id FROM route_slots s JOIN approval_routes r ON r.id = s.route_id WHERE r.name = 'QCPC Koito');
DELETE FROM route_slots WHERE route_id IN (SELECT id FROM approval_routes WHERE name = 'QCPC Koito');
DELETE FROM approval_routes WHERE name = 'QCPC Koito';

DELETE FROM document_rows WHERE template_part = 2;
DROP INDEX document_rows_point_key;
CREATE UNIQUE INDEX document_rows_point_key
    ON document_rows (document_id, section_id, template_point_id) NULLS NOT DISTINCT
    WHERE template_point_id IS NOT NULL;
ALTER TABLE document_rows DROP COLUMN template_part;
