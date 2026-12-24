# Audit rilis PFD lama: template, symbols, menu Home, dan alur verifikasi

- **Tanggal:** 17 Desember 2026
- **Permintaan pemilik:** cek ulang alur web dengan satu target, yaitu rilis dokumen lama untuk PFD, dalam bentuk poin-poin dengan bukti kode. Kode tidak diubah sebelum audit selesai.
- **Asumsi dari pemilik:** PPAP Staff dan PPAP Engineer dianggap sama hak dan alurnya. Pernyataan ini menjawab bagian PPAP Staff dari E-155 (opsi a). Status E-155 belum saya ubah, karena keputusan dicatat di brief atas permintaan pemilik.
- **Lanjutan dari:** `docs/rencana/audit-alur-dokumen-lama.md` (E-151 sampai E-155, K-1 sampai K-3).
- **Yang tidak dilakukan:** tidak ada kode aplikasi yang diubah. Alur belum dijalankan ulang di browser untuk laporan ini; bukti berasal dari kode, migrasi SQL, teks layar, dan test. Nomor baris bisa bergeser bila file berubah.
- **Temuan desain baru:** E-156 sampai E-159 di `docs/evaluasi-desain.md` (Terbuka). Cacat teks dan tampilan diberi kode K-4 sampai K-10. Semua rencana perbaikan berstatus **(usulan)**.

## 1. Template dan Symbols untuk PFD

### 1.1 Apakah PFD harus punya format template yang terbit dulu?

- **Ya, secara tidak langsung.** Dokumen lama tidak memilih format template sendiri; ia memakai **form set** customer (atau form set bawaan).
  - `formSetOf` (`internal/document/document.go:385-400`) menolak bila form set belum punya versi terbit: "The form set of this customer has no published version yet. Ask a form approver to publish it."
  - `migrateOne` memanggil `formSetOf` untuk setiap dokumen lama (`internal/document/migrate.go:188`).
- **Satu PFD lama butuh ketiga sheet terbit.** Form set hanya bisa terbit bila format PFD, PFMEA, dan CP-nya sudah terbit (`internal/template/formset.go:420`).
  - Format tanpa AP (PFD v1, PFMEA v1, Control Plan v1) diterbitkan pemegang E-11, yaitu PPAP Engineer, boleh penyusunnya sendiri (`internal/template/version.go:64-73`, D-143, D-209).
  - Form set diterbitkan pemegang V-3 (PPAP Engineer Supervisor), bukan penyusun draft-nya (`formset.go:394`, `:412`). Bawaannya semua pemegang V-3 harus setuju (D-148).
- **Data awal masih draft.** Versi format dan form set bawaan dibuat berstatus draft (`sql/migrations/00011_create_format_templates.sql:180`, `00019_form_sets.sql:117-122`).
- **Akibatnya untuk PFD:** sebelum PFD lama pertama bisa dimasukkan, PPAP Engineer menerbitkan tiga format, lalu Supervisor menerbitkan form set. Ini prasyarat yang tidak terlihat dari menu migrasi; daftar "Ready to migrate?" di `/migration` hanya menautkan ke Form sets (`web/src/routes/migration/+page.svelte:199-202`). Lihat E-158.
- **Dampak sesudah terbit:** isi versi terbit tidak bisa diubah (M3.4, trigger migrasi `00016`). Kolom lompatan PFD (Jump to dan Jump label, D-227) hanya ditambahkan ke versi **draft** PFD v1 (`00060_pfd_jumps.sql`). Bila PFD v1 sudah diterbitkan sebelum migrasi 00060 berjalan, kolom itu baru tersedia lewat versi baru.

### 1.2 Apa tujuan format template?

- Format template adalah **susunan form** satu jenis dokumen: field header, kolom baris, metode risiko, tabel skala, simbol, dan aturan sorot (`formatIntro`, `web/src/lib/i18n/en.ts:1718`).
- Isi baris dokumen disimpan sebagai JSONB dan divalidasi terhadap **versi** format yang dipakai dokumen itu (D-02, R-DOC-01). Dokumen menyimpan `format_version_id` dan `form_set_version_id` (`sql/migrations/00021_documents.sql`), jadi mengubah format tidak merusak dokumen lama.
- Field punya ID tetap; label hanya tampilan (R-TPL-02). Field disembunyikan, tidak dihapus.
- **Untuk PFD**, PFD v1 berisi:
  - header: Process or Line (`process_line`), ditambah field cover dari migrasi `00056`;
  - kolom otomatis: nomor langkah dan proses (`00014_filled_columns_and_form_layout.sql:42-53`, D-122, D-123);
  - kolom isian: Flow Symbol dan NG Disposition (`00011:186-191`);
  - lompatan: Jump to dan Jump label (`00060`).
- **Kegunaan nyata untuk PFD lama:** bila hardcopy PFD punya kolom yang belum ada di PFD v1 (misalnya keterangan proses), kolom itu ditambahkan di Format templates lewat **Add a header field or column**. Untuk PFD, hanya itu alasan menyentuh halaman ini. Metode risiko, tabel skala, aturan sorot, dan simbol tidak dipakai PFD.

### 1.3 Apa fungsi Symbols, dan apa kaitannya dengan PFD?

- **Symbols adalah simbol karakteristik khusus** untuk kolom bertipe `symbol` di PFMEA (Classification) dan CP (Special Characteristic) (`00011:221`, `:270`). Contoh bawaan: Critical Process, Revision, Important Character, Regulation (`00011:248-252`, `:287`).
- **Revision** ditempatkan sistem pada baris yang berubah, bersama nomor revisi, dan tidak dipilih di kolom (`formatSymbolsAutomatic`, `en.ts:1815`, R-REV-09).
- **Tidak ada kaitan dengan alur proses PFD.** Simbol alur PFD (Process, Alternate Process, Decision, Connector, Merge, Document) adalah **pilihan kolom Flow Symbol**, diatur di bagian Columns, bukan di bagian Symbols (`00011:186-189`).
- **PFD v1 tidak punya simbol dan tidak punya kolom simbol** (blok PFD `00011:177-200` tidak mengisi `format_symbols`).
- **Tetapi bagian Symbols tetap tampil untuk PFD**, dengan kotak kosong yang bisa diisi (`web/src/routes/format-templates/+page.svelte:579-593`; tidak ada syarat jenis dokumen). Nama "Symbols" mudah tertukar dengan simbol alur. Lihat K-5.

### 1.4 Apa fungsi Add a format template, dan mengapa membingungkan?

- **Fungsinya:** membuat format template baru, kosong atau salinan versi format lain (`formatCreateTitle`, `+page.svelte:596-659`). Templatenya bisa untuk semua customer atau satu customer, dengan metodologi dan metode risiko. Hasilnya versi 1 draft.
- **Kapan perlu untuk PFD:** hampir tidak pernah. PFD v1 sudah ada; menambah kolom cukup di template yang ada (versi draft baru). Template baru hanya perlu bila satu customer memakai bentuk PFD yang benar-benar lain.
- **Mengapa satu halaman dengan edit membingungkan** (bukti di `+page.svelte`):
  - Form **Add a format template** ada di bagian paling bawah, **di bawah** semua bagian template yang sedang dipilih (Header fields, Columns, Rating tables, Symbols). Pengguna yang sedang mengedit PFD v1 melihat form tambah template seolah-olah bagian dari PFD v1.
  - Pesan berhasil dan gagal memakai satu tempat di atas halaman untuk kedua form (`+page.svelte:386-387`).
  - Error nama memakai satu `fieldErrors.name` untuk ganti nama dan tambah template; error form tambah hanya tampil bila belum ada template terpilih (`:430`, `:603`).
  - Ada dua tombol yang mirip: **Add a header field or column** (menambah kolom ke template terpilih, `:450`) dan **Add format template** (membuat template baru, `:657`).
  - Pilihan **Methodology** dan **Risk method** tetap tampil dan wajib untuk PFD (lihat 1.5).

### 1.5 Apakah keterangan mengikuti Document type yang dipilih?

- **Tidak. Keterangannya statis.**
  - `formatIntro` sama untuk semua template dan menyebut metode risiko, tabel skala, dan simbol, padahal PFD tidak memakainya (`en.ts:1718`).
  - Daftar **Methodology** di form tambah selalu berisi AIAG 4th, AIAG-VDA, SQAM, dan AIAG CP 2024, apa pun Document type-nya (`+page.svelte:616-623`).
  - **Risk method** wajib dipilih untuk semua jenis bila tidak menyalin (`internal/template/service.go:424-429`). Server menerima PFD dengan RPN atau AP; tidak ada aturan bahwa PFD bermetode None.
  - Bagian Symbols tampil untuk PFD (1.3). Bagian Rating tables dan Highlight rule sudah disembunyikan bila metode risikonya None (`:509`), jadi PFD v1 tidak menampilkannya.
- **Teks hak akses usang:** "Only the admin changes format templates." (`formatReadOnly`, `en.ts:1721`, juga `id.ts:1720`). Sejak D-209 yang mengubah format template adalah PPAP Engineer (E-11), dan admin hanya melihat. Lihat K-4.

### 1.6 Apa fungsi Process templates, dan hubungannya dengan PFD?

- **Fungsinya sekarang:** satu process template per proses, berisi sub-proses dan poin isi untuk **PFMEA dan CP** (M3.2, M3.3). Poin bisa berlaku umum atau per customer, group model, atau model (D-129), dan diterbitkan per versi (M3.4).
- **PFD tidak lagi diisi dari process template** (D-214).
  - Server menolak poin PFD baru: "The PFD is filled in per document, so process templates have points for the PFMEA and the CP only." (`internal/template/process_service.go:203`).
  - Rakit dari template tidak mengisi PFD.
- **Arah hubungannya terbalik:** PFD menjadi sumber untuk PFMEA dan CP.
  - Setiap langkah PFD menunjuk satu proses dari master Processes (`process_id`).
  - Di PFMEA atau CP, **From PFD** (`GET`/`POST /api/v1/documents/{id}/pfd-composition`) menampilkan setiap langkah PFD beserta process template terbit prosesnya. Langkah tanpa template mendapat satu baris "--" (D-211 sampai D-213).
- **Untuk rilis PFD lama:**
  - process template **tidak dibutuhkan**;
  - master **Processes** **dibutuhkan**, karena setiap langkah memilih proses yang sudah ada (`checkRowKnown` di `internal/document/document.go`, dan syarat `processes > 0` di `/migration`).
- **Teks layar usang:** "A process template lists the sub-processes of one process and their points for PFD, PFMEA, and CP." (`processTemplateIntro`, `en.ts:1934`). Ini sejenis dengan E-150, yang mencatat ringkasan kontrak yang masih menyebut PFD. Lihat K-6.

## 2. Menu Home PPAP Engineer: kondisi sekarang dan kebutuhan

### 2.1 Isi Home sekarang

Bukti: `web/src/routes/+page.svelte`, desain "Home v2" (D-202).

- **Empat kartu aksi** (`+page.svelte:26-33`):
  - **Make a new document set** → `/numbers` (E-1). Keterangannya "Register the numbers ... then compose them from the templates" (`en.ts:268`); untuk PFD bagian "compose from templates" sudah tidak berlaku (D-214).
  - **Revise a document** → `/documents` (L-4).
  - **Find a document** → `/documents/released` (L-1).
  - **Print for signature** → `/documents` (E-5). Kartu ini membuka daftar dokumen, bukan form cetak; cetak ada di toolbar dokumen (Output → Print). Keterangannya hanya menyebut tanda tangan basah (`en.ts:274`).
- **Waiting for you** (`GET /api/v1/inbox`, `internal/inbox/inbox.go`). Jenisnya:
  - Sign: tanda tangan digital yang menunggu orang ini;
  - Review: review 3 tahun;
  - Verify: **permintaan perubahan** yang menunggu verifikasi;
  - Confirm: konfirmasi review berkala;
  - Release: scan sudah diunggah atau tanda tangan digital lengkap, menunggu rilis dicatat;
  - Yokoten.

  **Dokumen lama yang menunggu verifikasi tidak termasuk.**
- **Opened recently:** lima dokumen terakhir dibuka, disimpan di `localStorage` browser dengan kunci `revioten.recent` (`web/src/lib/recent.ts:14-15`). Daftar ini milik browser, bukan akun: di komputer bersama, akun lain melihat daftar yang sama, walau server tetap memeriksa hak saat dokumen dibuka.
- **Tidak ada kartu migrasi** dan **tidak ada daftar Open task.**

### 2.2 Pemetaan kebutuhan dengan kondisi sekarang

| Kebutuhan Home | Kondisi sekarang | Status | Bukti |
|---|---|---|---|
| Register nomor | Kartu "Make a new document set" ke `/numbers` | Ada, tetapi nama dan keterangannya tercampur dengan "membuat dokumen" | `+page.svelte:28`, `en.ts:267-268` |
| Make document | Tidak ada kartu. Form **Make a document** ada di `/documents`, sesudah memilih customer, nomor Reserved, dan model | Tercampur (di balik "Revise a document") | `web/src/routes/documents/+page.svelte:163`, `en.ts:202` |
| Migration document, muncul hanya bila mode migrasi aktif | Saklar ada (`migration_mode`, Admin → Settings, R-MIG-06). Home tidak punya kartu. Menu **Legacy documents** tampil untuk E-10 **walau mode mati** (`menu.ts:46`). Halaman `/documents` sudah memakai pola yang benar: tautan hanya bila E-10 dan mode menyala (`documents/+page.svelte:36-37`, `:200`) | Sebagian | `menu.ts:46`, `api/openapi.yaml` (`migration_mode`) |
| Tiga jalur PFD, PFMEA, CP | **Enter one set** di `/migration`: bawaan satu set, atau tanpa centang satu nomor per jenis (D-216). PFD saja bisa dengan mengisi kolom PFD saja | Ada | `migrate_set.go:132`, `POST /api/v1/migration/sets` |
| Input nomor lama, customer, model, lalu mulai PFD | Form Enter one set (customer, nomor, revisi, tanggal berlaku, nama di hardcopy, model). Sesudah itu pengguna kembali ke papan status dan membuka dokumennya sendiri | Ada, tanpa langkah lanjut otomatis | `web/src/routes/migration/+page.svelte` |
| Isi PFD | Grid di workbook: nomor langkah, proses, Flow Symbol, NG Disposition, Jump to | Ada | `web/src/routes/documents/view/+page.svelte` |
| Halaman review sesuai dokumen | **Preview** (diagram A4 dari rencana halaman server) dan tab **Cover** | Ada | `GET /api/v1/documents/{id}/page-preview` |
| Upload scan atau softcopy, opsional | Satu scan per revisi draft (PDF, PNG, JPG, maks 30 MB), di panel **Revisions**, bukan di panel Legacy document. Opsional (D-186) | Ada, letaknya terpisah | `POST /api/v1/documents/{id}/scan`, `internal/printout/service.go:413` |
| Tombol submit verifikasi | Tidak ada. Papan menebak "Waiting for check" dari jumlah baris | Belum Ada (E-153) | `migrate_set.go:50-53` |
| Verifikasi oleh PPAP Supervisor, Project Leader, atau Project Engineer customer | Verifikasi butuh **E-10** (`migrate.go:335`): PPAP Engineer dan PPAP Engineer Supervisor. **Project Leader dan Project Engineer tidak punya E-10** (`00049_role_matrix.sql`). Pemverifikasi bukan orang yang memasukkan atau mengisi (D-177) | Tidak Sesuai (E-156) | `migrate.go:330-359` |
| Notifikasi ke dashboard PIC | Tidak masuk **Waiting for you**. Ada email `migration_waiting` ke semua pemegang E-10 customer, dikirim saat dokumen dimasukkan (masih kosong) | Belum Ada (E-157) | `internal/inbox/inbox.go`, `internal/notify/notify.go:136` |
| Riwayat verifikasi untuk PIC lain | Papan status menampilkan `entered_by` dan `verified_by` sesudah terverifikasi. Tidak ada riwayat di Home, dan tidak ada tolak atau kembalikan | Sebagian (E-157) | `api/openapi.yaml:7306-7327` |
| Sesudah verifikasi berstatus release | Released (migrated), snapshot dan SHA-256, tanggal rilis = tanggal berlaku hardcopy | Ada | `migrate.go:378-384`, `sql/queries/migration.sql:42-50` |
| Find document, termasuk hasil migrasi | `/documents/released`: dokumen terbit satu customer, termasuk `released_migrated`; cari per nomor atau model setelah customer dipilih. Tidak bisa mencari lintas customer | Ada | `sql/queries/documents.sql:377-392`, `documents/released/+page.svelte` |
| Print for signature, basah atau digital | Cetak di toolbar dokumen: Draft, For signature, Reference copy, Controlled copy; Excel atau PDF. Kartu Home hanya membuka daftar dokumen | Sebagian | `internal/printout/service.go:125` |
| Waiting for you | Ada, enam jenis tugas; dokumen lama belum ikut | Sebagian | `internal/inbox/inbox.go:87-179` |
| Opened recently | Ada, lima dokumen, per browser | Ada (K-9) | `web/src/lib/recent.ts` |
| Open task (milik saya yang menunggu orang lain) | Tidak ada. Waiting for you hanya berisi yang menunggu **saya** | Belum Ada (E-159) | `+page.svelte:113-132` |

### 2.3 Yang tercampur atau membingungkan

- Kartu **Make a new document set** sebenarnya mendaftarkan nomor; membuat dokumen ada di halaman lain (`/documents`).
- Kartu **Revise a document** dan **Print for signature** sama-sama membuka `/documents`.
- Menu **Legacy documents** tampil saat mode migrasi mati; pengguna membuka halaman yang lalu berkata mode mati.
- Prasyarat migrasi PFD tersebar di empat tempat:
  - Admin → Settings (mode migrasi);
  - Template library → Format templates dan Form sets;
  - Master data → Customers dan Models;
  - Template library → Processes.
- Di workbook dokumen lama:
  - Next step menyuruh verifikasi sebelum mengisi (K-1);
  - tombol Signature dan Print For signature tampil, padahal tidak berlaku untuk dokumen lama (K-2, K-3);
  - scan ada di panel Revisions, terpisah dari panel Legacy document.

## 3. Bertentangan dengan keputusan yang berlaku

Disampaikan dulu sebelum apa pun dibangun (CLAUDE.md bagian 3, butir 7):

- **Pemverifikasi dokumen lama (E-156):** D-177 dan R-MIG-06 [DECIDED] menetapkan pemverifikasi adalah petugas migrasi (E-10) selain penyusun. Kebutuhan baru menambah Project Leader dan Project Engineer customer. Mengikuti kebutuhan ini berarti mengubah D-177.
- **Isi Home (E-159):** Home sekarang mengikuti D-202 [DECIDED] (empat kartu, Waiting for you, Opened recently). Daftar kartu baru (Register, Make, Migration, Find, Print, Open task) mengubah susunan D-202.
- **Scan opsional:** sudah sesuai D-186. Tidak perlu diubah.
- **Softcopy Excel:** bila "softcopy" berarti Excel yang diimpor sebagai isi, itu bertentangan dengan D-151 (Excel hanya dibandingkan). Bila berarti PDF hasil scan atau ekspor, unggahan scan yang ada sudah cukup.

## 4. Cacat teks dan tampilan (tidak butuh keputusan desain)

| Kode | Cacat | Bukti |
|---|---|---|
| K-4 | "Only the admin changes format templates." usang; sejak D-209 PPAP Engineer (E-11) | `en.ts:1721`, `id.ts:1720` |
| K-5 | Bagian Symbols tampil untuk PFD, yang tidak punya kolom simbol | `format-templates/+page.svelte:579-593` |
| K-6 | `processTemplateIntro` masih menyebut poin PFD (D-214) | `en.ts:1934` dan padanannya di `id.ts` |
| K-7 | Keterangan kartu Home "compose them from the templates" tidak berlaku untuk PFD (D-214) | `en.ts:268` |
| K-8 | Form tambah format template untuk PFD menawarkan metodologi PFMEA dan CP serta metode risiko RPN dan AP | `format-templates/+page.svelte:616-655`, `internal/template/service.go:424-429` |
| K-9 | Opened recently disimpan per browser, bukan per akun | `web/src/lib/recent.ts:14` |
| K-10 | Menu Legacy documents tampil walau mode migrasi mati | `web/src/lib/menu.ts:46` |

K-1 sampai K-3 dari audit sebelumnya tetap berlaku.

**Status 22 Desember 2026:** K-1 sampai K-8 dan K-10 diperbaiki di Tahap B (`docs/catatan/tahap-B-rapikan-dokumen-lama.md`). K-11 (poin PFD di Process templates) dan K-12 (tanda tangan digital revisi sesudah baseline terverifikasi) ditemukan saat Tahap B dan diperbaiki sesudahnya. K-9 tetap terbuka.

**Status 23 Desember 2026 (Tahap D2):**

- **K-13, diperbaiki:** di tabel Revisions, judul kolom "Signed scan" dan "Changes" tertukar dengan isinya (`RevisionsPanel.svelte`).
- **K-9, diperbaiki di Tahap E (D-240), 24 Desember 2026:** Opened recently disimpan per akun di database (`recent_documents`, migrasi 00063).
- **K-14, diperbaiki di Tahap C (D-238):** keterangan di Form sets dulu menulis "Only the admin changes form sets." (`formSetsReadOnly` di `en.ts` dan `id.ts`). Sejak D-209 yang mengubahnya PPAP Engineer (E-11). Sejenis dengan K-4.

## 5. Rencana perbaikan terarah untuk rilis PFD lama (usulan)

Prinsipnya: pengaman server dulu, lalu petunjuk layar, lalu susunan menu. Setiap tahap kecil, diuji, dan bisa dihentikan. Tahap yang menyentuh keputusan [DECIDED] menunggu jawaban pemilik.

### Tahap A · Pengaman server (butuh keputusan E-151)

- Verifikasi dokumen lama ditolak bila dokumen tidak punya baris.
- Test layanan di `internal/document`, dan `web/e2e/m7-migration.test.ts` diubah supaya mengisi baris dulu.
- E-152 (CP menunggu PFD) ikut di tahap ini bila disetujui. Untuk target PFD saja, E-151 yang terpenting.

### Tahap B · Rapikan teks dan tampilan (tanpa keputusan baru)

- Perbaiki K-1 sampai K-8 dan K-10:
  - Next step dokumen lama;
  - sembunyikan Signature dan For signature untuk baseline;
  - teks usang di Format templates, Process templates, dan Home;
  - Symbols dan Methodology menurut jenis dokumen;
  - menu Legacy documents hanya bila mode migrasi menyala.
- Teks baru ditambahkan ke `en.ts` dan `id.ts`, dan bab Help diperbarui (D-141).

### Tahap C · Format templates dipisah (keputusan UI kecil)

**Status 23 Desember 2026:** sudah dibangun (D-238), termasuk halaman **Add a form set** yang terpisah dan tautan langsung dari Form sets dan Legacy documents. Catatan: `docs/catatan/tahap-C-format-template-dan-form-set.md`.

- **Add a format template** pindah ke halaman atau dialog sendiri, dibuka dengan tombol di atas daftar.
- Halaman edit hanya menampilkan bagian yang dipakai jenis dokumennya. Untuk PFD: header, kolom, versi; tanpa Symbols.
- Keterangan halaman mengikuti jenis dokumen terpilih.

### Tahap D · Alur migrasi PFD dari awal sampai rilis (butuh keputusan E-153, E-156, E-157)

**Status 23 Desember 2026:** D1 sudah dibangun (V-4, Ready for check, Return, Waiting for you, riwayat pemeriksaan; catatan `docs/catatan/tahap-D1-pemeriksaan-dokumen-lama.md`). D2 juga sudah dibangun (D-237): langkah bernomor di `/migration`, PFD terbuka sesudah **Enter one set**, dan urutan panel; catatan `docs/catatan/tahap-D2-alur-dokumen-lama.md`.

- `/migration` menjadi langkah bernomor, masih dalam D-215:
  1. mode migrasi;
  2. form set terbit (dengan penjelasan bahwa tiga format perlu terbit, E-158);
  3. customer dan model;
  4. proses;
  5. nomor lama.
- Sesudah **Enter one set**, layar langsung membuka PFD yang baru dibuat.
- Panel Legacy document berisi, berurutan:
  1. data hardcopy;
  2. riwayat revisi;
  3. Preview;
  4. unggah scan (opsional);
  5. **Ready for check** (D-232, keputusan E-153): wajib sebelum **Verify against the hard copy**; mengubah baris, field header, atau riwayat revisi teks menghapus tandanya; email ke pemegang V-4 dikirim saat ditandai.
- **Ready for check** menulis tugas ke Waiting for you milik para pemegang V-4 (D-233, keputusan E-157), selain email. Tugas hilang dari yang lain begitu satu orang memverifikasi. Pemverifikasi bisa menekan **Return** dengan catatan wajib: tanda Ready for check hilang dan tugas kembali ke orang yang menandainya.
- Pemverifikasi mengikuti D-231 (keputusan E-156, 22 Desember 2026): pemegang hak baru V-4 "Verify legacy documents", yaitu PPAP Engineer, PPAP Engineer Supervisor, dan Project Leader (juga Project Engineer) yang memegang jabatan di Project Group customer (Positions). Memasukkan dokumen lama tetap E-10.
- Riwayat (siapa memasukkan, siapa menandai siap, siapa mengembalikan dengan catatan apa, siapa memverifikasi) tampil di panel Legacy document dan di papan status (D-233).

### Tahap E · Home PPAP Engineer (butuh keputusan E-159)

**Status 24 Desember 2026:** sudah dibangun (D-240, keputusan E-159 opsi a), termasuk K-9. Open task bernama **Waiting for others**. Catatan: `docs/catatan/tahap-E-home.md`.

- Kartu:
  - **Register numbers** → `/numbers`;
  - **Make a document** → `/documents`, bagian Make a document;
  - **Legacy documents** → `/migration`, hanya bila E-10 dan mode menyala;
  - **Find a document** → `/documents/released`;
  - **Print** → daftar dokumen dengan tombol cetak langsung.
- **Waiting for you** ditambah dokumen lama yang menunggu verifikasi.
- **Open task** (usulan nama, istilahnya perlu dicek di U1): pekerjaan milik saya yang sedang menunggu orang lain, misalnya PFD lama yang menunggu verifikasi atau draft yang menunggu tanda tangan.
- Opened recently disimpan per akun (K-9).

### Urutan yang disarankan

1. Tahap A (E-151), karena revisi terbit tidak bisa diubah (R-REV-02).
2. Tahap B, karena kecil dan tidak butuh keputusan.
3. Tahap D, sesudah E-153, E-156, dan E-157 diputuskan.
4. Tahap C dan E.

## 6. Pertanyaan untuk pemilik

1. **E-156:** apakah Project Leader dan Project Engineer customer boleh memverifikasi PFD lama? Itu mengubah D-177, yang sekarang membatasi verifikasi ke pemegang E-10.
2. E-157 sampai E-159: lihat opsi di `docs/evaluasi-desain.md`.
