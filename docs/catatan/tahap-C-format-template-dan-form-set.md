# Tahap C · Format templates dan Form sets: form tambah punya halaman sendiri

- **Tanggal:** 23 Desember 2026
- **Rencana:** Tahap C dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5). Rencananya disetujui pemilik ("Setuju, jalankan"), termasuk tiga usulan di luar audit: halaman **Add a form set**, tautan dari sheet, dan tautan langsung dari Legacy documents.
- **Keputusan yang dibangun:** D-238 (brief v1.66). Aturan penerbitan (D-139, D-143, D-148) dan penyembunyian (D-218) tidak berubah.
- **Tidak berubah:** database, server, dan kontrak API.

## 1. Apa yang dibuat

### Format templates

- **Add a format template** pindah ke `/format-templates/new`, dibuka dengan tombol di atas daftar. Sesudah ditambahkan, template barunya langsung terbuka dengan pesan berhasil.
- Pesan masalah form tambah tampil di form itu sendiri. Dulu error nama tidak tampil bila ada template yang sedang dipilih.
- Halaman edit mengikuti jenis dokumen template yang dipilih:
  - keterangannya berbeda untuk PFD, PFMEA, dan CP (`formatIntroText`);
  - baris **Risk method** tidak ditulis untuk PFD;
  - **Kind** di **Add a header field or column** hanya berisi jenis yang cocok (`fieldKinds` di `web/src/lib/formats.ts`).
- Template yang dipilih ikut di alamat, jadi tetap terbuka sesudah halaman dimuat ulang.

| Jenis kolom | PFD | PFMEA | CP |
|---|---|---|---|
| Text, Date, Select, Operation number, Process | ya | ya | ya |
| Symbol | tidak (K-5) | ya | ya |
| Rating, RPN, Action Priority | tidak | menurut metode risikonya | menurut metode risikonya |
| Process flow (D-122), nomor karakteristik (D-222) | tidak | tidak | ya |

### Form sets

- **Add a form set** pindah ke `/form-sets/new`. Sesudah ditambahkan, halaman Form sets terbuka di form set baru itu.
- Nama format di setiap sheet menaut ke versi format template-nya.
- **K-14:** keterangannya sekarang menyebut PPAP Engineer, bukan admin (D-209).

### Legacy documents

- Rincian form set yang belum terbit (D-237) menaut langsung ke versi format yang masih draft dan ke form set-nya. Dulu tautannya hanya membuka halaman daftarnya.

## 2. Cara mengulang dari nol

1. Jalankan server (`go run ./cmd/revioten`) dan login sebagai PPAP Engineer.
2. Buka Template library → **Format templates**. Pilih **PFD v1**, lalu lihat pilihan di **Kind**. Bandingkan dengan **PFMEA v1** dan **Control Plan v1**.
3. Muat ulang halaman (F5). Template yang sama masih terbuka.
4. Tekan **Add a format template**, lalu **Add format template** tanpa mengisi apa pun. Pesan masalahnya tampil di form itu.
5. Buka Template library → **Form sets**. Tekan tautan di bawah salah satu sheet; format template-nya terbuka.

## 3. Konsep yang dipelajari

**Alamat sebagai sumber pilihan**
- Pilihan yang hanya disimpan di variabel hilang saat halaman dimuat ulang, dan tidak bisa ditautkan.
- Di sini urutannya dibalik: memilih template hanya mengubah alamat, lalu halaman membuka isi menurut alamat itu.
- Karena hanya ada satu jalan, memilih dari daftar, menekan tautan, menekan Back, dan memuat ulang memberi hasil yang sama.

**`$effect` dan `afterNavigate`**
- `afterNavigate` berjalan sesudah setiap perpindahan halaman, jadi tampak cocok untuk membaca alamat.
- Di aplikasi ini layout baru memasang halaman sesudah sesi diperiksa. Saat halaman dimuat ulang, navigasi pertama sudah lewat, jadi `afterNavigate` tidak terpanggil dan halaman berhenti di "Loading…".
- `$effect` yang membaca `page.url.search` berjalan saat komponen dipasang dan setiap kali alamatnya berubah. Test E2E "muat ulang" yang menemukan kesalahan ini.

**Fungsi murni untuk aturan tampilan**
- Aturan "jenis kolom apa untuk jenis dokumen apa" ditulis di satu fungsi, `fieldKinds`, dan dites tanpa browser.

## 4. Keputusan kecil dan alasannya

- **Halaman sendiri, bukan dialog.** Halaman tambah mengikuti pola halaman import yang sudah ada, tombol Back browser bekerja, dan di HP formulirnya punya ruang penuh.
- **Memilih versi lama di baris Version tidak mengubah alamat.** Alamat hanya mencatat template, atau versi bila datang dari tautan.

## 5. Asumsi

- Kolom Process Flow dan nomor karakteristik tidak ditawarkan untuk PFMEA. D-122 dan D-222 hanya menyebut CP, dan tidak ada PFMEA bawaan yang memakainya.
- Kolom yang sudah ada di template tetap tampil dan bisa diubah, walau jenisnya tidak lagi ditawarkan.

## 6. Temuan

- **E-162 (baru):** server masih menerima kolom Symbol, Process Flow, dan nomor karakteristik untuk semua jenis dokumen. Layar sudah menyaringnya; servernya belum. Diputuskan dan dibangun sehari sesudahnya (D-239, bagian 9).

## 7. Status test

Dijalankan di komputer pemilik (Windows), 23 Desember 2026:

| Test | Hasil |
|---|---|
| Vitest (`npm --prefix web test`) | 31 berkas, 229 test lulus. Enam test baru dan satu test yang diperluas ditulis dulu dan gagal dulu |
| `npm --prefix web run check` | 0 error, 0 peringatan |
| E2E penuh (`npm --prefix web run test:e2e`) | 82 dari 82 lulus |
| Test Go | Tidak dijalankan ulang, karena tidak ada kode Go, SQL, atau kontrak yang berubah |

Yang ditambah di E2E:

- `web/e2e/formats.test.ts`: keterangan dan jenis kolom per jenis dokumen, halaman tambah, muat ulang, dan tampilan akun tanpa E-11 (termasuk K-14).
- `web/e2e/formsets.test.ts`: menambah form set (sebelumnya belum ada test E2E-nya), tautan sheet, dan tautan dari Legacy documents.
- `fitsPhone` di `web/e2e/helpers.ts`: memeriksa lebar 375px untuk formulir yang tidak terlihat admin, karena `responsive.test.ts` login sebagai admin.

Gambar Help yang diganti hanya `form-sets`.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi `fieldKinds(typeKey, area, risk)` dalam TypeScript.

- **Masukan:** jenis dokumen (`pfd`, `pfmea`, `cp`), area (`header`, `row`), dan metode risiko (`rpn`, `ap`, `none`).
- **Hasil:** daftar jenis field yang ditawarkan, menurut tabel di bagian 1. Field header hanya boleh Text, Date, Select, dan Document number.

Lalu tulis satu test untuk PFMEA bermetode AP. Bandingkan dengan `web/src/lib/formats.ts` dan `web/src/lib/formats.spec.ts`.

## 9. Lanjutan 24 Desember 2026: server ikut menolak (D-239, E-162)

**Keputusan pemilik:** "Ya, buat".

**Yang berubah**
- `cleanNewField` di `internal/template/template.go` menolak kolom Symbol untuk PFD, dan kolom Process Flow serta nomor karakteristik untuk PFD dan PFMEA. Jawabannya 422, kode `not_allowed` di field `kind`.
- `GetFormatVersion` di `sql/queries/templates.sql` ikut membaca jenis dokumen template-nya, supaya aturan itu tidak butuh query tambahan.
- Kontrak `addFormatField` di `api/openapi.yaml` menyebut aturannya. Bentuk data API tidak berubah.
- Kolom yang sudah ada tidak disentuh. Di database pengembangan tidak ada kolom yang melanggar aturan ini.

**Mengapa aturannya ditulis dua kali**
- Layar memakainya untuk menyusun pilihan, server untuk menolak. Yang menjaga data adalah server, karena API bisa dipanggil tanpa layar (R-API-01).
- Tabel di `internal/template/field_kinds_test.go` dan `web/src/lib/formats.spec.ts` sama. Bila aturannya berubah, keduanya diubah bersama.

**Cara mencoba**
1. Jalankan `go test -short ./internal/template -run TestFieldKindsPerDocumentType -v`. Test ini tidak butuh Docker.
2. Baca tabelnya, lalu hapus sementara satu `case` D-239 di `cleanNewField` dan jalankan lagi. Test menyebut jenis kolom mana yang lolos.

**Status test**

Dijalankan di komputer pemilik (Windows), 24 Desember 2026:

| Test | Hasil |
|---|---|
| Test Go semua paket (`go test ./...`) | Lulus. Test baru ditulis dulu dan gagal dulu |
| Uji performa (`TestPerformance`) | Lulus |
| `formats.spec.ts` dan `npm --prefix web run check` | 16 test lulus, 0 error |
| E2E `formats`, `formsets`, `versions` | 12 dari 12 lulus. E2E penuh tidak diulang, karena layar tidak berubah |

Pada putaran pertama paket `internal/server` gagal sebelum test-nya mulai: testcontainers melaporkan "rootless Docker is not supported on Windows", padahal Docker menyala dan paket lain lulus. Sesudah dijalankan ulang sendirian, 68 test-nya lulus. Bila pesan itu muncul lagi, jalankan ulang paketnya; test yang tidak sempat jalan tidak boleh dihitung lulus.
