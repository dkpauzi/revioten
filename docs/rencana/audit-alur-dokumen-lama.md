# Audit alur input dan penerbitan dokumen lama (PFD, PFMEA, CP)

- **Tanggal:** 17 Desember 2026
- **Permintaan pemilik:** audit menyeluruh alur input dan penerbitan dokumen lama, khususnya PFD, berbasis bukti kode, tanpa mengubah kode sebelum audit selesai.
- **Cakupan yang dibaca:** route SvelteKit (`web/src/routes`), menu (`web/src/lib/menu.ts`), katalog hak (`internal/access/access.go`), migrasi SQL peran dan dokumen, layanan migrasi (`internal/document/migrate.go`, `migrate_set.go`), PFD (`internal/document/pfdflow.go`, `internal/printout/`), unggah scan (`internal/printout/service.go`), notifikasi (`internal/notify/notify.go`), halaman dokumen (`web/src/routes/documents/view/+page.svelte`, `web/src/lib/documents/frame.ts`), kontrak (`api/openapi.yaml`), dan test E2E `web/e2e/m7-migration.test.ts`.
- **Yang tidak dilakukan:** tidak ada kode aplikasi yang diubah. Temuan desain dicatat di `docs/evaluasi-desain.md` sebagai E-151 sampai E-155 (Terbuka). Semua rekomendasi di bawah berstatus **(usulan)**.
- **Belum diverifikasi:** audit ini membaca kode dan test. Alurnya belum dijalankan ulang di browser untuk laporan ini. Nomor baris bisa bergeser bila file berubah.

## 1. Peta kode

### 1.1 Menu dan halaman

Menu disusun di `web/src/lib/menu.ts`. Menyembunyikan menu bukan pengaman; server memeriksa setiap panggilan.

| Kelompok menu | Halaman (route) | Hak untuk melihat menu |
|---|---|---|
| Home | `/` | semua |
| Documents | `/documents`, `/changes`, `/yokoten`, `/signatures` | L-4 |
| | `/dashboard`, `/periodic-reviews`, `/numbers` | semua |
| | `/documents/released` | L-1 |
| | `/performance` | L-5 |
| | `/migration` (Legacy documents) | E-10 (`menu.ts:46`) |
| | `/numbers/import` (Import legacy numbers) | E-8 (`menu.ts:48`) |
| Template library | `/format-templates`, `/process-templates`, `/form-sets`, `/processes`, `/referenced-documents`, `/print-layouts` | semua (ubah: E-6 atau E-11) |
| | `/process-templates/import`, `/processes/import` | E-6 |
| Master data | `/customers`, `/models`, `/document-types`, `/change-types`, `/positions`, `/approval-routes`, `/document-settings` | semua (ubah: E-11) |
| | `/customers/import` | E-11 |
| Admin | `/admin/health`, `/admin/settings` (mode migrasi), `/admin/notifications` | A-3 |
| | `/admin/accounts`, `/admin/accounts/import`, `/admin/roles`, `/admin/service-accounts` | A-1 |
| | `/admin/audit` | A-4 |

Halaman di luar menu: `/documents/view` (workbook satu dokumen), `/documents/check`, `/documents/released/view`, `/changes/view`, `/signatures/sign`, `/verify`, `/account/password`, `/help`, `/about`, `/login`.

### 1.2 Peran bawaan (D-199, migrasi `00049_role_matrix.sql` dan `00053`)

| Peran | Hak yang penting untuk dokumen lama | Cakupan |
|---|---|---|
| PPAP Engineer | E-1 daftar nomor, E-2 ubah draft, E-8 impor nomor lama, **E-10 migrasi**, E-11 master data, E-6 proses | semua customer |
| PPAP Engineer Supervisor | sama dengan PPAP Engineer, ditambah V-1 dan **V-3** (terbitkan form set) | semua customer |
| Project Leader | E-1 sampai E-5, V-1, S-1; **tanpa E-10, E-6, E-11** | Project Group sendiri (D-71), atau semua customer (D-206) |
| Manager | lihat, laporan kinerja, S-1 | semua |
| Viewer | lihat dokumen terbit (L-1) | semua |
| Admin | A-1, A-3, A-4; tidak memegang peran kerja (D-72) | |

- **PPAP Staff bukan peran.** Ia hanya jabatan (`positions`, migrasi `00008_create_positions_and_routes.sql`) yang bisa mengisi slot Prepared di rute approval. Di glosarium U1 ia disebut bersama PPAP Engineer sebagai penyusun dan dokumen kontrol.
- **Project Leader dan Project Engineer** adalah peran sekaligus jabatan per Project Group (halaman `/positions`).
- R-MIG-06 masih menulis bahwa peran migrasi dipegang "PPAP Staff dan PPAP Engineer" (D-69). Sejak D-199 hak E-10 ada di PPAP Engineer dan PPAP Engineer Supervisor, jadi teks itu tertinggal (E-155).
- Admin bisa menambah peran baru, misalnya "PPAP Staff", tanpa kode di Admin → Roles (D-199).

### 1.3 Tabel dan data

| Tabel | Isi yang menyangkut dokumen lama |
|---|---|
| `customers` | wajib punya Project Group (`internal/customer/service.go`, `findProjectGroup`) |
| `models`, `part_numbers` | dipilih saat dokumen dibuat; minimal satu model (`checkScope`) |
| `processes` | master proses; baris dokumen merujuk `process_id` yang harus ada (`checkRowKnown` di `internal/document/document.go`) |
| `document_numbers` | nomor teks (R-NUM-02); status Reserved, In use, Released, Skipped, Void, Obsolete |
| `documents` (`00021_documents.sql`) | satu dokumen per nomor; `origin` (`new` atau `migrated`), `status`, form set dan versi format, rute approval (boleh kosong), `header` JSONB, `created_by_person_id`. **Tidak ada kolom PIC atau pemilik dokumen** |
| `document_rows` | baris datar dengan isi JSONB yang divalidasi terhadap versi format (D-02) |
| `document_revisions` | revisi draft dan terbit; snapshot dan SHA-256; scan per revisi |
| `document_baselines` | data hardcopy dokumen lama: revisi saat ini, tanggal berlaku, nama Prepared dan Approved di hardcopy, waktu verifikasi, menit usaha |

### 1.4 Endpoint dokumen lama (`api/openapi.yaml`)

| Endpoint | Fungsi | Hak |
|---|---|---|
| `GET /api/v1/migration/overview` | kesiapan dan papan status per customer | E-10 |
| `POST /api/v1/migration/sets` | masukkan satu set (PFD, PFMEA, CP) | E-10, mode migrasi |
| `GET /api/v1/migration/numbers`, `POST /api/v1/migration/documents` | masukkan satu dokumen | E-10, mode migrasi |
| `PUT /api/v1/documents/{id}/history` | ganti riwayat revisi dari tabel hardcopy | E-10, baseline belum diverifikasi |
| `POST /api/v1/documents/{id}/scan` | unggah scan hardcopy (PDF, PNG, JPG; paling besar 30 MB) | E-10 untuk baseline, E-7 untuk dokumen baru |
| `POST /api/v1/documents/{id}/excel-comparison` | bandingkan dengan Excel lama; tidak disimpan (D-151) | E-10 |
| `GET /api/v1/documents/{id}/page-preview` | pratinjau halaman kertas | L-4 untuk draft |
| `POST /api/v1/documents/{id}/migration/verify` | verifikasi terhadap hardcopy, lalu Released (migrated) | E-10, bukan orang yang memasukkan atau mengisi |

## 2. Jawaban empat pertanyaan

### 2.1 Bagaimana input dokumen lama didukung, dan apakah butuh template dulu?

**Dokumen lama dan dokumen baru sudah dibedakan:**

| | Dokumen baru | Dokumen lama (Tahap 7, D-215, D-216) |
|---|---|---|
| Asal | `origin = new` | `origin = migrated` |
| Mulai dari | nomor Reserved, lalu **Make document** di `/documents` | `/migration` → **Enter one set**; nomor yang belum ada didaftarkan langsung sebagai Released |
| Revisi awal | 00 | revisi hardcopy saat ini (`SH-TR-020-02` berarti revisi 02) |
| Persetujuan | cetak For signature, tanda tangan basah atau digital, scan wajib, rilis oleh orang lain (E-7) | tidak ada tanda tangan ulang; orang kedua (E-10) memverifikasi terhadap hardcopy (D-177); scan opsional (D-186) |
| Status akhir | Released | Released (migrated), dengan snapshot dan SHA-256 |
| Saklar | | mode migrasi wajib menyala (R-MIG-06), diatur admin di Admin → Settings |

**Prasyarat sebelum dokumen lama bisa dimasukkan** (`/migration`, daftar "Ready to migrate?", `migrate_set.go:100`):

1. Mode migrasi menyala (admin).
2. **Form set customer sudah terbit.** Form set dan versi format bawaan dibuat sebagai draft (`00019_form_sets.sql`, `00011`). Versi format tanpa AP diterbitkan PPAP Engineer (E-11); form set diterbitkan PPAP Engineer Supervisor (V-3) yang bukan penyusun draft-nya, dan bawaannya semua pemegang V-3 harus setuju (D-148). Jadi **ya, template form harus terbit lebih dulu**.
3. Minimal satu model untuk customer.
4. Minimal satu proses di master proses.

**Process template tidak wajib.** PFD diisi langsung per dokumen (D-211, D-214). Saat PFMEA atau CP dirakit **From PFD**, langkah tanpa process template mendapat satu baris "--".

### 2.2 Bagaimana PFD direpresentasikan?

- **Bentuk data:** PFD adalah baris datar di `document_rows`, bukan graf. Setiap baris punya:
  - `position` (urutan);
  - `operation_number` (nomor langkah, misalnya 10, 20, 30);
  - `process_id` (dari master proses);
  - isi JSONB dengan field `flow_symbol`, `ng_disposition`, dan sejak D-227 `jump_to` dan `jump_label`.
- **Jenis simbol** (`00011_create_format_templates.sql:186`): Process, Alternate Process, Decision, Connector, Merge, Document. **Tidak ada simbol mulai atau selesai (terminator).** Baris tanpa simbol dianggap Process (ASUMSI E-95).
- **NG Disposition:** Scrap, NCP, Rework (D-219).
- **Urutan dan relasi:**
  - Langkah berikutnya **tersirat dari urutan baris**. Tidak ada field "next".
  - Satu-satunya relasi eksplisit adalah lompatan dari langkah Decision: `jump_to` adalah nomor langkah tujuan, dengan label OK, NG, Yes, atau No (D-227, migrasi `00060`, hanya versi draft PFD v1).
- **Diagram:**
  - `web/src/lib/documents/PfdDiagram.svelte` menggambar diagram otomatis dengan ELK, **hanya untuk dilihat**: `nodesDraggable`, `nodesConnectable`, dan `elementsSelectable` bernilai false.
  - Mengedit dilakukan di grid Tabulator.
  - Cetakan PFD adalah diagram A4 tegak (`internal/printout/diagram.go`, `flowjump.go`).
- **Hubungan ke CP:**
  - Hanya CP yang membawa langkah PFD (`carriesFlow`, `pfdflow.go:40`).
  - Saat dokumen dibaca, `loadFlow` mengambil langkah dari PFD set yang sama (`document.go:812`).
  - Saat rilis, langkah itu ikut dibekukan ke snapshot CP (`release.go:113`, D-212).
- **Dari nol atau dari dokumen lama:**
  - Keduanya sama: baris PFD diketik di grid.
  - **Copy from another model** menyalin set model lain ke dokumen yang masih kosong.
  - Excel lama hanya dibandingkan, tidak diimpor (D-151).
  - **Paste from Excel** ada tetapi dikesampingkan (D-151).

### 2.3 Struktur menu dan RBAC: apa yang membingungkan?

1. **Prasyarat migrasi tersebar di empat kelompok menu:**
   - mode migrasi di Admin → Settings;
   - form set dan format di Template library;
   - customer dan model di Master data;
   - proses di Template library → Processes.

   Halaman `/migration` sudah punya daftar kesiapan dengan tautan, tetapi tautan muncul hanya saat syaratnya gagal, dan tautan ke mode migrasi tidak ada, karena hanya admin yang bisa mengubahnya.
2. **Menu Documents panjang (12 entri)** dan mencampur kerja harian (Documents, Changes, Signatures), laporan (Dashboard, Performance, Periodic review), dan alat sekali pakai (Legacy documents, Import legacy numbers).
3. **Dua jalan memasukkan nomor lama:** Numbers → Import legacy numbers (E-8), dan Legacy documents → Enter one set, yang juga mendaftarkan nomor. Keduanya sah (D-216), tetapi tidak ada penjelasan kapan memakai yang mana.
4. **Toolbar dokumen lama menampilkan tombol yang tidak berlaku:**
   - **Signature** tampil untuk semua draft (`+page.svelte:501`), padahal server menolak baseline ("A migration baseline is released by verifying it against the hard copy.", `internal/signature/signature.go:381`).
   - **Print** For signature juga tidak diblokir.
5. **Scan hardcopy ada di panel Revisions**, terpisah dari panel Legacy document (baseline, riwayat, verifikasi).
6. **Urutan di alur yang diharapkan pemilik** (admin → akun → customer dan model → Project Group dan PIC → nomor → PFD → pratinjau → unggah → verifikasi → terbit) hampir semuanya ada, tetapi tidak ada satu layar yang menuntunnya dari awal sampai akhir.

### 2.4 Tabel kesenjangan

Status: **Ada** = sudah dibangun dan sesuai; **Sebagian** = ada tetapi kurang; **Belum Ada**; **Tidak Sesuai** = ada tetapi bertentangan dengan alur yang diharapkan.

| No | Alur yang diharapkan | Kondisi aktual di kode | Status | Bukti |
|---|---|---|---|---|
| 1 | Admin login dan membuat akun | `create-admin`, Admin → Accounts, Import accounts (D-224) | Ada | `/admin/accounts`, `/admin/accounts/import` |
| 2 | Peran PPAP Staff, PPAP Engineer, PPAP Supervisor, Project Leader | PPAP Engineer, PPAP Engineer Supervisor, Project Leader, Manager, Viewer. **PPAP Staff hanya jabatan** | Sebagian | `00049_role_matrix.sql`, `00008` |
| 3 | PPAP Engineer atau Staff mengisi Customer dan Model | E-11 dipegang PPAP Engineer dan Supervisor (D-209); Project Leader dan admin hanya melihat | Ada | `/customers`, `/models`, `/customers/import` |
| 4 | Input Group atau Project Leader, atur PIC | Project Group wajib untuk customer; Project Leader dan Project Engineer dicatat per Project Group di Positions. **Tidak ada field PIC per dokumen**; "Engineer" di review berkala adalah penyusun dokumen pertama (ASUMSI E-132) | Sebagian | `/positions`, `00021_documents.sql`, `internal/review/review.go:88` |
| 5 | Atur nomor dokumen | Numbers, Import legacy numbers (tiga kolom, D-216), atau nomor didaftarkan langsung oleh Enter one set | Ada | `/numbers`, `/numbers/import`, `migrate_set.go:132` |
| 6 | Template form tersedia | Form set dan format bawaan masih draft; harus terbit dulu (E-11, lalu V-3 orang lain) | Sebagian (prasyarat tersembunyi) | `00019_form_sets.sql`, `/form-sets` |
| 7 | Buat dokumen dari nomor, PFD dulu | Enter one set membuat PFD, PFMEA, dan CP sekaligus (kosong). Tidak ada pemaksaan PFD dulu; Next step menyarankan PFD dulu untuk dokumen baru (`nextFillPfd`) | Sebagian | `frame.ts:70`, `migrate_set.go` |
| 8 | Pilih Customer, Model, nomor | Ada di formulir Enter one set; model wajib | Ada | `migrate.go:185` (`checkScope`) |
| 9 | Susun process flow: langkah, jenis node, langkah berikutnya | Grid baris: nomor langkah, proses, Flow Symbol, NG Disposition, Jump to (Decision). Langkah berikutnya tersirat dari urutan | Sebagian | `00011:186`, `00060`, `pfdflow.go` |
| 10 | Jenis node process, decision, lainnya | Process, Alternate Process, Decision, Connector, Merge, Document. **Tidak ada start atau end** | Sebagian | `00011:186` |
| 11 | Langkah baru dengan proses baru (misalnya Part Receiving) | Proses harus ada di master Processes dulu; tidak bisa ditambah langsung dari grid. Tidak ada proses "Part Receiving" di data awal | Sebagian | `document.go` (`checkRowKnown`), `/processes` |
| 12 | Diagram yang bisa disusun dengan menggambar | Diagram otomatis, hanya dilihat | Tidak Sesuai dengan harapan, sesuai desain (D-211, D-219) | `PfdDiagram.svelte` |
| 13 | Simpan | Sel disimpan langsung di tabel; konflik ditolak (M4.3) | Ada | Workbook |
| 14 | Pratinjau | Preview dan tab Cover | Ada | `GET .../page-preview` |
| 15 | Unggah dokumen asli (PDF, scan) | Satu scan per revisi draft, ditimpa bila diunggah ulang; PDF, PNG, JPG sampai 30 MB; opsional (D-186). Excel lama hanya dibandingkan | Sebagian | `POST .../scan`, `internal/printout/service.go:413` |
| 16 | Kirim ke PPAP Engineer, Staff, atau Supervisor untuk verifikasi | **Tidak ada aksi kirim.** Status "Waiting for check" ditebak dari jumlah baris > 0. Email `migration_waiting` dikirim saat dokumen **dimasukkan** (masih kosong) | Belum Ada | `migrate_set.go:50-53`, `notify.go:136` |
| 17 | Verifikasi oleh orang lain | Orang kedua berhak E-10 (PPAP Engineer atau Supervisor), bukan yang memasukkan atau mengisi (D-177) | Ada | `migrate.go:330`, `:353` |
| 18 | Sesudah verifikasi, status Published | Released (migrated), snapshot dan SHA-256, tanggal rilis = tanggal berlaku hardcopy | Ada | `migrate.go:378-384` |
| 19 | Dokumen yang diverifikasi sudah lengkap | **Baseline kosong bisa diverifikasi**; test E2E memverifikasi CP tanpa baris | Belum Ada | `migrate.go:330`, `web/e2e/m7-migration.test.ts` |
| 20 | Process Flow CP sesuai PFD | CP bisa diverifikasi sebelum PFD set-nya; Process Flow yang dibekukan di snapshot bisa kosong atau belum lengkap | Belum Ada | `migrate.go:346`, `:378`; `document.go:812` |
| 21 | Membetulkan salah ketik data hardcopy | Hanya riwayat revisi yang bisa diganti. Revisi, tanggal berlaku, nama, dan model tidak bisa diubah sesudah dimasukkan | Belum Ada | `api/openapi.yaml:3039`; tidak ada endpoint lain |
| 22 | Petunjuk langkah berikutnya benar | Untuk baseline kosong, Next step menyuruh **verifikasi** sebelum **isi** (`frame.ts:83` sebelum `:86`); orang yang memasukkan tidak boleh memverifikasi | Tidak Sesuai | `web/src/lib/documents/frame.ts:83-88` |

## 3. Temuan

### 3.1 Temuan desain (dicatat di `docs/evaluasi-desain.md`)

| ID | Judul | Jenis |
|---|---|---|
| E-151 | Baseline dokumen lama bisa diverifikasi tanpa isi | Celah |
| E-152 | CP lama bisa diverifikasi sebelum PFD set-nya, sehingga Process Flow yang dibekukan kosong | Celah |
| E-153 | Tidak ada langkah "siap diperiksa" untuk dokumen lama, dan email menunggu verifikasi terkirim saat dokumen masih kosong | Celah |
| E-154 | Data baseline tidak bisa dibetulkan sebelum diverifikasi | Celah |
| E-155 | Istilah PPAP Staff dan PIC di alur pemilik tidak punya padanan peran atau field | Ambigu |

### 3.2 Cacat kode (bukan temuan desain, aturannya sudah jelas)

| No | Cacat | Bukti | Dampak |
|---|---|---|---|
| K-1 | Next step untuk baseline kosong menyuruh verifikasi sebelum mengisi | `frame.ts:83-88` | Penyusun diarahkan ke tombol yang akan menolaknya |
| K-2 | Tombol Signature tampil untuk draft baseline | `+page.svelte:501`, `signature.go:381` | Server menolak; pengguna bingung |
| K-3 | Print For signature tidak diblokir untuk baseline, dan mengisi tanggal rilis draft dengan tanggal hari ini | `internal/printout/service.go:186-195` | Saat verifikasi, tanggal itu ditimpa tanggal berlaku hardcopy (`sql/queries/migration.sql:47`), jadi data rilis tidak rusak. Tetapi cetakan For signature membawa tanggal yang salah untuk dokumen lama |

### 3.3 Yang sudah sesuai keputusan dan sebaiknya tidak diubah

| Harapan pemilik | Keputusan yang berlaku | Catatan |
|---|---|---|
| Verifikasi oleh PPAP Staff atau Supervisor | D-177: orang kedua berhak E-10 | Supervisor dan PPAP Engineer lain sudah bisa. Bila PPAP Staff menjadi peran, admin cukup memberinya E-10 |
| Unggah dokumen asli | D-186: scan opsional untuk dokumen lama | Mewajibkan scan berarti mengubah D-186 |
| Unggah file legacy (Excel) | D-151: Excel hanya dibandingkan | Mengimpor Excel berarti mengubah D-151 |
| PFD dulu | D-211 sampai D-214 | Sudah searah |
| Status "published" | Released (migrated), R-MIG-06 | Istilah di layar mengikuti U1; tidak dibuat istilah baru |

## 4. Rekomendasi (usulan)

### 4.1 Urutan pengerjaan yang paling aman

Urutan ini mendahulukan pengaman di server (mencegah data rilis yang salah, karena revisi terbit tidak bisa diubah, R-REV-02), lalu petunjuk di layar, lalu perubahan menu dan model data.

| Prioritas | Usulan | Menjawab | Perlu keputusan pemilik? | Ukuran |
|---|---|---|---|---|
| 1 | Server menolak verifikasi baseline tanpa baris. Test layanan, dan test E2E M7 diperbarui supaya mengisi baris dulu | E-151 | Ya (E-151) | Kecil |
| 2 | Server menolak verifikasi CP lama selama PFD set yang sama belum Released (migrated) atau masih kosong | E-152 | Ya (E-152) | Kecil |
| 3 | Next step: baseline kosong menampilkan "isi PFD" atau "isi dokumen" dulu; verifikasi hanya untuk orang selain penyusun | K-1 | Tidak (cacat) | Kecil |
| 4 | Sembunyikan Signature dan pilihan Print For signature untuk draft baseline | K-2, K-3 | Tidak (cacat) | Kecil |
| 5 | Tombol "Ready for check" di panel Legacy document, mirip **Ready to print** (D-202). Papan status memakai tanda ini, dan email `migration_waiting` dipindah ke tanda ini | E-153 | Ya (E-153) | Sedang |
| 6 | Ubah data baseline (revisi, tanggal berlaku, nama, model) selama belum diverifikasi, dengan audit log | E-154 | Ya (E-154) | Sedang |
| 7 | `/migration` menjadi daftar langkah bernomor: (1) mode migrasi, (2) form set terbit, (3) customer dan model, (4) proses, (5) nomor, (6) isi PFD, (7) isi PFMEA dan CP From PFD, (8) Ready for check, (9) verifikasi. Setiap langkah bertautan ke halamannya, dan papan status menampilkan langkah berikutnya per set | D-215 | Tidak, masih dalam D-215 | Sedang |
| 8 | Panel Legacy document memuat juga unggah scan (komponen yang sama dengan Revisions), supaya semua langkah dokumen lama ada di satu panel | 2.3 butir 5 | Tidak | Kecil |
| 9 | Tambah proses langsung dari grid PFD (dialog kecil, hak E-6) | Tabel no. 11 | Ya | Sedang |
| 10 | Kelompok menu baru untuk alat sekali pakai (misalnya Legacy documents dan Import legacy numbers dipindah ke kelompok sendiri), atau urutan Documents disusun menurut kerja | 2.3 butir 2 | Ya (mengubah susunan D-127) | Kecil |
| 11 | Simbol mulai dan selesai di Flow Symbol | Tabel no. 10 | Ya: perlu dicek dulu apakah form TR-020 atau WI memakai terminator | Kecil sampai sedang |
| 12 | Field PIC atau pemilik set dokumen | E-155 | Ya (E-155) | Sedang |

Yang **tidak** diusulkan: diagram PFD yang bisa digambar (drag dan sambung). Desainnya grid dengan diagram otomatis (D-211, D-219, D-227), dan mengubahnya berarti membuka keputusan itu.

### 4.2 Rencana langkah pertama (bila disetujui)

Prioritas 1 dan 2 dikerjakan bersama karena menyentuh fungsi yang sama (`VerifyMigration`):

1. Test dulu di `internal/document`:
   - baseline tanpa baris ditolak;
   - CP ditolak selama PFD set-nya belum diverifikasi;
   - CP diterima sesudah PFD diverifikasi;
   - PFMEA tidak bergantung pada PFD.
2. Kode di `migrate.go` sampai test lulus, dengan pesan error dua bahasa.
3. Perbarui `web/e2e/m7-migration.test.ts`, yang sekarang memverifikasi CP tanpa baris.
4. Catatan, temuan, dan commit dengan ID E-151 dan E-152.

## 5. Pertanyaan terbuka untuk pemilik

1. E-151 dan E-152: apakah verifikasi dokumen lama boleh ditolak server bila dokumennya kosong, atau bila PFD set-nya belum diverifikasi?
2. E-153 sampai E-155: lihat opsi di `docs/evaluasi-desain.md`.
