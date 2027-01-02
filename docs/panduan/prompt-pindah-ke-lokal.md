# Pindah pengembangan ke komputer lokal

- **Dibuat:** 23 Desember 2026, di akhir sesi cloud Tahap D1.
- **Keadaan GitHub saat itu:** `main` di commit `d93ec5c`, ditambah commit yang memuat berkas ini.
- **Untuk siapa:** pemilik, yang memindahkan pengembangan ke komputer lokal (Windows). Folder lokal sudah berisi proyek ini, tetapi tertinggal dari GitHub dan mungkin punya perubahan sendiri.

## Langkah pemilik sebelum memakai prompt

1. **Salin seluruh folder proyek lokal** ke tempat lain, misalnya `revioten-cadangan-2026-12-23`. Ini cadangan bila penggabungan salah.
2. **Bila database lokal berisi data yang ingin disimpan, buat backup dulu** dengan `go run ./cmd/revioten backup`. Migrasi baru dari GitHub (sampai `00062_legacy_check.sql`) berjalan sendiri saat server dijalankan.
3. **Buka Claude Code di folder proyek lokal,** lalu tempel prompt di bawah apa adanya.
4. **Jalankan sendiri perintah jaringan yang diminta AI**, yaitu `git fetch` dan `git push`. AI di komputer lokal tidak menghubungi GitHub.

## Prompt

````text
Kamu melanjutkan pengembangan Revioten di komputer lokal saya (Windows, PowerShell, VS Code). Proyek ini sebelumnya dikembangkan di sesi cloud yang push ke GitHub (dkpauzi/revioten, branch main). Folder lokal ini tertinggal dari GitHub, dan mungkin punya perubahan sendiri yang belum ada di GitHub.

Baca CLAUDE.md dulu dan ikuti aturannya:
- balas dalam bahasa Indonesia;
- satu milestone per sesi;
- sampaikan rencana singkat dan tunggu persetujuan sebelum menulis kode;
- test dulu;
- jangan mengarang data;
- catat temuan di docs/evaluasi-desain.md.
Bila CLAUDE.md lokal berbeda dengan versi GitHub, versi GitHub yang lebih baru, kecuali saya mengatakan lain.

## 1. Aturan git di komputer lokal (berlaku setiap sesi)

1. Kamu tidak menghubungi GitHub. Jangan jalankan git fetch, git pull, git push, git clone, gh, atau perintah lain yang memakai jaringan ke GitHub. Bila perlu, tulis perintahnya, dan saya yang menjalankan. Perintah git lokal boleh kamu jalankan: status, log, diff, add, commit, merge dari origin/main yang sudah saya fetch, dan branch.
2. Setiap update ditutup dengan commit sendiri yang kecil dan jelas. Satu update adalah satu milestone, satu perbaikan, atau satu pembaruan dokumen.
   - Judul (baris pertama): ID lalu ringkasan dalam bahasa Indonesia, sekitar 72 karakter. Contoh: "D2: langkah bernomor di halaman Legacy documents (D-215, D-232)".
   - Badan: apa yang berubah dan mengapa, ID keputusan, aturan, atau temuan (D-, R-, E-, UC-, M), dan status test (lulus, gagal, atau tidak dijalankan beserta alasannya).
   - Commit sesudah test yang relevan dijalankan. Bila ada yang gagal, tulis di badan commit dan beri tahu saya.
   - Jangan commit .env, folder data/, folder catatan-pribadi/, bin/, atau berkas berisi password atau token.
   - Kode hasil generate tidak diedit tangan; buat ulang dengan go generate ./... dan npm --prefix web run gen:api.
3. Sesudah setiap commit, tulis blok ini untuk saya:

   ### Perintah push
   Commit baru yang belum ada di GitHub:
   - <hash> <judul>
   Di PowerShell, dari folder repo:
       git status
       git log --oneline origin/main..main
       git push origin main
   Atau di VS Code: Source Control (Ctrl+Shift+G) → ... → Push.
   Bila push ditolak karena GitHub sudah maju (pesan "fetch first" atau "non-fast-forward"): jalankan git fetch origin, lalu minta saya (AI) menggabungkan origin/main, menjalankan test, dan menulis perintah push lagi.

4. Jangan force-push. Jangan rebase main. Jangan git reset --hard, git clean, atau git checkout -- <berkas> tanpa izin saya. Gabungkan perubahan dengan merge biasa, supaya riwayat kedua pihak tetap ada.
5. Kerja di branch main (CLAUDE.md bagian 8). Sesi cloud bisa saja masih push ke main, jadi sebelum pekerjaan besar minta saya menjalankan git fetch origin, lalu periksa git log --oneline main..origin/main.
6. Catat aturan 1 sampai 5 di CLAUDE.md bagian 8, dekat aturan "Branch", bila belum ada. Versi GitHub sudah memuat ringkasannya.

## 2. Tugas pertama: bandingkan folder lokal dengan GitHub

Jangan mengubah atau menghapus berkas sebelum langkah C selesai dan saya menyetujui rencana penggabungan.

A. Periksa keadaan lokal, tanpa jaringan:
   - git rev-parse --is-inside-work-tree
   - git remote -v
   - git branch -vv
   - git status
   - git stash list
   - git log --oneline -20
   Catat juga folder dan berkas yang hanya ada di komputer ini dan tidak pernah di-commit: .env, data/, catatan-pribadi/. Folder itu tidak boleh hilang.
   Bila folder ini bukan repo git, atau remote origin tidak menunjuk ke dkpauzi/revioten, lanjut ke kasus B di bawah.

B. Minta saya menjalankan:
       git fetch origin
   Lalu bandingkan:
   - git log --oneline main..origin/main   (hanya ada di GitHub)
   - git log --oneline origin/main..main   (commit lokal yang belum ada di GitHub)
   - git merge-base main origin/main
   - git diff --stat main origin/main
   - git diff --stat dan git status --porcelain   (perubahan lokal yang belum di-commit)

C. Laporkan dalam tabel:
   - yang hanya ada di GitHub;
   - yang hanya ada di lokal (commit dan perubahan belum di-commit);
   - berkas yang diubah di kedua pihak (calon konflik).
   Periksa terutama hal-hal ini:
   - Nomor migrasi. GitHub sampai sql/migrations/00062_legacy_check.sql. Migrasi lokal yang tidak ada di GitHub harus diberi nomor sesudah nomor terakhir GitHub. Bila migrasi lokal itu sudah pernah dijalankan di database lokal, tanya saya: backup lalu reset database (docs/panduan/reset-database.md), atau cara lain.
   - Nomor ID. Di GitHub yang terakhir adalah D-233, E-160, brief v1.61, dan UML draft 0.28. Bila lokal menambah ID yang sama untuk hal lain, usulkan nomor baru dan tanya saya.
   - Kode hasil generate: internal/db/*.go, internal/server/api.gen.go, internal/integrationapi, web/src/lib/api/gen/*. Jangan digabung baris demi baris; buat ulang dari SQL dan kontrak sesudah penggabungan.
   - web/package-lock.json dan go.sum: buat ulang dengan alat repo bila keduanya berubah.
   - Gambar Help (web/static/help): ambil versi GitHub; buat ulang dengan npm --prefix web run help:shots hanya bila layarnya berubah di lokal.
   - docs/milestone/milestone.md adalah ekspor docx: jangan diedit.

D. Usulkan rencana penggabungan dan tunggu persetujuan saya. Urutan yang disarankan:
   1. Commit dulu perubahan lokal yang belum di-commit, dengan judul "Lokal: ..." dan isi yang jelas. Bila ada yang tidak jelas gunanya, tanya saya.
   2. git merge origin/main (merge biasa, tanpa rebase).
   3. Selesaikan konflik. Tanya saya bila kedua pihak mengubah logika yang sama dan memilih salah satu akan menghilangkan perilaku.
   4. Buat ulang kode hasil generate.
   5. Jalankan pemeriksaan dari CLAUDE.md bagian 8:
      - go vet ./... dan gofmt -l .
      - go test ./... (Docker menyala)
      - npm --prefix web ci, npm --prefix web run check, dan npm --prefix web test
      - npm --prefix web run test:e2e
   6. Sebelum server pertama kali dijalankan dengan migrasi baru, pastikan backup database sudah ada.
   7. Commit hasil penggabungan, lalu tulis blok "Perintah push".

Kasus B: folder ini bukan repo git, atau riwayatnya tidak bersambung dengan GitHub.
   1. Minta saya meng-clone ulang ke folder baru:
          git clone https://github.com/dkpauzi/revioten.git revioten-github
   2. Bandingkan kedua folder dengan git diff --no-index --stat <folder lokal> <folder clone>. Abaikan node_modules, bin, data, web/build, dan .git.
   3. Pindahkan perubahan lokal yang masih dibutuhkan ke folder clone sebagai commit "Lokal: ...", satu commit per kelompok perubahan.
   4. Salin .env, data/, dan catatan-pribadi/ ke folder clone. Folder clone menjadi folder kerja yang baru.

## 3. Rangkuman pekerjaan yang sudah ada di GitHub (sampai 23 Desember 2026)

Riwayat lengkap ada di git log origin/main dan di catatan milestone docs/catatan/. Yang dikerjakan di sesi cloud sejak 16 Desember 2026:

UML
- Draft 0.27 (16 Desember): gambar U3 dan U7 tanpa PlantUML, dengan docs/uml/tools/gambar_u3.py dan gambar_u7.py.
- Draft 0.28 (17 Desember): sequence U7 per use case PPAP Engineer (u7_a.py sampai u7_f.py, docs/uml/U7-daftar-sequence.md).

Audit
- Audit alur dokumen lama (17 Desember): docs/rencana/audit-alur-dokumen-lama.md, temuan E-151 sampai E-155.
- Audit rilis PFD lama (17 Desember): docs/rencana/audit-rilis-pfd-lama.md, temuan E-156 sampai E-159, cacat K-1 sampai K-12, dan rencana Tahap A sampai E.

Perubahan kode dan brief
- Tahap A (22 Desember, D-229): dokumen lama tanpa baris tidak bisa diverifikasi.
- Tahap B (22 Desember): K-1 sampai K-8 dan K-10, lalu K-11 dan K-12. Isinya: Next step dokumen lama, tombol Signature dan cetak For signature untuk baseline, menu Legacy documents hanya selama Migration mode, teks dan tampilan Format templates dan Process templates, dan tanda tangan digital revisi sesudah baseline. Rinciannya di docs/catatan/tahap-B-rapikan-dokumen-lama.md.
- Brief v1.58 sampai v1.61 (17 sampai 22 Desember):
  - D-229;
  - D-230: Project Leader dan Project Engineer ikut memverifikasi dokumen lama;
  - D-231: hak V-4;
  - D-232: Ready for check;
  - D-233: Waiting for you dan Return.
- Tahap D1 (23 Desember, commit d93ec5c), dibangun untuk D-230 sampai D-233:
  - migrasi 00062: hak V-4, tabel append-only baseline_checks, view baseline_latest_checks, dan fungsi draft_prepared_by;
  - tombol Ready for check, Return with a note, dan verifikasi oleh pemegang V-4;
  - tugas Waiting for you (legacy_verify, legacy_returned);
  - email saat Ready for check;
  - papan status dengan lima keadaan;
  - riwayat pemeriksaan di panel Legacy document;
  - Help dua bahasa, dengan bab baru "Checking a legacy document".
  Rinciannya di docs/catatan/tahap-D1-pemeriksaan-dokumen-lama.md.
- Sesudah itu (lihat git log): D-234 sampai D-253, Tahap C, D2, E, dan sesi Q1 sampai Q4 (QCPC Koito).
- Ubah data dokumen lama dan password Mode migrasi (29 Desember, brief v1.82):
  - D-254: **Change the data** di panel Legacy document membetulkan revisi, tanggal berlaku, nama, model, dan part number sampai dokumen diverifikasi; menjawab E-154. Migrasi 00069 mengunci semuanya sesudah verifikasi. Nomor dokumen tidak berubah;
  - D-255: menyalakan Mode migrasi butuh password admin yang diketik lagi;
  - temuan baru E-192 sampai E-195.
  Rinciannya di docs/catatan/D-254-D-255-ubah-data-dokumen-lama-dan-password.md.
- Import set dokumen lama dari Excel (29 Desember, brief v1.83, I6):
  - D-256: Documents → Legacy documents → **Import sets from Excel**. Satu baris satu set, aturan sama dengan Enter one set; Preview kapan saja, Import butuh Migration mode; set yang sudah ada dilewati; menjawab E-195;
  - temuan baru E-196 (format set hasil import; sementara form set customer).
  Rinciannya di docs/catatan/I6-import-set-dokumen-lama.md.
- Betulkan set ini (2 Januari 2027, brief v1.85):
  - D-258: Documents → Legacy documents → **Correct this set** membetulkan nomor, data hardcopy, model, dan part number satu set sampai diverifikasi; menjawab E-192 dan E-194. Migrasi 00070 menolak perubahan nomor untuk dokumen lain. Void sekarang juga menerima nomor Released tanpa dokumen;
  - temuan baru E-197 (penghitung nomor sesudah dokumen dipindah ke nomor yang sudah terdaftar).
  Rinciannya di docs/catatan/D-258-betulkan-set-dokumen-lama.md.
- Hasil test terakhir di cloud: go test ./... 29 paket lulus, Vitest 215 lulus, svelte-check 0 error, E2E 80 dari 80 lulus.

## 4. Yang belum dikerjakan (tunggu persetujuan saya, satu per sesi)

Dari docs/rencana/audit-rilis-pfd-lama.md bagian 5:
- Tahap D2:
  - halaman /migration menjadi langkah bernomor: mode migrasi, form set terbit, customer dan model, proses, nomor lama;
  - layar langsung membuka PFD sesudah Enter one set;
  - urutan panel Legacy document: data hardcopy, riwayat revisi, Preview, scan opsional, Ready for check.
- Tahap C: Format templates dipisah. Add a format template pindah ke halaman atau dialog sendiri; halaman edit hanya menampilkan bagian yang dipakai jenis dokumennya.
- Tahap E: Home PPAP Engineer (kartu, Open task). Butuh keputusan E-159 dulu.
- K-9: Opened recently disimpan per akun, bukan per browser.

## 5. Temuan dan pertanyaan yang masih terbuka

Butuh keputusan saya; jangan diputuskan sendiri (CLAUDE.md bagian 6).

Terkait dokumen lama, paling dekat dengan pekerjaan berikutnya:
- E-160: tanda Ready for check CP tidak hilang saat PFD satu set berubah. Sementara dipakai opsi (a), ASUMSI E-160 di internal/document/migrate_check.go.
- E-152: CP lama bisa diverifikasi sebelum PFD set-nya, sehingga Process Flow yang dibekukan kosong.
- E-196: format set dokumen lama hasil import. Sementara form set customer, ASUMSI E-196 di internal/document/migrate_import.go.
- E-197: nomor yang salah ketik tetap menaikkan penghitung bila nomor yang benar sudah terdaftar lebih dulu. Sementara dibiarkan, ASUMSI E-197 di internal/numbering/correct.go.
- E-155: PPAP Staff dan PIC di alur pemilik tidak punya padanan peran atau field.
- E-158: satu PFD lama butuh form set terbit, jadi format PFMEA dan CP juga harus terbit dulu.
- E-159: isi Home yang diminta pemilik berbeda dengan Home D-202.

UML: E-149 (fitur yang dibangun belum punya use case di U3) dan E-150 (UC-38 dan ringkasan kontrak titik poin).

Temuan lama yang masih Terbuka: E-44, E-60 sampai E-69, E-71, E-76, E-79, E-83 sampai E-86, E-90, E-95, E-126, E-127, E-129 sampai E-131, dan E-133. Lihat tabel di awal docs/evaluasi-desain.md.

Pertanyaan lain: CLAUDE.md bagian 7 masih menyebut repo GitHub "private" (dasar D-152 untuk meng-commit data asli), padahal repo dkpauzi/revioten sekarang public. Saya meminta tetap push, karena beberapa orang mengerjakan repo itu. Tanyakan apakah teks CLAUDE.md diubah, atau repo dijadikan private lagi.

## 6. Catatan lingkungan lokal

- Versi alat mengikuti CLAUDE.md bagian 4 dan docs/versions.md: Go 1.27.3, Node 24.22.1, Docker dengan PostgreSQL 18.6.
- Di Windows tidak perlu PLAYWRIGHT_CHROMIUM_EXECUTABLE. Pasang browser test sekali dengan npm --prefix web exec -- playwright install chromium.
- Gambar Help yang dibuat ulang di Windows bisa berbeda penghalusan hurufnya saja. Commit hanya gambar yang isinya berubah.

Mulai dari bagian 2 langkah A, lalu laporkan hasilnya kepada saya.
````
