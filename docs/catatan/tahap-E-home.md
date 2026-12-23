# Tahap E · Home menurut hak akun dan daftar Waiting for others

- **Tanggal:** 24 Desember 2026
- **Rencana:** Tahap E dari `docs/rencana/audit-rilis-pfd-lama.md` (bagian 5). Rencananya disetujui pemilik ("Setuju, jalankan"), termasuk kartu **Revise a document** yang tetap ada dan nama **Waiting for others**.
- **Keputusan yang dibangun:** D-240 (brief v1.68), keputusan E-159 opsi (a). Menggantikan bagian Home di D-202. Peringatan review 3 tahun (D-196, D-202) dan dasbor admin (D-205) tidak berubah.
- **Belum dibangun:** bagian (4) D-240, **Opened recently** per akun (K-9). Daftarnya masih disimpan di browser.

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
