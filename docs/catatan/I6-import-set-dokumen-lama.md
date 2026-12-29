# I6 · Import set dokumen lama dari Excel (D-256)

- **Tanggal:** 29 Desember 2026
- **Permintaan:** "Usulan 4 jalankan", lalu "Setuju jalankan" pada rencananya. Usulan 4 adalah temuan E-195: setiap set dokumen lama harus diketik satu per satu di **Enter one set**, padahal dokumennya ratusan.
- **Keputusan yang dibangun:** D-256, import set dokumen lama dari berkas Excel. Ini menjawab E-195 (opsi a) dan menambah satu kalimat di R-MIG-02.
- **Migrasi baru:** tidak ada. Hanya satu query baru di `sql/queries/migration.sql`.
- **Tidak diimpor:** isi baris, riwayat revisi, dan scan hardcopy. Ketiganya tetap dikerjakan di halaman dokumen.

## 1. Apa yang dibuat

### Server

**Satu jalan untuk Enter one set dan import**
- Bagian tengah `MigrateSet` dipindah ke fungsi baru `enterSet` di `internal/document/migrate_set.go`. Fungsi ini mendaftarkan nomor yang belum ada, memeriksa bahwa nomornya satu set, lalu membuat setiap dokumen lewat `migrateOne`.
- `MigrateSet` (layar Enter one set) dan `ImportSets` (berkas Excel) sama-sama memanggil `enterSet`. Jadi aturan dan pesan errornya sama di kedua tempat.

**Import set** (`internal/document/migrate_import.go`)
- `SetImportTemplate` membuat berkas template: sheet **Sets** berisi 15 judul kolom, dan sheet **Help** yang menjelaskan setiap kolom. Kolom tanggal bertipe teks, supaya `2025-03-10` tidak diubah Excel.
- `ImportSets(actor, data, commit)` membaca berkas lalu memeriksa setiap baris:
  1. **Customer:** kode sekarang atau kode lama, lalu hak E-10 untuk customer itu.
  2. **Dokumen:** dokumen yang keempat kolomnya kosong tidak dibuat, jadi satu baris boleh hanya berisi PFD.
  3. **Nomor:** huruf besar dan spasi dirapikan. Revisi diambil dari akhir nomor (`SH-AB-010-02` menjadi nomor `SH-AB-010` revisi 2).
  4. **Nomor tanpa revisi:** bila sudah ada di register, revisi awal register yang dipakai (D-225). Bila belum ada, baris ditolak.
  5. **Nomor ganda:** nomor yang sudah muncul di baris sebelumnya ditolak, dengan menyebut barisnya.
  6. **Model dan part number:** dicari menurut nama. Nama yang persis menang, lalu nama yang sama tanpa membedakan huruf besar kecil. Model EOL ditolak. Part number harus milik salah satu model di baris itu.
  7. **Sudah ada:** set yang semua dokumennya sudah ada dilewati (`existing`). Set yang hanya sebagian ada ditolak, dengan petunjuk mengosongkan kolom dokumen yang sudah ada.
  8. **Masuk:** set dimasukkan lewat `enterSet` dalam transaksinya sendiri.
- **Preview** (`commit` false) menjalankan transaksi yang sama, lalu membatalkannya dengan sengaja (`errPreview`). Laporannya sama dengan Import, tanpa menyimpan apa pun. Preview tidak butuh Migration mode.
- **Import** (`commit` true) butuh Migration mode. Bila mode mati, seluruh berkas ditolak sebelum baris pertama.
- Penolakan dari aturan Enter one set diterjemahkan ke judul kolom berkas oleh `setField`. Contoh: `documents.cp.effective_date` menjadi `CP effective date`.
- Tanggal dibaca mentah (`RawCellValue`). Angka tanggal Excel diubah ke `YYYY-MM-DD`; teks lain diperiksa aturan tanggal Enter one set.
- Batas: berkas paling besar 5 MB, paling banyak 500 set.

**Bantuan di paket nomor** (`internal/numbering`)
- `CustomersByCode` (dulu `customersByCode`) sekarang dipakai juga oleh import set.
- `LegacyTextReader` (berkas baru `legacy_text.go`) membaca teks nomor lama menurut pola nomor yang berlaku: nomornya, revisinya bila ada, dan apakah teksnya nomor yang sah.

**Query baru**
- `FindLegacyNumbers` di `sql/queries/migration.sql`: nomor satu customer yang sudah ada di register, beserta revisi awalnya dan apakah sudah punya dokumen.

**API**
- `GET /api/v1/migration/set-import-template` (`getLegacySetImportTemplate`).
- `POST /api/v1/migration/set-imports?commit=` (`importLegacySets`), berkas dikirim sebagai multipart `file`.
- Laporannya `LegacySetImport`: baris, jumlah baru, sudah ada, salah, dan apakah disimpan. Setiap baris (`LegacySetImportRow`) membawa nomor baris Excel, kode customer, nomor dokumen, status, dan masalahnya. Field setiap masalah berisi judul kolom.
- Handler tipis di `internal/server/setimport.go`.

### Layar
- Halaman baru **Import sets of legacy documents** (`/migration/import`, `web/src/routes/migration/import/+page.svelte`): **Download the template**, pilih berkas, **Preview**, lalu **Import**.
- Tombol **Import sets from Excel** di bagian atas halaman Legacy documents. Halaman import tidak masuk menu (aturan halaman import).
- Selama Migration mode mati, halaman memberi tahu bahwa Preview tetap bisa, dan tombol Import nonaktif.
- Masalah satu baris ditulis bersama judul kolomnya, misalnya `Models: C-99 is not a model of CH.`, supaya mudah dicari di Excel.
- Teks layar baru ada di `en.ts` dan `id.ts` (kunci `legacyImport...`).

### Help dan dokumen
- Bab **Legacy documents**: satu langkah baru untuk import set, dan satu tip tentang Preview, Import, dan unggah ulang. Bab **Filling the data again after a database reset**: langkah terakhir mengimpor set. Keduanya dalam dua bahasa.
- Brief v1.83 (D-256, R-MIG-02), `docs/evaluasi-desain.md` (E-195 diputuskan, E-196 baru), CLAUDE.md (baris perintah I6), `docs/panduan/reset-database.md` (urutan import ke-6), dan `docs/panduan/prompt-pindah-ke-lokal.md`.

## 2. Yang berbeda dari rencana, dan alasannya

- **Satu baris, satu transaksi, tanpa satu set berjalan (`OneSet` mati).** Berkas selalu memuat setiap nomor, jadi nomor tidak perlu diturunkan dari nomor berjalan.
- **Nomor yang ditulis dua kali di berkas** ditolak di baris kedua. Rencana tidak menyebutnya, tetapi tanpa ini Preview melaporkan dua set "baru" untuk nomor yang sama, lalu Import menolak salah satunya.
- **Model EOL ditolak.** Enter one set juga tidak menawarkan model EOL.

## 3. Cara mengulang dari nol

1. **Siapkan data.** Customer dan model (Master data → Customers, atau import I5), proses, dan form set terbit untuk customer itu.
2. **Nyalakan Migration mode** di Admin → Settings, dengan password admin (D-255).
3. **Buka halamannya.** Login dengan akun PPAP Engineer, Documents → **Legacy documents** → **Import sets from Excel**.
4. **Isi template.** Tekan **Download the template**, buka sheet Sets, lalu isi satu set per baris dengan data karangan. Contoh:
   - Customer code `AB`, Models `K-125`;
   - PFD `SH-AB-010-02`, `2025-03-10`, `Budi Santoso`, `Siti Aminah`;
   - kolom PFMEA dan CP boleh dikosongkan.
5. **Preview.** Pilih berkasnya lalu tekan **Preview**. Tidak ada yang tersimpan; periksa baris yang salah.
6. **Import.** Tekan **Import**. Set yang benar masuk, dan papan Legacy documents menampilkan setiap dokumen di revisinya.
7. **Unggah lagi.** Tekan **Preview** sekali lagi: set tadi kini berstatus "Already entered, not changed".
8. **Lewat test:** `TESTCONTAINERS_RYUK_DISABLED=true go test ./internal/document/ -run TestImportLegacySets -v`.

## 4. Konsep yang dipelajari

**Preview dengan transaksi yang dibatalkan**
- Cara paling jujur menjawab "apakah baris ini akan masuk?" adalah mencoba memasukkannya.
- Preview menjalankan aturan yang sama di dalam transaksi, lalu mengembalikan error buatan (`errPreview`). `db.WithTx` lalu menjalankan ROLLBACK.
- Nomor, dokumen, audit log, dan email yang sempat ditulis ikut hilang, karena semuanya di transaksi yang sama.
- Laporan Preview karena itu sama dengan hasil Import, tanpa menulis aturan pemeriksaan kedua kali.

**Satu transaksi per baris**
- Bila seluruh berkas satu transaksi, satu baris salah membatalkan semuanya.
- Dengan satu transaksi per baris, baris yang salah ditolak sendiri, dan baris lain tetap masuk.

**Idempoten: aman diulang**
- Set yang semua dokumennya sudah ada dilewati, bukan ditolak.
- Berkas yang sama bisa diunggah lagi, misalnya sesudah database direset, tanpa membuat dokumen ganda.

**Menyesuaikan pesan ke tempat orang membacanya**
- Aturan Enter one set memberi nama field API (`documents.cp.effective_date`).
- Orang yang membaca laporan import melihat berkas Excel, jadi namanya diganti ke judul kolom (`CP effective date`).
- Aturannya tetap satu; hanya alamat pesannya yang diterjemahkan.

**Tanggal di Excel**
- Excel menyimpan tanggal sebagai angka hari sejak 1900, misalnya 45726.
- Dibaca mentah, angka itu diubah ke `YYYY-MM-DD` dengan `excelize.ExcelDateToTime`.
- Template membuat kolom tanggal bertipe teks, supaya tulisan `2025-03-10` tidak diubah Excel.

## 5. Asumsi

- **Format set hasil import memakai form set customer** (atau form set bawaan), seperti isian awal Enter one set (ASUMSI E-196 di `internal/document/migrate_import.go`). Set dengan format lain, misalnya QCPC Koito, dimasukkan lewat Enter one set.
- **Nama model dan part number dicocokkan persis dulu, lalu tanpa membedakan huruf besar kecil.**
- **Satu berkas boleh memuat beberapa customer.** Hak E-10 diperiksa per customer.
- **Template tidak memuat baris contoh**, supaya baris contoh tidak ikut terimpor.

## 6. Temuan

- **E-195 (Sulit dibangun):** diputuskan oleh D-256, opsi (a).
- **E-196 (Celah, Terbuka):** berkas import tidak punya kolom format, padahal Enter one set bisa memilih format per set (D-248). Dipakai sementara: form set customer.

## 7. Status test

**Go**
- `TestImportLegacySets` (`internal/document/migrate_import_test.go`, baru). Isinya:
  - judul kolom template, sheet Help, dan template ditolak tanpa E-10;
  - Preview saat Migration mode mati memberi laporan lengkap, tanpa nomor dan dokumen baru;
  - tujuh jenis baris salah: customer tidak dikenal, model tidak dikenal, nomor baru tanpa revisi, nomor ganda di berkas, dokumen tanpa nomor, tanggal tidak sah, dan part number milik model lain;
  - baris kosong dilewati tanpa laporan;
  - Import ditolak saat mode mati, dan Preview ditolak tanpa E-10;
  - Import memasukkan tiga set dengan revisi dari akhir nomor, revisi awal register untuk nomor tanpa revisi, dan tanggal dari sel tanggal Excel;
  - satu baris menjadi satu batch nomor;
  - unggah ulang memberi `existing`;
  - set yang sebagian sudah ada ditolak dengan petunjuknya;
  - berkas bukan Excel dan berkas tanpa set ditolak utuh.
- Test sempat dirusak dengan sengaja (pembacaan tanggal Excel dimatikan). Lima pemeriksaan gagal, lalu kodenya dikembalikan.
- Diperbarui: dua baris di tabel izin per operasi (`internal/server/permissions_test.go`).
- Seluruh `go test ./...` lulus: 29 paket bertest, termasuk uji performa. `go vet` dan `gofmt` bersih.

**Frontend dan E2E**
- Vitest 34 berkas, 265 test lulus. svelte-check 0 error.
- E2E 94 lulus dari 94.
- `help:shots` lulus. Gambar bab Legacy documents (`migration.png`, dua bahasa) diperbarui karena ada tombol baru; gambar lain hanya berbeda penghalusan huruf, jadi tidak di-commit.
- `web/e2e/migration-import.test.ts` (baru), dengan fixture karangan `web/e2e/fixtures/legacy-sets-import.xlsx` (customer CH dan model C-1 dari test m5). Alurnya:
  1. template diunduh;
  2. Preview memberi 2 set baru dan 1 baris salah (model C-99);
  3. Import memasukkan keduanya;
  4. unggah ulang memberi 2 "sudah masuk";
  5. papan Legacy documents menampilkan revisi 2, 3, 5, dan 1.
- Halaman baru ditambahkan ke `responsive.test.ts` dan `shapes.test.ts`.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi Go `excelDate(text string) string`:
- teks kosong dikembalikan kosong;
- teks yang sudah berbentuk `2006-01-02` dikembalikan apa adanya;
- teks yang berupa angka 1 atau lebih dibaca sebagai tanggal Excel dengan `excelize.ExcelDateToTime(v, false)`, lalu ditulis sebagai `YYYY-MM-DD`;
- teks lain dikembalikan apa adanya, supaya aturan tanggal yang menolaknya.

Lalu tulis satu test tabel dengan empat kasus: `""`, `"2025-03-10"`, `"45726"`, dan `"10/03/2025"`. Hitung sendiri dulu tanggal untuk 45726, lalu bandingkan dengan fungsi `excelDate` di `internal/document/migrate_import.go`.
