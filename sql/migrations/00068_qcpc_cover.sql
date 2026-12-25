-- Sesi Q4 · Pilihan cover QCPC (D-248, D-252).
--
-- Cetakan QCPC punya dua pilihan: cover internal ditambah lembar depan QCPC
-- ('internal_qcpc'), atau hanya lembar depan QCPC ('qcpc').
--
--   customers.qcpc_cover   pilihan bawaan customer, diatur PPAP Engineer di
--                          Print layouts. Kosong berarti belum diatur: cover
--                          mengikuti layout format, yaitu cover internal
--                          ditambah lembar depan QCPC.
--   print_logs.cover       cover yang dipakai cetakan itu (M6.6). Kosong untuk
--                          form lain dan untuk cetakan sebelum migrasi ini.
--
-- Role aplikasi sudah boleh menulis kedua tabel (migrasi 00005 dan 00040).
-- Catatan cetak tetap hanya bisa ditambah.

-- +goose Up
ALTER TABLE customers
    ADD COLUMN qcpc_cover text,
    ADD CONSTRAINT customers_qcpc_cover_check CHECK (qcpc_cover IN ('internal_qcpc', 'qcpc'));
ALTER TABLE print_logs
    ADD COLUMN cover text,
    ADD CONSTRAINT print_logs_cover_check CHECK (cover IN ('internal_qcpc', 'qcpc'));

-- +goose Down
ALTER TABLE print_logs
    DROP CONSTRAINT print_logs_cover_check,
    DROP COLUMN cover;
ALTER TABLE customers
    DROP CONSTRAINT customers_qcpc_cover_check,
    DROP COLUMN qcpc_cover;
