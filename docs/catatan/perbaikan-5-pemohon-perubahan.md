# Perbaikan, sesi 5 · Akun pemohon perubahan

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "siapkan akun untuk request perubahaan, dimana fiturnya hanya fokus untuk melihat PFD, PFMEA dan control plan yang tersedia, kemudian fitur request perubahaan, dan juga bisa melacak sudah sampai mana request nya". Rencana dan mockupnya disetujui: "Setuju, jalankan".
- **Keputusan yang dicatat:** D-244 (brief v1.72) dan D-245 (brief v1.73, bagian 8).
- **Aturan yang dipakai:** R-CHG-01 dan R-CHG-02 (permintaan perubahan dan dokumen pendukung), R-SEC-10 (peran adalah kumpulan hak), R-SEC-11 (pemohon tidak memverifikasi sendiri), D-195 (dokumen terbit untuk semua akun), D-196 (review berkala), D-197 (laporan kinerja), D-240 (Home menurut hak).
- **Ini sesi terakhir** dari lima sesi perbaikan yang diminta 24 Desember 2026.

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Peran baru | **Change requester** (Pemohon perubahan): hak L-1 sampai L-3 dan E-3, untuk semua customer | `sql/migrations/00064_change_requester.sql` |
| Pembagian hak | E-3 hanya untuk mengajukan perubahan. SQAM, logo, yokoten, dan review berkala memakai E-4. Peran yang memegang E-3 ikut mendapat E-4 | `internal/change/`, `internal/review/`, `internal/notify/`, `internal/inbox/` |
| Permintaan sendiri saja | Akun dengan E-3 tanpa L-4 hanya membaca dan mengubah permintaannya sendiri; yang lain dijawab "tidak ditemukan" | `readScope` di `internal/change/request.go` |
| Tahap pelacakan | Dihitung per dokumen dari verifikasi, draft, Ready to print, scan, tanda tangan digital, dan rilis | `internal/change/stage.go` |
| Satu kiriman | Permintaan dan berkasnya dikirim bersama. Bila satu berkas ditolak, tidak ada yang tersimpan | `POST /api/v1/change-requests`, `internal/server/changerequests.go` |
| Layar | Daftar **My requests**, formulir **Request a change**, garis waktu di halaman perubahan, tombol di dokumen terbit, menu dan Home ringkas | `web/src/routes/requests/`, `web/src/lib/changes/StageTimeline.svelte`, `web/src/lib/requests.ts` |
| Laporan kinerja | Permintaan pemohon dihitung di jumlah; orangnya tidak masuk daftar PPAP Engineer | `internal/metrics/performance.go`, fungsi SQL `requests_only` |

## 2. Cara mengulang dari nol

1. Tulis testnya dulu: pemohon mengirim permintaan, pemohon lain dan draft tertutup, lalu setiap tahap dari diajukan sampai terbit (`requester_test.go`, `changerequests_test.go`). Semuanya harus gagal.
2. Tulis migrasi 00064. Beri E-4 ke pemegang E-3 **sebelum** kode memindahkan pemeriksaannya, supaya tidak ada peran yang kehilangan akses.
3. Ganti `RequestChange` menjadi `WorkRevisions` di SQAM, logo, yokoten, review, email, dan daftar tugas.
4. Tulis `stage.go`. Mulai dari fungsi murni yang menerima data satu dokumen dan mengembalikan tahapnya, baru query-nya.
5. Tambah kontrak di `api/openapi.yaml`, lalu `go generate ./...` dan `npm --prefix web run gen:api`.
6. Tulis `requests.ts` beserta testnya, lalu halaman daftar, formulir, dan garis waktu.
7. Jalankan `web/e2e/requests.test.ts`.

## 3. Konsep yang dipelajari

- **Data turunan tidak disimpan.** Tahap permintaan tidak punya kolom sendiri di database. Ia dihitung setiap kali dibaca dari kejadian yang sudah tercatat. Kolom status yang diisi terpisah bisa lupa diperbarui, sedangkan hasil hitungan selalu cocok dengan datanya.
- **"Tidak ditemukan" lebih aman daripada "tidak boleh".** Jawaban 403 untuk permintaan orang lain memberi tahu bahwa permintaan itu ada. Jawaban 404 tidak memberi tahu apa pun.
- **Menyembunyikan menu bukan keamanan.** Menu ringkas hanya merapikan layar. Yang menutup akses adalah pemeriksaan di server, dan test memeriksanya lewat API, bukan lewat tombol.
- **Dua bagian dalam satu kiriman.** `multipart/form-data` membawa isian formulir dan berkas dalam satu permintaan, jadi permintaan tanpa bukti tidak pernah sempat tersimpan.

## 4. Asumsi

- Nama peran "Pemohon perubahan" dan "Change requester" adalah usulan yang disetujui bersama rencananya. Belum dicocokkan dengan WI.
- Formulir pemohon mengikuti mockup, jadi kategori 4M dan nomor rujukan tidak ditanyakan. API tetap menerimanya.
- Halaman master data dan register nomor hanya hilang dari menu pemohon. Alamatnya masih bisa dibuka, karena hak dasar L-2 terkunci.
- Akun yang turun peran menjadi pemohon tetap melihat permintaan lama yang ia ajukan sendiri.
- Akun yang memegang peran lain sekaligus, misalnya Project Leader yang juga pemohon, memakai menu dan Home biasa.
- Tahap **Tanda tangan** dimulai dari kejadian pertama di antara Ready to print, scan bertanda tangan, atau pengiriman tanda tangan digital. Bila dokumennya dikembalikan penanda tangan, tahapnya kembali ke **Draft dikerjakan**.

## 5. Temuan desain

- **E-173** (diputuskan, D-245, lihat bagian 8): R-CHG-02 mewajibkan dokumen pendukung, tetapi formulir PPAP Engineer menerima permintaan tanpa lampiran.
- **E-174** (diputuskan, D-244): di kode, hak E-3 lebih luas daripada di matriks hak.

Gambar sequence U7 untuk yokoten, SQAM, dan review berkala masih menulis hak E-3. Sumbernya di `docs/uml/tools/`, dan belum digambar ulang di sesi ini.

## 6. Status test

| Test | Hasil |
|---|---|
| `go test ./...` | 28 paket lulus. `internal/health` gagal sekali karena Docker tidak menjawab saat banyak container dinyalakan, lalu lulus tiga kali saat diulang |
| Migrasi 00064 | Dicoba mundur lalu maju dua kali |
| Uji performa | Daftar permintaan sendiri memakai 7 query, baik untuk 1 maupun 16 permintaan |
| `go vet ./...`, `gofmt -l internal cmd` | Bersih |
| `npm --prefix web run check` | 0 error, 0 warning |
| `npm --prefix web test` | 240 lulus |
| E2E penuh, 87 test | 86 lulus. `process-content-import` melewati batas tunggu 5 detik sekali, lalu lulus saat diulang |
| E2E sesudah Help dan indentasi terakhir | 47 test yang terkait (dokumen, perubahan, Home, Help, dokumen terbit, pemohon, tampilan HP) lulus semua |
| Diperiksa mata | Laptop 1280 px dan HP 375 px. Di HP daftar permintaan menjadi kartu, karena kolom tahapnya semula tersembunyi di kanan layar |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi Go `overall(stages []string) string`. Masukannya tahap setiap dokumen dalam satu permintaan, hasilnya tahap permintaan itu: tahap dokumen yang paling tertinggal. Urutannya draft, signing, released. Tulis testnya lebih dulu, termasuk satu dokumen, dua dokumen dengan tahap berbeda, dan daftar kosong. Sesudah itu bandingkan dengan `stages` di `internal/change/stage.go`, lalu jelaskan mengapa permintaan yang satu dokumennya sudah terbit belum disebut terbit.

## 8. Lanjutan: lampiran wajib saat verifikasi (D-245)

Pemilik memutuskan E-173 dengan "Wajib saat verifikasi".

- **Hasilnya:** permintaan dari layar tetap boleh dikirim tanpa lampiran. Verifikator tidak bisa menerimanya sebelum ada paling sedikit satu dokumen pendukung. Menolak tetap bisa.
- **Di server:** `checkEvidence` di `internal/change/verify.go` membaca lampiran sesudah baris perubahannya terkunci. Lampiran yang dilepas orang lain pada saat yang sama jadi tidak ikut terhitung.
- **Di layar:** tombol **Accept** tidak aktif, dan alasannya tertulis di atasnya. Formulir perubahan memberi tahu pemohon sejak awal.
- **Cakupan (dikonfirmasi pemilik):** hanya permintaan dari layar. Yokoten, propagasi template, SQAM, perubahan logo, dan usulan dari aplikasi lain tidak ikut, karena sudah merujuk sumbernya sendiri. Permintaan dari review berkala diajukan di layar, jadi ikut.
- **Permintaan lama** yang masih menunggu verifikasi dan belum punya lampiran juga ikut aturan ini.
- **Konsep:** pemeriksaan di layar hanya untuk kenyamanan. Yang menjaga aturannya server, di dalam transaksi yang sama dengan perubahan statusnya. Bila diperiksa sebelum transaksi, ada celah waktu di antara "diperiksa" dan "disimpan".

**Status test (24 Desember 2026):**

- `go test -count=1 ./...`: semua paket lulus kecuali `internal/document`, yang gagal karena Docker sesaat tidak menjawab saat container-nya dibuat. Paket itu diulang sendiri dan lulus. `go vet` dan `gofmt` bersih.
- `TestAcceptNeedsEvidence` gagal sebelum aturannya ditulis dan lulus sesudahnya.
- svelte-check 0 error, Vitest 240 test lulus, E2E 87 dari 87 lulus. Sesudah E2E hanya jarak teks peringatan yang diubah (CSS), lalu diperiksa mata.
- E2E M5.3 sempat gagal karena nama verifikator kini tampil di dua tempat (pemverifikasi dan pengunggah lampiran). Yang diperbaiki pencarian di test-nya.
- Diperiksa mata di laptop dan HP, dua bahasa. Permintaan terima yang dikirim langsung ke API tanpa lampiran dijawab 422.
- Tur otomatis (`npm --prefix web run tour`) sudah disesuaikan di komputer pemilik, tetapi belum dijalankan ulang.
