# Help dan tur menurut tiga jalur (D-260, D-261)

- Tanggal: 2 Januari 2027
- Status: selesai.

## 1. Tujuan dan apa yang dibuat

Pemilik meminta Help yang menunjukkan langkah demi langkah untuk tiga pekerjaan (membuat dokumen baru, merevisi dokumen, dan memasukkan dokumen lama), dan tur otomatis yang sama dengan keadaan aplikasi sekarang.

**Help (D-260)**

- Di atas daftar isi Help ada tiga pilihan jalur. Setiap langkah menyebut pelakunya, menu dan tombolnya, hasil beserta statusnya, dan tautan ke bab rinci. Langkah yang harus dikerjakan orang lain ditandai.
- Alamatnya `/help#path-new`, `/help#path-revision`, dan `/help#path-legacy`. Di layar hanya satu jalur yang tampil; saat dicetak ketiganya ikut.
- Semua bab diperiksa terhadap aplikasi. Yang usang dibetulkan: nama peran lama, nama tombol toolbar, siapa yang memverifikasi, tanda tangan kertas atau digital, dan nomor yang bebas lagi (D-259).
- Semua gambar dipotret ulang. Gambar Indonesia tidak lagi memuat pesan berbahasa Inggris, gambar bab Dokumen memperlihatkan tabel barisnya, dan gambar bab impor nomor lama memakai halaman yang benar.

**Tur (D-261)**

- Lima bagian: persiapan, tiga jalur Help, dan sesudah berjalan. `TOUR_PATH` memutar satu bagian; bagian yang dibutuhkannya dijalankan dulu dengan cepat.
- Langkah yang usang dibetulkan: password untuk menyalakan Migration mode (D-255), PFD yang langsung terbuka sesudah **Enter one set** (D-237), dan **Ready for check** sebelum orang kedua memverifikasi (D-232).
- Yang baru ikut diputar: pemohon perubahan dan garis waktunya (D-244), lampiran wajib (D-245), pilihan format (D-249), **Correct this set** (D-258), import set dari Excel (D-256), dan pengembalian dengan catatan (D-233).
- Datanya karangan. Tur lama yang memuat data asli disimpan di `data/arsip-tur-tokairika/` di komputer pemilik (tidak di-commit).
- Keterangan bisa menunjuk bagian layar yang dijelaskannya. Bagian itu digulir ke tengah dan disorot selama keterangannya dibaca.
- Pita keterangan ada di bawah layar supaya menu atas terlihat, kecuali di halaman dokumen, yang tab sheet-nya ada di bawah.

## 2. Cara mengulang

1. Isi jalur: `web/src/lib/help/paths-en.ts` dan `paths-id.ts`. Bentuknya dijelaskan tipe `HelpPath` di `content.ts`.
2. Tampilan: `web/src/routes/help/+page.svelte`.
3. Gambar: `npm --prefix web run help:shots`, lalu `npm --prefix web run build`.
4. Tur: satu berkas per bagian di `web/tour/`. Langkah jalur dijelaskan dengan `tell(page, 'path-new', 3, 'teks')`.
5. Periksa tur tanpa menonton. Di PowerShell:
   ```powershell
   $env:TOUR_SPEED="fast"; $env:TOUR_HEADLESS="1"; npm.cmd --prefix web run tour
   ```

## 3. Konsep yang dipelajari

- **Hash di alamat** (`#path-new`) dipakai sebagai keadaan layar. Jalur yang terbuka bisa dibagikan sebagai tautan dan tombol kembali browser tetap bekerja, tanpa menyimpan apa pun.
- **Klik menunggu layar diam.** Pada kecepatan normal tur sempat gagal karena kliknya datang saat halaman masih bergulir, sehingga tombolnya tertekan tetapi tidak dilepas di tempat yang sama. Kamera sekarang menunggu sampai letak elemennya tidak berubah selama seperempat detik.
- **Satu sumber untuk judul langkah.** Tur membaca judul dari Help dan memeriksa di akhir bahwa semua langkahnya sudah diputar (`expectAllTold`). Help dan tur tidak bisa berbeda tanpa ketahuan.

## 4. Keputusan

- D-260: tiga jalur di halaman Help, bab lama tetap.
- D-261: tur mengikuti tiga jalur itu, satu jalur bisa diputar sendiri, dan datanya karangan.

## 5. Asumsi

- Pelaku setiap langkah mengikuti isi peran bawaan (D-199). Bila admin mengubah isi peran, pelakunya bisa berbeda.
- QCPC Koito tidak diputar di tur. Tur hanya memperlihatkan kotak pilihan format.

## 6. Temuan baru

Tidak ada temuan desain. Satu kekurangan di aplikasi ditemukan saat memeriksa tur, dan belum diperbaiki karena di luar rencana:

- Di panel **Print**, **Purpose** sudah bisa dipilih sebelum daftar revisi selesai dimuat. Begitu selesai, pilihannya kembali ke **Draft** tanpa pemberitahuan (`load` di `web/src/lib/documents/PrintPanel.svelte`). Di komputer yang lambat, orang bisa mengira mencetak **For signature** padahal keluarnya draft. Usulan: pilihan itu nonaktif sampai daftarnya dimuat, seperti tombol Excel dan PDF.

## 7. Status test

Dijalankan di komputer pemilik, 2 Januari 2027:

- Tur kecepatan normal, semuanya: 5 bagian lulus, 22 menit. Persiapan 6 menit, dokumen baru 6, revisi 4, dokumen lama 4, sesudah berjalan 2.
- Tur kecepatan cepat per jalur (`new`, `revision`, `legacy`): lulus.
- E2E penuh: 96 lulus. Ini juga mencakup D-259.
- Vitest: 281 lulus. `svelte-check`: 0 error. `go vet` dan `gofmt`: bersih.
- Test Go: lulus. Kode Go tidak berubah sejak D-259.

## 8. Yang belum dikerjakan

`web/tour/alur.tour.ts` (urutan bagian) dan `docs/panduan/skenario-alur-web.md` masih dikecualikan di `.gitignore` sejak 22 November 2026, karena dulu memuat data asli. Keduanya sekarang hanya berisi data karangan. Mengikutkannya ke repo menunggu keputusan pemilik.

## 9. Latihan tulis tangan

1. Tanpa AI, tambahkan satu tautan "Langkah berikutnya" di akhir setiap langkah jalur, yang menggulir ke langkah sesudahnya. Tulis test E2E-nya dulu.
2. Tambahkan satu keterangan di `web/tour/admin.ts` untuk halaman **About**, lalu jalankan `TOUR_PATH` bernilai `admin`.
