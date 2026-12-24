# Perbaikan cetak, sesi 1 · PDF dan halaman cetak

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "hasil export excel, halaman covernya tidak sesuai dengan yang di harapkan, begitu juga dengan isinya. ketika export pdf, selalu gagal". Rencana lima sesi disetujui, dan sesi 1 dijalankan: "Setuju, jalankan".
- **Aturan yang dipakai:** R-PRT-03 dan D-172 (PDF lewat Chrome atau Edge yang terpasang), D-211 (satu rencana halaman untuk pratinjau, PDF, dan Excel), D-219 (simbol alur), D-220 (cover), D-226 (tepi halaman).
- **Bukan bagian sesi ini:** bentuk cover, bingkai, warna SCRAP/NCP/REWORK, dan PFMEA tegak (sesi 2); garis PFD yang bertabrakan (sesi 3).

## 1. Penyebab dan perbaikannya

| Yang terlihat | Penyebab | Perbaikan |
|---|---|---|
| Export PDF selalu gagal | Server menunggu Edge menutup diri. Edge 159 sudah menulis PDF-nya, tetapi tidak keluar atau keluar dengan kode 1. | `PDF` (`internal/printout/pdf.go`) menunggu berkas PDF lengkap, lalu menutup browser yang ia nyalakan (E-163). Folder sementaranya dihapus, dan bila masih terkunci dicoba lagi di latar belakang. |
| Kaki halaman menimpa kepala form di PDF | Kaki halaman ditempel ke jendela (`position: fixed`), dan browser menggambarnya di tempat yang salah pada halaman kedua dan seterusnya. | Kaki halaman dan tulisan DRAFT menjadi bagian dari setiap lembar (`internal/printout/html.go`). |
| Cover PDF PFMEA dan CP mendatar di A3 | Aturan `@page cover` tertulis di catatan D-220, tetapi belum ada di kode. | Cover menjadi halaman A4 tegak sendiri. |
| Isi PDF lebih kecil dari ukurannya | Isian cover lebih lebar dari kertas, jadi browser mengecilkan seluruh dokumen sekitar 9%. | Lebar isian mengikuti isinya, dan bagian yang keluar dari tepi cover dipotong (E-165). |
| PFD di Excel terbelah saat dicetak | Excel mengganti A4 dengan Letter yang lebih pendek. | Skala cetak PFD tetap dan dihitung untuk kertas yang lebih pendek (`diagramZoom`, E-164). |
| Simbol di Excel tidak sejajar dengan barisnya, dan konektor muncul di halaman lain | Simbol diletakkan menurut jarak dari atas lembar, padahal Excel membulatkan tinggi baris. | Simbol CP diikat ke baris langkahnya. Diagram PFD menjadi satu grup per halaman (`internal/printout/xlsxdraw.go`, E-164). |
| Revisi pertama tertulis "-00" di tabel riwayat | Label revisi dipakai apa adanya. | Tabel riwayat menulis "00", "01" (`Build` di `internal/printout/model.go`). Data tersimpan tidak berubah. |

## 2. Cara mengulang dari nol

1. Tulis `pdf_test.go`: browser tiruan yang menulis PDF tetapi tidak keluar, keluar dengan kode gagal, lambat, atau tidak menulis apa pun. Test memakai program test itu sendiri sebagai browsernya (`main_test.go`).
2. Ubah `PDF` supaya menunggu berkas yang dibuka `%PDF` dan ditutup `%%EOF`.
3. Tulis `TestHTMLAndPDF`: ukuran kertas setiap halaman dibaca dari `MediaBox`, dan skala isi dibaca dari isi halamannya.
4. Pindahkan kaki halaman ke setiap lembar, tambah `@page cover`, dan betulkan lebar isian cover.
5. Tulis `xlsxpages_test.go`, lalu ganti jangkar shape di `xlsxdraw.go`.
6. Periksa mata: `REVIOTEN_SAMPLE_DIR=<folder> go test -short ./internal/printout -run TestSampleTokairika`, lalu buka PDF dan Excel-nya. Di Excel lihat **File → Print**.

## 3. Konsep yang dipelajari

- **Nilai hasilnya, bukan programnya.** Program luar bisa selesai bekerja tanpa keluar, atau keluar dengan kode gagal padahal berkasnya jadi. PDF selalu ditutup dengan `%%EOF`, jadi kelengkapannya bisa diperiksa langsung.
- **Jangkar sel di Excel.** Gambar di Excel bisa diikat ke lembar (jarak dari atas) atau ke sel. Yang diikat ke sel ikut bergeser bila tinggi baris berubah, jadi tetap di tempatnya.
- **Browser mengecilkan yang terlalu lebar.** Saat mencetak, satu elemen yang melewati tepi kertas membuat semua halaman mengecil, juga halaman yang tidak memuat elemen itu.

## 4. Asumsi

- Batas waktu browser 60 detik. Di komputer pemilik satu PDF selesai dalam beberapa detik.
- Baris riwayat lama yang tersimpan sebagai "-00" dicetak "00", tanpa mengubah datanya.
- PFD di Excel boleh sedikit lebih kecil daripada di PDF, supaya utuh di kertas A4 dan Letter.

## 5. Temuan desain baru

E-163, E-164, dan E-165, semuanya sudah dibereskan dan tidak mengubah keputusan.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test ./...` tanpa uji performa, `go vet`, `gofmt` | Semua lulus. Sesudahnya hanya pembersihan folder sementara di `pdf.go` yang berubah, lalu paket `printout` dan `submission` diulang dan lulus |
| `TestPerformance` | Lulus |
| `npm --prefix web run check` | 0 error |
| Vitest | 234 lulus |
| `npm --prefix web run test:e2e` | 85 lulus, PDF dibuat dengan Edge |
| PDF lewat server dengan Edge | 12 dari 12 berhasil: CP, CP dengan lompatan, PFD, dan Form Control Submission, dua putaran berurutan dan satu putaran bersamaan. Satu per satu 1,7 sampai 2,9 detik; empat sekaligus sampai 12 detik |
| Dicetak lewat Excel 16 | PFD 2 halaman dan CP 2 atau 3 halaman, sama di A4 dan Letter |
| help-shots | Tidak dijalankan, karena tidak ada layar yang berubah |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `waitFile(path string, done func([]byte) bool, limit time.Duration) ([]byte, error)`. Fungsi itu membaca berkas setiap 100 milidetik, mengembalikan isinya begitu `done` benar, dan mengembalikan error bila `limit` lewat. Uji dengan goroutine yang menulis `abc` lalu, 300 milidetik kemudian, `abcEND`; `done` benar bila isinya diakhiri `END`. Bandingkan dengan `waitPDF` di `internal/printout/pdf.go`.
