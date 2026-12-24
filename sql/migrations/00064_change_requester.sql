-- D-244 · Akun pemohon perubahan.
--
--   E-3 dan E-4        E-3 kini hanya berarti mengajukan satu permintaan
--                      perubahan dan mengurusnya selama masih diajukan.
--                      Perubahan surut SQAM, perubahan logo, yokoten, dan
--                      review berkala butuh E-4 (U3 bagian 3). Setiap peran
--                      yang sudah memegang E-3 ikut mendapat E-4, jadi tidak
--                      ada akun yang kehilangan pekerjaan.
--   peran baru         Change requester (Pemohon perubahan): hak dasar L-1
--                      sampai L-3 dan E-3, untuk semua customer. Tanpa L-4 ia
--                      hanya melihat dokumen terbit dan permintaannya sendiri.
--   requests_only      satu aturan "orang ini hanya pemohon" untuk laporan
--                      kinerja: ia memegang E-3 tetapi tidak memegang E-4.

-- +goose Up
INSERT INTO role_permissions (role_id, permission_code)
SELECT role_id, 'E-4' FROM role_permissions WHERE permission_code = 'E-3'
ON CONFLICT DO NOTHING;

-- Peran baru tampil sesudah Manager. Peran aktif lain bergeser satu; peran lama
-- (nomor urut di atas 100, D-199) tidak ikut.
UPDATE roles SET sort_order = sort_order + 1 WHERE sort_order BETWEEN 5 AND 99;
INSERT INTO roles (id, level, sort_order, name_en, name_id, builtin, group_scope)
VALUES ('change_requester', 'edit', 5, 'Change requester', 'Pemohon perubahan', true, false);
INSERT INTO role_permissions (role_id, permission_code)
VALUES ('change_requester', 'L-1'), ('change_requester', 'L-2'), ('change_requester', 'L-3'), ('change_requester', 'E-3');

-- +goose StatementBegin
CREATE FUNCTION requests_only(person uuid) RETURNS boolean
LANGUAGE sql STABLE AS $$
    SELECT coalesce(bool_or(rp.permission_code = 'E-3'), false) AND NOT coalesce(bool_or(rp.permission_code = 'E-4'), false)
    FROM accounts a
    JOIN account_roles ar ON ar.account_id = a.id
    JOIN role_permissions rp ON rp.role_id = ar.role_id
    WHERE a.person_id = person
$$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION requests_only(uuid) TO revioten_app;

-- +goose Down
DROP FUNCTION requests_only(uuid);
DELETE FROM account_roles WHERE role_id = 'change_requester';
ALTER TABLE role_permissions DISABLE TRIGGER role_permissions_guard;
DELETE FROM role_permissions WHERE role_id = 'change_requester';
ALTER TABLE role_permissions ENABLE TRIGGER role_permissions_guard;
ALTER TABLE roles DISABLE TRIGGER roles_guard;
DELETE FROM roles WHERE id = 'change_requester';
ALTER TABLE roles ENABLE TRIGGER roles_guard;
UPDATE roles SET sort_order = sort_order - 1 WHERE sort_order BETWEEN 6 AND 99;
