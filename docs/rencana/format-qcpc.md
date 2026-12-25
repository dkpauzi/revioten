# Rancangan · Format QCPC Koito untuk Control Plan

- **Dibuat:** 25 Desember 2026, atas permintaan pemilik.
- **Status:** disetujui pemilik pada hari yang sama (D-247 sampai D-249). **Keempat sesinya dibangun 25 Desember 2026** (catatan: `docs/catatan/Q1-format-qcpc-koito.md`, `Q2-cetakan-qcpc.md`, `Q3-lembar-depan-qcpc.md`, dan `Q4-cetak-lembar-depan.md`).
- **Mockup:** `docs/rencana/mockup-qcpc.html`.
- **Sumber bentuk form:** manual kualitas PT Indonesia Koito edisi 2026 (Lampiran 10, form F-PIK-QA-022) dan satu contoh form terisi. Keduanya tidak ada di repo.

QCPC (Quality Control Process Chart) adalah bentuk Control Plan yang diminta PT Indonesia Koito. Isinya sama dengan Control Plan, tetapi kolom, cover, dan simbolnya mengikuti form customer itu.

## 1. Yang diminta

1. Format QCPC bisa dipilih seperti format lain.
2. Format dipilih per dokumen, misalnya PFD v1, PFMEA v2, dan QCPC Koito untuk Control Plan.
3. Untuk customer yang punya format sendiri, cover bisa dipilih: cover internal ditambah cover QCPC, atau hanya cover QCPC.
4. Diagram alur di QCPC punya gaya sendiri dan tidak menggantikan PFD internal.

## 2. Yang sudah ada dan yang belum

| Bagian | Sekarang | Yang perlu dibangun |
|---|---|---|
| Kombinasi format | Form set sudah bisa berisi format apa saja per sheet (D-133) | Dokumen baru selalu memakai form set customer. Pilihan saat membuat dokumen belum ada |
| Kolom tabel | Format template bisa diberi kolom baru | Format QCPC Koito dan empat kunci kolom baru |
| Kepala dan cover | Dipilih menurut jenis dokumen di kode | Dipilih menurut format |
| Diagram alur | Langkah PFD sudah ikut dibekukan di snapshot Control Plan (D-212) | Gambar dengan lambang QCPC |
| Daftar part | Belum ada | Data baru di dokumen |
| Rute approval | Dua rute; bawaannya menurut customer | Rute QCPC Koito, dan format yang membawa rutenya sendiri |

## 3. Memilih format

Di **Buat dokumen** dan **Enter one set** (dokumen lama) ada tiga pilihan: PFD, PFMEA, dan Control Plan. Isi awalnya mengikuti bawaan customer.

- Kombinasi yang sudah disetujui sebagai form set langsung bisa dipakai.
- Kombinasi baru diajukan sekali lewat tombol **Ajukan kombinasi ini**. Sistem membuat draft form set, lalu PPAP Engineer Supervisor menyetujuinya seperti sekarang (D-139, D-148).
- Dokumen kedua dan ketiga di set yang sama mengikuti pilihan pertama, supaya satu set tidak memakai dua kombinasi.
- Dokumen yang sudah ada tidak berubah. Memindah dokumen lama ke QCPC tidak termasuk rancangan ini (D-171, Q-07).

## 4. Lembar tabel

A3 mendatar. Kolomnya:

| Kolom QCPC | Kunci kolom | Isi |
|---|---|---|
| NO, PROCESS NAME | otomatis | Dari PFD, tidak diketik |
| FACILITIES | `machine_tool` | Kunci yang sama dengan Control Plan v1 dan v2 |
| STANDARD OPERATION | `relevant_document` | Terisi dari master dokumen terkait |
| POINT | `control_point` (baru) | Karakteristik produk; bila kosong, karakteristik proses |
| STANDARD | `specification_tolerance` | Spesifikasi dari karakteristik yang sama |
| TOOLS/METHOD | `evaluation_technique` | Kunci yang sama |
| FREQUENCY INITIAL | `initial_frequency` (baru) | Diketik |
| FREQUENCY REGULAR | `sample_frequency` | Kunci yang sama |
| DATA RECORD | `data_record` (baru) | Diketik |
| RE-ACTION PLAN | `reaction_plan` | Kunci yang sama |
| REMARKS | `row_remarks` (baru) | Diketik |

- Kunci yang sama membuat isi process template terpakai ulang (D-146). Kolom baru muncul sendiri di halaman Process templates, karena halaman itu menggabungkan kolom semua format.
- POINT dan STANDARD butuh aturan baru: satu kolom bisa membaca beberapa kunci cadangan. Urutannya `control_point`, `product_characteristic`, lalu `process_characteristic`. STANDARD mengikuti sumber yang terpilih. Bila satu poin berisi karakteristik produk dan proses sekaligus, poin itu menjadi dua baris. Keduanya tetap tertaut ke poinnya, supaya propagasi template menjangkau keduanya (kolom `template_part`, E-183).
- Simbol penting dan simbol regulasi dipilih di kolom `special_char_class` yang sempit di layar, lalu dicetak di dalam kolom POINT.
- Isi kepala: production code memakai kunci `phase` dengan dua pilihan (PRE LAUNCH dan MASS PRODUCTION), ditambah packaging dan marking. Berpindah ke MASS PRODUCTION adalah revisi biasa.
- Sample size dan PIC tidak punya kolom di QCPC. Isinya tidak dipindah otomatis; penyusun menulisnya di REMARKS bila perlu.
- Halaman pertama memuat kepala lengkap dengan revision record dan persetujuan. Halaman berikutnya hanya kepala atas, supaya baris lebih banyak (D-250).
- REVISION RECORD memuat empat revisi terakhir. TOT ITEM adalah jumlah baris yang ditambah, diubah, atau dihapus sejak revisi terbit sebelumnya. APPROVAL hanya terisi untuk revisi bertanda tangan digital (D-250).
- FACILITIES dan STANDARD OPERATION satu langkah digabung bila isinya sama atau sel di bawahnya kosong (D-250).
- Segitiga merah tanda revisi tetap dipakai seperti cetakan lain (D-241).

## 5. Lembar depan (cover QCPC)

A4 mendatar, mengikuti form. Aturan "semua cover A4 tegak" (D-241) tetap berlaku untuk cover internal.

| Bagian | Sumber |
|---|---|
| Logo dan nama supplier | Data perusahaan (D-220) |
| Customer, part number, part name | Dokumen |
| Diagram alur | Langkah PFD internal satu set |
| Daftar part (nomor, nama, material, in plant atau out plant, supplier) | Diketik atau ditempel dari Excel, disimpan per dokumen |
| Catatan pengendalian dokumen | Riwayat revisi, 11 baris; revisi lama yang tidak muat ditunjuk ke cover internal (D-253) |
| Persetujuan supplier | Rute approval QCPC Koito; ruang di atas nama untuk tanda tangan dan stempel |
| Persetujuan customer | Judulnya nama customer dari master data; kotaknya kosong untuk diisi customer |
| Nomor form customer | Bawaan format (F-PIK-QA-022), bisa diganti di Format templates |

Diagramnya:

- **Satu sumber langkah.** PFD internal tetap dokumen sendiri dengan nomornya sendiri. QCPC menggambar langkah yang sama dengan delapan lambang form customer. Bila langkah di PFD berubah, diagram QCPC ikut berubah selama masih draft.
- Lambang awal: Decision menjadi quality inspection, simbol lain menjadi proses. Penyusun menggantinya per langkah di tab **Lembar depan**.
- Lompatan (D-227) digambar di kiri lambang, supaya tidak melewati nama proses. Bila jalurnya tidak bebas, lompatan ditulis, misalnya "OK → 12" (D-252). Aturan bentroknya diperiksa dengan cara yang sama seperti D-242.
- Sampai 14 langkah memakai dua kolom, sampai 30 langkah tiga kolom, dan sisanya di lembar depan berikutnya (D-252).
- Pindah kolom memakai garis, bukan konektor huruf, karena lingkaran kecil di form ini berarti WIP stock station.
- Kotak NCP, SCRAP, dan REWORK tidak digambar, karena form tidak punya simbolnya.
- Bagian per PCB (D-155): setiap PCB mendapat lembar depan dan lembar tabelnya sendiri. Semua lembar depan ada di depan, lalu semua tabel (D-252).
- Langkah atau part yang berubah sejak revisi sebelumnya mendapat segitiga merah (D-241, D-252).

Daftar part yang lebih dari 39 baris berlanjut di lembar lanjutan. Hurufnya kecil (sekitar 6 pt) karena form memuat 39 baris di A4.

## 6. Pilihan cover

Pilihan ini tampil di panel **Cetak**, hanya untuk format yang punya cover sendiri:

- **Cover internal + cover QCPC**
- **Hanya cover QCPC**

Isi awalnya diatur per customer di **Print layouts**; sebelum diatur, dipakai cover internal + cover QCPC (D-252). Pilihan yang dipakai dicatat di log cetak. Isi dokumen dan hash-nya sama untuk kedua pilihan, karena cover hanya cara mencetak.

### Rute approval QCPC Koito (D-249)

Form QCPC punya tiga kotak untuk supplier, jadi dibuat rute dengan tepat tiga penanda tangan:

| Kotak di form | Tahap | Judul cetak | Jabatan yang boleh |
|---|---|---|---|
| Dibuat (Prepared) | Prepared | Process. Eng | PPAP Engineer, PPAP Staff, Project Leader, Project Engineer |
| Diperiksa (Checked) | Checked | Engineer | Project Engineer, Project Leader |
| Disetujui (Approved) | Approved | NPI Manager | NPI Manager |

- Judul dan jabatan mengikuti contoh QCPC terisi milik pemilik dan dua rute yang sudah ada. Akibatnya, QA QC Manager tidak menandatangani QCPC.
- Rute ini terpasang sendiri pada Control Plan berformat QCPC Koito, tanpa mengisi alasan. PFD dan PFMEA di set yang sama tetap memakai rute bawaan customer (D-47).
- Cover internal Control Plan itu memuat tiga penanda tangan yang sama, jadi kedua pilihan cover selalu cocok.
- Rute adalah master data, jadi bisa diubah di **Approval routes**.
- Bila rute lain dengan beberapa Approved tetap dipilih dengan alasan, kotak SUPPLIER di lembar depan dibagi menurut jumlah penanda tangan, sama seperti di tabel. Jadi tidak ada penanda tangan yang hilang, dan **Hanya cover QCPC** tidak perlu ditolak (D-252).

## 7. Urutan pembangunan

Setiap sesi ditutup dengan test, catatan, Help dua bahasa, dan commit sendiri.

| Sesi | Isi | Selesai bila |
|---|---|---|
| Q1 (selesai) | Format QCPC Koito, kolom baru, kunci cadangan, rute QCPC Koito, dan pilihan format saat membuat dokumen | Satu set PFD v1, PFMEA v2, dan QCPC Koito bisa dibuat, diisi, dan dirakit dari process template; Control Plan-nya memakai rute QCPC Koito |
| Q2 (selesai) | Lembar tabel di pratinjau, PDF, dan Excel | Bentuknya sama dengan mockup, dan Control Plan v1 dan v2 tidak berubah |
| Q3 (selesai) | Tab Lembar depan: lambang per langkah dan daftar part, ikut snapshot dan perbandingan revisi; lambangnya ikut saat menyalin model | Revisi terbit tidak berubah walaupun PFD atau daftar part diubah |
| Q4 (selesai) | Cetakan lembar depan dan pilihan cover | Dua pilihan cover benar di PDF dan Excel, tanpa garis yang bertabrakan |

Yang dijaga di semua sesi:

- Snapshot mendapat field baru yang boleh kosong, jadi hash revisi lama tidak berubah (R-REV-02).
- Tab Check, tanda tangan digital, submission, yokoten, dan pencatatan dokumen lama tetap berjalan untuk QCPC.
- Daftar part tidak ikut disalin dari model lain, karena part-nya milik model asal (D-251).

## 8. Keputusan pemilik (25 Desember 2026)

| ID | Pertanyaan | Keputusan |
|---|---|---|
| K-1 (E-177) | Bentuk form QCPC di repo public | Boleh, dengan nama customer dan nomor form (D-247) |
| K-2 (E-178) | Persetujuan kombinasi format baru | Ya, sekali per kombinasi (D-248) |
| K-3 (E-179) | Tempat memilih cover | Saat mencetak, dengan bawaan per customer (D-248) |
| K-4 (E-180) | Tempat menyimpan lambang QCPC | Di dokumen QCPC; PFD internal tidak berubah (D-248) |
| K-5 (E-181) | Kotak Disetujui hanya satu | Dibuat rute baru **QCPC Koito** (D-249) |
| Nama | QCPC v1 | Diganti menjadi **QCPC Koito** (D-248) |

## 9. Tafsiran yang perlu ditanyakan ke customer

Manual tidak menjelaskan hal berikut (E-182). Sampai ada jawaban, dipakai tafsiran di kolom kanan.

| Bagian form | Tafsiran sementara |
|---|---|
| TOT ITEM di revision record | Jumlah baris yang berubah di revisi itu, dihitung sistem |
| INITIAL dan REGULAR | INITIAL untuk awal produksi atau ganti model, REGULAR untuk pemeriksaan rutin |
| PACKAGING dan MARKING | Cara mengemas dan cara memberi tanda produk, teks bebas |
| Dua tempat persetujuan (cover dan tabel) | Keduanya diisi orang yang sama |
| Urutan tabel | Mengikuti nomor langkah PFD |

## 10. Catatan lain dari manual

- PFMEA boleh memakai form supplier sendiri, jadi PFMEA v2 bisa dipasangkan dengan QCPC.
- QCPC diserahkan dua kali: PRE LAUNCH sebelum tahap uji produksi, lalu MASS PRODUCTION sesudahnya.
- QCPC disimpan 20 tahun sesudah produk berhenti. Sistem tidak menghapus revisi terbit, tetapi penyimpanan backup selama itu belum diatur.
