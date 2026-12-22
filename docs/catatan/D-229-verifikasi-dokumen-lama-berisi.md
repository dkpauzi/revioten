# D-229 · Tahap A: dokumen lama tanpa baris tidak bisa diverifikasi

- **Tanggal:** 17 Desember 2026
- **Keputusan:**
  - **D-229:** dokumen lama harus punya baris sebelum diverifikasi. Memutuskan E-151, opsi (a).
  - **D-230:** Project Leader dan Project Engineer ikut memverifikasi dokumen lama. Ini mengubah D-177 dan memutuskan pertanyaan utama E-156. Belum dibangun; caranya diputuskan sebelum Tahap D.
  - Brief v1.58.
- **Rencana:** Tahap A dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5).
- **Migrasi baru:** tidak ada.

## 1. Apa yang dibuat

- **Pengaman di server:** `VerifyMigration` (`internal/document/migrate.go`) menolak dokumen lama yang belum punya baris.
  - Penolakannya berupa masalah input `rows:required` dengan pesan "Enter the rows of the document before verifying it against the hard copy."
  - Riwayat revisi dari tabel hardcopy tidak dihitung sebagai isi.
- **Urutan pemeriksaan:**
  1. hak E-10;
  2. mode migrasi;
  3. baseline masih terbuka;
  4. pemverifikasi bukan orang yang memasukkan atau mengisi (D-177);
  5. **dokumen punya baris** (baru);
  6. menit usaha.
- **Teks layar dua bahasa:**
  - kunci `migrationVerifyNoRows` di `web/src/lib/i18n/en.ts` dan `id.ts`;
  - scope baru `migration` di `web/src/lib/errors.ts`, dipakai `web/src/lib/documents/MigrationPanel.svelte`.

  Kode `rows:required` juga dipakai saat menempel baris ("Send at least one row."), jadi teks khusus ini hanya berlaku di panel migrasi.
- **Help:** satu tip baru di bab dokumen lama, kedua bahasa (`web/src/lib/help/en.ts`, `id.ts`).
- **Kontrak API:** deskripsi `verifyMigration` di `api/openapi.yaml` sekarang menyebut syarat baris (D-229) dan scan opsional (D-186). Sebelumnya masih tertulis scan wajib. Kode hasil generate tidak berubah, karena deskripsi tidak masuk ke kode.
- **Test:**
  - `TestMigrateLegacyDocument` mencoba memverifikasi dokumen kosong lebih dulu;
  - Vitest untuk teks khusus panel migrasi (`errors.spec.ts`);
  - E2E M7: penyusun mengisi satu baris sebelum CP diverifikasi, dan pemverifikasi kedua ditolak saat memverifikasi PFD lama yang masih kosong (SH-CH-060).
- **Dokumen:**
  - brief v1.58 (D-229, D-230, status D-177);
  - `docs/evaluasi-desain.md` (E-151 Diputuskan, E-156 Diputuskan sebagian);
  - `CLAUDE.md`.

## 2. Yang berbeda dari rencana, dan alasannya

- E-152 (CP menunggu PFD set-nya) tidak ikut, karena belum disetujui pemilik. Laporan audit menyebutnya ikut "bila disetujui".
- Next step yang masih menyuruh verifikasi sebelum mengisi (K-1) tetap untuk Tahap B. Sekarang server menolak verifikasi dokumen kosong, jadi perbaikan K-1 makin perlu.

## 3. Cara mengulang dari nol

1. `docker compose up -d`, lalu jalankan server (`go run ./cmd/revioten`).
2. Dengan akun admin, nyalakan **Migration mode** (Admin → Settings), lalu buat dua akun berperan PPAP Engineer.
3. Dengan akun pertama:
   - buka Documents → **Legacy documents**, pilih customer;
   - hilangkan centang **One set (same running number)**, lalu isi hanya baris PFD: nomor, revisi, tanggal berlaku, dan nama di hardcopy;
   - centang model, lalu tekan **Enter the set**.
4. Dengan akun kedua:
   - buka PFD itu dari papan status;
   - tekan **Baseline** di toolbar (panel **Migration baseline**), lalu **Verify against the hard copy**;
   - hasilnya: "The document has no rows yet. Enter the content as on the hard copy before verifying it."
5. Dengan akun pertama, isi langkah PFD di tabel.
6. Dengan akun kedua, verifikasi lagi. Statusnya menjadi Released (migrated).

Test:
- `go test ./internal/document/ -run TestMigrateLegacyDocument`;
- `npm --prefix web test`;
- `npm --prefix web run test:e2e` (berkas `m7-migration.test.ts`).

## 4. Konsep yang dipelajari

- **Pengaman di server, bukan hanya di layar.** Tombol di layar bisa disembunyikan, tetapi API tetap bisa dipanggil langsung (curl, integrasi). Aturan yang melindungi data rilis ditaruh di layanan, satu tempat untuk semua klien (R-API-01).
- **Mencegah lebih murah daripada memperbaiki.** Revisi terbit tidak bisa diubah (R-REV-02, trigger database). Dokumen kosong yang sempat terbit hanya bisa diisi lewat permintaan perubahan dan revisi berikutnya. Karena itu pemeriksaannya dipasang sebelum snapshot dibuat.
- **Masalah per field dan teks per formulir.**
  - Server mengirim `field` dan `code` (R-API-13), dan layar memetakan pasangan itu ke teks dua bahasa.
  - Bila pasangan yang sama berarti lain di formulir lain, pakai scope (`problemText(detail, 'migration')`). Dengan begitu teks satu formulir tidak bocor ke formulir lain.
- **Test dulu.** Test baru gagal dengan "dapat `<nil>`" (dokumen kosong lolos), lalu lulus sesudah satu `if` ditambahkan.

## 5. Asumsi

- **Baris tanpa isi tetap dihitung baris.** Dokumen lama tidak dibersihkan sebelum migrasi (R-MIG-01), dan pemverifikasi yang mencocokkan isinya dengan hardcopy. Server hanya menolak dokumen yang sama sekali belum punya baris.
- **Urutan pemeriksaan:** orang yang tidak boleh memverifikasi mendapat jawaban itu dulu, sebelum pesan tentang isi. Jadi penyusun tidak diminta mengisi lalu tetap ditolak.

## 6. Temuan desain

- **Tidak ada temuan baru.** E-151 diputuskan (D-229). E-156 diputuskan sebagian (D-230): cara memberi haknya, opsi (b) hak baru atau (c) E-10 untuk peran Project Leader, ditanyakan sebelum Tahap D.
- **Catatan lingkungan (bukan temuan desain):** di container cloud, Docker Hub menolak unduhan image (`429 Too Many Requests`). Image PostgreSQL 18.6 diambil dari mirror resmi `mirror.gcr.io` lalu diberi nama `postgres:18.6`. Node 24.22.1 dipasang dari nodejs.org dengan checksum SHA-256 yang dicocokkan.

## 7. Status test

- Go: semua 29 paket lulus (`go test -count=1 ./...`), `go vet` dan `gofmt` bersih.
- Vitest: 197 lulus. svelte-check: 0 error.
- E2E: 79 lulus dan 1 gagal (`help.test.ts`), dengan `m7-migration.test.ts` yang diubah ikut lulus.
- Kegagalan `help.test.ts` sudah ada sebelum perubahan ini:
  - langkahnya: sesudah tautan daftar isi diklik, bab Accounts tidak berada di layar (`toBeInViewport`);
  - dijalankan sendiri pada kode ini: 1 gagal, 2 lulus;
  - dengan teks Help sebelum perubahan: 3 gagal, 2 lulus.

  Dugaan, belum diperiksa: gambar di bab atas selesai dimuat sesudah halaman bergulir, sehingga bab Accounts terdorong ke bawah. Test ini tidak dilewati atau dimatikan. Perbaikannya diusulkan masuk Tahap B.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi Go `checkHasRows(rows []Row) *problem.Problem`:
- bila daftar kosong, kembalikan masalah `rows` dengan kode `required`;
- bila tidak kosong, kembalikan `nil`.

Lalu tulis satu test tabel dengan dua kasus: kosong dan satu baris. Bandingkan dengan pemeriksaan di `VerifyMigration` (`internal/document/migrate.go`).
