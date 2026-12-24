# Tahap E · Home menurut hak akun, Waiting for others, dan Opened recently per akun

- **Tanggal:** 24 Desember 2026
- **Rencana:** Tahap E dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5). Rencananya disetujui pemilik ("Setuju, jalankan"), termasuk kartu **Revise a document** yang tetap ada dan nama **Waiting for others**.
- **Keputusan yang dibangun:** D-240 (brief v1.68), keputusan E-159 opsi (a). Menggantikan bagian Home di D-202. Peringatan review 3 tahun (D-196, D-202) dan dasbor admin (D-205) tidak berubah.
- **Dua update:** bagian 1 sampai 8 adalah kartu dan Waiting for others. **Opened recently** per akun (K-9, D-240 butir 4) dibangun sesudahnya, di bagian 9.

## 1. Apa yang dibuat

### Kartu Home

Kartu mengikuti hak akun, bukan nama peran. Aturannya di `homeCards` (`web/src/lib/home.ts`).

| Kartu | Membuka | Hak |
|---|---|---|
| Register numbers | Numbers | E-1 |
| Make a document | Documents, langsung ke formulirnya sesudah customer dipilih | E-2 |
| Legacy documents | Menu dokumen lama | E-10, selama Migration mode menyala |
| Revise a document | Changes (dulu Documents) | E-3 |
| Find a document | Released documents | L-1 |
| Print for signature | Documents, dengan tombol **Print** di setiap baris | E-5 |

- Tombol **Print** membuka dokumen dengan panel cetaknya sudah terbuka (`?tool=print`).
- Laptop menampilkan tiga kolom, tablet dua, dan HP satu.

### Waiting for others

Daftar baru di sebelah **Waiting for you**: pekerjaan yang saya kirim dan sekarang menunggu orang lain.

| Yang ditunggu | Kapan hilang |
|---|---|
| Tanda tangan digital, beserta nama penanda tangan berikutnya | Semua sudah menandatangani, atau permintaannya ditutup |
| Verifikasi permintaan perubahan saya | Diterima atau ditolak |
| Konfirmasi review tanpa perubahan yang saya catat | Dikonfirmasi |
| Pencatatan rilis draft yang ikut saya susun dan sudah ditandatangani | Rilisnya dicatat |
| Pemeriksaan dokumen lama yang saya tandai Ready for check | Diverifikasi, dikembalikan, atau isinya berubah |

- Endpoint-nya tetap `GET /api/v1/inbox`. Jawabannya ditambah `others` dan `others_total`; bidang lama tidak berubah.
- Pekerjaan customer yang draftnya tidak lagi boleh dilihat akun itu tidak ikut (L-4, D-71).

### Dua kesalahan lama di Waiting for you

Ditemukan saat menulis daftar kebalikannya:

- Tugas **Release** dulu juga tampil untuk penyusun drafnya. Server selalu menolaknya, karena pencatat rilis harus orang lain (R-SEC-11). Sekarang penyusun melihatnya di Waiting for others.
- Dokumen lama yang punya scan hardcopy dulu tampil sebagai tugas **Release**. Dokumen lama terbit lewat verifikasi (R-MIG-06), jadi tugas itu dihapus.

## 2. Cara mengulang dari nol

1. Jalankan server (`go run ./cmd/revioten`) dan login sebagai PPAP Engineer. Lima kartu tampil.
2. Login sebagai admin di jendela lain, buka Admin → Settings, dan nyalakan **Migration mode**. Muat ulang Home PPAP Engineer: kartu **Legacy documents** tampil.
3. Tekan **Make a document**, lalu pilih customer. Formulirnya langsung terlihat.
4. Tekan **Revise a document**, ajukan satu perubahan, lalu kembali ke Home. Perubahannya tampil di **Waiting for others**.
5. Login sebagai verifikator customer itu. Perubahan yang sama tampil di **Waiting for you**. Sesudah diputuskan, keduanya hilang.

## 3. Konsep yang dipelajari

**Dua daftar dari satu aturan**
- Satu pekerjaan punya dua sisi: orang yang menunggu dan orang yang ditunggu. Pemisahnya aturan yang sama, misalnya `draft_prepared_by`.
- Query yang satu memakai `NOT draft_prepared_by(...)`, yang lain `draft_prepared_by(...)`. Karena itu dokumen yang sama tidak mungkin tampil di kedua daftar satu orang.
- Menulis daftar kebalikannya memperlihatkan kesalahan di daftar yang lama.

**Tugas harus bisa dikerjakan**
- Tugas yang selalu ditolak server lebih buruk daripada tidak ada tugas, karena orang mengira ada yang salah dengan dirinya. Test sekarang memeriksa kedua daftar untuk setiap orang di setiap langkah (`expectKind`).

**Menambah bidang tanpa merusak yang lama**
- `Inbox` ditambah dua bidang, tidak diubah. Klien lama yang tidak mengenalnya tetap berjalan.

## 4. Keputusan kecil dan alasannya

- **Satu panggilan API untuk kedua daftar.** Home selalu menampilkan keduanya.
- **Label di Waiting for others tidak berwarna.** Merah berarti "Anda perlu bertindak", dan di daftar itu orang lain yang bertindak.
- **Kartu tidak menyebut nama peran.** Isi peran bisa diubah admin (D-66), jadi kartu yang bergantung nama peran bisa salah.

## 5. Asumsi

- "Pekerjaan saya" untuk draft yang menunggu rilis berarti draft yang ikut disusun orang itu, dengan ukuran yang sama seperti larangan mencatat rilis (`draft_prepared_by`).
- Kartu berlaku untuk semua akun kerja. Pemilik meminta Home PPAP Engineer; karena disaring menurut hak, akun lain otomatis mendapat bagian yang sesuai.

## 6. Temuan

- Tidak ada temuan desain baru. Kedua kesalahan di bagian 1 adalah kesalahan kode, dan sudah diperbaiki.
- Istilah **Waiting for you** dan **Waiting for others** belum ada di glosarium U1. UML tidak diubah tanpa permintaan pemilik.
- Tombol **Print** membuat setiap baris Documents punya dua tautan yang memuat nomornya. Test lama yang mencari tautan menurut sebagian namanya sekarang memakai nama yang tepat (`exact: true`).

## 7. Status test

Dijalankan di komputer pemilik (Windows), 24 Desember 2026:

| Test | Hasil |
|---|---|
| `go test ./...` | Semua paket lulus. Test baru di `internal/inbox/others_test.go` ditulis dulu dan gagal dulu |
| `TestPerformance` | Lulus. Kotak masuk 19 query, untuk 6 dan untuk 51 dokumen |
| Vitest (`npm --prefix web test`) | 32 berkas, 234 test lulus |
| `npm --prefix web run check` | 0 error, 0 peringatan |
| E2E penuh (`npm --prefix web run test:e2e`) | 82 dari 84 lulus di putaran penuh. Dua sisanya lulus saat diulang: `m4-compose` (pencarian tautan yang belum tepat, sudah dibetulkan) dan `processtemplates` (melewati batas 30 detik saat komputer berat; 6,9 detik saat diulang) |

- E2E baru: `web/e2e/m7-home.test.ts` (kartu per hak dan Migration mode, langsung ke formulir, panel cetak, Waiting for others dari kirim sampai diputuskan).
- Tampilan diperiksa dengan potret layar di laptop, tablet, dan HP, dengan dan tanpa kartu Legacy documents.
- Tidak diuji: menandatangani lewat layar sampai daftar Waiting for others berubah. Isinya diuji di test Go.

## 8. Latihan tulis tangan (tanpa AI)

Tulis query SQL yang memberi permintaan perubahan yang diajukan seseorang dan sudah menunggu verifikasi lebih dari 7 hari, dari yang tertua.

1. Mulai dari `OthersChanges` di `sql/queries/inbox.sql`.
2. Tambahkan syarat pada `created_at`.
3. Jalankan di psql dengan ID orang dari tabel `people`.
4. Bandingkan hasilnya dengan Waiting for others orang itu.

## 9. Opened recently per akun (K-9)

### Apa yang berubah

| | Dulu | Sekarang |
|---|---|---|
| Tempat simpan | Browser (`localStorage`) | Tabel `recent_documents`, satu baris per akun dan dokumen (migrasi 00063) |
| Pindah komputer | Daftarnya kosong | Daftarnya sama |
| Satu browser dipakai dua orang | Daftarnya tercampur | Setiap akun punya daftar sendiri |
| Revisi dan status | Seperti saat dokumennya dibuka | Selalu yang terbaru |

- Endpoint: `GET /api/v1/recent-documents` dan `PUT /api/v1/recent-documents/{documentId}` dengan `{"view":"draft"}` atau `{"view":"released"}`.
- Hak mencatat sama dengan hak membuka halamannya: L-4 untuk draft, L-1 untuk dokumen terbit.
- Yang lebih lama dari lima dokumen terakhir dihapus dari database.
- Daftar lama di browser dihapus saat Home dibuka. Isinya tidak dipindahkan, karena tidak diketahui milik akun mana.

### Cara mencoba

1. Login, buka dua dokumen, lalu kembali ke Home. Keduanya tampil, yang terakhir dibuka di atas.
2. Login dengan akun yang sama di browser lain. Daftarnya sama.
3. Login dengan akun lain di browser pertama. Daftarnya milik akun itu.

### Konsep yang dipelajari

**Menyimpan rujukan, bukan salinan**
- Dulu nomor, model, revisi, dan statusnya ikut disalin, jadi bisa usang. Sekarang yang disimpan hanya ID dokumen dan halaman yang dibuka. Sisanya dibaca saat daftar tampil.

**Row-level security menurut pemilik**
- Kebijakan tabel dokumen bertanya "bolehkah akun ini melihat customer itu". Kebijakan `recent_documents` lebih sederhana: `account_id` harus sama dengan akun yang sedang login.
- Kebijakan yang sama berlaku untuk menulis, jadi akun tidak bisa mengisi daftar milik akun lain. `TestRecentDocumentsRowLevelSecurity` membuktikannya langsung ke tabel.

**PUT yang boleh diulang**
- Membuka dokumen yang sama dua kali tidak menambah baris. `ON CONFLICT ... DO UPDATE` hanya memperbarui waktunya.

### Keputusan kecil dan asumsi

- **Dicatat oleh permintaan terpisah, bukan sebagai efek samping membaca dokumen.** Membaca dokumen lewat `GET` tetap tidak mengubah apa pun.
- **Tidak dicatat di audit log.** Ini kemudahan pribadi, bukan peristiwa bisnis. Admin juga tidak bisa membacanya lewat aplikasi.
- **Kartu Legacy documents tidak menunggu daftar lain.** Dulu kartu itu baru tampil sesudah semua daftar di Home selesai dimuat, lalu menggeser kartu lain. K-9 menambah satu daftar lagi, jadi pengaturan Migration mode sekarang dibaca terpisah.
- **Kegagalan mencatat tidak ditampilkan.** Dokumennya tetap terbuka seperti biasa.
- Dokumen yang tidak boleh lagi dibuka akun itu hilang dari daftarnya.

### Status test

Dijalankan di komputer pemilik (Windows), 24 Desember 2026:

| Test | Hasil |
|---|---|
| `go test -skip TestPerformance ./...` | Semua paket lulus |
| `TestPerformance` | Lulus 3 dari 3 saat komputer senggang. Satu putaran sebelumnya, tepat sesudah semua test lain, gagal: pratinjau PFMEA 524 ms, batasnya 500 ms. Diukur ulang: 298, 71, dan 90 ms. Kode pratinjau tidak diubah di update ini |
| Vitest | 32 berkas, 234 test lulus |
| `npm --prefix web run check` | 0 error, 0 peringatan |
| E2E penuh, sebelum kartu Legacy documents dibuat tidak menunggu daftar lain | 85 dari 85 lulus dalam satu putaran (7,5 menit) |
| E2E penuh, kode terakhir | 83 dari 85 lulus (10,2 menit, komputer sedang berat). Dua sisanya lulus saat diulang: `m6-signatures` melewati batas 30 detik (biasanya 17 detik), dan `m6-submission` ikut gagal karena memakai akun dari test itu |

- Test baru: `internal/inbox/recent_test.go` (ditulis dulu dan gagal dulu), satu test di `web/e2e/m7-home.test.ts` (dua browser dan dua akun), dan tambahan di `web/e2e/released.test.ts` (dokumen terbit).
- Query daftar tetap 6 untuk satu dokumen maupun lima, dan mencatat satu dokumen juga 6 query. Keduanya di bawah 15 ms.
- Pemotret gambar Help (`web/help-shots/help.shots.ts`) sekarang menunggu kartu Legacy documents dan daftar Submission control tampil dulu. Sebelumnya gambarnya bisa terambil sebelum isinya dimuat. Gambar Home tidak berubah.
- Diagram ERD U8 belum memuat tabel `recent_documents`. UML tidak diubah tanpa permintaan pemilik.
