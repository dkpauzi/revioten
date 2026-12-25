# Paket UML · Sistem PFD, PFMEA, dan CP

- **Versi:** draft 0.34, 25 Desember 2026. Draft 0.34 (brief v1.80, migrasi 00068) hanya memperbarui istilah Lembar depan di U1 (D-252); kolom `qcpc_cover` di `customers` dan `cover` di `print_logs` belum ada di U8. Draft 0.33 (brief v1.79, migrasi 00067) hanya menambah istilah Lembar depan, Lambang QCPC, dan Daftar part di U1 (D-251); kolom `front_sheet` dan `front_sheet_version` di `documents` belum ada di U8. Draft 0.32 (brief v1.78, migrasi 00066) hanya menambah istilah Bentuk cetakan di U1 (D-250); kolom `print_form`, `form_number`, dan `print_layout_id` belum ada di U8. Draft 0.31 (brief v1.77, migrasi 00065) hanya menambah istilah QCPC Koito dan memperbarui Form set di U1 (D-248); kolom baru `approval_route_id` dan `template_part` belum ada di U8, yang masih dari migrasi 00061. Draft 0.30, 24 Desember 2026. Draft 0.30 (brief v1.75) hanya memperbarui kelompok menu di U1 (D-246); gambar sequence yokoten di U7 masih menulis menu lama, Documents → Yokoten. Draft 0.29 (brief v1.72, migrasi 00064) menambah peran Pemohon perubahan dan tahap permintaan di U1 dan U3, dan memindahkan yokoten, SQAM, logo, serta review berkala dari hak E-3 ke E-4 (D-244). Hanya teksnya yang berubah: gambar U3 dan U7 masih draft 0.28, dan sequence yokoten, SQAM, serta review berkala masih menulis hak E-3. Draft 0.28, 17 Desember 2026. Draft 0.28 menambah 32 sequence diagram U7, satu untuk setiap use case PPAP Engineer yang sudah dibangun (D-199), beserta daftarnya di `U7-daftar-sequence.md`; temuan UC-38 dan ringkasan kontrak poin PFD dicatat sebagai E-150. Draft 0.27, 16 Desember 2026. Draft 0.27 menggambar U3 dan U7 tanpa PlantUML atau Mermaid: sepuluh diagram use case dan enam sequence diagram di `gambar/`, dibuat oleh skrip Python di `tools/`. Aktor U3 disesuaikan dengan matriks peran D-199, UC-09 pindah ke PPAP Engineer (D-209), UC-63 menjadi MVP (D-177), dan fitur yang belum punya use case dicatat sebagai E-149. Draft 0.26, 30 November 2026. Draft 0.26 (brief v1.57, kode sampai D-228, migrasi 00061) menambah UC-66 sampai UC-69 (import dari Excel) di U3, istilah lompatan, konektor, dan form tersembunyi di U1, catatan langkah PFD di snapshot revisi di U5, dan membangkitkan ulang U8 (89 tabel, termasuk logo perusahaan D-223). Draft 0.25, 24 November 2026. Draft 0.25 memecah U4 menjadi diagram pendek, membetulkan sintaksnya, dan menambah alur pembuatan template. Draft 0.24 menambah U4, activity diagram dengan swimlane untuk dokumen baru (tanda tangan basah dan digital), migrasi, dan revisi, dari brief v1.53 dan kode sampai I5. Draft 0.23 (21 November 2026, brief v1.40 dan kode sampai D-209, migrasi 00053, sesuai D-80: UML mengikuti kode) memindahkan master data dari admin ke PPAP Engineer di U3 (hak E-11 menggantikan A-2). Draft 0.22 menambah DocumentSubmission di U5 dan U8. Draft 0.21 menambah error_reports dan problem_reports di U8, dan Project Leader pembantu (D-206) di U3. Draft 0.20 menambah tanda tangan digital di U5-J dan U8 (SignatureRequest, SignatureSlot, Signature). Draft 0.19 mengganti matriks peran di U3 dan menambah atribut peran di U5 dan U8. Draft 0.18 menambah EOL model, tanda siap cetak, dan kunci laporan pemicu di U5-J dan U8. Draft 0.17 menambah U5-J review berkala, UC-58 dan UC-65, hak L-5, dan U8 dari migrasi 00047. Draft 0.16 menyusul kode Tahap 4 sampai 9: U5-F sampai U5-I baru, U8 dibangkitkan ulang dari database (79 tabel), U2 menambah aplikasi lain, web ECR, Microsoft 365, dan antivirus, U3 menambah status pembangunan, notifikasi, dan ECR, U6 baru. Riwayat: draft 0.12 dari pemilik; 0.13 dan 0.14 menambah hasil tinjauan desain UI dan keputusan D-121 sampai D-126. Nama jabatan mengikuti bagan organisasi NPI (D-54).
- **Tujuan:** bahan bagi tim IT untuk membangun versi mereka sendiri tanpa melihat kode (D-33, D-38). Paket ini dibekukan sebagai v1.0 di milestone M8.4 (R-UML-03).
- **Kode berjalan sejajar:** mulai 27 Oktober 2026 kode dibangun sejajar dengan UML yang tersisa, dan dipakai untuk mengevaluasi desain (D-77). Temuan dari kode dicatat di `docs/evaluasi-desain.md` lalu diputuskan pemilik (usulan, brief bagian 15).

## Isi dan status

| ID | Artefak | File | Status |
|---|---|---|---|
| U1 | Glosarium | `U1-glosarium.md` | Draft 0.30: kelompok menu (D-246). Draft 0.29: Pemohon perubahan dan Tahap permintaan (D-244). Draft 0.26: lompatan, konektor, dan form tersembunyi (D-218, D-227, D-228). Draft 0.16: istilah migrasi, dasbor, API integrasi, web ECR, email notifikasi, dan row-level security. Draft 0.11 sampai 0.15: istilah layar Inggris (D-98), penomoran, format template, process template, kolom terisi otomatis, menu, dan varian poin. Kolom Cek WI diisi pemilik. |
| U2 | Diagram konteks C4 | `U2-c4-konteks.puml`, `export/U2-c4-konteks.svg`, `export/U2-c4-konteks.png` | Draft 0.16 (sumber diperbarui, gambar di `export/` masih draft 0.7 sampai dirender ulang) |
| U3 | Diagram use case dan spesifikasi use case | `U3-daftar-use-case.md`, `gambar/U3-*.svg` dan `.png` (10 diagram, dari `tools/gambar_u3.py`) | Draft 0.27: gambar baru tanpa PlantUML, aktor menurut D-199, UC-58 dan UC-65 ikut tergambar, UC-66 sampai UC-69 di U3-F. `U3-use-case.puml`, `U3-gaya.iuml`, dan `export/U3-*` (selain U3-H peta pengguna) adalah versi lama dan tidak dipakai lagi. Draft 0.26: UC-66 sampai UC-69, import akun, customer dan model, proses, dan isi process template dari Excel (I1 sampai I5). Draft 0.16: bagian Status pembangunan, U3-G API integrasi dan ECR, U3-H email notifikasi, U3-I portal (masa depan). Gambar di `export/` masih draft 0.9 sampai dirender ulang. Spesifikasi lengkap (prasyarat, alur, hasil) masih langkah 5 urutan S2. |
| U3 (lampiran) | Peta pengguna dan hak akses | `U3-peta-pengguna.md`, `U3-peta-pengguna.puml`, `export/U3-H-peta-pengguna.svg` dan `.png` | Baseline, disetujui pemilik 27 Oktober 2026 (D-66). Draft 0.16 menambah layar Roles, row-level security, dan bagian 7 "Siapa yang butuh akun"; isi matriks hak tidak berubah. |
| U4 | Activity diagram dengan swimlane | `U4-activity.puml` (11 diagram) | Draft 0.25: U4-E1 dan U4-E2 pembuatan template, U4-A1 sampai U4-A3 dokumen baru dengan tanda tangan basah, U4-B tanda tangan digital, U4-C1 dan U4-C2 migrasi, U4-D1 dan U4-D2 revisi. Setiap diagram dibuat pendek supaya bisa ditempel ke server PlantUML. Belum dirender |
| U5 | Diagram kelas domain | `U5-kelas-domain.puml` (10 diagram) | Draft 0.26: langkah PFD dan lompatan di snapshot revisi CP (D-212, D-227). Draft 0.16: U5-F dokumen dan baris, U5-G perubahan dan revisi, U5-H cetak dan migrasi, U5-I integrasi dan notifikasi. Draft 0.17: U5-J review berkala. U5-E berisi usulan UX yang belum diputuskan. |
| U6 | State machine | `U6-state-machine.puml` (5 diagram) | Draft 0.16, baru: nomor dokumen, perubahan, revisi, versi template dan form set, email dan job ekspor |
| U7 | Sequence diagram | `U7-daftar-sequence.md`, `gambar/U7-*.svg` dan `.png` (38 diagram, dari `tools/gambar_u7.py` dengan data di `tools/u7_a.py` sampai `u7_f.py`) | Draft 0.28: satu diagram per use case PPAP Engineer yang sudah dibangun (`U7-UCnn-*`), dengan daftar use case yang tidak digambar dan alasannya. Draft 0.27, baru: U7-1 alokasi nomor, U7-2 propagasi template dan verifikasi, U7-3 cetak, scan, dan rilis, U7-4 verifikasi QR, U7-5 usulan perubahan lewat API, U7-6 yokoten (brief bagian 18 dan urutan S2). Isi diambil dari kode; pesan menyebut endpoint (U10) dan tabel (U8), bukan nama fungsi |
| U8 | ERD fisik | `U8-erd.puml` (10 diagram), dibangkitkan oleh `tools/u8_dari_database.py` | Draft 0.26: 89 tabel dan 174 hubungan sampai migrasi 00060 (migrasi 00061 hanya mengubah data). Draft 0.16: 79 tabel dan 147 hubungan sampai migrasi 00046, ditandai `<<RLS>>` untuk tabel yang disaring database. Jangan diedit tangan: jalankan skripnya lagi sesudah migrasi baru. Belum dirender |
| Lampiran | Usulan desain UI dan temuan register | `usulan-desain-ui.md` | Draft 0.12, status semua butir Terbuka |
| U9 | Diagram komponen C4 dan deployment | | Belum. Gambaran tertulisnya ada di `docs/presentasi/dokumen-untuk-it.md` bagian 2 dan 6 |
| U10 | File OpenAPI | `api/openapi.yaml` (UI API `/api/v1`) dan `api/integration.yaml` (API integrasi `/integration/v1`, Tahap 9) | Berjalan per milestone. Bentuk API integrasi dijaga contract test (`api/integration.contract.json`) |
| U11 | Catatan keputusan | Log keputusan di brief bagian 6 | Berjalan |
| U12 | Skenario penerimaan (Given, When, Then) | | Belum (S4) |
| U13 | Matriks keterlacakan | | Belum |
| U14 | Kebutuhan kualitas | | Belum. Sebagian ada di `docs/presentasi/dokumen-untuk-it.md` bagian 4, 5, dan 7. Batas performa usulan (baca di bawah 500 ms, tanpa N+1; tulis di bawah 2 detik) dan hasil ukurnya: E-148 dan `internal/server/perf_test.go` |

## Cara menggambar U3 dan U7 (tanpa PlantUML)

Sejak draft 0.27, gambar U3 dan U7 dibuat oleh skrip Python sendiri, bukan PlantUML atau Mermaid. Isinya ditulis sebagai data di bagian bawah skrip, jadi bila daftar use case atau alur di kode berubah, ubah datanya lalu jalankan lagi dari root repo:

```
python docs/uml/tools/gambar_u3.py
python docs/uml/tools/gambar_u7.py
```

- `gambar_u7.py` menerima awalan nama untuk menggambar sebagian, misalnya `python docs/uml/tools/gambar_u7.py U7-UC4`, dan `--tanpa-png` untuk SVG saja. Mesin sequence diagram ada di `tools/sequence_dasar.py`; data diagram per use case di `tools/u7_a.py` sampai `u7_f.py` (lihat `U7-daftar-sequence.md`).

- Hasilnya ditulis ke `gambar/`: SVG (bisa dibuka di browser dan diperbesar tanpa pecah) dan PNG skala 2.
- Skrip Python hanya memakai pustaka bawaan. Lebar teks dihitung dari tabel lebar huruf Inter di `tools/lebar_huruf.py` (dibuat sekali oleh `tools/buat_lebar_huruf.py`, butuh Pillow).
- PNG dibuat oleh `tools/svg_ke_png.mjs` lewat Chromium dari Playwright: butuh Node dan `npm --prefix web ci`, dan sekali `npm --prefix web exec -- playwright install chromium`. Tanpa Node, hanya SVG yang ditulis. Bila Pillow terpasang, PNG diperkecil menjadi 128 warna.
- Huruf di SVG: Inter bila terpasang, lalu Segoe UI dan Arial. Di Windows tanpa Inter, teks tampil dengan Segoe UI yang sedikit lebih sempit, jadi tetap muat.
- Tata letaknya sengaja sederhana: setiap use case diberi kolom dan baris, dan aktor diberi baris. Bila garis menabrak bentuk lain, pindahkan barisnya di data.
- Terbukti di container cloud (16 Desember 2026) dengan Python 3.13, Node 22, dan Chromium bawaan; belum dicoba di komputer pemilik.

## Cara merender (PlantUML, untuk diagram lain)

Alat dan versinya mengikuti brief bagian 7:
- PlantUML v1.2026.9
- C4-PlantUML v2.14.0, sudah disalin ke `lib/` beserta lisensi MIT-nya
- Java dan Graphviz terpasang. Draft ini dirender dengan OpenJDK 21.0.12 dan Graphviz 2.43.0.

Jalankan dari folder ini:

```
java -jar plantuml-1.2026.9.jar -tsvg -o export U2-c4-konteks.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U2-c4-konteks.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U3-use-case.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U3-use-case.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U3-peta-pengguna.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U3-peta-pengguna.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U5-kelas-domain.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U5-kelas-domain.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U8-erd.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U8-erd.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U6-state-machine.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U6-state-machine.puml
java -jar plantuml-1.2026.9.jar -tsvg -o export U4-activity.puml
java -jar plantuml-1.2026.9.jar -tpng -o export U4-activity.puml
```

U8 dibangkitkan dari database, bukan ditulis tangan. Sesudah migrasi baru, dari root repo dengan PostgreSQL menyala:

```
python docs/uml/tools/u8_dari_database.py revioten
```

**15 November 2026:** sumber draft 0.16 belum dirender, karena Java dan PlantUML belum terpasang di komputer pemilik. Gambar di `export/` masih versi lama sampai perintah di atas dijalankan.

U5 dan U8 ditulis di container cloud. Pada 3 November 2026 keduanya, beserta U3, berhasil dirender di container dengan PlantUML 1.2022.12 dan Graphviz, versi lama yang ada di sana, jadi sintaksnya sudah lolos pemeriksaan dasar. U2 tidak bisa dirender dengan versi lama itu karena C4-PlantUML 2.14.0 butuh PlantUML yang lebih baru. Jalankan perintah di atas di komputer pemilik, lalu commit hasilnya. Bila PlantUML menolak salah satu baris, catat pesannya agar file sumbernya dibetulkan.

File diagram memasang `RELATIVE_INCLUDE` sebelum include. Dengan begitu C4-PlantUML diambil dari `lib/`, bukan dari internet, dan versinya tetap terkunci (R-UML-04).

## Konvensi

- Setiap elemen membawa ID dari brief (R-, D-, SC-), supaya bisa ditelusuri ke aturannya (R-UML-01).
- Paket ini menggambarkan perilaku, data, dan aturan, bukan struktur kode. Tim IT boleh memakai stack lain (R-UML-02).
- Penjelasan ditulis dalam bahasa Indonesia. Nama jabatan, standar, dan tahap tanda tangan memakai istilah brief dan WI (R-UML-05, usulan).
- Elemen masa depan (latihan tahap 9 dan 10) digambar putus-putus dan berwarna abu-abu (R-UML-06, usulan).
- Hubungan putus-putus berarti tindakan di atas kertas, di luar sistem. Contohnya tanda tangan basah.

## Yang masih menunggu jawaban

Pertanyaan yang lebih luas ada di brief bagian 12. Temuan dari kode yang belum diputuskan pemilik, termasuk yang menyentuh U1, U3, U5, dan U8, ada di `docs/evaluasi-desain.md` (status Terbuka).
