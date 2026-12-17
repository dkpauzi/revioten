# U7 · Daftar sequence diagram

- Paket UML: draft 0.28, 17 Desember 2026 (draft 0.27: 16 Desember 2026).
- Draft 0.28 menambah satu sequence diagram untuk setiap use case PPAP Engineer yang sudah dibangun (permintaan pemilik, 17 Desember 2026: "per use case untuk ppap enginer saja"). Enam diagram alur dari draft 0.27 tetap ada.
- PPAP Engineer di sini berarti peran D-199. Peran ini memegang use case beraktor Penyusun, PPAP Engineer, Dokumen kontrol, dan Petugas migrasi di U3. Di setiap gambar, aktornya ditulis "PPAP Engineer" bersama aktor U3 dan hak yang diperiksa server, misalnya "sebagai Penyusun · hak E-2".
- Isi gambar diambil dari kode (D-80). Pesan menyebut endpoint (`api/openapi.yaml`) dan tabel (U8), bukan nama fungsi Go (R-UML-02). Nama fungsi hanya ditulis di baris "Sumber kode" di bawah gambar.

## Cara membaca

- Garis penuh dengan kepala penuh adalah pesan sinkron. Garis putus-putus dengan kepala terbuka adalah balasan.
- Kotak sempit di garis hidup berarti peserta itu sedang bekerja.
- Bingkai **critical** adalah satu transaksi database: semua langkah di dalamnya berhasil, atau semuanya batal.
- **alt** adalah pilihan, **opt** berarti bila, dan **loop** berarti berulang.
- Nomor langkah berurutan di setiap gambar. Teks berhuruf mono adalah permintaan HTTP.

## Diagram per use case

Semua berkas ada di `gambar/` sebagai `.svg` dan `.png`.

### A. Akses dan pengaturan (`tools/u7_a.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-03 | Kelola customer, Project Group, group model, model, dan part number | PPAP Engineer (E-11) | `U7-UC03-customer-model` | `internal/customer/service.go`, `internal/product/service.go` |
| UC-04 | Kelola master proses | PPAP Engineer (E-6) | `U7-UC04-master-proses` | `internal/process/service.go` |
| UC-05 | Kelola jenis dokumen, jenis perubahan, dan sumber perubahan | PPAP Engineer (E-11) | `U7-UC05-jenis-dokumen-perubahan` | `internal/numbering/service.go`, `internal/change/service.go` |
| UC-06 | Kelola rute approval | PPAP Engineer (E-11) | `U7-UC06-rute-approval` | `internal/approval/service.go`, `internal/customer/service.go` |
| UC-09 | Kelola master dokumen terkait | PPAP Engineer (E-6) | `U7-UC09-dokumen-terkait` | `internal/template/refdoc.go`, `internal/document/refs.go` |

### B. Penomoran dan template (`tools/u7_b.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-10 | Daftarkan nomor dokumen | Penyusun (E-1) | `U7-1-alokasi-nomor` (draft 0.27) | `internal/numbering` |
| UC-11 | Daftarkan nomor sebagai set | Penyusun (E-1) | `U7-UC11-nomor-set` | `internal/numbering/set.go` |
| UC-13 | Ubah status nomor | Dokumen kontrol (E-8) | `U7-UC13-status-nomor` | `internal/numbering/registry.go` |
| UC-14 | Impor nomor lama | Dokumen kontrol (E-8) | `U7-UC14-impor-nomor-lama` | `internal/numbering/import.go`, `import_file.go` |
| UC-20 | Kelola format template | PPAP Engineer (E-11) | `U7-UC20-format-template` | `internal/template/service.go` |
| UC-21 | Kelola process template | PPAP Engineer (E-6) | `U7-UC21-process-template` | `internal/template/process_service.go` |
| UC-22 | Terbitkan versi template | PPAP Engineer (E-6, E-11), dengan PPAP Engineer Supervisor (V-3) | `U7-UC22-terbitkan-versi` | `internal/template/version.go` |
| UC-23 | Propagasikan versi template | PPAP Engineer (E-6) | `U7-2-propagasi-template` (draft 0.27) | `internal/document/propagate.go`, `internal/change` |

### C. Dokumen dan perakitan (`tools/u7_c.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-30 | Rakit dokumen baru dari template | Penyusun (E-2) | `U7-UC30-rakit-dokumen` | `internal/document/document.go`, `compose_pfd.go` |
| UC-31 | Mulai dari komposisi model lain | Penyusun (E-2) | `U7-UC31-salin-model-lain` | `internal/document/copy.go` |
| UC-32 | Edit baris di editor tabel | Penyusun (E-2) | `U7-UC32-edit-baris` | `internal/document/document.go` |
| UC-33 | Tempel blok sel dari Excel | Penyusun (E-2) | `U7-UC33-tempel-excel` | `web/src/lib/paste.ts`, `internal/document/document.go` |
| UC-34 | Atur urutan proses dan nomor operasi | Penyusun (E-2) | `U7-UC34-urutan-nomor-operasi` | `internal/document/order.go` |
| UC-35 | Tandai perbedaan lokal atau putus tautan | Penyusun (E-2) | `U7-UC35-perbedaan-putus-tautan` | `internal/document/difference.go` |
| UC-36 | Cek PFMEA dan CP berdampingan | PPAP Engineer (V-2) | `U7-UC36-cek-pfmea-cp` | `internal/document/comparison.go` |

### D. Perubahan dan revisi (`tools/u7_d.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-40 | Ajukan permintaan perubahan | Penyusun (E-3) | `U7-UC40-ajukan-perubahan` | `internal/change/request.go`, `attachment.go`, `internal/storage` |
| UC-42 | Isi daftar periksa dampak | Penyusun (E-3) | `U7-UC42-daftar-periksa-dampak` | `internal/change/impact.go` |
| UC-43 | Kerjakan draft revisi | Penyusun (E-2) | `U7-UC43-draft-revisi` | `internal/change/verify.go`, `internal/document/ready.go` |
| UC-44, UC-45 | Jalankan yokoten, putuskan per dokumen target | Penyusun (E-3) | `U7-6-yokoten` (draft 0.27) | `internal/change` |
| UC-46 | Terapkan perubahan surut SQAM | Penyusun (E-3) | `U7-UC46-perubahan-surut-sqam` | `internal/change/sqam.go`, `logo.go` |

### E. Cetak dan rilis (`tools/u7_e.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-50, UC-52 | Cetak untuk tanda tangan, catat rilis | Penyusun (E-5), Dokumen kontrol (E-7) | `U7-3-cetak-rilis` (draft 0.27) | `internal/printout`, `internal/document/release.go` |
| UC-53 | Cetak salinan terkendali | Dokumen kontrol (E-9) | `U7-UC53-salinan-terkendali` | `internal/printout/service.go` |
| UC-58 | Review berkala set dokumen | Penyusun (E-3), dengan orang kedua (V-1) | `U7-UC58-review-berkala` | `internal/review/review.go` |

### F. Migrasi, ukuran, dan import (`tools/u7_f.py`)

| UC | Nama | Aktor U3 | Gambar | Sumber kode |
|---|---|---|---|---|
| UC-60 | Masukkan dokumen lama sebagai baseline | Petugas migrasi (E-10) | `U7-UC60-dokumen-lama` | `internal/document/migrate_set.go`, `migrate.go` |
| UC-61 | Bandingkan dengan Excel lama | Petugas migrasi (L-4) | `U7-UC61-bandingkan-excel-lama` | `internal/document/excelcompare.go` |
| UC-62 | Tautkan baris hasil tempel ke template | Petugas migrasi (E-2) | `U7-UC62-tautkan-baris` | `internal/document/link.go` |
| UC-63 | Verifikasi terhadap hardcopy bertanda tangan | Petugas migrasi kedua (E-10) | `U7-UC63-verifikasi-hardcopy` | `internal/document/migrate.go` |
| UC-65 | Lihat laporan kinerja PPAP Engineer | Penyusun atau supervisor (L-5) | `U7-UC65-laporan-kinerja` | `internal/metrics/performance.go` |
| UC-67 | Import customer dan model dari Excel | PPAP Engineer (E-11) | `U7-UC67-import-customer-model` | `internal/masterimport/masterimport.go` |
| UC-68 | Import nama proses dan alias dari Excel | PPAP Engineer (E-6) | `U7-UC68-import-proses` | `internal/process/import.go` |
| UC-69 | Import isi process template dari Excel | PPAP Engineer (E-6) | `U7-UC69-import-isi-process-template` | `internal/template/process_import.go` |

## Diagram alur dari draft 0.27

Enam diagram ini menggambar alur yang melintasi beberapa use case dan aktor. Datanya ada di `tools/gambar_u7.py`.

| Gambar | Isi | Use case |
|---|---|---|
| `U7-1-alokasi-nomor` | Alokasi nomor dengan baris penghitung dan kunci idempoten (R-NUM-03) | UC-10 |
| `U7-2-propagasi-template` | Propagasi versi process template, lalu verifikasi | UC-23, UC-41 |
| `U7-3-cetak-rilis` | Cetak untuk tanda tangan, unggah scan, dan catat rilis | UC-50, UC-52 |
| `U7-4-verifikasi-qr` | Verifikasi cetakan lewat QR | UC-56 |
| `U7-5-usulan-api` | Usulan perubahan lewat API integrasi | UC-82, UC-87, UC-41 |
| `U7-6-yokoten` | Yokoten ke model lain | UC-44, UC-45 |

## Use case PPAP Engineer yang tidak digambar

| UC | Alasan |
|---|---|
| UC-24, UC-25 | Belum dibangun (usulan UX-03 dan UX-01). |
| UC-38 | Belum punya kode sendiri. SC-ESD-K001 dicatat sebagai dokumen terkait (UC-09, D-89); titik masuk dan keluar R-DOC-10 belum dibangun. Lihat E-150. |
| UC-39 | Belum dibangun (usulan UX-02). |
| UC-51 | Belum dibangun (M5.5a usulan). |
| UC-55 | Belum dibangun (usulan). Catatan cetak sudah ada (UC-53), tetapi layar salinan yang harus ditarik belum. |
| UC-85 | Masa depan (D-192). |
| UC-37, UC-47, UC-54, UC-64 | Milik semua pengguna internal, bukan khusus PPAP Engineer. |
| UC-41 | Milik Verifikator. Langkahnya ada di U7-2 dan di awal UC-43. |

Tanda tangan digital (D-198), Form Control Submission (D-207), dan penyetujuan form set (D-139) belum punya nomor use case (E-149), jadi belum digambar per use case.

## Cara menggambar ulang

Dari root repo:

```
python docs/uml/tools/gambar_u7.py               # semua diagram U7
python docs/uml/tools/gambar_u7.py U7-UC4        # hanya yang namanya diawali U7-UC4
python docs/uml/tools/gambar_u7.py --tanpa-png   # hanya SVG
```

- Mesin gambar ada di `tools/sequence_dasar.py`. Isi setiap diagram ditulis sebagai data di `tools/u7_a.py` sampai `tools/u7_f.py`, satu fungsi per use case.
- Untuk menambah diagram: tulis fungsi baru dengan `@diagram("U7-UCnn-nama")` di modul kelompoknya, lalu jalankan skrip. Diagram baru otomatis ikut.
- Pemeriksaan cepat dengan PNG skala 1: `SVG_SKALA=1 python docs/uml/tools/gambar_u7.py U7-UC40`.
- Syarat PNG sama dengan U3: Node dan Playwright (lihat README bagian "Cara menggambar U3 dan U7").
