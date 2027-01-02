# D-259 · Nomor salah ketik dokumen lama bebas lagi

- **Tanggal:** 2 Januari 2027
- **Permintaan:** "yang ditinggalkan, berarti nomor belum di gunakan, saya rasa jika void artinya tidak bisa digunakan kembali?" Pada rencananya: "1. OK".
- **Keputusan yang dibangun:** D-259. Ini menjawab E-197, dan mengubah R-NUM-04 dan D-258.
- **Migrasi baru:** `sql/migrations/00071_free_mistyped_number.sql`.

## 1. Apa yang dibuat

Contoh: satu set terketik 260, padahal di hardcopy 026, dan 026 sudah ada di register.

| Asal nomor 260 | Sesudah **Correct this set** |
|---|---|
| Baru masuk register bersama set itu (Enter one set atau import set) | Hilang dari register, tercatat di audit log (**Free again in the register**), dan nomor baru berlanjut dari 027 |
| Sudah ada di register sebelumnya, misalnya dari impor nomor lama | Tetap Released tanpa dokumen, menunggu dokumennya sendiri; nomor baru berlanjut sesudahnya |

Tidak ada nomor yang otomatis menjadi Void, karena nomor Void tidak pernah bisa dipakai lagi.

- `NumberCameWithDocument` mengenali nomor yang lahir bersama dokumennya: batch impor, dan `created_at` nomor sama dengan `created_at` dokumen. Keduanya sama karena `now()` di PostgreSQL adalah waktu mulai transaksi, dan set dimasukkan dalam satu transaksi.
- Fungsi database `free_mistyped_number` menghapus nomor itu. Role aplikasi tetap tidak punya `DELETE` di register.
- `ApplyCorrections` membebaskan nomornya sesudah dokumennya pindah, lalu menghitung ulang penghitungnya.

## 2. Cara mengulang

1. `go test ./internal/document -run TestCorrectSet`
2. Di layar, dengan Migration mode menyala: impor nomor `SH-AB-026` di Numbers → **Import legacy numbers**, masukkan set `SH-AB-260` di Legacy documents, lalu **Correct this set** ke `SH-AB-026`. Di Numbers, 260 tidak ada lagi dan nomor berikutnya 027.

Perintah yang harus gagal (SQLSTATE 55000), karena nomornya bukan salah ketik dokumen itu:

`docker compose exec db psql -U revioten -d revioten -c "SELECT free_mistyped_number(n.id, d.id) FROM document_numbers n, documents d LIMIT 1"`

## 3. Konsep yang dipelajari

**Pengecualian lewat fungsi, bukan lewat hak**
- `GRANT DELETE` akan membuka penghapusan untuk semua nomor. Fungsi `SECURITY DEFINER` berjalan dengan hak pemiliknya dan hanya bisa melakukan satu hal dengan syarat yang sudah ditulis di dalamnya.

**Waktu transaksi sebagai tanda asal**
- `now()` tidak berubah selama satu transaksi. Dua baris dengan waktu yang sama persis berasal dari transaksi yang sama.

## 4. Asumsi dan batas

- Nomor salah yang terlanjur ditinggalkan sebelum perubahan ini tetap di register. Nomor itu bisa di-Void, atau dipakai dokumennya sendiri.
- Bila nomor baru sudah didaftarkan sesudah nomor yang salah (misalnya 261), penghitungnya tidak turun di bawah nomor itu. Nomor 260 lalu menjadi lubang di register.

## 5. Status test

Dijalankan di komputer pemilik (Windows), 2 Januari 2027.

| Pemeriksaan | Hasil |
|---|---|
| `go vet ./...`, `gofmt -l .` | Bersih |
| Test Go `document`, `numbering`, `change`, `server`, `db`, `audit` | Lulus |
| svelte-check | 0 error |
| Vitest | 276 test lulus |
| E2E (Playwright) | Dijalankan bersama pembaruan Bantuan dan tur di hari yang sama, lihat `Help-dan-tur-tiga-jalur.md` |

## 6. Latihan tulis tangan

Tulis ulang syarat `WHERE` di `free_mistyped_number` tanpa melihat berkasnya, lalu hapus satu syarat dan jalankan `TestCorrectSetKeepsRegistered`. Syarat mana yang testnya belum menangkap?
