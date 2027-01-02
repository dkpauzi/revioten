# D-254 dan D-255 · Ubah data dokumen lama sebelum dikunci, dan password Mode migrasi

- **Tanggal:** 29 Desember 2026
- **Permintaan:** "karena sekarang masih migrasi dan ada kemungkinan ada kesalahan input data atau typo. semua hal masih bisa di edit. tapi begitu di loc karena migrasi sudah selesai baru tidak bisa di edit lagi. dan peng aktifan model migrasi pakai pass atau apa gitu biar lebih aman". Dari empat usulan Claude Code dipilih: "Mulai usulan 1 dan 3".
- **Keputusan yang dibangun:**
  - D-254: data hardcopy dokumen lama bisa dibetulkan sampai dokumen diverifikasi. Ini menjawab temuan lama E-154 (opsi a);
  - D-255: menyalakan Mode migrasi butuh password admin yang diketik lagi. Ini mengubah R-MIG-06.
- **Migrasi baru:** `sql/migrations/00069_legacy_edit.sql`.
- **Belum dibangun (menunggu):**
  - usulan 2, salah ketik di nomor dokumen lama (E-194). Ini menyentuh aturan nomor (R-NUM-02), jadi ditanyakan dulu ke pemilik desain;
  - usulan 4, import set dokumen lama dari Excel (E-195). Arahnya sudah dipilih, dibangun di sesi lain.

## 1. Apa yang dibuat

### Database (migrasi 00069)

- Role aplikasi mendapat hak sekecil mungkin:
  - `UPDATE` hanya untuk empat kolom `document_baselines` (revisi, tanggal berlaku, Prepared by, Approved by);
  - `UPDATE` hanya untuk kolom `revision` di `document_revisions`;
  - `DELETE` di `document_models` dan `document_part_numbers`.
- Fungsi `legacy_scope_guard()` menolak (SQLSTATE 55000) kecuali dokumennya dokumen lama yang belum diverifikasi. Fungsi ini dipasang di tiga trigger:
  - `document_models_legacy_guard` (sebelum DELETE);
  - `document_part_numbers_legacy_guard` (sebelum DELETE);
  - `document_revisions_legacy_guard` (sebelum UPDATE kolom revision, hanya bila nilainya berubah).
- Trigger lama `document_baseline_reject_change` tetap menolak perubahan baseline sesudah verifikasi.
- Hasilnya: dokumen baru dan dokumen lama yang sudah terverifikasi tidak pernah kehilangan model atau part number, dan nomor revisinya tidak pernah diganti, juga bila seseorang mencoba lewat psql.

### Server

**D-254: Change the data**
- `ChangeBaseline` di `internal/document/migrate_edit.go`:
  - memeriksa hak E-10 untuk customer dokumen;
  - mengunci dokumen dengan `lockBaseline`: mode migrasi harus menyala, dan dokumennya draft dokumen lama yang belum diverifikasi;
  - memakai pemeriksaan yang sama dengan Enter one set (revisi 0 sampai 999, tanggal wajib, panjang nama, model dan part number milik customer itu);
  - menolak melepas part number yang dipakai bagian per PCB: "PN is used by the section X. Change the section first.";
  - bila tidak ada yang berubah, tidak menulis apa pun: tanda Ready for check tetap, dan tidak ada baris audit;
  - bila ada yang berubah: revisi draft dan dokumen ikut diganti, model dan part number diganti, `TouchDocument` menggeser `updated_at` (tanda Ready for check terhapus), lalu audit `document.baseline_changed` dengan isian "lama → baru" untuk setiap field yang berubah.
- Orang yang membetulkan data dihitung sebagai penyusun draft oleh fungsi `draft_prepared_by`, karena aksinya `document.%`. Jadi orang itu tidak bisa memeriksa dokumennya (D-177).
- Endpoint `PUT /api/v1/documents/{documentId}/migration/baseline` (operationId `changeMigrationBaseline`, body `BaselineChange`). Handler tipis di `internal/server/migration.go`.

**D-255: password Mode migrasi**
- `settings.Service` menerima pemeriksa password (`PasswordConfirmer`, dipenuhi `auth.Service.ConfirmPassword`).
- Hanya saat mode migrasi berpindah dari mati ke menyala:
  - password kosong ditolak `password:required`, dan tidak dihitung gagal login;
  - password salah ditolak `password:incorrect` dan dihitung gagal login, sama dengan tanda tangan digital;
  - mematikan mode, atau menyimpan saat mode sudah menyala, tidak butuh password.
- Password tidak pernah disimpan dan tidak ditulis ke audit log (R-SEC-14). Test memeriksanya.
- Field `password` ditambahkan ke `SystemSettingsUpdate` di kontrak.

### Layar

- **Panel Legacy document**, langkah 1 **Data on the hard copy**:
  - menampilkan juga model dan part number dokumen;
  - tombol **Change the data** untuk pemegang E-10 selama dokumen belum diverifikasi. Formulirnya berisi revisi, tanggal berlaku, Prepared by, Approved by, centang model (model customer yang belum EOL, ditambah model dokumen itu sendiri), dan centang part number model yang dicentang;
  - sesudah disimpan tampil pesan `role="status"`, dan riwayat pemeriksaan menulis bahwa isi berubah sesudah ditandai;
  - sesudah verifikasi tampil keterangan bahwa datanya terkunci.
- **Admin → Settings:** kotak **Your password** muncul hanya saat Mode migrasi baru dicentang dan belum tersimpan. Password dikosongkan sesudah disimpan.
- `errors.ts`: `password:required` dan `password:incorrect`.
- Label audit `document.baseline_changed`: "Legacy document data corrected" / "Data dokumen lama dibetulkan".
- Teks baru di `en.ts` dan `id.ts` dengan kunci yang sama.

### Help dan dokumen

- Bab **Legacy documents** dan **Filling the data again after a database reset** di kedua bahasa: password saat menyalakan mode, dan **Change the data** beserta batasnya.
- Brief v1.82 (D-254, D-255, R-MIG-06), `docs/evaluasi-desain.md` (E-154 diputuskan, E-192 sampai E-195 baru), CLAUDE.md, `docs/panduan/reset-database.md`, dan ringkasan di `docs/panduan/prompt-pindah-ke-lokal.md`.

## 2. Yang berbeda dari rencana, dan alasannya

- **`writeOnly` dihapus dari field password di kontrak.** Generator tipe TypeScript (@hey-api) membuang field `writeOnly` dari tipe permintaan, jadi layar tidak bisa mengirimnya. Field password lain di kontrak juga tidak memakai `writeOnly`.
- **Model dan part number ditampilkan di langkah 1.** Sebelumnya langkah ini hanya menampilkan empat field. Tanpa model dan part number, orang tidak bisa melihat apa yang akan dibetulkan.

## 3. Cara mengulang dari nol

1. **Jalankan server** (`go run ./cmd/revioten`), sehingga migrasi 00069 berjalan sendiri.
2. **Coba password Mode migrasi.** Login dengan akun admin, buka Admin → Settings, centang **Migration mode**:
   - tekan **Save** tanpa password: ditolak "Type your password.";
   - ketik password yang salah: ditolak "The password is not correct." (satu kali gagal login);
   - ketik password admin: tersimpan, dan kotak password hilang;
   - hilangkan centangnya lalu **Save**: mati tanpa password.
3. **Masukkan satu set lama.** Nyalakan lagi Mode migrasi. Dengan akun PPAP Engineer: Documents → **Legacy documents** → **Enter one set**.
4. **Betulkan datanya.** Di dokumen, buka **Baseline** di toolbar, lalu **Change the data** di langkah 1. Ganti misalnya Approved by, lalu **Save the data**. Admin → Audit log menampilkan "Legacy document data corrected" dengan nilai lama dan baru.
5. **Coba aturan empat mata.** Akun yang membetulkan data tidak mendapat tombol verifikasi. Akun PPAP Engineer atau Project Leader lain yang memverifikasi.
6. **Coba kunci di database.** Sesudah diverifikasi, perintah berikut harus gagal dengan SQLSTATE 55000:
   ```
   docker compose exec db psql -U revioten -d revioten -c "DELETE FROM document_models WHERE document_id IN (SELECT document_id FROM document_baselines WHERE verified_at IS NOT NULL)"
   ```

## 4. Konsep yang dipelajari

**GRANT per kolom**
- `GRANT UPDATE (a, b) ON t` memberi hak ubah hanya untuk kolom yang disebut.
- Query yang mencoba mengubah kolom lain ditolak `permission denied`, walaupun ada di tabel yang sama.
- Ini cara membatasi hak tanpa view atau fungsi tambahan.

**Trigger penjaga dengan `WHEN`**
- `BEFORE UPDATE OF revision ... WHEN (NEW.revision IS DISTINCT FROM OLD.revision)` hanya berjalan bila nilainya sungguh berubah.
- `IS DISTINCT FROM` memperlakukan NULL seperti nilai biasa, berbeda dengan `<>`.
- Satu fungsi trigger bisa dipakai beberapa tabel. `TG_TABLE_NAME` dan `TG_OP` memberi tahu tabel dan operasinya.

**Simpan yang sama berarti tidak berubah**
- Bila isian sama dengan data sekarang, server tidak menulis apa pun.
- Tanpa ini, menekan Save tanpa mengubah apa pun akan menghapus tanda Ready for check dan menulis audit kosong.

**Konfirmasi ulang untuk aksi penting**
- Sesi login membuktikan siapa yang memegang browser, bukan bahwa orangnya masih di depan layar.
- Mengetik password lagi memastikan orangnya hadir, untuk aksi yang membuka pintu besar.
- Password kosong tidak dihitung gagal login, supaya orang tidak terkunci karena lupa mengetik.

**Satu aturan, satu tempat**
- Pemeriksaan isian Change the data memakai fungsi yang sama dengan Enter one set. Pesan error di kedua tempat selalu sama.

## 5. Asumsi

- **Perubahan berlaku untuk satu dokumen** (ASUMSI E-192 di `internal/document/migrate_edit.go`). Dokumen lain di set dibetulkan sendiri-sendiri, karena bisa saja sudah diverifikasi.
- **Password yang diketik adalah password akun admin itu sendiri** (E-193, dikonfirmasi pemilik di D-257), bukan password khusus mode migrasi.
- **Riwayat revisi tidak masuk Change the data.** Riwayat sudah punya formulirnya sendiri di langkah 2.
- **Model EOL tetap bisa dipertahankan** bila sudah tertaut ke dokumen, tetapi tidak ditawarkan untuk ditambahkan.
- **Change the data hanya selama Mode migrasi menyala**, sama dengan pekerjaan dokumen lama lainnya (R-MIG-06).

## 6. Temuan

- **E-154 (Celah):** diputuskan oleh D-254, opsi (a).
- **E-192 (Ambigu, diputuskan D-258, 2 Januari 2027):** data dibetulkan per dokumen atau per set. Sekarang keduanya bisa: per dokumen di panelnya, per set lewat **Correct this set**.
- **E-193 (Ambigu, diputuskan D-257, 2 Januari 2027):** password akun admin atau password khusus. Yang dipakai: password akun admin.
- **E-194 (Celah, diputuskan D-258, 2 Januari 2027):** salah ketik di nomor dokumen lama. Dibangun sebagai **Correct this set** (`D-258-betulkan-set-dokumen-lama.md`).
- **E-195 (Sulit dibangun, Terbuka):** dokumen lama dimasukkan satu set demi satu set. Arah yang dipilih: import set dari Excel. Belum dibangun.

## 7. Status test

**Go**
- Seluruh `go test ./...` lulus: 29 paket bertest, termasuk uji performa. `go vet` dan `gofmt` bersih.
- Test baru:
  - `TestChangeBaseline` (`internal/document/legacy_edit_test.go`): membetulkan semua field; simpan tanpa perubahan tidak menghapus tanda dan tidak menulis audit; pengubah data tidak bisa memeriksa; semua pemeriksaan isian; Viewer ditolak; mode mati ditolak; part number bagian per PCB tidak bisa dilepas; sesudah verifikasi ditolak; DELETE dan UPDATE lewat SQL ditolak 55000;
  - `TestModelsOfNewDocumentLocked`: model dokumen baru tidak bisa dilepas lewat SQL;
  - `TestMigrationModePassword` (`internal/settings`): password kosong, salah, dan benar; hanya satu pemeriksaan dihitung; tanpa password saat mematikan; password tidak masuk audit log.
- Diperbarui: tabel izin per operasi (`internal/server/permissions_test.go`) dan `TestSystemSettingsEndpoints` (password diteruskan dan tidak dikembalikan).

**Frontend dan E2E**
- Vitest 34 berkas, 265 test lulus. svelte-check 0 error.
- E2E 93 lulus dari 93. `m7-migration.test.ts` sekarang menjalankan juga:
  1. Save tanpa password ditolak, password salah ditolak, password admin diterima;
  2. **Change the data** menambah approver yang terlewat, dan data baru tampil di langkah 1.
- `accounts-import.test.ts`, `m7-home.test.ts`, dan `help.shots.ts` mengetik password admin saat menyalakan mode.
- `help:shots` lulus. Gambar baru hanya berbeda penghalusan huruf, jadi tidak di-commit.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis migrasi goose kecil untuk tabel `document_models(document_id, model_id)`. Isinya:
- `GRANT DELETE` untuk role `revioten_app`;
- satu fungsi trigger yang menolak DELETE dengan SQLSTATE `55000`, kecuali ada baris di `document_baselines` untuk dokumen itu dengan `verified_at IS NULL`;
- trigger `BEFORE DELETE ... FOR EACH ROW`;
- bagian `-- +goose Down` yang membuang semuanya dengan urutan terbalik.

Petunjuk: fungsi trigger untuk DELETE mengembalikan `OLD`, bukan `NEW`. Bandingkan hasilnya dengan `sql/migrations/00069_legacy_edit.sql`.
