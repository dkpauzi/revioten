# Tahap B · Rapikan teks dan tampilan untuk rilis PFD lama (K-1 sampai K-8, K-10)

- **Tanggal:** 22 Desember 2026
- **Rencana:** Tahap B dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5), disetujui pemilik ("ok").
- **Keputusan baru:** tidak ada. Semua butir adalah cacat yang mengikuti keputusan yang sudah ada (D-177, D-186, D-209, D-214, D-215, D-229, R-MIG-06).
- **Migrasi baru:** tidak ada.

## 1. Apa yang dibuat

**Alur dokumen lama**
- **K-1, Next step** (`nextStep` di `web/src/lib/documents/frame.ts`):
  - dokumen lama yang masih kosong sekarang mendapat langkah mengisi, sama seperti dokumen biasa: PFD "isi langkah PFD", PFMEA dan CP "rakit dari PFD", tanpa PFD "rakit dari process template";
  - langkah verifikasi baru muncul sesudah ada baris, dengan teks baru: "bila isinya sudah sama dengan hardcopy, orang selain yang memasukkannya memverifikasi".
  - Layar tidak tahu siapa penyusunnya (`created_by` hanya nama), jadi kalimatnya berlaku untuk penyusun dan pemverifikasi.
- **K-2, tombol Signature:** disembunyikan untuk draft dokumen lama yang belum diverifikasi.
  - Syaratnya di satu fungsi, `openBaseline` (`frame.ts`): draft, punya baseline, baseline belum diverifikasi.
  - Sesudah verifikasi, revisi berikutnya ditandatangani seperti dokumen biasa.
- **K-3, Print For signature:**
  - pilihan itu tidak ditawarkan untuk draft dokumen lama yang belum diverifikasi (`PrintPanel.svelte`);
  - server menolaknya dengan `purpose:not_allowed` (`internal/printout/service.go`), karena cetakan itu mengisi tanggal rilis dengan tanggal hari ini (D-59), padahal dokumen lama terbit dengan tanggal berlaku hardcopy (R-MIG-06);
  - deskripsi `printDocument` di `api/openapi.yaml` menyebut aturan ini.
- **K-10, menu Legacy documents:**
  - hanya tampil untuk pemegang E-10 selama Migration mode menyala;
  - `buildMenu` (`web/src/lib/menu.ts`) menerima keadaan sistem `{ migrationMode }`;
  - layout membaca `GET /api/v1/system-settings` setiap pindah halaman, jadi saklar yang diubah admin terlihat tanpa memuat ulang browser. Bila gagal dibaca, menu itu tidak ditawarkan.

**Format templates dan Process templates**
- **K-4:** "Only the admin changes format templates." menjadi "Only a PPAP Engineer changes format templates." (D-209).
- **K-5:** bagian **Symbols** tidak tampil untuk format PFD. PFD tidak punya kolom simbol karakteristik; simbol alurnya adalah pilihan kolom Flow Symbol.
- **K-8, form Add a format template:**
  - metodologi ditawarkan menurut jenis dokumen (`allowedMethodologies` di `web/src/lib/formats.ts`):

    | Jenis | Metodologi |
    |---|---|
    | PFD | SQAM |
    | PFMEA | AIAG 4th, AIAG-VDA, SQAM |
    | CP | SQAM, AIAG CP 2024 |

  - metode risiko PFD hanya None (`allowedRiskMethods`);
  - mengganti jenis dokumen mengosongkan pilihan yang tidak cocok lagi;
  - server menolak hal yang sama dengan `methodology:not_allowed` dan `risk_method:not_allowed` (`checkMethodologyAndRisk` di `internal/template/service.go`), dengan teks dua bahasa;
  - `checkDocumentType` sekarang juga mengembalikan kunci jenis dokumen, sehingga pemeriksaan poin PFD di `process_service.go` tidak membaca jenis dokumen dua kali.
- **K-6:** pengantar Process templates tidak lagi menyebut poin PFD: "PFD tidak dirakit dari template: PFD diisi per dokumen" (D-214).

**Home**
- **K-7:** keterangan kartu pertama: "Isi PFD dulu, lalu rakit PFMEA dan Control Plan dari langkahnya" (D-211, D-214).

**Help**
- Bab Format templates: satu tip tentang pilihan menurut jenis dokumen dan PFD tanpa Symbols.
- Bab Legacy documents: dua tip, yaitu Signature dan For signature tidak ditawarkan, dan menu hanya tampil selama Migration mode menyala.
- Kedua bahasa.

**Test Help yang kadang gagal**
- Penyebabnya: gambar Help dimuat malas (`loading="lazy"`) tanpa ukuran. Sesudah tautan daftar isi diklik, gambar di bab atas baru dimuat, tingginya bertambah, dan bab tujuan terdorong keluar layar.
- Perbaikannya di halaman, bukan di test: `<img>` diberi `width="1280" height="800"`, sama dengan viewport pemotret di `web/playwright.help.config.ts`. Browser memesan tingginya lebih dulu. Ini juga memperbaiki lompatan daftar isi bagi pengguna.
- Test-nya tidak diubah dan tidak dilewati.

## 2. Yang berbeda dari rencana, dan alasannya

- **SQAM tetap ditawarkan untuk PFD.** Glosarium U1 dan brief menyebut SQAM sebagai manual customer yang bisa mengatur format dan aturan dokumen, tanpa membatasi jenisnya.
- **CP tetap boleh RPN dan AP.** Rencana hanya membatasi PFD. Apakah CP perlu metode risiko adalah pertanyaan desain, bukan cacat, jadi tidak diubah.
- **Pesan server baru diberi teks dua bahasa** (`formatMethodologyNotAllowed`, `formatRiskNotAllowed`). Ini tambahan kecil supaya penolakan server tidak tampil hanya dalam bahasa Inggris.

## 3. Cara mengulang dari nol

1. `docker compose up -d`, lalu `go run ./cmd/revioten`.
2. **Menu (K-10):**
   - login sebagai PPAP Engineer: menu Documents tidak memuat **Legacy documents**;
   - admin menyalakan **Migration mode** (Admin → Settings);
   - PPAP Engineer pindah halaman: menu itu muncul.
3. **Dokumen lama kosong (K-1 sampai K-3):**
   - masukkan PFD lama lewat **Legacy documents** dan buka dokumennya;
   - kotak Next step berbunyi "Fill in the PFD: ...", bukan verifikasi;
   - toolbar tidak punya **Signature**;
   - di **Print**, tujuan hanya **Draft**.
4. Isi satu langkah PFD. Next step berganti menjadi "Legacy document: when the content matches the signed hard copy, someone other than the person who entered it verifies it."
5. **Format templates (K-4, K-5, K-8):**
   - pilih **PFD v1**: bagian Symbols tidak ada;
   - di **Add a format template**, pilih Document type PFD: Methodology hanya None dan SQAM, Risk method hanya None.
6. Test:
   - `go test ./internal/printout/ ./internal/template/`;
   - `npm --prefix web test`;
   - `npm --prefix web run test:e2e`.

## 4. Konsep yang dipelajari

- **Urutan pemeriksaan menentukan perilaku.** `nextStep` membaca aturan dari atas ke bawah, dan aturan pertama yang cocok menang. K-1 hanya memindah satu `if` ke bawah pemeriksaan dokumen kosong. Test tabel di `frame.spec.ts` membuktikan urutan itu.
- **Satu sumber untuk satu syarat.** Syarat "draft dokumen lama belum diverifikasi" dipakai tombol Signature dan panel Print. Ditulis sekali di `openBaseline`, jadi keduanya tidak bisa berbeda.
- **Layar menyaring, server menolak.** Layar hanya menawarkan pilihan yang masuk akal (metodologi, For signature). Server tetap menolak pilihan yang salah, karena API bisa dipanggil tanpa layar (R-API-01).
- **Ukuran gambar yang dipesan.** Atribut `width` dan `height` membuat browser tahu rasio gambar sebelum gambarnya datang (CSS `height: auto` tetap menyesuaikan lebar). Tanpa itu, isi halaman bergeser saat gambar dimuat.
- **Fungsi yang mengembalikan lebih banyak.** `checkDocumentType` sekarang mengembalikan kunci jenis dokumen, sehingga pemanggilnya tidak perlu membaca database lagi.

## 5. Asumsi

- Metodologi per jenis dokumen mengikuti nama manualnya:
  - AIAG 4th dan AIAG-VDA adalah manual FMEA;
  - AIAG CP 2024 adalah manual Control Plan;
  - SQAM untuk semua jenis.
- Menu membaca Migration mode setiap pindah halaman. Satu permintaan kecil per halaman cukup untuk aplikasi localhost ini.

## 6. Temuan

- **Tidak ada temuan desain baru.**
- **K-12, cacat lama di luar Tahap B (diperbaiki sesudahnya, bagian 9):**
  - `internal/signature/signature.go` menolak pengiriman tanda tangan digital bila `d.Baseline != nil`;
  - baseline tetap ada sesudah diverifikasi (`loadBaseline` di `internal/document/migrate.go`), jadi draft revisi berikutnya dari dokumen lama yang sudah terbit (lewat permintaan perubahan) juga ikut ditolak;
  - syarat yang tepat: baseline yang belum diverifikasi, seperti `openBaseline` di layar;
  - belum ada test untuk kasus ini;
  - usulan waktu itu: satu baris perbaikan beserta test, bila pemilik setuju.
- **K-11, sisa teks D-214 di Process templates (diperbaiki sesudahnya, bagian 9):** terlihat di gambar Help Process templates.
  - Teks pengantar poin masih "A point is one row-level item for PFD, PFMEA, or CP." (`en.ts` dan `id.ts`).
  - Daftar poin masih menampilkan judul PFD dengan "No points yet". D-214 hanya menyisakan poin PFD lama untuk dibaca, jadi judul itu cukup tampil bila memang ada poin PFD lama.
  - Sejenis dengan K-6, tetapi tidak ada di rencana yang disetujui.

## 7. Status test

- **Go:** semua 29 paket lulus (`go test -count=1 ./...`), `go vet` dan `gofmt` bersih. Test baru:
  - `TestPrintMigratedHistory` (cetak For signature untuk baseline ditolak);
  - `TestCreateTemplate`, yaitu lima kasus tolak dan satu kasus PFD SQAM yang boleh.
- **Vitest:** 31 berkas, 210 test lulus. Test baru ada di:
  - `frame.spec.ts` (K-1, `openBaseline`);
  - `menu.spec.ts` (K-10);
  - `formats.spec.ts` (K-8);
  - `errors.spec.ts`.
- **svelte-check:** 0 error.
- **E2E:** 80 lulus dari 80, termasuk `help.test.ts`.
  - `m7-migration.test.ts` sekarang memeriksa Next step dokumen lama kosong dan terisi, tidak adanya tombol Signature, dan tujuan cetak yang hanya Draft.
  - Putaran pertama: 79 lulus dan 1 gagal (`versions.test.ts`). Test itu memakai salinan format PFD dan memeriksa bahwa kotak Symbols terkunci di versi terbit. Sejak K-5 kotak itu memang tidak ada untuk PFD, jadi pemeriksaannya diganti menjadi "Symbols tidak tampil untuk PFD". Pemeriksaan lain di test itu tidak diubah.
  - Putaran berikutnya memunculkan dua test lama yang kadang gagal. Penyebab keduanya ditemukan, lalu test-nya diperbaiki (tidak dilewati):
    - **`formsets.test.ts`** (sekali gagal, 25 test berikutnya ikut gagal karena form set tidak terbit). Pemeriksaan "Supervisor tidak melihat Save sheets" (`toHaveCount(0)`) hanya lulus bila berjalan sebelum halaman selesai dimuat. Sejak D-199 dan D-209, PPAP Engineer Supervisor memegang E-11, jadi tombol itu memang tampil untuknya. Test sekarang menunggu bagiannya termuat, lalu memeriksa tombolnya tampil.
    - **`m5-changes.test.ts`, test M5.8** (sekali gagal). Halaman login bertanya "sudah login?" saat dimuat. Bila jawabannya datang sesudah `asUser` login lewat API, halaman pindah ke Home dan formulir login tidak ditemukan. `asUser` sekarang menunggu jaringan tenang (`waitForLoadState('networkidle')`) sebelum login lewat API.
  - Sesudah kedua perbaikan: dua putaran berturut-turut lulus 80 dari 80.
- **Gambar Help:** `help:shots` lulus. Hampir semua gambar berubah, tetapi hanya karena cara huruf dihaluskan di container ini (isi layar sama, dicek pada gambar Login). Yang disimpan hanya gambar Home dua bahasa, karena teks kartunya berubah (K-7). Gambar lain dikembalikan ke versi sebelumnya; gambar Process templates tidak memuat teks pengantar yang diubah.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi TypeScript `allowedRiskMethods(typeKey: string | undefined): string[]`:
- PFD hanya `['none']`;
- jenis lain `['rpn', 'ap', 'none']`.

Lalu tulis dua test Vitest: PFD dan PFMEA. Bandingkan dengan `web/src/lib/formats.ts` dan `formats.spec.ts`.

## 9. Lanjutan: K-11 dan K-12 (22 Desember 2026)

Pemilik meminta K-11 dan K-12 diperbaiki sesudah Tahap B ("Perbaiki K-11 dan K-12").

### Yang dibuat

- **K-12, tanda tangan digital revisi sesudah dokumen lama terverifikasi (D-198, R-MIG-06):**
  - `Send` di `internal/signature/signature.go` sekarang hanya menolak baseline yang belum diverifikasi (`d.Baseline != nil && d.Baseline.VerifiedAt == nil`). Syaratnya sama dengan pencatatan rilis (`internal/document/release.go`), cetak For signature (`internal/printout/service.go`), dan `openBaseline` di layar.
  - Test baru `TestLegacyDocumentNextRevision` (`internal/signature/signature_test.go`): baseline yang belum diverifikasi ditolak (`status:not_allowed`); sesudah diverifikasi orang lain, revisi berikutnya dibuka seperti `openDrafts` di `internal/change`, lalu terkirim untuk tanda tangan digital. Test ini gagal dulu sebelum perbaikan, di revisi 5.
  - Layar tidak berubah: tombol Signature sudah memakai `openBaseline`, jadi sudah tampil untuk revisi itu. Hanya server yang menolaknya.
- **K-11, poin PFD di Process templates (D-214):**
  - Teks pengantar poin (`pointsIntro`, dua bahasa) sekarang menyebut PFMEA dan CP saja, dan bahwa poin PFD lama hanya untuk dibaca.
  - Fungsi baru `shownPointTypes` (`web/src/lib/processTemplates.ts`): daftar poin sub-proses menampilkan PFMEA dan CP, dan PFD hanya bila sub-proses itu masih punya poin PFD lama.
  - Test Vitest di `processTemplates.spec.ts` dan pemeriksaan E2E di `processtemplates.test.ts` (tidak ada judul PFD untuk sub-proses tanpa poin PFD).
  - Bab Help Process templates sudah benar, jadi teksnya tidak diubah. Gambar `process-templates.png` dua bahasa diperbarui; gambar lain dikembalikan karena hanya berbeda penghalusan huruf.

### Cara mengulang

1. Server: pastikan customer-nya **Digital allowed** (Master data → Customers, kolom Signatures). Login sebagai PPAP Engineer, masukkan dokumen lama, tambah satu baris, lalu akun PPAP Engineer lain memverifikasinya. Ajukan perubahan untuk dokumen itu dan terima. Di draft revisi berikutnya, tekan **Signature**, pilih Prepared dan Checked, ketik password, lalu **Send for digital signature**. Sebelum K-12 ditolak "A migration baseline is released by verifying it against the hard copy."
2. Layar: Template library → Process templates, pilih proses, tekan **Points** pada sub-proses. Tidak ada judul PFD kecuali sub-proses punya poin PFD lama.

### Status test

- Go: `TestLegacyDocumentNextRevision` gagal sebelum perbaikan dan lulus sesudahnya; seluruh paket `internal/signature` lulus; `go vet` dan `gofmt` bersih. Seluruh `go test ./...`: 29 paket lulus.
- Vitest 31 berkas, 210 test lulus; svelte-check 0 error.
- E2E 80 lulus dari 80; `help:shots` lulus.

### Temuan

Tidak ada temuan desain baru.

### Latihan tulis tangan

Tanpa melihat kode, tulis `shownPointTypes(types, subprocess)`: kembalikan semua jenis kecuali PFD, dan PFD hanya bila `subprocess.points` berisi poin dengan jenis PFD. Lalu tulis satu test untuk sub-proses tanpa poin PFD.
