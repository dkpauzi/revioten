-- D-228: PFMEA v2, Control Plan v2, dan set AIAG-VDA tampil lagi.
--
-- D-218 (migrasi 00054) menyembunyikan ketiganya supaya pekerjaan fokus ke
-- form tipe Tokairika. Pemilik meminta keduanya aktif kembali (30 November
-- 2026: "aktifkan kembali untuk format PFMEA v2 dan Control plan v2 nya"),
-- beserta set AIAG-VDA supaya bisa dipilih customer. Saklar hidden tetap ada:
-- PPAP Engineer masih bisa menyembunyikannya lewat layar.

-- +goose Up
UPDATE format_templates SET hidden = false
WHERE name IN ('PFMEA v2', 'Control Plan v2') AND customer_id IS NULL;
UPDATE form_sets SET hidden = false WHERE key = 'aiag_vda';

-- +goose Down
UPDATE format_templates SET hidden = true
WHERE name IN ('PFMEA v2', 'Control Plan v2') AND customer_id IS NULL;
UPDATE form_sets SET hidden = true
WHERE key = 'aiag_vda'
  AND NOT EXISTS (SELECT 1 FROM customers c WHERE c.default_form_set_id = form_sets.id);
