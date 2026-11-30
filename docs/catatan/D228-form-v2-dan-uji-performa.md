# D-228 · PFMEA v2 dan Control Plan v2 tampil lagi, uji performa, dan cek N+1

- **Tanggal:** 30 November 2026
- **Persetujuan pemilik:**
  - "aktifkan kembali untuk format PFMEA v2 dan Control plan v2 nya. kemudian cek kembali apakah ada milestone yang terlewat. kemudian lakukan testing, termasuk uji peforma nya, (termasuk cek N+1 problem), jika sudah oke, update help dan tur otomatis nya. kemudian update juga semua panduannya, termasuk UML nya";
  - jawaban pertanyaan: cara mengaktifkan "Migrasi baru", set AIAG-VDA "Ya, ikut dimunculkan", dan data uji serta batas performa "Usulan saya".
- **Aturan yang dipakai:**
  - D-218: form tersembunyi. Bagian "disembunyikan dulu" digantikan D-228; saklar Hide tetap ada.
  - D-133 dan D-139: form set AIAG-VDA dan penyetuju form.
  - D-141: Help.
  - U14 (kebutuhan kualitas) belum ada, jadi batas performa masih usulan (E-148).
- **Temuan:** E-148 (target performa belum ada, dan tempel banyak baris lambat).

## 1. Apa yang dibuat

| Bagian | Isi |
|---|---|
| Form v2 tampil | Migrasi 00061 (`sql/migrations/00061_show_v2_forms.sql`) mengisi `hidden = false` untuk PFMEA v2, Control Plan v2, dan set AIAG-VDA. Langkah Down menyembunyikannya lagi, kecuali set yang sudah dipilih customer. **Hide** dan **Show hidden** tetap ada. |
| Test form | `internal/template/hidden_test.go`: kelima form tampil, dan test Hide sekarang menyembunyikan dulu lalu memunculkan lagi. E2E `formats.test.ts` dan `formsets.test.ts`: v2 tampil tanpa Show hidden, dan set AIAG-VDA bisa disembunyikan lalu dimunculkan lagi. |
| Penghitung query | `internal/db/dbtest/count.go`: tracer pgx (`queryCounter`) menghitung query dan batch per request lewat `dbtest.CountQueries(ctx)`. Tracer dipasang di pool aplikasi test lewat `db.ConnectWithTracer` (`internal/db/db.go`). `REVIOTEN_TRACE_SQL=1` mencetak baris pertama setiap query yang dihitung. |
| Layanan asli untuk test | `internal/server/realdeps_test.go`: `realDeps` merakit semua layanan asli untuk handler. Dipakai `permissions_test.go` dan `perf_test.go`. |
| Uji performa | `internal/server/perf_test.go` (`TestPerformance`) mengukur tiga kelompok: 14 endpoint dokumen dengan set kecil dan besar, 8 endpoint daftar dengan 6 lalu 51 dokumen, dan jalur tulis. Test gagal bila jumlah query naik lebih dari 2, baca lebih dari 500 ms, atau tulis lebih dari 2 detik. |
| AddRows lebih cepat | `AddRows` (`internal/document/document.go`) memeriksa semua baris dulu dan mengingat proses yang sudah dicek (`checkRowKnown`). Sesudah itu semua baris ditulis dengan satu query `AddDocumentRows` (`sql/queries/documents.sql`, `jsonb_array_elements ... WITH ORDINALITY`). |
| Help | Bab Format templates dan Form sets di kedua bahasa: kelima form bisa dipilih, dengan Hide dan Show hidden. Gambar Help diperbarui (`help:shots`). |
| Tur | Langkah 8 menyebut v2 tersedia sejak D-228 untuk customer yang memakai set AIAG-VDA. |
| Panduan | `membangun-manual.md` bagian 8.11 (uji performa dan N+1), daftar periksa fitur baru, dan baris tabel error. `reset-database.md`: urutan lima berkas import, dan v2 tampil sesudah reset. `panduan-operasional.md`: perintah uji performa dan baris "Halaman terasa lambat". `skenario-alur-web.md` dan `alur-migrasi-tokairika.md`: nama v1 dan v2. |
| UML (draft 0.26) | U1: Lompatan, Konektor, Form tersembunyi. U3: UC-66 sampai UC-69 (import I1, I5, I2, I3), UC-14 dari Excel (I4), diagram U3-F, dan peta pengguna. U5: catatan snapshot alur PFD dengan lompatan. U8: dibuat ulang dari database (89 tabel; migrasi 00061 tidak menambah tabel), dengan `company_logos` dan `logo_changes` masuk grup U8-I. README: status U14 merujuk E-148. |
| Brief dan CLAUDE.md | Brief v1.57: D-228, catatan di D-218, riwayat versi. CLAUDE.md: baris form tersembunyi dan baris uji performa. |

## 2. Hasil uji performa

Diukur di komputer pemilik (Windows, PostgreSQL 18.6 di container testcontainers) pada 30 November 2026. Waktunya median tiga kali panggil sesudah satu pemanasan. Data kecil: PFD 4 langkah, PFMEA 30 baris, CP 22 baris, dan 6 dokumen. Data besar: PFD 40 langkah, PFMEA 300 baris, CP 220 baris, dan 51 dokumen.

| Endpoint | Query kecil | Query besar | Waktu kecil | Waktu besar |
|---|---|---|---|---|
| Buka dokumen pfd | 13 | 13 | 6.6 ms | 6.9 ms |
| Pratinjau pfd | 25 | 25 | 10.6 ms | 12.3 ms |
| Riwayat revisi pfd | 15 | 15 | 7.2 ms | 8.1 ms |
| Beda dengan template pfd | 18 | 18 | 8.2 ms | 8.9 ms |
| Buka dokumen pfmea | 13 | 13 | 7.2 ms | 18.2 ms |
| Pratinjau pfmea | 25 | 25 | 13.9 ms | 40.2 ms |
| Riwayat revisi pfmea | 15 | 15 | 11.8 ms | 37.3 ms |
| Beda dengan template pfmea | 18 | 18 | 11.6 ms | 31.1 ms |
| Buka dokumen cp | 25 | 25 | 24.7 ms | 22.8 ms |
| Pratinjau cp | 37 | 37 | 19.9 ms | 32.7 ms |
| Riwayat revisi cp | 27 | 27 | 13.8 ms | 21.6 ms |
| Beda dengan template cp | 30 | 30 | 19.9 ms | 21.9 ms |
| Rakit dari PFD (CP) | 47 | 47 | 23.0 ms | 40.7 ms |
| PFMEA dan CP berdampingan | 42 | 42 | 22.8 ms | 48.7 ms |
| Daftar dokumen (6 lalu 51 dokumen) | 6 | 6 | 18.4 ms | 29.1 ms |
| Register nomor (6 lalu 51 dokumen) | 7 | 7 | 3.4 ms | 3.0 ms |
| Dokumen lama (migrasi) (6 lalu 51 dokumen) | 10 | 10 | 4.7 ms | 3.5 ms |
| Dokumen terbit (6 lalu 51 dokumen) | 6 | 6 | 4.6 ms | 3.1 ms |
| Review 3 tahun (6 lalu 51 dokumen) | 8 | 8 | 6.3 ms | 3.8 ms |
| Dasbor (6 lalu 51 dokumen) | 10 | 10 | 20.4 ms | 33.0 ms |
| Kotak masuk (6 lalu 51 dokumen) | 13 | 13 | 7.8 ms | 7.1 ms |
| Kinerja PPAP (6 lalu 51 dokumen) | 14 | 14 | 8.4 ms | 6.7 ms |

| Jalur tulis | Query | Waktu |
|---|---|---|
| Tambah 4 baris pfd | 41 | 26.4 ms |
| Tambah 30 baris pfmea | 41 | 23.4 ms |
| Tambah 22 baris cp | 77 | 37.0 ms |
| Tambah 40 baris pfd | 77 | 35.5 ms |
| Tambah 300 baris pfmea | 77 | 66.2 ms |
| Tambah 220 baris cp | 113 | 80.0 ms |
| Rakit CP dari PFD, 4 langkah | 166 | 92.4 ms |
| Rakit CP dari PFD, 40 langkah | 238 | 141.7 ms |

Cara membacanya:

- **Tidak ada N+1 di jalur baca.** Di semua 22 endpoint, jumlah query untuk data kecil dan data besar sama. Endpoint paling lambat adalah PFMEA dan CP berdampingan, 48,7 ms dengan data besar, jauh di bawah batas usulan 500 ms.
- **AddRows sebelum dan sesudah perbaikan.**
  - 300 baris PFMEA: 636 query dan 2.105,8 ms menjadi 77 query dan 66,2 ms.
  - 220 baris CP: 512 query dan 1.159,1 ms menjadi 113 query dan 80,0 ms.
- **Kenaikan yang tersisa di jalur tulis tidak diubah (E-148):**
  - Setiap proses berbeda diperiksa satu kali. Dari 4 ke 40 proses ada 36 query lagi.
  - CP butuh 36 query lebih banyak daripada PFMEA, di kedua ukuran. Angka ini sama dengan tiga kali selisih buka dokumen (25 − 13 = 12). Dugaannya: dokumen dimuat tiga kali dalam satu AddRows, dan memuat CP juga membaca langkah PFD set-nya. Dugaan ini belum ditelusuri per query.
  - Rakit dari PFD menulis dua query per langkah.

## 3. Pemeriksaan milestone yang terlewat

Yang dibandingkan: `docs/milestone/milestone.md` (S1 sampai S8, M0.1 sampai M9.6, Gerbang 0 sampai 9) dengan catatan di `docs/catatan/`, status di `docs/uml/README.md`, dan kode.

**Sudah dibangun dan punya catatan:**
- S1 digantikan CLAUDE.md yang ditulis dari brief (D-77); S2 sebagian (lihat di bawah); S3 lewat dokumen referensi di `docs/referensi/` (D-154); S5 punya catatan sendiri;
- M0.1 sampai M5.10, satu catatan per milestone;
- Tahap 6 sampai 9 sebagai catatan gabungan (M6, M7, M8, M9; M9.1 sampai M9.5);
- C1 sampai C4, I1 sampai I5, FS-A sampai FS-D, dan S5;
- catatan keputusan D-128 sampai D-227.

**Sengaja belum dibangun, sesuai aturan:**
- M5.5a: masih usulan.
- M9.6 webhook: opsional (E-125).
- Tahap 10: [DEFERRED] (D-192).
- M4.4 tempel dari Excel: sudah dibangun, lalu dikesampingkan (D-151).
- Bagian M6 yang masih usulan (E-110): R-APR-10, R-APR-11, R-PRT-06, R-PUB-07, dan pembacaan QR dari scan.
- Bagian M7: R-MIG-08 (usulan), arsip Excel lama (bagian opsional R-REV-05), dan impor isi dari Excel (D-151).
- Use case berstatus usulan: UC-15, UC-24, UC-25, UC-39, UC-51, UC-55.

**Kemungkinan terlewat (perlu keputusan pemilik):**
1. **D-137: cari per proses dan tampilan genba.**
   - Cakupannya [DECIDED]. Urutan bangunnya [PROPOSED]: sesudah Tahap 4 dan 6.
   - Tahap 4 dan 6 sudah selesai, tetapi kedua fitur belum dibangun. Yang sudah ada hanya hak G-1 (catatan genba) di katalog hak, dengan keterangan "dipakai saat tampilan genba dibangun".
2. **Bagian UML yang diminta S2 dan S4 tetapi belum dibuat:**
   - U7 sequence diagram. Baris S2 meminta "diagram urutan untuk propagasi template dan yokoten".
   - Spesifikasi use case U3 dan skenario penerimaan U12, Given/When/Then (urutan S2 langkah 5 yang masih usulan, dan S4: 10 sampai 15 skenario yang ditelusuri ke UML, termasuk SC-01 sampai SC-04).
   - U13 matriks keterlacakan (S2 langkah 8).
   - U14 kebutuhan kualitas. Sebagian sudah ada di `docs/presentasi/dokumen-untuk-it.md` dan E-148.
3. **S6 tinjauan dengan agen spec-reviewer.** Tidak ada catatannya. Fungsi yang mirip sudah berjalan: temuan E- di `docs/evaluasi-desain.md`, catatan Tahap 1 dan Tahap 2, dan tinjauan desain UI dengan UML 0.12. Tetapi tinjauan spec-reviewer beserta catatan keputusannya, seperti yang diminta S6, belum tercatat.

**Tugas pemilik yang masih terbuka (kode tidak bisa menyelesaikannya):**
- S7 (ukur baseline Excel) dan S8 (konfirmasi atasan), keduanya usulan.
- Latihan tulis tangan Gerbang 0 sampai 9.
- Demo dan pengukuran waktu Gerbang 4.
- M6.2 / Gerbang 6: cetak di printer pabrik.
- M7.6: pilot dengan dua sampai tiga model nyata.
- M8.2: restore di mesin lain.
- M8.4: penilaian IT tanpa melihat kode.
- M8.5: angka QCC dari pengukuran nyata.

## 4. Cara mengulang dari nol

1. **Form v2.**
   - Ubah test dulu: `hidden_test.go` (kelima form tampil), lalu E2E `formats` dan `formsets`.
   - Tulis migrasi 00061 dengan langkah Up dan Down.
   - Jalankan `go test ./internal/template/`.
2. **Penghitung query.**
   - Tambah `ConnectWithTracer` di `internal/db/db.go`.
   - Tulis `count.go` dengan lima method tracer pgx.
   - Pasang tracer di `NewPools` (`dbtest.go`).
3. **Uji performa.**
   - Pindahkan perakitan layanan dari `permissions_test.go` ke `realDeps`.
   - Tulis `TestPerformance`: siapkan data, panggil handler lewat `httptest`, hitung query dengan `CountQueries`, lalu bandingkan data kecil dan besar.
4. **Jalankan dan baca hasilnya.** Jalankan `go test -count=1 ./internal/server/ -run TestPerformance -v`. Untuk endpoint yang jumlah query-nya naik, jalankan ulang dengan `REVIOTEN_TRACE_SQL=1` dan cari query yang berulang.
5. **Perbaiki AddRows.**
   - Tambah query `AddDocumentRows` di `sql/queries/documents.sql`, lalu jalankan `go generate ./internal/db/`.
   - Ubah `AddRows` supaya memeriksa semua baris dulu, lalu menulis sekali.
   - Jalankan `go test ./internal/document/` dan uji performa lagi.
6. **Help, gambar, dan tur.** Perbarui teks Help kedua bahasa, lalu jalankan `npm --prefix web run help:shots` dan `npm --prefix web run build`. Jalankan tur dengan `TOUR_SPEED=fast TOUR_HEADLESS=1 npm --prefix web run tour`.
7. **UML.** Jalankan `python -I docs/uml/tools/u8_dari_database.py revioten` saat PostgreSQL menyala, lalu render dengan PlantUML.

## 5. Konsep yang dipelajari

- **Masalah N+1.** Satu query mengambil daftar, lalu satu query lagi untuk setiap isinya. Dengan 10 baris terasa cepat; dengan 300 baris menjadi 301 perjalanan ke database. Cara mendeteksinya: hitung query untuk data kecil dan besar. Bila jumlahnya naik mengikuti data, ada N+1.
- **Tracer pgx.** pgx memanggil `TraceQueryStart` sebelum setiap query. Penghitung disimpan di `context`, jadi hanya request yang diukur yang terhitung, dan test lain tidak terpengaruh.
- **Banyak baris dengan satu INSERT.** Semua baris dikirim sebagai satu array JSON. `jsonb_array_elements(...) WITH ORDINALITY` membongkarnya menjadi baris tabel beserta nomor urutnya, sehingga posisi baris bisa dihitung di SQL. sqlc menolak `unnest` dengan banyak argumen, jadi cara JSON ini yang dipakai.
- **Ingat hasil pemeriksaan.** Sebuah `map[string]bool` mencatat proses yang sudah dicek. Proses yang sama di 300 baris cukup diperiksa sekali.
- **Median sesudah pemanasan.** Panggilan pertama lebih lambat, karena koneksi dan cache belum siap. Satu panggilan pemanasan lalu median tiga panggilan memberi angka yang lebih stabil.

## 6. Keputusan

- **D-228.** PFMEA v2, Control Plan v2, dan set AIAG-VDA tampil lagi lewat migrasi baru. Saklar Hide tetap ada, dan aturannya juga tetap: set bawaan dan set yang dipilih customer tidak bisa disembunyikan.
  - Alasan migrasi baru: semua database (pengembangan, E2E, deploy) mendapat perubahan yang sama, dan migrasi 00054 tidak diubah.
- **Batas performa (E-148):** baca di bawah 500 ms, jumlah query naik paling banyak 2, dan tulis di bawah 2 detik. Ketiganya usulan yang dipilih pemilik ("Usulan saya") sampai ada target dari pengguna nyata.

## 7. Asumsi

- **Batas waktu diukur di localhost dengan satu pengguna.** Waktu di jaringan pabrik dengan 10 sampai 50 pengguna (U14) belum diukur.
- **Kenaikan query di jalur tulis diterima:** satu pemeriksaan per proses berbeda, dan dua query per langkah saat rakit dari PFD. Keduanya bergantung pada jumlah proses atau langkah, bukan baris, dan waktunya jauh di bawah 2 detik.
- **Dokumen yang dimuat berulang di satu edit tidak diubah.** Jumlahnya tetap berapa pun barisnya.
- **Database pengembangan baru sampai migrasi 00060** sesudah reset tadi. Migrasi 00061 berjalan otomatis saat server dinyalakan berikutnya.

## 8. Temuan desain baru

E-148 (diputuskan sebagian). Batas performanya masih usulan sampai ada target dari pengguna nyata. Celah di bagian 3 (D-137, bagian UML S2 dan S4, dan S6) bukan temuan baru: semuanya sudah tercatat di brief dan milestone, hanya belum dikerjakan.

## 9. Status test

| Test | Hasil |
|---|---|
| `go test -p 2 ./...`, `go vet`, `gofmt` | 29 paket lulus, bersih |
| `TestPerformance` | lulus (11,4 detik), tabel di bagian 2 |
| `npm --prefix web run check` | 0 error, 0 warning |
| Vitest | 196 lulus |
| `npm --prefix web run test:e2e` | 80 lulus |
| help-shots dan build | lulus, gambar diperbarui |
| Tur (`fast`, tanpa jendela) | lulus |

## 10. Latihan tulis tangan

Tanpa AI, tulis ulang fungsi ini supaya hanya memakai satu query, berapa pun jumlah dokumennya:

```go
// Mengambil nama customer untuk setiap dokumen.
func customerNames(ctx context.Context, conn *pgx.Conn, docIDs []string) (map[string]string, error) {
	names := map[string]string{}
	for _, id := range docIDs {
		var name string
		err := conn.QueryRow(ctx, `SELECT c.name FROM documents d
			JOIN customers c ON c.id = d.customer_id WHERE d.id = $1`, id).Scan(&name)
		if err != nil {
			return nil, err
		}
		names[id] = name
	}
	return names, nil
}
```

Petunjuk: `WHERE d.id = ANY($1)` menerima seluruh slice sekaligus. Ambil `d.id` dan `c.name` dalam satu query dengan `JOIN`, lalu isi map dari hasilnya.

Lalu hitung jumlah query untuk 5 dan 50 dokumen sebelum dan sesudah diubah, dengan `dbtest.CountQueries`. Bandingkan dengan cara `TestPerformance` di `internal/server/perf_test.go`.
