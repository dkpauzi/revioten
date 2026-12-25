# Q2 · Cetakan tabel QCPC Koito

- **Tanggal:** 25 Desember 2026
- **Permintaan pemilik:** Control Plan berformat QCPC Koito tampil dan tercetak seperti form customer. Rencana sesi disetujui dengan "Setuju, jalankan".
- **Keputusan yang dipakai:** D-247 dan D-248 (bentuk form), D-249 (rute), D-241 (segitiga revisi), D-198 (tanda tangan digital), D-155 (bagian per PCB). Pilihan isi lembar dicatat sebagai **D-250**.
- **Aturan yang dipakai:** R-PRT-01, R-PRT-02, R-REV-02, R-REV-09.
- **Rancangan:** `docs/rencana/format-qcpc.md` dan `docs/rencana/mockup-qcpc.html`.
- **Belum termasuk:** lembar depan (Q3 dan Q4) dan pilihan cover (Q4). Sampai Q4, QCPC dicetak dengan cover internal di depannya.

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Milik format | Bentuk cetakan, nomor form F-PIK-QA-022, dan layout "QCPC Koito" (A3 mendatar, 9,5 pt, margin 7 mm). Layout format menang atas layout customer. Salinan format membawa semuanya | `sql/migrations/00066_qcpc_print.sql`, `internal/template` |
| Susunan lembar | Kepala lengkap di halaman pertama, kepala singkat di halaman berikutnya, judul tiga tingkat, sel gabungan per langkah, baris kosong sampai bawah halaman terakhir setiap PCB | `internal/printout/qcpc.go` |
| PDF dan pratinjau | HTML yang sama untuk keduanya | `internal/printout/qcpchtml.go`, `web/src/lib/documents/PreviewSheet.svelte` |
| Excel | Susunan sama; kepala ditulis di setiap halaman, pemisah halaman manual, simbol sebagai shape | `internal/printout/xlsxqcpc.go` |
| Lebar tulisan | Tinggi baris dihitung dari lebar huruf Arial Narrow sebenarnya | `internal/printout/textwidth.go` |
| REVISION RECORD | TOT ITEM dan APPROVAL dihitung dari revisi terbit | `fillRecords` di `internal/printout/service.go`, `ChangedRows` di `internal/document/diff.go` |
| Format templates | Menampilkan bentuk cetakan dan layout; nomor form bisa diganti selama versinya draft | `web/src/routes/format-templates/+page.svelte` |
| Help | Tiga keterangan baru di bab "Memilih format satu set", kedua bahasa | `web/src/lib/help/en.ts`, `id.ts` |

## 2. Cara mengulang dari nol

1. Simpan dulu cetakan PFD, PFMEA, dan Control Plan yang sekarang sebagai acuan. Sesudah selesai, cetakan itu harus sama persis.
2. Tulis migrasi: bentuk cetakan dan nomor form di versi format, layout di format, lalu isi untuk QCPC Koito.
3. Tulis test lembarnya (`internal/printout/qcpc_test.go`): isi kepala, sel gabungan, pembagian halaman, dua PCB, simbol, dan Excel.
4. Tulis `qcpcLayout`, yang hanya menghitung: kolom, tinggi baris, dan halaman. Belum menggambar apa pun.
5. Tulis HTML dari hasil hitungan itu, lalu potret dan bandingkan dengan mockup.
6. Tulis Excel dari hitungan yang sama. Ekspor lewat Excel sungguhan, karena jumlah halamannya tidak terlihat dari berkasnya.
7. Isi TOT ITEM dan APPROVAL, sambungkan ke pratinjau, lalu tambahkan nomor form di Format templates.
8. Perluas E2E `web/e2e/m7-qcpc.test.ts` dan uji performa, lalu bandingkan dengan acuan dari langkah 1.

## 3. Konsep yang dipelajari

- **Hitung sekali, gambar tiga kali.** `qcpcLayout` menghasilkan daftar halaman berisi sel, tinggi, dan simbol. HTML dan Excel hanya menggambarnya. Karena itu baris ke-12 selalu mulai di halaman 2, di mana pun dilihat.
- **Berkas benar belum tentu cetakannya benar.** Test Excel lulus, tetapi Excel mencetak 4 halaman, padahal seharusnya 2. Kolomnya melebar 6,7% saat dicetak. Garis bingkai yang ada di berkas juga tidak tergambar karena kolomnya terlalu sempit. Keduanya baru terlihat sesudah berkasnya dibuka di Excel.
- **Acuan sebelum mengubah.** Cetakan lama disimpan sebelum kode disentuh. Membandingkan berkas lebih dapat dipercaya daripada mengingat bentuk lamanya.
- **Bentuk sebagai data, bukan nama.** Kode bertanya "bentuk cetaknya QCPC?", bukan "namanya QCPC Koito?". Format bisa diganti nama atau disalin tanpa merusak cetakannya.

## 4. Asumsi

- Isian kepala yang terlalu panjang dipotong sesudah enam baris, supaya tabelnya tetap punya tempat.
- Judul kolom mengikuti format, jadi kolom kedua tertulis PROCESS NAME. Di mockup tertulis NAME.
- Baris baru ditandai segitiga di sel pertamanya yang tidak digabung (melanjutkan asumsi E-168).
- Batas kotak kepala di Excel mengikuti garis kolom tabel yang terdekat (E-187).
- Kolom Excel dibuat 6,7% lebih sempit dari ruang cetak (E-188).

## 5. Temuan desain

- **E-186** (terbuka): bentuk cetakan dan layout milik format belum bisa diganti lewat layar.
- **E-187** (terbuka): blok kepala di Excel tidak bisa selebar di PDF.
- **E-188** (terbuka): lebar kolom Excel saat dicetak bisa berbeda per printer. Baru diperiksa dengan Microsoft Print to PDF.

## 6. Status test

| Test | Hasil |
|---|---|
| Cetakan lama terhadap acuan | 16 berkas PFD, PFMEA, dan Control Plan sama persis |
| Semua test Go | Lulus. `TestPrintService` sempat gagal karena mengharapkan tiga layout bawaan; sekarang empat, karena QCPC Koito punya layout sendiri |
| Uji performa | Lulus. Pratinjau QCPC 39 query untuk data kecil dan data besar, 52 ms untuk data besar |
| Migrasi 00066 | Turun ke 65 lalu naik lagi berhasil di database test. Belum dicoba turun saat QCPC Koito sudah terbit |
| `npm run check` dan Vitest | 0 error; 257 lulus |
| E2E | 90 dari 91 lulus dalam satu kali jalan. Test tanda tangan digital melewati batas 30 detik karena berjalan bersama test Go; diulang tanpa beban lain, lulus dalam 15,7 detik |
| Gambar Help | Dibuat ulang; isinya sama dengan yang lama, jadi tidak di-commit. Skrip pemotretnya diperbaiki: sekarang menunggu dokumen tercentang sebelum mengirim permintaan perubahan |
| Diperiksa mata | PDF dan Excel untuk contoh pendek, dua PCB, dan panjang. Excel dibuka di Excel sungguhan dan diekspor ke PDF: 2, 2, dan 5 halaman, sama dengan PDF |
| Belum diperiksa | Printer A3 sungguhan, dan tur otomatis |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `mergeRuns(cells []string) []int`. Masukannya isi satu kolom untuk satu langkah, dari atas ke bawah. Hasilnya tinggi setiap sel dalam baris: sel yang isinya sama dengan sel di atasnya, atau kosong, bergabung ke atas dan hasilnya 0. Contoh: `["WI-1", "", "WI-1", "WI-2"]` menjadi `[3, 0, 0, 1]`. Tulis testnya lebih dulu, termasuk untuk daftar kosong dan daftar yang semuanya kosong. Sesudah itu bandingkan dengan `rowsOf` di `internal/printout/qcpc.go`, lalu jelaskan mengapa penggabungan harus dihitung lagi sesudah pemisah halaman.
