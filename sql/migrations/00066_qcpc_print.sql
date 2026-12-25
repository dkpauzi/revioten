-- Sesi Q2 · Cetakan tabel QCPC Koito (D-247, D-248).
--
-- Bentuk cetak menjadi data milik format, bukan nama format di kode:
--
--   format_template_versions.print_form
--                      bentuk lembar tabelnya: 'standard' (kepala seperti
--                      TR-020, D-220) atau 'qcpc' (Quality Control Process
--                      Chart). Hanya Control Plan yang boleh 'qcpc'.
--   format_template_versions.form_number
--                      nomor form yang tercetak di bawah tabel, misalnya
--                      F-PIK-QA-022. Kosong berarti tidak dicetak. Hanya untuk
--                      bentuk 'qcpc', karena bentuk standar tidak mencetaknya.
--   format_templates.print_layout_id
--                      layout cetak milik format, seperti rutenya (migrasi
--                      00065). Menang atas layout customer, karena ukuran
--                      kertas dan hurufnya ditentukan form itu. Kosong berarti
--                      layout customer atau bawaan jenis dokumen (R-PRT-02).
--
-- Bentuk cetak dan nomor form ada di versi, jadi revisi terbit tetap dicetak
-- dengan nomor form versinya sendiri.

-- +goose Up
ALTER TABLE format_template_versions
    ADD COLUMN print_form text NOT NULL DEFAULT 'standard',
    ADD COLUMN form_number text,
    ADD CONSTRAINT format_template_versions_print_form_check CHECK (print_form IN ('standard', 'qcpc')),
    ADD CONSTRAINT format_template_versions_form_number_check CHECK (
        form_number IS NULL
        OR (print_form = 'qcpc' AND form_number <> '' AND form_number = btrim(form_number) AND char_length(form_number) <= 50));
ALTER TABLE format_templates ADD COLUMN print_layout_id uuid REFERENCES print_layouts (id);

-- Huruf 9,5 pt dan margin 7 mm seperti mockup yang disetujui pemilik
-- (docs/rencana/mockup-qcpc.html).
INSERT INTO print_layouts (name, document_type_id, is_default, layout)
SELECT 'QCPC Koito', t.id, false,
       '{"paper": "A3", "orientation": "landscape", "font_size": 9.5, "margins_mm": {"top": 7, "right": 7, "bottom": 7, "left": 7}, "cover": true, "revision_marks": true, "widths": {}}'::jsonb
FROM document_types t WHERE t.key = 'cp';

-- Format QCPC Koito dikenali dari key kolomnya: control_point hanya ada di
-- format itu dan salinannya (migrasi 00065). Namanya tidak dipakai, karena bisa
-- diganti pengguna. Versi yang sudah terbit ikut diisi: sebelum migrasi ini
-- bentuk cetaknya belum ada, jadi trigger penolak dimatikan sebentar (lihat
-- catatan di kepala migrasi 00016).
ALTER TABLE format_template_versions DISABLE TRIGGER format_template_versions_published;
UPDATE format_template_versions
SET print_form = 'qcpc', form_number = 'F-PIK-QA-022'
WHERE template_id IN (SELECT template_id FROM format_fields WHERE key = 'control_point');
ALTER TABLE format_template_versions ENABLE TRIGGER format_template_versions_published;
UPDATE format_templates
SET print_layout_id = (SELECT id FROM print_layouts WHERE name = 'QCPC Koito')
WHERE id IN (SELECT template_id FROM format_template_versions WHERE print_form = 'qcpc');

-- Nomor form bisa diganti selama versinya draft. Bentuk cetak dan layout
-- milik format tidak diganti dari layar, jadi tanpa hak UPDATE.
GRANT UPDATE (form_number) ON format_template_versions TO revioten_app;

-- +goose Down
REVOKE UPDATE (form_number) ON format_template_versions FROM revioten_app;
ALTER TABLE format_templates DROP COLUMN print_layout_id;
DELETE FROM customer_print_layouts WHERE layout_id IN (SELECT id FROM print_layouts WHERE name = 'QCPC Koito');
DELETE FROM print_layouts WHERE name = 'QCPC Koito';
ALTER TABLE format_template_versions
    DROP CONSTRAINT format_template_versions_form_number_check,
    DROP CONSTRAINT format_template_versions_print_form_check,
    DROP COLUMN form_number,
    DROP COLUMN print_form;
