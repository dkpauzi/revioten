# Tahap D1 · Pemeriksaan dokumen lama: V-4, Ready for check, Return, dan Waiting for you

- **Tanggal:** 23 Desember 2026
- **Rencana:** Tahap D dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5), dipecah menjadi D1 (bagian ini) dan D2. Rencana D1 disetujui pemilik ("ok lnjurkan").
- **Keputusan yang dibangun:**
  - D-230: Project Leader dan Project Engineer customer ikut memverifikasi dokumen lama;
  - D-231: hak baru V-4;
  - D-232: Ready for check;
  - D-233: Waiting for you, Return dengan catatan, dan riwayat.
- **Migrasi baru:** `sql/migrations/00062_legacy_check.sql`.
- **Belum dibangun (D2):**
  - langkah bernomor di `/migration`;
  - membuka PFD langsung sesudah **Enter one set**;
  - urutan panel Legacy document (data hardcopy, riwayat, Preview, scan, Ready for check).

## 1. Apa yang dibuat

### Database (migrasi 00062)

**Hak V-4 (D-231)**
- Nama: "Verify legacy documents" / "Verifikasi dokumen lama".
- Level Verifikasi, urutan sesudah V-3.
- Dipegang PPAP Engineer, PPAP Engineer Supervisor, dan Project Leader.
- Project Leader bercakupan Project Group sendiri. Dia hanya memeriksa customer yang Project Group-nya dia pegang sebagai jabatan Project Leader atau Project Engineer (Positions, D-230), kecuali cakupannya **All customers** (D-206).
- E-10 tetap berarti memasukkan dokumen lama.

**Tabel `baseline_checks`**
- Satu baris per peristiwa pemeriksaan: `ready` (ditandai siap) atau `returned` (dikembalikan).
- Append-only: role aplikasi hanya punya SELECT dan INSERT.
- Ada kebijakan RLS yang mengikuti tabel `documents`.
- Baris `ready` menyimpan `content_at`, yaitu `documents.updated_at` saat ditandai.
- Baris `returned` wajib punya catatan, paling banyak 2000 karakter. Aturan ini ditegakkan constraint.

**View `baseline_latest_checks`**
- Isinya peristiwa terakhir per dokumen (`DISTINCT ON`).
- Dibuat `WITH (security_invoker = true)`, supaya RLS tetap berlaku untuk pembacanya.

**Fungsi SQL `draft_prepared_by(doc, person)`**
- Isinya aturan empat mata: orang yang memasukkan atau mengubah draft tidak memeriksanya.
- Dipakai dua tempat: query `PreparedDraft` dan query tugas Home, jadi aturannya hanya ditulis sekali.
- Menandai siap dihitung sebagai menyusun. Mengembalikan dan memverifikasi tidak.

### Server

**`MarkMigrationReady`** (`internal/document/migrate_check.go`)
- Butuh hak E-10 dan mode migrasi menyala.
- Dokumen harus punya baris (`rows:required`, D-229).
- Dokumen yang sudah ditandai ditolak (`status:not_allowed`).
- Dicatat di audit log sebagai `document.migration_ready`.

**`ReturnMigration`**
- Butuh hak V-4.
- Hanya untuk dokumen yang tandanya masih berlaku.
- Orang yang memasukkan atau mengubah draft tidak boleh mengembalikan (`migration_verifier:not_allowed`).
- Catatan wajib (`note:required`).
- Dicatat di audit log sebagai `document.migration_returned` beserta catatannya.

**`VerifyMigration`**
- Sekarang memeriksa V-4, bukan E-10.
- Menolak dokumen yang tidak ditandai, atau berubah sesudah ditandai (`ready_for_check:required`).

**Tanda siap hilang sendiri**
- Tanda berlaku selama baris terakhir adalah `ready` dan `content_at = documents.updated_at`.
- Setiap perubahan isi menggeser `updated_at`:
  - baris, lewat `s.edit` → `TouchDocument`;
  - header, lewat `SetDocumentHeader`;
  - tautan baris ke template;
  - riwayat revisi teks: `SetHistory` sekarang juga memanggil `TouchDocument`.

**Waiting for you** (`internal/inbox/inbox.go`)
- Ada dua jenis tugas baru, dan keduanya hanya tampil selama mode migrasi menyala.
- **`legacy_verify`**:
  - untuk pemegang V-4 customer itu yang tidak ikut menyusun draft;
  - judulnya "SC-CH-050 rev 04", rinciannya "CH · nama penanda".
- **`legacy_returned`**:
  - untuk orang yang terakhir menandai siap;
  - rinciannya catatan Return.
- Begitu satu orang memverifikasi, kedua tugas hilang.

**Email `migration_waiting`** (`internal/notify/notify.go`)
- Sekarang dikirim saat Ready for check, bukan saat dokumen dimasukkan.
- Penerimanya pemegang V-4 customer itu.
- Teksnya baru, dalam dua bahasa.

**Papan status** (`/migration`)
- Lima keadaan: Empty, Draft, Waiting for check, Returned, Released (migrated).
- Ditambah peristiwa terakhir (`last_check`).

**Kontrak API** (`api/openapi.yaml`)
- `POST /api/v1/documents/{id}/migration/ready`;
- `POST /api/v1/documents/{id}/migration/return`;
- skema `BaselineCheck`;
- `DocumentBaseline.ready` dan `checks`;
- enum keadaan papan dan jenis tugas Home.

### Layar

**Panel Legacy document** (`web/src/lib/documents/MigrationPanel.svelte`)
- **Riwayat pemeriksaan:**
  - isinya dimasukkan, ditandai siap, dikembalikan beserta catatannya, dan diverifikasi;
  - ditambah pemberitahuan bila isi berubah sesudah ditandai.
- **Bagian petugas migrasi (E-10):**
  - riwayat revisi teks;
  - **Ready for check**, yang nonaktif selama dokumen belum punya baris.
- **Bagian pemeriksa (V-4):**
  - **Verify against the hard copy** dan **Return with a note**;
  - baru tampil sesudah dokumen ditandai, dan tidak untuk penandanya sendiri.
  - Bagi pemeriksa yang juga memegang E-10, teks "menunggu pemeriksa" tidak tampil.

**Next step** (`nextStep` dan `legacyCheckState` di `web/src/lib/documents/frame.ts`)
- **Petugas migrasi:**
  - "tandai Ready for check";
  - "perbaiki lalu tandai lagi" untuk dokumen yang dikembalikan;
  - "menunggu pemeriksa" sesudah ia menandai.
- **Pemeriksa:**
  - "cocokkan dengan hardcopy, lalu verifikasi atau kembalikan";
  - langkah ini juga untuk Project Leader yang tidak memegang E-2.

**Halaman lain**
- **Home:** dua jenis tugas baru di Waiting for you. **Open** pada `legacy_verify` adalah tombol utama.
- **Papan `/migration`:**
  - warna per keadaan, lewat `data-legacy` di `app.css`;
  - "ditandai oleh" dan "dikembalikan oleh: catatan".
- **Admin → Roles:** V-4 tampil sendiri dari katalog hak.
- **Audit log:** label dua peristiwa baru.

**Teks layar**
- Teks dua bahasa yang masih menyebut "petugas migrasi lain memverifikasi" disesuaikan:
  - pengantar halaman;
  - petunjuk mode migrasi;
  - petunjuk papan;
  - petunjuk panel;
  - pesan error penyusun yang mencoba memeriksa;
  - penerima email di Admin → Notifications.

### Help dan dokumen
- **Help:**
  - bab Legacy documents diperbarui: dua langkah baru dan tips baru;
  - bab baru **Checking a legacy document** / **Memeriksa dokumen lama** dengan gambar `legacy-check.png`;
  - tips peran Project Leader menyebut pemeriksaan dokumen lama;
  - gambar `migration.png` diperbarui;
  - gambar lain dikembalikan, karena hanya berbeda penghalusan huruf dan tanggal.
- **U3** (`docs/uml/U3-peta-pengguna.md` dan `U3-daftar-use-case.md`): baris V-4, dan aktor serta ringkasan UC-63.
- **Lainnya:**
  - `docs/rencana/matriks-peran-dan-hak.md`: baris V-4;
  - `docs/rencana/audit-rilis-pfd-lama.md`: status Tahap D;
  - CLAUDE.md: baris dokumen lama dan baris menu migrasi;
  - `docs/evaluasi-desain.md`: status E-153, E-156, dan E-157 menjadi dibangun, dan temuan baru E-160.

## 2. Yang berbeda dari rencana, dan alasannya

- **E2E memakai Project Leader bercakupan All customers (D-206), bukan pemegang jabatan Project Group.**
  - Alasannya: jabatan Project Leader GR1 sudah dipegang akun dari `approval.test.ts`, dan satu Project Group hanya boleh punya satu pemegang per jabatan (D-54). Mengganti pemegangnya bisa mengganggu test lain.
  - Cakupan per Project Group, termasuk Project Engineer, diuji di test Go (`TestLegacyCheck`, `TestLegacyCheckTasks`, `TestMigrationWaitingNotice`).
- **Pemeriksa yang ikut mengubah draft tidak bisa memeriksa.** Aturan lama ini (`PreparedDraft`) sekarang berlaku juga untuk Return. Alasannya: R-SEC-11 berlaku untuk keduanya.
- **Kunci katalog `legacyReadyTitle` sudah dipakai** untuk "Ready to migrate?" di `/migration`. Bagian Ready for check memakai kunci `legacyMark*`.

## 3. Cara mengulang dari nol

1. **Siapkan mode migrasi.** Jalankan server (`go run ./cmd/revioten`), sehingga migrasi 00062 berjalan sendiri. Dengan akun admin, nyalakan **Migration mode** di Admin → Settings, lalu buat dua akun:
   - satu berperan PPAP Engineer;
   - satu berperan Project Leader.
2. **Catat jabatan Project Leader.** Dengan akun PPAP Engineer (master data), di Master data → Positions catat akun Project Leader sebagai pemegang jabatan Project Leader atau Project Engineer untuk Project Group customer. Atau beri akun itu cakupan **All customers** di Accounts.
3. **Masukkan dan tandai.** Dengan akun PPAP Engineer:
   - Documents → **Legacy documents**, pilih customer, lalu **Enter one set**;
   - buka satu dokumen dan tambah baris;
   - tekan **Baseline** di toolbar, lalu **Ready for check**.
   - Papan menulis Waiting for check. Pemegang V-4 customer itu mendapat email bila email dinyalakan.
4. **Kembalikan dengan catatan.** Login sebagai Project Leader:
   - Home → Waiting for you → **Open**;
   - **Baseline**, tulis catatan, lalu **Return with a note**.
5. **Perbaiki dan tandai lagi.** Login lagi sebagai PPAP Engineer:
   - Home menampilkan tugas Returned beserta catatannya;
   - perbaiki dokumen, lalu **Ready for check** lagi.
6. **Verifikasi.** Login sebagai Project Leader, lalu **Verify against the hard copy**. Statusnya menjadi Released (migrated), dan riwayat pemeriksaan menampilkan semua langkah.
7. **Coba tanda hilang.** Ubah satu sel di dokumen yang sudah ditandai: papan kembali ke Draft, dan panel menulis bahwa isi berubah sesudah ditandai.
8. **Coba ubah riwayat lewat role aplikasi.** Harus gagal dengan `permission denied`:
   ```
   docker compose exec db psql -U revioten_app -d revioten -c "UPDATE baseline_checks SET note = note WHERE false"
   ```

## 4. Konsep yang dipelajari

**Tanda berlaku selama isinya tidak berubah**
- Tanda Ready for check tidak dihapus oleh setiap operasi edit.
- Tanda menyimpan cap waktu isi dokumen saat ditandai (`content_at`).
- Tanda dianggap berlaku hanya bila cap itu masih sama dengan `documents.updated_at`.
- Akibatnya, operasi edit baru tidak perlu ingat untuk menghapus tanda. Cukup menggeser `updated_at`, yang memang sudah dilakukan setiap edit.

**Riwayat append-only, bukan kolom status**
- Keadaan "siap", "dikembalikan", atau "draft" dihitung dari baris terakhir.
- Riwayat lengkap tetap ada untuk ditampilkan dan untuk audit.
- Role aplikasi tidak punya UPDATE dan DELETE, jadi riwayatnya tidak bisa ditulis ulang.

**View `security_invoker`**
- View PostgreSQL biasa berjalan dengan hak pemiliknya, jadi RLS tabel di bawahnya bisa terlewati.
- Dengan `security_invoker = true`, view memakai hak orang yang membaca.
- sqlc juga membaca kolom LEFT JOIN ke view sebagai nullable, sedangkan `LEFT JOIN LATERAL` tidak.

**Satu fungsi SQL untuk satu aturan**
- `draft_prepared_by` dipakai oleh pemeriksaan satu dokumen dan oleh daftar tugas Home.
- Kedua tempat itu tidak bisa berbeda pendapat tentang siapa penyusun, dan daftar tugas tidak memeriksa dokumen satu per satu (tanpa N+1).

**Hak terpisah untuk peran yang berbeda**
- Petugas migrasi memasukkan dokumen (E-10). Pemeriksa memverifikasi (V-4).
- Project Leader bisa memeriksa tanpa ikut bisa memasukkan atau menandai.

## 5. Asumsi

- **Ready for check butuh minimal satu baris.** Sama dengan syarat verifikasi (D-229).
- **Setiap perubahan dokumen menghapus tanda**, termasuk menautkan baris ke template. Brief menyebut baris, header, dan riwayat; tautan juga mengubah dokumen.
- **Yang boleh Return sama dengan yang boleh Verify:** pemegang V-4, bukan penyusun.
- **Return tidak mengirim email.** Catatannya menunggu di Waiting for you penanda. D-233 hanya menyebut tugas.
- **Perubahan PFD tidak menghapus tanda CP satu set.** Ini ASUMSI E-160 di `MarkMigrationReady`.
- **Tugas Returned hanya untuk orang yang terakhir menandai siap** (D-233: "kembali ke orang yang menandainya"). Petugas migrasi lain tetap melihat keadaan Returned di papan.

## 6. Temuan

- **E-160 (Ambigu, Terbuka):** tanda Ready for check CP tidak hilang saat PFD satu set berubah, padahal kolom Process Flow CP diambil dari PFD.
  - Opsi:
    - (a) tetap;
    - (b) perubahan PFD juga menghapus tanda PFMEA dan CP;
    - (c) pemberitahuan di panel CP.
  - Dipakai sementara: (a). Tidak menghambat.

## 7. Status test

**Go**
- Seluruh `go test ./...` lulus: 29 paket, termasuk uji performa.
- Test baru:
  - `TestLegacyCheck` (`internal/document/legacy_check_test.go`): urutan tanda, Return, dan verifikasi; lima jenis edit yang menghapus tanda; Project Leader dan Project Engineer per Project Group; orang luar Project Group; penolakan UPDATE dan DELETE riwayat;
  - `TestLegacyCheckTasks` (`internal/inbox`);
  - `TestMigrationWaitingNotice` (`internal/notify`).
- Diperbarui:
  - matriks hak (`access`, `auth`);
  - tabel izin per operasi (`internal/server/permissions_test.go`);
  - `migrate_test.go` dan `signature_test.go`.
- `go vet` dan `gofmt` bersih.

**Frontend dan E2E**
- Vitest 31 berkas, 215 test lulus, termasuk enam test langkah dokumen lama di `frame.spec.ts`. svelte-check 0 error.
- E2E 80 lulus dari 80. `m7-migration.test.ts` sekarang menjalankan:
  1. tandai siap;
  2. Project Leader mengembalikan dengan catatan (catatan kosong ditolak);
  3. tugas Returned di Home penanda dan keadaan Returned di papan;
  4. perbaiki dan tandai lagi;
  5. Project Leader memverifikasi;
  6. PFD kosong tidak bisa ditandai.
- `help:shots` lulus.

## 8. Latihan tulis tangan

Tanpa melihat kode, tulis query SQL yang memberi keadaan pemeriksaan satu dokumen lama: `ready`, `returned`, atau `draft`. Datanya:
- tabel `baseline_checks(document_id, kind, content_at, created_at)`;
- `documents(id, updated_at)`.

Aturannya:
- baris terakhir `ready` dan `content_at = updated_at` berarti `ready`;
- baris terakhir `returned` berarti `returned`;
- selain itu `draft`.

Petunjuk: `DISTINCT ON (document_id) ... ORDER BY document_id, created_at DESC`. Bandingkan dengan view `baseline_latest_checks` di `sql/migrations/00062_legacy_check.sql` dan query `ListLegacyDocuments` di `sql/queries/migration.sql`.
