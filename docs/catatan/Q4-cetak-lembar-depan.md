# Q4 · Cetakan lembar depan QCPC Koito dan pilihan cover

- **Tanggal:** 25 Desember 2026
- **Permintaan pemilik:** untuk customer yang punya format sendiri, cover bisa dipilih: cover internal ditambah cover QCPC, atau hanya cover QCPC. Rencana sesi disetujui dengan "Setuju, jalankan".
- **Keputusan yang dipakai:** D-248 (pilihan cover, alur dari PFD internal), D-250 (tabel QCPC), D-251 (isi lembar depan), D-241 (segitiga merah), D-242 (garis tidak bertabrakan). Pilihan di sesi ini dicatat sebagai **D-252**.
- **Aturan yang dipakai:** R-PRT-01, R-PRT-02, R-PRT-04, R-REV-02.
- **Rancangan:** `docs/rencana/format-qcpc.md` bagian 5 dan 6, dan `docs/rencana/mockup-qcpc.html` bagian 4.
- **Belum termasuk:** isian form yang menunggu jawaban customer (E-182), dan mengganti layout format lewat layar (E-186).

Dengan sesi ini, keempat sesi format QCPC Koito selesai.

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Susunan lembar | Satu daftar kotak dan gambar dalam milimeter, dipakai PDF, pratinjau, dan Excel | `internal/printout/qcpcfront.go` |
| Alur proses | Dua atau tiga kolom, garis lompatan di kiri lambang, dan lembar lanjutan | `internal/printout/qcpcfrontflow.go` |
| PDF dan pratinjau | A4 mendatar di depan tabel; setiap halaman pratinjau membawa ukuran kertasnya sendiri | `internal/printout/qcpcfronthtml.go`, `web/src/lib/documents/PreviewSheet.svelte` |
| Excel | Sheet **QCPC Cover** di depan sheet **QCPC** | `internal/printout/xlsxqcpcfront.go` |
| Pilihan cover | Saat mencetak, bawaan per customer, dan catatan di log cetak | `sql/migrations/00068_qcpc_cover.sql`, `coverOf` di `internal/printout/service.go`, `layouts.go` |
| API | `cover` di permintaan cetak, `default_cover` di log cetak, dan `PUT /api/v1/customers/{id}/qcpc-cover` | `api/openapi.yaml`, `internal/server/printing.go` |
| Layar | Pilihan **Cover** di panel Print, dan **Cover of the QCPC** di Print layouts | `PrintPanel.svelte`, `web/src/routes/print-layouts/+page.svelte` |
| Help | Bab "Memilih format satu set" dan bab cetak, kedua bahasa | `web/src/lib/help/en.ts`, `id.ts` |

## 2. Cara mengulang dari nol

1. Simpan dulu semua contoh cetak sebagai acuan (`REVIOTEN_SAMPLE_DIR=<folder> go test -short ./internal/printout -run TestSample`), supaya nanti bisa dibuktikan cetakan lama tidak berubah.
2. Tulis test isi dan letak lembar depan (`qcpcfront_test.go`): tulisan yang harus ada, kotak yang tidak saling menimpa, dan garis yang tidak menembus lambang atau tulisan.
3. Tulis susunannya sebagai daftar kotak (`frontCell`) dan gambar (`frontPart`). Jangan menulis HTML atau Excel di sini.
4. Tulis penggambar HTML, lalu lihat PDF-nya di samping mockup.
5. Tulis penggambar Excel dari daftar yang sama. Buka hasilnya di Excel sungguhan dan bandingkan jumlah halamannya dengan PDF.
6. Tulis migrasi pilihan cover, aturan pemilihannya, lalu test layanannya: pilihan saat mencetak, pilihan customer, dan bawaan format.
7. Tambahkan kontrak API, test hak akses, dan layarnya.
8. Bandingkan lagi semua contoh cetak dengan acuan.

## 3. Konsep yang dipelajari

- **Satu susunan, beberapa penggambar.** Letak setiap kotak dihitung sekali. PDF dan Excel hanya menerjemahkan daftar yang sama, jadi isinya tidak bisa berbeda.
- **Dari kotak bebas ke baris dan kolom Excel.** Excel tidak mengenal kotak bebas. Semua tepi kotak dikumpulkan, diurutkan, dan yang berdekatan disatukan. Hasilnya menjadi garis baris dan kolom, lalu setiap kotak menjadi sel gabungan.
- **Kecilkan isinya, bukan skala cetaknya.** Pada skala cetak selain 100%, Excel membulatkan setiap baris ke bawah, sehingga lembarnya jauh lebih kecil dari yang diminta. Lembar depan ditulis 93% lebih kecil lalu dicetak pada skala 100%.
- **Garis bersama digambar satu kali.** Bila dua kotak bersebelahan masing-masing menggambar tepinya, garisnya tampak tebal dan tipis bergantian.
- **Test bisa lulus walau ada yang kurang.** Test memastikan kotak tidak saling menimpa, tetapi tidak memeriksa apakah ada ruang kosong. Karena itu baris kosong di catatan revisi sempat hilang tanpa ketahuan. Sekarang tinggi seluruh kotaknya ikut diperiksa.

## 4. Asumsi

- QR, bila dinyalakan, dicetak di kanan atas lembar depan hanya bila cover internal tidak dicetak (E-190).
- Riwayat yang tidak muat di 11 baris tidak dicetak; yang terbaru didahulukan. Sejak D-253 baris pertamanya menyebut revisi mana yang tidak tertulis, misalnya "Revisions 0 to 2: see the internal cover".
- Lembar tambahan yang hanya berisi lanjutan daftar part menulis "See page N" di panel alurnya, supaya panel yang kosong tidak dikira hilang.
- Tulisan yang terlalu panjang untuk kotaknya dibagi beberapa baris atau dikecilkan. Nama yang tetap tidak muat dipotong dengan tanda "…".
- Lembar depan di Excel 7% lebih kecil dari PDF, karena Excel bisa mengganti A4 dengan Letter menurut printernya (E-164).
- Pratinjau tidak menampilkan cover internal, sama seperti format lain, jadi pilihan cover hanya terlihat di PDF dan Excel.

## 5. Temuan desain

- **E-190** (terbuka): form QCPC tidak punya tempat untuk QR bila cover internal tidak dicetak.
- **E-191** (diputuskan pemilik di hari yang sama, D-253): riwayat revisi lengkap tidak tercetak bila hanya cover QCPC yang dipilih. Lembar depan sekarang menulis petunjuk ke cover internal (`frontNotes` di `internal/printout/qcpcfront.go`, dijaga `TestFrontNotes`).
- Usulan di rancangan untuk menolak cetakan tanpa cover internal pada rute dengan lebih dari tiga penanda tangan tidak dipakai. Kotak SUPPLIER dibagi menurut jumlah penanda tangan (D-252).

## 6. Status test

| Test | Hasil |
|---|---|
| Cetakan PFD, PFMEA, dan Control Plan biasa terhadap acuan | HTML sama persis. Isi berkas Excel sama persis; bedanya hanya urutan di `[Content_Types].xml`, yang memang acak setiap kali dibuat |
| Semua test Go | Lulus (29 paket). Dua paket (`notify` dan `process`) semula gagal karena Docker sesaat tidak menjawab, lalu lulus saat diulang |
| Uji performa | Lulus, dijalankan sendirian. Pratinjau QCPC tetap 39 query untuk data kecil dan data besar (56 ms) |
| Excel sungguhan terhadap PDF | Jumlah halaman sama di enam contoh, termasuk 38 langkah dengan 64 part, dan dua PCB |
| `npm run check` dan Vitest | 0 error; 265 lulus |
| E2E | 93 dari 93 lulus dalam satu kali jalan (8,4 menit), termasuk satu test baru untuk sesi ini |
| Diperiksa mata | PDF dan Excel semua contoh, pratinjau, panel Print di lebar laptop dan HP, dan Print layouts |
| Belum diperiksa | Cetakan di printer sungguhan, dan tur otomatis |

Dua kesalahan ditemukan dan diperbaiki sebelum commit. Riwayat revisi yang lebih panjang dari ruangnya meninggalkan baris kosong tanpa garis; ditemukan saat meninjau kode. Tabel catatan cetak melebarkan seluruh halaman di HP; ditemukan test E2E.

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `cuts(edges []float64, snap float64) []float64`. Masukannya semua tepi kiri dan kanan kotak dalam milimeter, tidak berurutan dan boleh sama. Hasilnya daftar garis kolom yang urut, dengan tepi yang jaraknya kurang dari `snap` disatukan. Lalu tulis `span(cuts []float64, left, right float64) (first, last int)` yang memberi kolom pertama dan terakhir satu kotak. Tulis testnya lebih dulu, termasuk dua kotak bersebelahan yang tepinya berbeda 0,01 mm: keduanya harus menempati kolom yang berurutan dan tidak saling menimpa. Sesudah itu bandingkan dengan `setCuts` dan `cell` di `internal/printout/xlsxqcpcfront.go`.
