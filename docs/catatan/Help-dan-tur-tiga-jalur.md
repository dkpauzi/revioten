# Help dan tur menurut tiga jalur (D-260)

- Tanggal: 2 Januari 2027
- Status: bagian Help selesai. Bagian tur otomatis belum dikerjakan (lihat bagian 8).

## 1. Tujuan dan apa yang dibuat

Pemilik meminta Help yang menunjukkan langkah demi langkah untuk tiga pekerjaan: membuat dokumen baru, merevisi dokumen, dan memasukkan dokumen lama.

- Di atas daftar isi Help ada tiga pilihan jalur. Setiap langkah menyebut pelakunya, menu dan tombolnya, hasil beserta statusnya, dan tautan ke bab rinci. Langkah yang harus dikerjakan orang lain ditandai.
- Alamatnya `/help#path-new`, `/help#path-revision`, dan `/help#path-legacy`. Di layar hanya satu jalur yang tampil; saat dicetak ketiganya ikut.
- Semua bab diperiksa terhadap aplikasi. Yang usang dibetulkan: nama peran lama, nama tombol toolbar, siapa yang memverifikasi, tanda tangan kertas atau digital, dan nomor yang bebas lagi (D-259).
- Semua gambar dipotret ulang. Gambar Indonesia tidak lagi memuat pesan berbahasa Inggris, gambar bab Dokumen memperlihatkan tabel barisnya, dan gambar bab impor nomor lama memakai halaman yang benar.

## 2. Cara mengulang

1. Isi jalur: `web/src/lib/help/paths-en.ts` dan `paths-id.ts`. Bentuknya dijelaskan tipe `HelpPath` di `content.ts`.
2. Tampilan: `web/src/routes/help/+page.svelte`.
3. Gambar: `npm --prefix web run help:shots`, lalu `npm --prefix web run build`.

## 3. Konsep yang dipelajari

Hash di alamat (`#path-new`) dipakai sebagai keadaan layar. Jalur yang terbuka bisa dibagikan sebagai tautan dan tombol kembali browser tetap bekerja, tanpa menyimpan apa pun.

## 4. Keputusan

- D-260: tiga jalur di halaman Help, bab lama tetap.

## 5. Asumsi

- Pelaku setiap langkah mengikuti isi peran bawaan (D-199). Bila admin mengubah isi peran, pelakunya bisa berbeda.

## 6. Temuan desain baru

Tidak ada.

## 7. Status test

- Vitest: 281 lulus. `svelte-check`: 0 error.
- E2E `help.test.ts` dan `language.test.ts`: 3 lulus.
- E2E penuh belum dijalankan untuk D-259 dan D-260. Test Go tidak dijalankan untuk D-260, karena kode Go tidak berubah.

## 8. Yang belum dikerjakan

Tur otomatis (`web/tour/alur.tour.ts`), sudah disetujui pemilik:

- Langkah 3: isi password admin saat menyalakan Migration mode (D-255).
- Langkah 28: PFD langsung terbuka sesudah Enter one set, dan Ready for check ditekan sebelum orang kedua memverifikasi (D-232, D-237).
- Betulkan keterangan menu lama, tambahkan fitur sejak D-243, susun menurut tiga jalur, dan ganti datanya dengan data karangan.
- Perbarui `docs/panduan/skenario-alur-web.md`, lalu jalankan E2E penuh.

## 9. Latihan tulis tangan

Tanpa AI, tambahkan satu tautan "Langkah berikutnya" di akhir setiap langkah jalur, yang menggulir ke langkah sesudahnya. Tulis test E2E-nya dulu.
