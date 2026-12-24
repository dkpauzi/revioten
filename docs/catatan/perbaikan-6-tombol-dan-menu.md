# Perbaikan, sesi 6 · Bentuk tombol dan susunan menu

- **Tanggal:** 24 Desember 2026
- **Permintaan pemilik:** "tolong cek untuk setiap tombol, saya terkadang ragu mana yang tombol dan mana yang teks biasa, kemudian untuk pengelompokkan menu nya, apakah anda ada saran? saya rasa dengan pengelompokkan saat ini cukup membuat saya ragu."
- **Jawaban atas mockup:** "Susunan A" (`docs/rencana/mockup-tombol-dan-menu.html`).
- **Keputusan yang dicatat:** D-246 (brief v1.75). Mengubah kelompok menu di D-127.
- **Aturan yang dipakai:** D-127 (design system), D-128 (dua bahasa, HP sampai laptop), D-205 (Report a problem selalu tampil), D-215 dan K-10 (Legacy documents hanya saat Migration mode), D-244 (menu ringkas pemohon).

## 1. Yang dibuat

| Bagian | Hasil | Berkas |
|---|---|---|
| Satu aturan bentuk | Ungu berarti bisa ditekan. Aksi utama ungu penuh, aksi lain kotak putih bergaris ungu, tautan ungu bergaris bawah, tombol nonaktif abu-abu | `web/src/app.css` |
| Yang bukan tombol | Label status dan ikon hiasan tidak lagi ungu. Yang dulu ungu menjadi biru, hijau kebiruan, atau abu-abu | `web/src/app.css`, `web/src/routes/+page.svelte` |
| Ikon | Satu komponen untuk semua ikon tombol | `web/src/lib/Icon.svelte` |
| Toolbar dokumen | Setiap tombol berkotak dan berikon. Judul kelompok **Template** hanya tampil bila ada tombolnya; semula judul itu berdiri sendiri di PFD yang sudah berisi baris | `web/src/routes/documents/view/+page.svelte` |
| Kartu dan tautan kembali | Kartu yang membuka halaman mendapat garis ungu dan panah. Tautan kembali mendapat panah kiri | kelas `card-link` dan `back` di `app.css` |
| Menu | Kelompok **Changes** dan **Reports** baru, judul bagian, dan keterangan pendek setiap halaman | `web/src/lib/menu.ts`, `web/src/routes/+layout.svelte` |
| Import | Keluar dari menu, dibuka lewat tombol di halaman asalnya | lima halaman asal |
| Menu akun | **Change password** dan **About** ada di bawah nama akun | `web/src/routes/+layout.svelte` |
| Penjaga | Test membuka setiap halaman, panel samping dokumen, dan halaman tanda tangan, lalu gagal bila ada bentuk yang melanggar | `web/e2e/shapes.test.ts`, `wrongShapes` di `web/e2e/helpers.ts` |

Alamat halaman, hak, dan server tidak berubah.

## 2. Cara mengulang dari nol

1. Tulis testnya dulu: `menu.spec.ts` untuk susunan menu dan `shapes.test.ts` untuk bentuk tombol. Keduanya harus gagal.
2. Tentukan token warna di `app.css`. Periksa kontras garis tombol terhadap putih: paling sedikit 3 banding 1 (WCAG 1.4.11).
3. Tulis satu blok gaya untuk `button`, `a.button`, dan tombol pilih berkas, lalu hapus gaya tombol di tiap halaman yang menimpanya.
4. Jalankan `shapes.test.ts` dan perbaiki halaman yang disebutnya satu per satu.
5. Susun ulang `menu.ts`: kelompok berisi bagian, dan bagian berisi halaman. Setelah itu baru ubah tampilannya di `+layout.svelte`.
6. Ubah `openFromMenu` supaya test hanya menyebut halamannya, bukan kelompoknya.
7. Perbarui Help dua bahasa, lalu jalankan `npm --prefix web run help:shots`.

## 3. Konsep yang dipelajari

- **Affordance.** Bentuk benda memberi tahu cara memakainya. Bila tombol dan label memakai warna yang sama, orang harus mencoba dulu untuk tahu mana yang bisa ditekan.
- **Aturan yang bisa diuji.** "Tombol harus jelas" sulit diperiksa. "Semua yang ungu bisa ditekan, dan semua yang bisa ditekan berkotak atau bergaris bawah" bisa dibaca komputer lewat `getComputedStyle`, jadi halaman baru ikut terjaga.
- **Satu sumber susunan.** Test dulu menulis nama kelompok dan nama halaman. Sekarang kelompoknya dicari di `menu.ts`, sehingga memindah halaman ke kelompok lain tidak mengubah test satu per satu.
- **Kelompok menurut pekerjaan.** Orang mencari halaman dengan pertanyaan "saya mau apa", bukan "data ini disimpan di mana".

## 4. Asumsi

- Nama kelompok **Changes** (Perubahan) dan **Reports** (Laporan), judul bagian, nama halaman **All documents** (Semua dokumen), dan keterangan pendek adalah usulan yang disetujui bersama mockup. Belum dicocokkan dengan WI.
- Garis tombol dibuat sedikit lebih gelap daripada di mockup, karena warna di mockup kontrasnya hanya 2,18 banding 1.
- Kelompok yang isinya satu halaman untuk akun itu tampil sebagai tautan langsung dengan nama halamannya. Contohnya **Dashboard** pada akun admin.
- Pilihan berkas ("Choose File") ditulis browser dalam bahasa browser, jadi tidak ikut tombol EN dan ID.

## 5. Temuan desain

- **E-175** (diputuskan, D-246): tombol, tautan, label status, dan teks biasa memakai bentuk dan warna yang sama.
- **E-176** (diputuskan, D-246): kelompok menu tidak mengikuti pekerjaan, dan Dokumen berisi sampai 11 halaman.

## 6. Status test

| Test | Hasil |
|---|---|
| Sebelum kode ditulis | `menu.spec.ts` 11 gagal dan `shapes.test.ts` gagal, seperti yang diharapkan |
| `npm --prefix web run check` | 0 error, 0 warning |
| `npm --prefix web test` | 244 lulus |
| E2E penuh | 90 dari 90 lulus dua kali; putaran kedua sesudah semua perubahan selesai. Ada tiga test baru: dua untuk bentuk tombol, satu untuk menu akun |
| Diperiksa mata | Laptop 1280 px dan HP 390 px, bahasa Indonesia: Beranda, menu, dokumen beserta panel sampingnya, daftar dokumen, import, dan Admin |
| `go test` | Tidak dijalankan. Di kode Go hanya satu komentar yang berubah; `go vet` paketnya bersih |
| Tur otomatis | Pemanggil menunya sudah disesuaikan di komputer pemilik, tetapi belum dijalankan |

## 7. Latihan tulis tangan

Tanpa AI, tulis fungsi TypeScript `groupOf(label, groups)`. Masukannya nama halaman dan daftar kelompok menu, hasilnya nama kelompok yang berisi halaman itu, atau `null` bila tidak ada. Tulis testnya lebih dulu: halaman di kelompok pertama, halaman di bagian kedua satu kelompok, dan halaman yang tidak ada di menu. Sesudah itu bandingkan dengan `menuGroupOf` di `web/src/lib/menu.ts`, lalu jelaskan mengapa test layar lebih tahan perubahan bila memakai fungsi itu.
