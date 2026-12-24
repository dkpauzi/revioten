# Perbaikan, sesi 4 · Tambah baris PFD

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "untuk pengisian PFD, tambahkan kotak untuk input jumlah baris, sehingga user bisa input perkiraan baris yang di butuhkan, agar tidak pencet manual satu-satu. tambahkan tombol tambah baris di bawah, agar tidak perlu scroll terus ke atas, dan kotak isian jumlah baris juga akan bertambah otomatis setelah tambah baris". Rencananya, termasuk empat usulan, disetujui: "Setuju, jalankan".
- **Keputusan yang dicatat:** D-243 (brief v1.71).
- **Aturan yang dipakai:** R-DOC-01 (baris datar), R-DOC-02 (ID baris tetap), R-DOC-07 (dua orang tidak saling menimpa), D-155 (bagian per PCB), M4.6 (penomoran otomatis).
- **Bukan bagian sesi ini:** akun pemohon perubahan (sesi 5).

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Jumlah baris di server | Satu operasi yang menjadikan dokumen atau satu PCB berisi tepat N baris. Baris berisi tidak pernah dihapus | `internal/document/rowcount.go`, `PUT /api/v1/documents/{id}/row-count` |
| Penomoran otomatis | Baris kosong dilewati dan tidak menghabiskan nomor | `internal/document/order.go`, `web/src/lib/order.ts` |
| Tombol di bawah tabel | **Add row** di PFD, PFMEA, dan CP; kotak **Number of rows** dan **Apply** hanya di PFD | `web/src/lib/documents/RowCountBar.svelte` |
| Ketikan yang belum tersimpan | Tindakan yang mengganti isi tabel menunggu sel yang sedang disimpan (E-171) | `web/src/routes/documents/view/+page.svelte`, `Workbook.svelte` |
| Audit log | Peristiwa baru `document.row_count_set`, berisi jumlah sebelum dan sesudah. Ikut dihitung sebagai pekerjaan menyusun di laporan kinerja | `internal/audit/audit.go`, `sql/queries/performance.sql` |

Tidak ada migrasi database.

## 2. Cara mengulang dari nol

1. Tulis `rowcount_test.go`: menambah, mengurangi, jumlah yang sama, baris berisi, dua PCB, batas 1.000, dan delapan permintaan bersamaan. Semuanya harus gagal dulu.
2. Tambah tiga query di `sql/queries/documents.sql`: menambah N baris kosong, menghapus daftar baris, dan merapatkan urutan. Jalankan `go generate ./...`.
3. Tulis `empty()` dan `SetRowCount`. Pakai `edit`, supaya hak akses, kunci dokumen, dan audit log ikut dengan sendirinya.
4. Ubah `operationNumbers` supaya melewati baris kosong, lalu samakan `stepsOf` di frontend.
5. Tambah endpoint di `api/openapi.yaml`, lalu `go generate ./...` dan `npm --prefix web run gen:api`.
6. Buktikan masalah E-171 di program lama: perlambat penyimpanan sel, ketik satu sel, lalu tekan **Add row**.
7. Tulis `RowCountBar.svelte` dan pasang di bawah `Workbook`. Jalankan `m4-rows.test.ts`.

## 3. Konsep yang dipelajari

- **Meminta hasil, bukan perubahan.** Layar mengirim "jadikan 30 baris", bukan "tambah 25 baris". Bila permintaannya terkirim dua kali, hasilnya tetap 30. Sifat ini disebut idempoten.
- **Dua permintaan yang berlomba.** Browser tidak menjamin permintaan pertama selesai lebih dulu. Jawaban yang datang terakhir belum tentu berisi data terbaru, jadi urutannya harus dijaga sendiri. Di sini caranya merangkai `Promise`: tindakan berikutnya dimulai sesudah yang sebelumnya selesai.
- **Menjaga tempat di layar.** Tabel yang bertambah tinggi mendorong tombolnya ke bawah. `holdPlace` mengukur letak tombol sebelum dan sesudah, lalu menggulir halaman sebesar selisihnya.

## 4. Asumsi

- "Kosong" berarti tanpa proses, tanpa nomor yang diketik, tanpa tautan template, dan semua kolomnya kosong. Nomor otomatis bukan isi, karena bukan ketikan penyusun.
- Mengecilkan angka tidak meminta konfirmasi, karena yang dihapus hanya baris kosong.
- Bila orang lain baru saja menambah atau menghapus baris di dokumen yang sama, tabelnya tetap benar, tetapi angka di pesan hasil dihitung dari jumlah yang tampil sebelum tombol ditekan.
- Panel rakit, salin, dan bandingkan belum menunggu sel yang sedang disimpan. Panel itu dibuka dan diisi dulu, jadi selnya biasanya sudah selesai tersimpan. Ini belum diuji.

## 5. Temuan desain

- **E-171** (dibereskan): ketikan terakhir bisa kembali ke isi lama di layar bila baris ditambah sebelum selnya selesai disimpan.
- **E-172** (terbuka, butuh keputusan pemilik): baris kosong di PFMEA dan Control Plan ikut tercetak dan ikut dirilis tanpa peringatan.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test -count=1 ./...` | Semua paket lulus kecuali `internal/document`: `TestSections` memakai baris kosong yang dulu dinomori. Sesudah barisnya diberi isi, seluruh paket itu diulang dan lulus. `TestPerformance` lulus |
| `go vet ./...`, `gofmt -l internal cmd` | Bersih |
| `npm --prefix web run check` | 0 error, 0 warning |
| `npm --prefix web test` | 233 lulus |
| E2E penuh, 86 test | 83 lulus di putaran pertama, yang dijalankan sebagai dua kelompok bersamaan. Tiga test kena batas waktu (`accounts-import`, satu di `formsets`, `m6-signatures`). Ketiganya diulang tanpa beban lain dan lulus |
| Diperiksa mata | Laptop 1280 px dan HP 375 px, dalam bahasa Indonesia |
| Waktu, 900 baris | Menambah 894 baris 2,3 detik, menghapusnya lagi 1,4 detik (sekali ukur, komputer pemilik) |

Dilihat saat memeriksa, tidak diubah: tombol **Remove** di tabel tetap berbahasa Inggris bila bahasa diganti selagi dokumen terbuka. Sesudah halaman dimuat ulang, tulisannya mengikuti bahasa yang dipilih.

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi TypeScript `lastFilled(rows: string[][]): number`. Masukannya daftar baris, dan setiap baris adalah daftar isi selnya. Hasilnya nomor baris berisi yang paling bawah, atau 0 bila semuanya kosong. Sel yang hanya berisi spasi dihitung kosong. Tulis testnya lebih dulu, termasuk daftar tanpa baris. Sesudah itu bandingkan dengan `lastFilledRow` di `web/src/lib/order.ts`, dan jelaskan mengapa `+ 1` di sana juga benar untuk hasil 0.
