# D-258 · Betulkan satu set dokumen lama

- **Tanggal:** 2 Januari 2027
- **Permintaan:** "E-194, buat fitur agar bisa di betulkan, namun khusus dokumen yang menggunakan sistem migrasi". Pada rencananya: "Setuju, jalankan".
- **Keputusan yang dibangun:** D-258. Nomor, data hardcopy, model, dan part number satu set dokumen lama dibetulkan dalam satu formulir sampai diverifikasi. Ini menjawab E-192 dan E-194, dan mengubah R-NUM-02, R-NUM-04, dan D-254.
- **Migrasi baru:** `sql/migrations/00070_legacy_number_correction.sql`.

## 1. Apa yang dibuat

### Aturan nomor

| Nomor yang benar | Yang terjadi |
|---|---|
| Belum terdaftar | Teks nomornya diganti di tempat. Nomor yang salah bebas lagi, dan penghitungnya kembali ke nomor terbesar di register |
| Sudah terdaftar, belum punya dokumen | Dokumennya pindah ke nomor itu. Nomor yang ditinggalkan bebas lagi bila baru masuk register bersama set ini, dan tetap di register bila sudah ada sebelumnya (D-259, lihat `D-259-nomor-salah-ketik-bebas-lagi.md`) |
| Dipakai dokumen lain, atau Void, Obsolete, Skipped | Ditolak, dengan menyebut nomornya |
| Kode customer lain, atau di luar pola | Ditolak, dengan pesan yang sama dengan Enter one set |

### Database (migrasi 00070)

- Role aplikasi mendapat `UPDATE` untuk tiga kolom `document_numbers` (number, customer_code, sequence) dan satu kolom `documents` (document_number_id).
- Trigger `document_numbers_legacy_guard` menolak (SQLSTATE 55000) perubahan nomor yang bukan milik dokumen lama yang belum diverifikasi.
- Trigger `documents_legacy_number_guard` menolak pemindahan dokumen lain, dan nomor tujuan yang berbeda customer, berbeda jenis, atau sudah Void, Obsolete, atau Skipped.
- Fungsi `number_has_document` menjawab apakah satu nomor dipakai dokumen, tanpa bergantung pada dokumen yang boleh dilihat akunnya.

### Server

- `internal/numbering/correct.go`:
  - `LockLegacyNumbers` mengunci customer dan semua penghitungnya;
  - `PlanCorrections` memeriksa semua nomor tanpa mengubah apa pun;
  - `ApplyCorrections` menjalankan hasil pemeriksaan itu dan menghitung ulang penghitungnya.
- `internal/document/migrate_correct.go`: `CorrectSet` memeriksa seluruh isian satu set, lalu menyimpan semuanya dalam satu transaksi. Pemeriksaan data hardcopy memakai fungsi yang sama dengan **Change the data** (`checkBaselineChange` di `migrate_edit.go`).
- Semua dokumen tetap satu set sesudah dibetulkan (`checkOneSet`): bila satu dokumen pindah ke nomor yang sudah terdaftar, semuanya harus pindah ke pendaftaran yang sama, dengan form set yang sama.
- **Void** sekarang juga menerima nomor Released yang tidak punya dokumen.
- Endpoint `PUT /api/v1/documents/{documentId}/migration/set` (`correctMigrationSet`).
- Audit log: `document_number.corrected` untuk nomornya dan `document.baseline_changed` untuk dokumennya, dengan nilai lama dan baru.

### Layar

- Papan status di **Legacy documents** punya satu tombol **Correct this set** per set, selama set itu masih punya dokumen yang belum diverifikasi.
- Halaman `/migration/correct`:
  - satu tabel untuk nomor, revisi, tanggal berlaku, dan nama; lalu model dan part number untuk seluruh set;
  - selama **One set** dicentang, nomor lain mengikuti nomor yang diketik;
  - isian yang berubah ditandai, dengan nilai sebelumnya di bawahnya;
  - kotak **What will change** merinci semua perubahan sebelum disimpan;
  - dokumen yang sudah diverifikasi tampil terkunci.
- Bila dokumen satu set punya model yang berbeda-beda, pilihan modelnya dimulai kosong. Model yang benar di satu dokumen jadi tidak tertimpa diam-diam.
- Logikanya di `web/src/lib/correction.ts`, dengan test di `correction.spec.ts`.

## 2. Cara mengulang dari nol

1. Jalankan server, sehingga migrasi 00070 berjalan sendiri.
2. Nyalakan **Migration mode** (Admin → Settings). Dengan akun PPAP Engineer, buka Documents → **Legacy documents** dan masukkan satu set dengan nomor yang sengaja salah, misalnya 260 padahal seharusnya 026.
3. Di papan status, tekan **Correct this set**. Ketik nomor PFD yang benar; PFMEA dan CP mengikuti.
4. Baca **What will change**, lalu tekan **Save the correction**.
5. Buka **Numbers**. Nomor 260 tidak ada lagi. Nomor baru berikutnya kembali ke urutan sebelum salah ketik.
6. Coba melanggar aturannya lewat psql. Perintah ini harus gagal dengan SQLSTATE 55000 bila ada nomor Reserved, dan `ROLLBACK` membatalkannya bagaimanapun hasilnya:
   ```
   docker compose exec db psql -U revioten -d revioten -c "BEGIN" -c "UPDATE document_numbers SET number = number || 'X' WHERE status = 'reserved'" -c "ROLLBACK"
   ```

## 3. Konsep yang dipelajari

**Periksa semua dulu, baru simpan**
- Pemeriksaan (`PlanCorrections`) dipisah dari penyimpanan (`ApplyCorrections`).
- Semua masalah tampil sekaligus, dan tidak ada yang tersimpan setengah.

**Urutan kunci yang sama**
- Pendaftaran nomor dan pembetulan mengunci hal yang sama dengan urutan yang sama: customer, penghitung, dokumen, nomor, lalu audit log.
- Bila urutannya berbeda, dua transaksi bisa saling menunggu (deadlock).

**Pengecualian dijaga di database**
- Melonggarkan `GRANT` membuat role aplikasi bisa mengubah kolom itu di semua baris. Trigger mempersempitnya lagi ke baris yang boleh.

**`SECURITY DEFINER`**
- Fungsi ini berjalan dengan hak pembuatnya, bukan hak pemanggilnya. Dipakai karena row-level security menyembunyikan dokumen customer lain, sehingga nomor yang terpakai bisa tampak kosong.

## 4. Asumsi dan batas

- E-197 (nomor yang ditinggalkan) dijawab oleh D-259.
- Customer yang salah pilih tidak bisa dibetulkan di formulir ini.
- Bila set berasal dari import Excel, berkasnya juga harus dibetulkan. Kalau tidak, import berikutnya memasukkan nomor yang salah lagi.
- Bila set itu punya nomor terdaftar yang belum punya dokumen, nomor itu tidak ikut dibetulkan. Nomor itu bisa di-Void.

## 5. Temuan

- **E-192** dan **E-194** diputuskan oleh D-258.
- **E-197 (Celah):** penghitung nomor sesudah dokumen dipindah ke nomor yang sudah terdaftar. Diputuskan di hari yang sama (D-259).

## 6. Status test

Dijalankan di komputer pemilik (Windows), 2 Januari 2027.

| Pemeriksaan | Hasil |
|---|---|
| `go vet ./...`, `gofmt -l .` | Bersih |
| Test Go, semua paket | Lulus, dalam dua putaran (lihat di bawah) |
| svelte-check | 0 error |
| Vitest | 276 test lulus |
| E2E (Playwright) | 95 test lulus, dalam dua putaran (lihat di bawah) |
| Gambar Help | Dibuat ulang; gambar baru `legacy-correct.png` |

**Test Go**
- Putaran pertama menjalankan semua paket. `TestDocumentGuards` gagal karena masih memeriksa aturan lama: role aplikasi sama sekali tidak boleh mengganti nomor dokumen. Test itu sekarang memastikan trigger yang menolaknya (SQLSTATE 55000).
- Di putaran yang sama, `process`, `product`, dan `server` gagal menyalakan container database, jadi tidak ada test-nya yang berjalan.
- Keempat paket itu diulang dan lulus, termasuk uji performa.

**E2E**
- Putaran penuh pertama: 89 lulus, 6 gagal, 21 menit. Saat itu test Go berjalan bersamaan dan komputernya penuh, jadi hasilnya tidak dipakai.
- Putaran penuh kedua, sendirian: 94 lulus, 1 gagal, 12 menit. Yang gagal `m6-signatures`: semua langkahnya berhasil, tetapi batas 30 detik habis di pemeriksaan terakhir. Test ini membuat lima akun dan login enam kali, dan pernah lulus dalam 29,4 detik.
- `m6-signatures` sekarang memakai `test.slow()` seperti test panjang lain. Batas setiap pemeriksaan (5 detik) tetap. Diulang bersama prasyaratnya: lulus, 18,7 detik.

**Pelajaran:** E2E dijalankan sendirian, tanpa test Go yang berjalan bersamaan.

## 7. Latihan tulis tangan

Tanpa melihat kode, tulis fungsi Go `nextAfter(numbers []int, wrong, right int) int`. Fungsi ini memberi nomor berjalan berikutnya sesudah `wrong` dibetulkan menjadi `right`:
- bila `right` belum ada di `numbers`, `wrong` diganti `right`, dan hasilnya nomor terbesar ditambah satu;
- bila `right` sudah ada, `wrong` tetap di daftar, dan hasilnya nomor terbesar ditambah satu.

Tulis test-nya dulu untuk tiga keadaan: `{41, 260}` dengan 260 menjadi 26; `{26, 41, 260}` dengan 260 menjadi 26; dan `{26}` dengan 26 menjadi 300. Bandingkan hasilnya dengan `RecountCounter` di `sql/queries/document_numbers.sql`.
