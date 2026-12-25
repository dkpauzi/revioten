# Q1 · Format QCPC Koito dan pilihan format saat membuat dokumen

- **Tanggal:** 25 Desember 2026
- **Permintaan pemilik:** format Control Plan menurut QCPC Koito yang bisa dipilih, misalnya PFD v1, PFMEA v2, dan QCPC Koito dalam satu set. Rencana sesi disetujui dengan "Setuju, jalankan".
- **Keputusan yang dipakai:** D-247 (bentuk form boleh di repo), D-248 (format dipilih per dokumen), D-249 (rute QCPC Koito).
- **Aturan yang dipakai:** D-133, D-139, D-148 (form set), D-146 (kunci kolom), D-47 (rute lain butuh alasan), D-218 (form tersembunyi), R-CMP-04 (baris tertaut ke poin).
- **Rancangan:** `docs/rencana/format-qcpc.md` dan `docs/rencana/mockup-qcpc.html`.
- **Belum termasuk:** cetakan berbentuk QCPC. Tabelnya dibangun di Q2, lembar depannya di Q3, dan pilihan cover di Q4. Sampai Q2, dokumen QCPC dicetak dalam bentuk Control Plan internal.

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Format QCPC Koito | Versi 1 draft, 13 kolom baris dan 3 isian header, dua simbol (Important Point dan Customer Regulation) | `sql/migrations/00065_qcpc_koito.sql` |
| Rute QCPC Koito | Satu Prepared, satu Checked, satu Approved. Terpasang sendiri lewat `format_templates.approval_route_id`, tanpa alasan. PFD dan PFMEA tetap memakai rute customer | migrasi 00065, `chooseFormat` di `internal/document/document.go` |
| Koito set | PFD v1, PFMEA v2, QCPC Koito; versi 1 draft | migrasi 00065 |
| Pilihan format | Tiga pilihan di **Make a document** dan **Enter one set**. Keadaannya ditulis di bawahnya: sudah terbit, menunggu penyetuju, formatnya belum terbit, atau belum ada | `web/src/lib/formatChoice.ts`, `web/src/lib/documents/FormatChoice.svelte` |
| Pengajuan kombinasi | Tombol **Propose this combination** (E-11) membuat form set draft. Pemegang V-3 yang bukan pengajunya menerbitkan | komponen yang sama |
| Satu set satu kombinasi | Dokumen kedua dan ketiga mengikuti form set dokumen pertama. Server menolak pilihan lain, juga bila dua permintaan datang bersamaan | `chooseFormSet` di `internal/document/document.go` |
| POINT dan STANDARD | Terisi dari karakteristik produk atau proses beserta spesifikasinya. Poin yang berisi keduanya menjadi dua baris yang tetap tertaut | `rowContents` di `internal/document/compose.go`, `internal/template/control_point.go` |
| Halaman Format templates | Menampilkan rute milik format | `web/src/routes/format-templates/+page.svelte` |
| Help | Bab baru "Choose the formats of a set" / "Memilih format satu set" beserta gambarnya | `web/src/lib/help/en.ts`, `id.ts` |

## 2. Cara mengulang dari nol

1. Tulis testnya dulu: isi awal migrasi (`internal/template/qcpc_test.go`), lalu pemilihan form set dan isi baris (`internal/document/qcpc_test.go`).
2. Tulis migrasi: kolom rute di `format_templates`, kolom bagian di `document_rows`, lalu format, rute, dan form set.
3. Tambah query yang mengunci semua nomor satu pendaftaran dan yang mencari form set dokumen lain. Jalankan `go generate ./internal/db/`.
4. Tulis `chooseFormSet` dan `chooseFormat`, lalu pakai di pembuatan dokumen baru dan dokumen lama.
5. Tulis `rowContents`, lalu ganti pemakaian `rowContent` di perakitan, perbandingan, propagasi, dan tautan baris.
6. Tambah `form_set_id` di `api/openapi.yaml`, lalu `go generate ./internal/server/` dan `npm --prefix web run gen:api`.
7. Tulis `formatChoice.spec.ts`, logikanya, lalu komponennya. Pasang di dua halaman.
8. Tulis skenario E2E `web/e2e/m7-qcpc.test.ts`, lalu Help dua bahasa dan `npm --prefix web run help:shots`.

## 3. Konsep yang dipelajari

- **Mengunci sebelum memeriksa.** Dua orang bisa membuat dokumen pertama dan kedua satu set pada saat yang sama. Keduanya melihat "belum ada dokumen lain", lalu memilih kombinasi berbeda. Karena itu semua nomor set dikunci dulu, dengan urutan yang sama, baru diperiksa. Urutan yang sama mencegah dua transaksi saling menunggu.
- **Nomor yang punya arti tetap.** Bagian baris semula dihitung menurut urutan: bagian 1 adalah karakteristik pertama yang ada. Bila versi template berikutnya menambah karakteristik produk, bagian 1 berganti arti dan baris proses tertimpa. Sekarang 1 selalu produk dan 2 selalu proses.
- **Keadaan sebagai tipe.** `ChoiceState` adalah salah satu dari lima bentuk, dan setiap bentuk hanya membawa data yang dibutuhkannya. Layar tidak perlu menebak dari beberapa variabel boolean.
- **Aturan di server, petunjuk di layar.** Layar mengunci tombol sampai kombinasinya terbit, tetapi server memeriksa hal yang sama. Layar hanya membuat aturan itu terlihat lebih awal.

## 4. Asumsi

- Judul cetak dan jabatan rute mengikuti contoh terisi milik pemilik: Process. Eng, Engineer, dan NPI Manager (D-249).
- Form set yang dipakai selalu versi terbit terakhirnya. Bila dokumen lain di set yang sama sudah memakai versi lama, versi lama itu yang diikuti.
- Nama form set hasil pengajuan disusun dari nama formatnya, misalnya "PFD v1 + PFMEA v1 + QCPC Koito". Namanya bisa dilihat di Form sets.
- Kolom NO dan PROCESS NAME berasal dari langkah PFD seperti Control Plan lain.
- Dokumen yang sudah ada tidak berubah format (D-171).

## 5. Temuan desain

- **E-183** (terbuka): satu poin bisa menjadi dua baris. Dipakai: dua baris tertaut dengan nomor bagian tetap.
- **E-184** (terbuka): tautan format ke rute belum bisa diganti lewat layar.
- **E-185** (terbuka): isi Control Method, Owner, Poka-Yoke, dan beberapa simbol tidak punya kolom di QCPC Koito, dan dilewati tanpa pemberitahuan.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test ./...` | Semua paket lulus. `internal/server` sempat gagal di uji performa (656 ms, batas 500 ms) saat berjalan bersama E2E; diulang sendirian lulus, dan jumlah query-nya tidak naik |
| `go vet ./...`, `gofmt -l` | Bersih |
| `npm --prefix web run check` | 0 error, 0 warning |
| `npm --prefix web test` | 257 lulus |
| E2E penuh | 91 dari 91 lulus. Sesudah itu nomor bagian baris dibuat tetap, jadi 18 test yang menyentuh form set, perakitan, perubahan, dokumen lama, dan QCPC diulang: 18 lulus |
| Migrasi 00065 | Down lalu Up dijalankan di database test: berhasil. Belum dijalankan di database pemilik |
| Diperiksa mata | Formulir pilihan format di laptop, kedua bahasa. Lebar HP diperiksa test E2E |
| Belum diperiksa | Cetakan QCPC (Q2 sampai Q4) dan tur otomatis |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `pickSide(point map[string]string) []string`. Masukannya isi satu poin dengan kunci `product` dan `process`; hasilnya daftar bagian yang ada, misalnya `["product", "process"]`, `["process"]`, atau kosong. Tulis testnya lebih dulu untuk empat keadaan: keduanya ada, hanya produk, hanya proses, dan nilai yang hanya berisi spasi. Sesudah itu bandingkan dengan `rowContents`, lalu jelaskan dengan kalimat sendiri mengapa nomor bagian tidak boleh dihitung dari urutan daftar itu.
