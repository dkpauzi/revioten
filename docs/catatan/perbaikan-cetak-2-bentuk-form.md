# Perbaikan cetak, sesi 2 · Bentuk cover, simbol, dan lembar isi

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "hasil export excel, halaman covernya tidak sesusai dengan yang di harapkan, begitu juga dengan isinya" dan "warna shape dari NCP, Rework dan scrap belum sesusai". Mockup versi 2 (`docs/rencana/mockup-cetak-sesi-2.html`) disetujui: "Setuju, jalankan".
- **Keputusan yang dicatat:** D-241 (brief v1.69). D-241 mengubah D-219 (garis kotak di belah ketupat) dan bobot kolom di D-227, serta memperjelas R-REV-09 dan D-121.
- **Aturan yang dipakai:** D-211 (satu rencana halaman untuk pratinjau, PDF, dan Excel), D-220 (cover dan kepala form), R-TPL-02 (kolom punya ID tetap, nama hanya tampilan).
- **Bukan bagian sesi ini:** garis PFD yang bertabrakan, warna diagram di layar, dan konektor yang menutupi OK (sesi 3, E-166).

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Cover | Bingkai, nomor dokumen dalam kotak, sepuluh baris riwayat bernomor, dan garis tanda tangan. Semua cover A4 tegak | `head.go`, `xlsxhead.go` |
| Simbol | SCRAP, NCP, dan REWORK kuning dengan tulisan merah, NG merah, OK biru. Nama inspeksi langsung di belah ketupat. Kolom Process Flow sekitar 41 mm, supaya NG tidak mepet | `flowsvg.go`, `diagram.go`, `xlsxdraw.go` |
| Tanda revisi | Segitiga merah di sel yang berubah, dan di PFD di samping langkahnya. Kolom Rev dihapus | `marks.go` |
| Judul kolom | Putih, kolom tanpa grup setinggi dua baris. Di PFMEA, SEV, Class, OCC, DET, dan RPN ditulis ke bawah | `columns.go` |
| Lembar | Bingkai tebal, "Page 1 of N" di kanan atas, dan kaki halaman di luar bingkai | `html.go`, `xlsx.go`, `xlsxdiagram.go` |
| Pratinjau | Bentuknya sama dengan PDF | `PreviewSheet.svelte`, `api/openapi.yaml` |

Berkas Go ada di `internal/printout/`.

Tiga commit: cover, warna simbol, lalu lembar isi beserta tanda revisi.

## 2. Cara mengulang dari nol

1. Tulis test di `sheet_test.go`: sel mana yang bertanda, judul mana yang ditulis ke bawah, dan ukuran huruf Excel. Jalankan dan pastikan gagal.
2. Tulis `marks.go`. Fungsi `marks` membandingkan setiap isian dengan revisi terbit sebelumnya, lalu memberi nilai benar atau salah per kolom.
3. Tulis `columns.go`, yaitu judul dan lebar kolom untuk cetakan. Label di format template tidak diubah.
4. Hitung tinggi judul dan baris di `plan.go`. Pratinjau, PDF, dan Excel memakai angka yang sama.
5. Ubah gambar HTML (`html.go`, `head.go`, `diagram.go`), lalu Excel (`xlsx.go`, `xlsxflow.go`, `xlsxhead.go`, `xlsxdiagram.go`).
6. Ubah kontrak API, jalankan `go generate ./...` dan `npm --prefix web run gen:api`, lalu ubah `PreviewSheet.svelte`.
7. Periksa mata: `REVIOTEN_SAMPLE_DIR=<folder> go test -short ./internal/printout -run TestSampleTokairika`, lalu buka PDF dan Excel-nya.

Bila `go generate` tidak bisa mengunduh modul, modul yang sudah ada di komputer bisa dipakai (Git Bash):

```bash
P=$(go env GOMODCACHE | tr '\\' '/')/cache/download
GOPROXY="file:///$P" GONOSUMDB='*' go generate ./internal/server
```

## 3. Konsep yang dipelajari

- **Tanda dihitung per isian.** Dulu satu baris hanya punya satu tanda. Sekarang setiap kolom dibandingkan sendiri, jadi pembaca langsung melihat apa yang berubah.
- **Lebar lembar Excel menentukan ukuran huruf di kertas.** Lembar yang lebih lebar dari kertas dikecilkan Excel sampai muat, dan hurufnya ikut mengecil. Lembar sekarang dibuat selebar kertas, jadi huruf 7 pt di Excel mendekati 7 pt di PDF.
- **Berkas Excel bisa rusak tanpa error.** Ukuran huruf shape disimpan per seratus point dan harus bilangan bulat. Pecahan seperti `695.81` membuat Excel menolak berkasnya, walaupun program lain bisa membacanya. `TestShapeFontSize` menjaga hal ini.
- **`&N` di Excel menghitung semua lembar**, juga cover. Karena itu jumlah halaman ditulis langsung dari rencana halaman.

## 4. Asumsi

- **ASUMSI E-168:** baris baru mendapat satu segitiga di isian pertamanya, dan langkah baru di nama prosesnya. Baris yang dihapus, nomor karakteristik, dan kolom Process Flow tidak ditandai.
- Layout cetakan tidak dibekukan di revisi. Cetak ulang revisi lama memakai bentuk baru, tetapi isinya tidak berubah.
- Huruf cetakan Arial Narrow. Server tanpa huruf itu memakai Liberation Sans Narrow atau Arial.
- Lebar kolom Excel ikut skala layar Windows. Di komputer pemilik, isi PFMEA dan CP di Excel tercetak sekitar 7% lebih kecil daripada di PDF, dan diagram PFD menyisakan sedikit ruang di kanan. Jumlah halamannya tetap sama.

## 5. Temuan desain

- E-167 diputuskan lewat D-241.
- E-168 baru dan terbuka: letak tanda revisi untuk baris baru.
- Glosarium U1 masih menulis bahwa segitiga ada "di samping baris yang berubah". Kalimat itu perlu disesuaikan dengan D-241 saat UML diperbarui berikutnya.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test ./...` tanpa uji performa, `go vet`, `gofmt` | Semua lulus. Sesudahnya hanya satu gaya CSS di `head.go` yang berubah, lalu paket `printout` dan `submission` diulang dan lulus |
| `TestPerformance` | Lulus. Jumlah query pratinjau tidak naik |
| `npm --prefix web run check` | 0 error |
| Vitest | 234 lulus |
| `npm --prefix web run test:e2e` | 85 lulus. Test pratinjau diulang sesudah perubahan CSS dan lulus |
| Dicetak lewat Excel 16 dan Edge, data karangan | Jumlah halaman isi sama di PDF dan Excel: CP 2, PFMEA 3, PFD 2 |
| help-shots | Tidak dijalankan. Gambar bab cetakan hanya menampilkan panel Print, yang tidak berubah |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `changedCells(old, now []string) []bool`. Hasilnya benar untuk setiap kolom yang isinya berbeda, dan kolom yang hanya ada di `now` dianggap berubah. Tulis testnya lebih dulu: baris sama, satu kolom berbeda, dan `old` kosong. Sesudah itu bandingkan dengan `marks` di `internal/printout/marks.go`, dan jelaskan mengapa baris baru di sana hanya mendapat satu tanda.
