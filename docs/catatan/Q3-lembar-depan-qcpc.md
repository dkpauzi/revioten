# Q3 · Isi lembar depan QCPC Koito

- **Tanggal:** 25 Desember 2026
- **Permintaan pemilik:** Control Plan berformat QCPC Koito punya halaman depan sendiri, dengan diagram alur bergaya customer, tanpa menggantikan PFD internal. Rencana sesi disetujui dengan "Setuju, jalankan".
- **Keputusan yang dipakai:** D-247 dan D-248 (bentuk form), D-212 (langkah PFD dibekukan), D-155 (bagian per PCB), D-151 (tempel dari Excel). Pilihan isi lembar depan dicatat sebagai **D-251**.
- **Aturan yang dipakai:** R-DOC-02, R-DOC-07, R-REV-02, R-REV-06.
- **Rancangan:** `docs/rencana/format-qcpc.md` bagian 5 dan `docs/rencana/mockup-qcpc.html`.
- **Belum termasuk:** mencetak lembar depan dan pilihan cover (Q4). Hasil cetak tidak berubah di sesi ini.

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Penyimpanan | Kolom `front_sheet` dan `front_sheet_version` di `documents`, terkunci selama tanda tangan digital | `sql/migrations/00067_front_sheet.sql` |
| Aturan isi | Lambang per langkah, daftar part, dan penolakan bila orang lain sudah mengubahnya | `internal/document/frontsheet.go` |
| Revisi terbit | Lambang dan daftar part ikut snapshot. Tanpa draft terbuka, halaman dokumen menampilkan alur revisi yang terbit | `internal/document/release.go`, `released.go`, `Get` di `document.go` |
| Perbandingan revisi | Lambang dan part yang ditambah, diubah, atau dihapus | `frontChanges`, `web/src/lib/documents/DiffPanel.svelte` |
| Salin model | Lambang ikut, daftar part tidak | `internal/document/copy.go` |
| Bagian per PCB | Setiap bagian punya langkah dan daftar part sendiri; bagian yang masih berisi part tidak bisa dihapus | `internal/document/sections.go` |
| API | `PUT /api/v1/documents/{id}/front-sheet`, dan isinya di jawaban dokumen | `api/openapi.yaml`, `internal/server/documents.go` |
| Gambar lambang | Delapan lambang sebagai SVG dari server | `internal/printout/frontsymbols.go` |
| Layar | Tab **Front sheet** (Lembar depan) di dokumen dan di Released documents | `web/src/lib/documents/FrontSheet.svelte`, `web/src/lib/frontsheet.ts`, `SheetTabs.svelte` |
| Help | Tiga keterangan di bab "Memilih format satu set" dan satu di bab Dokumen, kedua bahasa | `web/src/lib/help/en.ts`, `id.ts` |

## 2. Cara mengulang dari nol

1. Tulis migrasi: dua kolom di `documents`, hak UPDATE untuk role aplikasi, dan pasang ulang trigger pengunci tanda tangan supaya mencakup kedua kolom itu.
2. Tulis test isi lembar depan (`internal/document/frontsheet_test.go`) sebelum kodenya: lambang bawaan, lambang yang tetap di langkahnya saat nomornya berubah, dan penolakan versi lama.
3. Tulis `SetFrontSheet` lewat `edit()`, sama seperti header dan baris. Dengan begitu hak akses, kunci dokumen, dan audit log ikut dengan sendirinya.
4. Tambahkan lambang dan daftar part ke snapshot dengan `omitempty`, lalu buktikan snapshot dokumen biasa tidak berubah satu huruf pun.
5. Tambahkan perbandingan, salin model, dan bagian per PCB, masing-masing dengan testnya.
6. Tulis kontrak API, buat ulang kodenya, lalu tambahkan endpoint-nya ke test hak akses dan uji performa.
7. Tulis logika layar dan testnya (`web/src/lib/frontsheet.spec.ts`), baru komponennya.
8. Perluas E2E `web/e2e/m7-qcpc.test.ts` sampai revisi terbit.

## 3. Konsep yang dipelajari

- **Menempel pada ID, bukan nomor.** Nomor langkah berubah saat urutan diubah. Lambang disimpan dengan ID baris PFD, jadi tetap milik langkah yang sama.
- **Simpan hanya yang berbeda dari bawaan.** Langkah tanpa pilihan mengikuti simbol PFD. Bila simbol PFD berubah dari Process menjadi Decision, lambangnya ikut berubah tanpa ada yang perlu diperbarui.
- **Field baru tidak boleh mengubah hash lama.** Snapshot ditulis sebagai JSON. Dengan `omitempty`, field yang kosong tidak ditulis, jadi hash dokumen yang sudah terbit tetap sama.
- **Kunci isian selama menyimpan.** Jawaban server mengganti isi layar. Apa pun yang diketik di antara tombol Save dan jawaban itu akan hilang. Test menemukannya karena satu penyimpanan memakan 0,7 detik.
- **Pesan lama bisa menipu.** Pesan "saved" dari simpanan sebelumnya masih tampil saat simpanan berikutnya berjalan. Test, dan juga orang, mengira pekerjaannya sudah selesai. Pesan lama sekarang dihapus begitu penyimpanan dimulai.

## 4. Asumsi

- Paling banyak 300 part per dokumen, dihitung bersama untuk semua bagian per PCB (E-189).
- Satu part cukup punya nomor atau nama; isian lain boleh kosong.
- Saat menempel dari Excel, tanda apa pun selain kosong dan "-" di kolom IN PLANT atau OUT PLANT dianggap dipilih. Bila keduanya bertanda, pilihannya dikosongkan.
- Di perbandingan revisi, part dicocokkan menurut nomornya. Part yang nomornya diganti tampil sebagai satu dihapus dan satu ditambah.
- Dokumen QCPC yang sedang ditandatangani digital saat pembaruan ini dipasang akan punya hash berbeda, karena lambangnya sekarang ikut dihitung. Tanda tangannya perlu dikirim ulang. Keadaan ini tidak ada di database pemilik.

## 5. Temuan desain

- **E-189** (terbuka): batas jumlah part di lembar depan belum ditetapkan. Sementara dipakai 300.

## 6. Status test

| Test | Hasil |
|---|---|
| Cetakan lama terhadap acuan | 16 berkas PFD, PFMEA, dan Control Plan sama persis, dan tiga contoh QCPC juga sama |
| Semua test Go | Lulus (29 paket) |
| Uji performa | Lulus, dijalankan sendirian. Buka dokumen QCPC 25 query untuk data kecil dan data besar (27 ms); simpan 40 langkah dan 300 part 73 query, 113 ms |
| Migrasi 00067 | Turun ke 66 lalu naik lagi berhasil di database test |
| `npm run check` dan Vitest | 0 error; 265 lulus |
| E2E | 88 dari 92 lulus dalam satu kali jalan (17,6 menit). Satu gagal karena nama proses di test baru bertabrakan dengan test lain; namanya diganti. Tiga melewati batas waktu saat CPU penuh (permintaan sampai 5,6 detik). Berkas keempat test itu diulang saat komputer tidak penuh: 20 dari 20 lulus |
| Diperiksa mata | Tab Front sheet di lebar laptop dan HP, dan di Released documents |
| Belum diperiksa | Tur otomatis, dan menempel dari berkas Excel customer yang sungguhan |

Tiga kesalahan di layar diperbaiki sebelum commit. Dua ditemukan test E2E: halaman bergeser ke samping di HP karena judul kolom yang disembunyikan, dan isian yang hilang bila diubah saat menyimpan. Satu ditemukan saat meninjau kode: isian yang belum disimpan tersetel ulang bila tombol lain di toolbar memuat ulang dokumen.

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `effective(defaults, chosen map[string]string) map[string]string`. `defaults` berisi lambang bawaan setiap langkah, `chosen` berisi pilihan pengguna. Hasilnya lambang yang berlaku untuk setiap langkah di `defaults`; pilihan untuk langkah yang sudah tidak ada dilewati. Lalu tulis kebalikannya, `minimal(defaults, chosen)`, yang membuang pilihan yang sama dengan bawaannya. Tulis testnya lebih dulu, dan buktikan `effective(defaults, minimal(defaults, chosen))` selalu sama dengan `effective(defaults, chosen)`. Sesudah itu bandingkan dengan `frontFlow` dan `cleanSymbols` di `internal/document/frontsheet.go`.
