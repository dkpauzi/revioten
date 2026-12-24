# Perbaikan cetak, sesi 3 · Garis alur PFD dan Control Plan

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "untuk PFD, cek ketika process AOI loncat ke VMI, dan ada 2nd side yang process nya kembali ke loading, garis nya akan bertabrakan". Rencana dan mockup (`docs/rencana/mockup-garis-sesi-3.html`) disetujui: "Setuju, jalankan".
- **Keputusan yang dicatat:** D-242 (brief v1.70). D-242 mengubah D-219, D-227, dan bagian 7 brief (Svelte Flow dan ELK dilepas), dan memperluas D-226.
- **Aturan yang dipakai:** D-155 (bagian per PCB), D-211 (satu rencana halaman untuk pratinjau, PDF, dan Excel), D-241 (warna simbol).
- **Bukan bagian sesi ini:** kotak jumlah baris dan tombol tambah baris di bawah tabel (sesi 4), dan akun pemohon perubahan (sesi 5).

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Garis atau huruf | Lompatan menjadi garis hanya bila jalurnya bebas. Selain itu dipakai konektor huruf. Beberapa lompatan ke langkah yang sama berbagi satu huruf | `flowjump.go` (`jumpLanes`, `connectorLetters`) |
| Diagram PFD | Garis lewat di luar konektor. Setiap PCB mulai di kolom baru dengan judulnya | `diagram.go`, `xlsxdiagram.go` |
| Control Plan | Langkah terakhir di halaman punya ruang untuk konektornya. Langkah inspeksi yang hanya punya satu baris pendek menjadi setinggi 14 mm, supaya tulisan OK tidak tertimpa simbol berikutnya. PCB berikutnya tidak lagi disambung panah | `plan.go`, `flowsvg.go`, `xlsxflow.go` |
| Simbol per PCB | Langkah dicari menurut bagian dan nomornya, jadi nomor yang sama di dua PCB memakai simbolnya sendiri | `model.go` (`stepOf`), `service.go` |
| Judul bagian | Tidak pernah tertinggal sendirian di bawah halaman, juga di PFMEA | `plan.go` (`Paginate`) |
| Diagram di layar | Gambar yang sama dengan cetakan, dari server | `PfdDiagram.svelte` |
| Halaman dokumen di HP | Tidak lagi bergeser ke samping. Penyebabnya teks tersembunyi di tombol toolbar, yang sudah ada sebelum sesi ini | `documents/view/+page.svelte` |

Berkas Go ada di `internal/printout/`. Paket `@xyflow/svelte` dan `elkjs` beserta 18 paket turunannya dilepas dari `web/package.json`.

Cetakan PFD dan Control Plan ada di satu commit, karena keduanya memakai aturan yang sama. Diagram di layar dan dokumen masing-masing punya commit sendiri, begitu juga perbaikan halaman di HP.

## 2. Cara mengulang dari nol

1. Tulis `collide_test.go`. Test ini membaca SVG yang sudah jadi, lalu mencari garis yang menembus simbol, konektor, atau tulisan. Buktikan dulu bahwa pemeriksanya menemukan tabrakan yang dibuat sengaja (`TestCollisionsFindsThem`).
2. Jalankan terhadap semua pasangan lompatan. Dengan kode lama test ini harus gagal: untuk dua lompatan di alur 8 langkah, garisnya bertabrakan di 588 dari 1.372 alur PFD dan 875 dari 1.372 alur Control Plan. Dengan kode baru tidak ada.
3. Tulis `jumpLanes`: masukannya daftar lompatan dan ruang di kanan alur, hasilnya jarak garis setiap lompatan. Yang tidak ada di hasilnya memakai huruf.
4. Pakai `jumpLanes` di `DiagramLayout` (PFD) dan `flowPages` (Control Plan).
5. Pakai kunci bagian dan nomor (`stepKey`) untuk mencari langkah, lalu beri judul dan kolom baru per bagian.
6. Tambah aturan tepi halaman di `pageEdges`, dan ulangi test sampai tidak ada tabrakan.
7. Ganti isi `PfdDiagram.svelte` dengan `diagram_svg` dari page-preview, lalu lepas kedua paketnya: `npm --prefix web uninstall @xyflow/svelte elkjs`.
8. Periksa mata: `REVIOTEN_SAMPLE_DIR=<folder> go test -short ./internal/printout -run TestSampleTokairika`, lalu buka `sample-pfd-jump`, `sample-cp-jump`, `sample-pfd-pcb`, dan `sample-cp-pcb`.

## 3. Konsep yang dipelajari

- **Test yang melihat hasil, bukan hitungan.** Test lama memeriksa angka letak, jadi garis yang menembus lingkaran tetap lulus. Test baru membaca gambarnya, seperti mata pembaca.
- **Mencoba semua kemungkinan.** Alurnya hanya 8 langkah, jadi semua pasangan lompatan bisa dicoba. Alur yang lebih panjang diwakili 600 alur acak. Angka acaknya selalu sama (seed tetap), jadi kegagalan bisa diulang.
- **Satu aturan, dua gambar.** PFD punya beberapa jalur garis, Control Plan hanya satu. Bedanya cukup ditulis sebagai data (`jumpRoom`), jadi aturannya tidak ditulis dua kali.
- **Mengulang sampai stabil.** Lompatan yang berubah menjadi huruf bisa menghalangi garis lain. Karena itu `jumpLanes` menghitung ulang dari awal setiap ada yang berubah. Perulangannya pasti berhenti, karena setiap putaran menambah satu huruf dan jumlah lompatannya terbatas.

## 4. Asumsi

- Cetak ulang revisi lama memakai gambar baru. Langkahnya tidak berubah, tetapi huruf konektornya bisa berbeda dari kertas yang sudah ditandatangani. Ini sudah disebut di rencana yang disetujui.
- Diagram di layar menampilkan semua PCB sekaligus, seperti cetakan. Dulu hanya bagian yang sedang dibuka.
- Baris PFD yang belum punya nomor langkah tidak digambar, sama seperti di cetakan. Dulu diagram layar menggambarnya. Keterangan di atas diagram menyebutkannya.
- Menyimpan sel tidak memuat ulang dokumen, supaya kursor di tabel tidak hilang. Karena itu diagram yang lama tidak ikut berubah saat sel diketik, walaupun keterangannya menyebut ikut. Sekarang halaman menghitung sel yang tersimpan, dan diagram diminta ulang setiap angkanya naik.
- Bagian PCB yang sudah dihapus dari dokumen tetapi masih ada di revisi lama dicari menurut nomor langkahnya saja, seperti sebelum sesi ini.
- Control Plan yang punya banyak langkah inspeksi satu baris bisa menjadi sedikit lebih panjang, karena tinggi 14 mm tadi.

## 5. Temuan desain

- E-166, E-169, dan E-170 diputuskan lewat D-242.
- E-169 dikoreksi: catatan awalnya menyebut Control Plan sudah benar, padahal panah dan konektor halamannya masih menyambung dua PCB.
- Tidak ada temuan baru.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test -count=1 ./...` | Semua paket lulus, termasuk `TestNoCollisions` dan `TestPerformance` |
| `go vet ./...`, `gofmt -l internal cmd` | Bersih |
| `npm --prefix web run check` | 0 error, 0 warning |
| `npm --prefix web test` | 230 lulus. Empat test penyusun diagram lama ikut dihapus bersama kodenya |
| E2E penuh, putaran pertama | 84 dari 85 lulus. M5.7 gagal karena alat bantu test membuka menu sebelum halaman selesai berpindah sesudah login |
| E2E penuh, putaran kedua | 84 dari 85 lulus, M5.7 ikut lulus. Yang gagal pemeriksaan HP yang baru ditambahkan: halaman dokumen selebar 806 px di layar 375 px |
| E2E terkait (`formsets m4-documents m4-compose m4-preview responsive interaction`), sesudah toolbar diperbaiki | 13 lulus. E2E penuh tidak diulang, karena yang berubah hanya satu baris CSS di toolbar |
| Diperiksa mata, data contoh | PDF lewat Edge dan Excel 16. Garis tidak bertabrakan, dan pembagian halamannya sama di PDF dan Excel |

Excel di komputer pemilik mencetak halaman A4 (cover dan PFD) di kertas Letter, walaupun berkasnya tertulis A4. Ini sudah dicatat di sesi 1: skala PFD dihitung supaya utuh di kedua kertas.

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `crosses(aFrom, aTo, bFrom, bTo int) bool`. Hasilnya benar bila dua lompatan di kanan alur pasti berpotongan, yaitu bila rentangnya saling tumpang sebagian. Rentang yang terpisah, atau satu rentang di dalam rentang lain, tidak berpotongan. Tulis testnya lebih dulu dengan empat kasus itu, termasuk lompatan mundur. Sesudah itu bandingkan dengan fungsi `lane` di `jumpLanes`, dan jelaskan mengapa di sana titik masuknya digeser 0,4 langkah ke atas.
