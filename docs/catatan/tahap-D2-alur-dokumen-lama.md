# Tahap D2 · Menu dokumen lama yang berurutan: lima langkah, PFD langsung terbuka, dan urutan panel

- **Tanggal:** 23 Desember 2026
- **Rencana:** Tahap D dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5), bagian kedua. Rencananya disetujui pemilik ("Setuju, jalankan"), termasuk E-158 opsi (a).
- **Keputusan yang dibangun:** D-237 (brief v1.65). Aturan migrasi D-215 sampai D-217, D-186, D-229, dan D-231 sampai D-233 tidak berubah.
- **Tidak berubah:** database, server, dan kontrak API. Semua data yang dibutuhkan sudah ada di API.

## 1. Apa yang dibuat

### Lima langkah di Legacy documents (`web/src/routes/migration/+page.svelte`)

- **Ready to migrate?** sekarang daftar bernomor di bawah pilihan customer: Migration mode, Form set, Models, Processes, dan Legacy numbers.
- Setiap langkah bertanda **Done**, **Not ready**, atau **Optional**, dan yang belum siap menautkan ke halaman untuk membereskannya.
- **Legacy numbers** menulis jumlah nomor terdaftar yang belum punya dokumen. Langkah ini opsional, karena **Enter one set** juga mendaftarkan nomor baru.
- Logikanya di `readySteps` (`web/src/lib/migration.ts`), terpisah dari halaman supaya bisa dites.

### Rincian form set yang belum terbit (E-158 opsi a)

- Bila form set belum terbit, langkah 2 merinci status ketiga format template, hak yang dibutuhkan untuk menerbitkan form set, dan orang yang persetujuannya masih ditunggu.
- Datanya dari `GET /api/v1/form-sets`, yang hanya dibaca bila form set memang belum terbit. Logikanya di `formSetGap` (`web/src/lib/migration.ts`).

### Sesudah Enter one set

- PFD set itu langsung terbuka. Set tanpa PFD membuka dokumen pertamanya.
- Pesan "… entered" ikut terbawa dan tampil di halaman dokumen.
- **Back to Legacy documents** kembali ke menu dengan customer yang sama. Pilihan customer sekarang ikut di alamat (`/migration?customer=…`), jadi tombol Back browser juga kembali ke sana.

### Panel Migration baseline (`web/src/lib/documents/MigrationPanel.svelte`)

- **Check history** ada di atas, supaya catatan Return langsung terlihat.
- Di bawahnya lima langkah bernomor:
  1. Data on the hard copy
  2. Revision history from the legacy table
  3. Preview
  4. Scan of the hard copy (optional)
  5. Ready for check, atau Verify dan Return bagi pemeriksa
- Unggah scan pindah dari panel **Revisions** ke langkah 4. Rilis biasa tetap mengunggah scan di **Revisions**. Keduanya memakai komponen yang sama, `web/src/lib/documents/ScanUpload.svelte`.
- Sesudah baseline diverifikasi, nomor langkah dan Preview tidak tampil; datanya tetap bisa dibaca.

### Perbaikan lain

- **K-13:** di tabel **Revisions**, judul kolom "Signed scan" dan "Changes" tertukar dengan isinya. Sekarang sesuai.
- **Help:** bab Legacy documents dan Checking a legacy document diperbarui di dua bahasa. Gambar yang diganti: `migration`, `legacy-check`, `document-control` (K-13), dan `versions` (masih memuat teks sebelum Tahap B).

## 2. Cara mengulang dari nol

1. Jalankan server (`go run ./cmd/revioten`). Dengan akun admin, nyalakan **Migration mode** di Admin → Settings.
2. Login sebagai PPAP Engineer, buka Documents → **Legacy documents**, lalu pilih customer.
3. Bereskan langkah yang bertanda **Not ready**. Untuk melihat rincian form set, pilih customer yang form set-nya belum terbit.
4. Isi **Enter one set** dengan satu nomor, lalu tekan **Enter the set**. PFD-nya terbuka.
5. Tekan **Baseline** di toolbar dan ikuti kelima langkahnya.
6. Tekan **Back to Legacy documents**. Customer yang sama masih terpilih, dan papan menampilkan set yang baru.

## 3. Konsep yang dipelajari

**Membawa pesan ke halaman berikutnya**
- Pesan hasil aksi biasanya variabel di halaman itu, jadi hilang saat pindah halaman.
- `goto(alamat, { state: { notice } })` menitipkan data ke riwayat browser, dan halaman tujuan membacanya dari `page.state`.
- Pesan tidak masuk ke alamat, dan hilang bila halaman dimuat ulang. Itu cocok untuk pesan sekali tampil.
- Pilihan customer kebalikannya: harus bertahan saat dimuat ulang, jadi disimpan di alamat.

**Keadaan dihitung, bukan disimpan**
- `readySteps` dan `formSetGap` adalah fungsi murni: masukannya jawaban API, hasilnya keadaan langkah.
- Karena tidak menyentuh layar, keduanya dites tanpa browser.

**Komponen bersama dengan callback**
- `ScanUpload` tidak menampilkan pesannya sendiri, tetapi mengirimnya lewat `onresult`.
- Dengan begitu setiap panel tetap punya satu tempat pesan.

## 4. Keputusan kecil dan alasannya

- **Pilihan customer tetap di atas kelima langkah.** Rencana audit menaruh customer di langkah 3, tetapi form set di langkah 2 sudah bergantung pada customer.
- **Tautan rincian form set menuju halaman, belum ke versinya.** Halaman Format templates ditata ulang di Tahap C, jadi tautan langsung lebih tepat dibuat di sana.

## 5. Asumsi

- Set tanpa PFD membuka dokumen pertamanya (urutan PFD, PFMEA, CP). Sudah ditulis di rencana dan D-237.
- Mengunggah scan sesudah Ready for check tidak menghapus tandanya, karena D-232 hanya menyebut baris, header, dan riwayat revisi. Perilaku ini tidak berubah dari D1.

## 6. Temuan

- Tidak ada temuan desain baru. E-158 diputuskan (D-237).
- **E-154 tetap terbuka dan sekarang lebih terlihat:** langkah 1 panel menampilkan data hardcopy, tetapi salah ketiknya belum bisa dibetulkan.
- **K-14, terbuka:** keterangan di Form sets masih menulis bahwa hanya admin yang mengubah form set (sejenis K-4).
- **UML tertinggal, tidak diubah:** diagram U4-C2 (`docs/uml/U4-activity.puml`) masih memakai alur sebelum D1, yaitu tanpa **Ready for check** (D-232), **Return** (D-233), dan pemeriksa V-4 (D-231). U4-C1 belum menyebut bahwa PFD langsung terbuka (D-237). Memperbaruinya butuh permintaan pemilik.

## 7. Status test

Dijalankan di komputer pemilik (Windows), 23 Desember 2026:

| Test | Hasil |
|---|---|
| Vitest (`npm --prefix web test`) | 31 berkas, 223 test lulus. Delapan test baru untuk `readySteps` dan `formSetGap` ditulis dulu dan gagal dulu |
| `npm --prefix web run check` | 0 error, 0 peringatan |
| E2E penuh (`npm --prefix web run test:e2e`) | 80 dari 80 lulus |
| Test Go | Tidak dijalankan ulang, karena tidak ada kode Go, SQL, atau kontrak yang berubah |

Yang ditambah di E2E:

- `web/e2e/m7-migration.test.ts`: urutan langkah, PFD langsung terbuka, tautan kembali dengan customer yang sama, urutan panel, Preview, unggah scan di panel, dan kolom K-13.
- `web/e2e/formsets.test.ts`: rincian form set yang belum terbit.

Tur otomatis lokal (`web/tour/alur.tour.ts`, tidak di-commit) belum mengikuti Tahap D1 dan D2, jadi berhenti di langkah dokumen lama.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi `readySteps(o, freeNumbers)` dalam TypeScript.

- **Masukan:** `migration_mode` dan `form_set_published` (boolean), `models` dan `processes` (angka), dan `freeNumbers` (angka).
- **Hasil:** lima objek `{ key, state }` berurutan.
- **Aturan:** langkah nomor lama tidak pernah berkeadaan `open`.

Lalu tulis satu test untuk kasus "mode mati dan belum ada model". Bandingkan dengan `web/src/lib/migration.ts` dan `web/src/lib/migration.spec.ts`.
