# Versi komponen

Hasil cek ulang M0.1 terhadap R-VER-01 sampai R-VER-05 (D-44), untuk semua item di brief bagian 7.

- **Tanggal dicek:** 27 Oktober 2026, dari container cloud Claude Code. Dicek ulang 28 Oktober 2026 tanpa perubahan.
- **Versi yang dipakai** adalah versi stabil atau LTS terbaru (D-90), dengan masa tunggu untuk dua kasus khusus (D-91, lihat bagian "Aturan yang berlaku"). Sejak brief v1.16, brief bagian 7 hanya menyebut line, dan versi tepatnya hanya ada di file ini.
- **Tanggal rilis** memakai UTC dari sumber yang disebut. Tanggal di brief bisa berbeda satu hari karena zona waktu (WIB = UTC+7).
- Versi dikunci saat paketnya pertama kali dipasang: modul Go di `go.mod` dan `go.sum` (mulai M0.2), paket npm di `package.json` dan `package-lock.json` (mulai M0.4), dan image Docker di `compose.yaml` (M0.1).
- Alat generate Go (oapi-codegen dan sqlc, mulai M0.5) tidak masuk `go.mod`. Versinya dikunci di baris `//go:generate go run <modul>@<versi>` (`internal/server/generate.go` dan `internal/db/generate.go`), dan isi unduhannya diperiksa lewat checksum database Go (sum.golang.org).

## Aturan yang berlaku

| Aturan | Isi | Dasar |
|---|---|---|
| Stabil | Hanya rilis stabil: tanpa alpha, beta, rc, next, canary, atau nightly. Untuk npm berarti dist-tag `latest`. | R-VER-01, D-44 |
| Line yang didukung | Node memakai line LTS, Go salah satu dari dua line terbaru, dan PostgreSQL major terbaru yang sudah GA. | R-VER-02 |
| Peer dependency | Semua peer dependency cocok tanpa `--force` atau `--legacy-peer-deps`. | R-VER-03 |
| Terbaru | Pakai versi stabil atau LTS terbaru, termasuk patch terbaru. | R-VER-05, E-13 |
| Masa tunggu 14 hari | Major baru biasanya dipakai setelah ada patch. Dua kasus khusus mendapat masa tunggu: (1) line yang baru punya satu rilis boleh dipakai bila tidak ada line lain yang memenuhi peer dependency, dan rilisnya sudah berumur minimal 14 hari; pengecualiannya dicatat di tabel ini, dan begitu patch keluar, pindah ke patch terbaru. (2) Paket 0.x memakai versi terbaru yang sudah berumur minimal 14 hari saat pertama kali dipasang. | R-VER-04, E-14 |
| Kapan dikunci | Versi dikunci saat paketnya pertama kali dipasang, dan dicek ulang di milestone itu. | E-13 |
| Dependensi tidak langsung | Modul yang ditarik oleh paket lain (tanda `// indirect` di `go.mod`) mengikuti pilihan Go (minimal version selection) dan tidak dikunci satu per satu. Contoh: testcontainers-go menarik golang.org/x/crypto v0.54.0. Di M0.5, goose v3.29.0 menaikkannya ke v0.58.0, versi yang memang dipilih untuk argon2id di M1.1. | Catatan M0.3, M0.5 |

## Sumber dan cara mengecek

| Sumber | Perintah atau alamat | Bisa dibuka dari cloud? |
|---|---|---|
| Modul Go | `go list -m -versions <modul>`, lalu `go list -m -json <modul>@<versi>` (field `Time`) lewat proxy.golang.org | Ya |
| Toolchain Go | `go list -m -versions golang.org/toolchain` | Ya |
| Halaman rilis Go | https://go.dev/doc/devel/release | Tidak (ditolak proxy) |
| Paket npm | `npm view <paket> dist-tags time --json`, `npm view <paket>@<versi> peerDependencies engines` | Ya |
| Node.js | https://nodejs.org/dist/index.json (kolom `lts`) | Ya |
| PostgreSQL | Tag git `REL_18_6` di github.com/postgres/postgres (tanggal commit "Stamp 18.6"), tag image di Docker Hub | Ya |
| Halaman rilis PostgreSQL | https://www.postgresql.org/support/versioning/ | Tidak (ditolak proxy) |
| PlantUML, C4-PlantUML, ClamAV, OpenAPI | `git ls-remote --tags` ke repo GitHub resmi, lalu tanggal tag | Ya |

Halaman rilis resmi go.dev dan postgresql.org belum dicek. Silakan buka dari komputer Anda bila ingin memastikan tanggal pengumuman resminya.

## Runtime dan database

| Komponen | Versi yang dipakai | Tanggal rilis | Dicek | Sumber | Catatan |
|---|---|---|---|---|---|
| Go | 1.27.3 | 2026-10-19 | 2026-10-27 | proxy.golang.org, `golang.org/toolchain` | Terbaru. Line yang didukung: 1.27 dan 1.26 (terbaru 1.26.10), jadi memenuhi R-VER-02. Belum ada 1.28 (rc pun belum). Build `windows-amd64` tersedia. Dikunci di `go.mod` (`go 1.27.3`) sejak M0.2, setelah dicek ulang 28 Oktober 2026. |
| PostgreSQL | 18.6 | 2026-08-11 | 2026-10-27 | Tag `REL_18_6` (commit "Stamp 18.6"), Docker Hub `postgres:18.6` | Terbaru di line 18. PostgreSQL 19 masih RC 1 (tag `REL_19_RC1`, 2026-10-12; image `19rc1`), jadi tidak dipakai (R-VER-01, R-VER-02). Brief v1.15 menulis 2026-10-15 dari halaman rilis; halaman postgresql.org tidak bisa dibuka dari cloud, jadi belum diverifikasi apakah 15 Oktober adalah tanggal pengumuman resminya (E-53). |
| Image Docker PostgreSQL | `postgres:18.6` | Tag diperbarui 2026-10-21 | 2026-10-27 | Docker Hub | Digest saat dicek: `sha256:edb0c08dc33befd0262ab3b5cf1c4f3f8cfd8b09e88c05b45adee29d6761ddb6`, sama dengan `18.6-trixie` (basis Debian 13). Tag bisa dibangun ulang untuk patch OS, digest tidak. |
| Node.js | 24.22.1 LTS (Krypton) | 2026-10-20 | 2026-10-27 | nodejs.org/dist/index.json | Terbaru di line 24 LTS. Node 26 (terbaru 26.12.1) masih Current, belum LTS. Cek lagi di M0.4. Memenuhi syarat SvelteKit 3 (Node 22.17 atau lebih baru). |
| npm | 11.19.1 | Ikut Node 24.22.1 | 2026-10-27 | `npm -v` setelah memasang Node 24.22.1 | Tidak dipasang terpisah. Versinya mengikuti Node. |

## Backend Go

| Komponen | Versi yang dipakai | Tanggal rilis | Dicek | Sumber | Catatan |
|---|---|---|---|---|---|
| pgx | v5.11.0 | 2026-09-07 | 2026-10-28 | proxy.golang.org | Terbaru. Dikunci di `go.mod` sejak M0.3. |
| sqlc | v1.31.1 | 2026-04-22 | 2026-10-28 | proxy.golang.org | Terbaru. Dipakai sejak M0.5 lewat `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1` (tidak masuk `go.mod`). Di Linux dengan cgo, parser SQL memakai pg_query_go (C). Di Windows, atau bila cgo mati, sqlc memakai parser WebAssembly (wasilibs/go-pgquery), jadi tidak butuh compiler C. Pertama kali dijalankan butuh waktu kompilasi (sekitar 30 detik sampai 1 menit), lalu tersimpan di cache. |
| goose | v3.29.0 | 2026-10-11 | 2026-10-28 | proxy.golang.org | Terbaru. Dipakai sebagai library sejak M0.5 (Provider API, migrasi di-embed). Dikunci di `go.mod`. Menaikkan beberapa modul tidak langsung lewat MVS, antara lain golang.org/x/crypto ke v0.58.0 dan go.opentelemetry.io/otel ke v1.47.0. |
| River | v0.49.0 | 2026-10-05 | 2026-10-28 | proxy.golang.org | Paket 0.x, ikut masa tunggu 14 hari (E-14). v0.50.0 (rilis 2026-10-27) baru memenuhi syarat mulai 2026-11-10. River merilis minor tanpa patch (v0.45.0 sampai v0.50.0 semuanya .0). Versinya dikunci saat pertama kali dipakai. |
| excelize | v2.11.1 | 2026-11-02 | 2026-11-14 | proxy.golang.org | Terbaru, dipasang di Tahap 6 (M6.2). Line v2.11 sudah punya dua rilis, jadi masa tunggu E-14 tidak berlaku. Sebelumnya dicatat v2.11.0 (2026-07-06), belum pernah dipasang. |
| rsc.io/qr | v0.2.0 | 2018-06-05 | 2026-11-14 | proxy.golang.org | Terbaru. Paket 0.x, lolos masa tunggu 14 hari (E-14). Dipakai sejak M6.5 untuk QR di cetakan (saklar bawaannya mati, D-62). |
| testcontainers-go | v0.44.0 | 2026-08-07 | 2026-10-28 | proxy.golang.org | Terbaru. Paket 0.x, lolos masa tunggu 14 hari (E-14). Dikunci di `go.mod` sejak M0.3, bersama modul `modules/postgres` v0.44.0 (rilis yang sama). Saat test berjalan, ia memakai image `testcontainers/ryuk:0.14.0` (bawaan v0.44.0) untuk membuang container test, dan image `postgres:18.6` yang sama dengan `compose.yaml`. |
| golang.org/x/crypto (argon2id) | v0.58.0 | 2026-10-09 | 2026-10-28 | proxy.golang.org | Terbaru. Dipakai langsung sejak M1.1 (paket `argon2`). Modul golang.org/x memakai nomor 0.x; v0.58.0 sudah berumur 19 hari, jadi lolos masa tunggu E-14. |
| filippo.io/age | v1.3.2 | 2026-08-29 | 2026-10-30 | proxy.golang.org | Terbaru di line v1 (rilis sebelumnya v1.3.1, v1.3.0, v1.2.1). Dipakai sejak M1.7 untuk mengenkripsi backup dengan passphrase (scrypt). File hasilnya juga bisa dibuka dengan alat `age` resmi tanpa aplikasi ini. Menarik filippo.io/hpke v0.4.0 sebagai dependensi tidak langsung. |
| golang.org/x/term | v0.47.0 | 2026-10-09 | 2026-10-28 | proxy.golang.org | Terbaru. Dipakai sejak M1.1 untuk membaca password admin dari terminal tanpa menampilkannya (`revioten create-admin`). Paket 0.x, berumur 19 hari, lolos E-14. |
| go.yaml.in/yaml/v3 | v3.0.5 | 2026-07-26 | 2026-10-28 | proxy.golang.org | Terbaru. Hanya dipakai test (`TestPublicRoutesMatchContract` membaca `api/openapi.yaml`). Sebelumnya sudah ada di `go.mod` sebagai dependensi tidak langsung. |
| oapi-codegen | v2.8.1 | 2026-10-24 | 2026-10-28 | proxy.golang.org | Dipakai sejak M0.5 lewat `go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.1` (tidak masuk `go.mod`), dengan `std-http-server` dan `strict-server`. Line v2.8 punya dua rilis (v2.8.0 dan v2.8.1), jadi tidak termasuk kasus E-14. README v2.8.1 masih menyebut dukungan OpenAPI 3.1 sebagai "initial", jadi kontrak tetap 3.0.4 (D-38). |
| oapi-codegen runtime (`github.com/oapi-codegen/runtime`) | v1.8.0 | 2026-10-23 | 2026-10-28 | proxy.golang.org | Terbaru di line v1 (R-VER-04 menghitung line per major). Dipakai kode hasil generate untuk membaca body JSON. Dikunci di `go.mod` sejak M0.5. |

## Frontend (dipakai mulai M0.4)

Semua versi di bawah adalah dist-tag `latest`, kecuali TypeScript (lihat catatannya).

Sejak M0.4, paket yang dipakai ditulis dengan versi tepat di `web/package.json` (tanpa `^`) dan dikunci di `web/package-lock.json`. `web/.npmrc` berisi `engine-strict=true`, dan `engines` di `web/package.json` meminta Node 24 (>=24.22.1 <25). Dicek ulang 28 Oktober 2026 tanpa perubahan.

Hasil `npm audit` (28 Oktober 2026, M0.4): 4 temuan tingkat rendah, semuanya berasal dari satu paket tidak langsung, `deepmerge` (GHSA-gcqx-w48m-w2h4, prototype poisoning di `mergeObject`). Paket ini ditarik `@sveltejs/vite-plugin-svelte` dan hanya dipakai saat build, tidak ikut ke browser. Saran `npm audit fix --force` (menurunkan SvelteKit ke 0.0.30) tidak diikuti. Dicek ulang setiap kali paket frontend diperbarui.

Hasil `npm audit` setelah M0.5: 8 temuan (4 rendah, 4 tinggi). Yang rendah masih `deepmerge` di atas. Yang tinggi berasal dari `js-yaml` 4.2.0 (GHSA-52cp-r559-cp3m, GHSA-5p4m-2wfm-xmqj, GHSA-2883-xcg3-v3hh: YAML jahat bisa membuat CPU bekerja kuadratik). Versi itu dikunci tepat oleh `@hey-api/json-schema-ref-parser` 1.4.4, bagian dari `@hey-api/openapi-ts` 0.99.0. Paket ini hanya dipakai saat generate, untuk membaca kontrak kita sendiri (`api/openapi.yaml`), dan tidak ikut ke browser, jadi risikonya rendah. Saran `npm audit fix --force` (menurunkan ke 0.97.0) tidak diikuti.

| Komponen | Versi yang dipakai | Tanggal rilis | Dicek | Sumber | Catatan |
|---|---|---|---|---|---|
| Svelte | 5.57.3 | 2026-10-26 | 2026-10-28 | npm | Diperbarui dari 5.57.2 (E-13). Memenuhi peer SvelteKit 3.1.0 (^5.57.1). |
| SvelteKit (`@sveltejs/kit`) | 3.1.0 | 2026-10-14 | 2026-10-27 | npm | Terbaru. Peer: vite ^8.0.12, svelte ^5.57.1, typescript ^6.0.0, vite-plugin-svelte ^7.0.0. Engines: Node >=22.17. Semua cocok (R-VER-03). |
| `@sveltejs/adapter-static` | 4.0.0 | 2026-10-01 | 2026-10-28 | npm | **Masih satu-satunya rilis di line 4** (watch item R-VER-04). Peer `@sveltejs/kit ^3.0.0-next.0` cocok dengan 3.1.0. **Pengecualian E-14:** line ini satu-satunya yang mendukung SvelteKit 3, dan rilisnya sudah lebih dari 14 hari, jadi boleh dipakai di M0.4. Pindah ke patch 4.0.x begitu tersedia. |
| Vite | 8.3.5 | 2026-10-21 | 2026-10-27 | npm | Terbaru. Engines: Node ^20.19 atau >=22.12. |
| `@sveltejs/vite-plugin-svelte` | 7.3.1 | 2026-09-23 | 2026-10-27 | npm | Terbaru. Peer: vite ^8, svelte ^5.46.4. Cocok. |
| TypeScript | 6.0.3 | 2026-04-16 | 2026-10-27 | npm | Versi terbaru di line 6. dist-tag `latest` sudah 7.0.2, tapi SvelteKit 3.1.0 (^6.0.0) dan svelte-check 4.7.7 (^5 atau ^6) belum menerima 7 (R-VER-03). |
| svelte-check | 4.7.7 | 2026-10-16 | 2026-10-27 | npm | Terbaru. Peer typescript ^5.0.0 atau ^6.0.0. |
| Vitest | 5.0.5 | 2026-10-15 | 2026-10-27 | npm | Terbaru. Peer vite ^8 cocok. Engines: Node ^22.12, ^24, atau >=26. |
| Playwright (`@playwright/test`) | 1.64.1 | 2026-10-14 | 2026-10-28 | npm | Terbaru. Dipasang sejak M0.5 untuk test E2E. Butuh Chromium revisi 1248 (Chrome for Testing 156.0.8078.4): di komputer pemilik pasang sekali dengan `npm --prefix web exec -- playwright install chromium` (perintah yang sama dengan CLAUDE.md, E-55). Container cloud hanya punya Chromium revisi 1243 di `/opt/pw-browsers`, jadi di cloud test memakai variabel `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/opt/pw-browsers/chromium`. |
| `@types/node` | 24.19.2 | 2026-10-09 | 2026-10-28 | npm | Dipasang sejak M0.5 supaya file Node (konfigurasi Playwright, `web/e2e/server.mjs`) lolos svelte-check. Mengikuti line Node yang dipakai (24), bukan dist-tag `latest` (26.6.5, untuk Node 26). Tidak punya peer dependency. |
| `@fontsource-variable/geist` | 5.3.0 | 2026-07-19 | 2026-11-08 | npm | Terbaru. Huruf Geist (variable) untuk design system D-127, dibundel ke aplikasi sehingga tidak diambil dari internet. Lisensi OFL-1.1. Tanpa peer dependency. Line 5 punya beberapa rilis dan rilis ini lebih dari 14 hari (E-14). |
| `@fontsource-variable/geist-mono` | 5.3.0 | 2026-07-19 | 2026-11-08 | npm | Terbaru. Huruf Geist Mono untuk nomor, kode, dan nilai yang perlu rata (D-127). Lisensi OFL-1.1. Tanpa peer dependency. |
| tabulator-tables | 6.7.1 | 2026-10-22 | 2026-11-12 | npm | Terbaru. Dipasang di M4.2 untuk tabel workbook. Lisensi MIT. Tanpa peer dependency. |
| `@types/tabulator-tables` | 6.3.6 | 2026-07-12 | 2026-11-12 | npm | Terbaru. Tipe TypeScript untuk Tabulator (pustakanya tidak membawa tipe sendiri). Lisensi MIT. |
| `@xyflow/svelte` | 1.7.1 | 2026-11-02 | 2026-11-14 | npm | Terbaru (dist-tag `latest`; `next` 2.0.0-next.7 tidak dipakai, R-VER-01). Dipasang di M4.10 untuk diagram PFD. Peer `svelte ^5.25.0` cocok dengan 5.57.3. Line 1.x sudah punya banyak rilis, jadi tanpa masa tunggu. Lisensi MIT. **Dilepas 24 Desember 2026 (D-242):** diagram PFD di layar memakai SVG dari server. |
| elkjs | 0.12.1 | 2026-10-28 | 2026-11-14 | npm | Terbaru. Paket 0.x, jadi ikut masa tunggu 14 hari (E-14): lewat pada 11 November 2026. Penata letak diagram PFD (M4.10). Tanpa peer dependency. Lisensi EPL-2.0 OR GPL-3.0-or-later (dicek di `package.json` paketnya). Dimuat hanya saat diagram dibuka. **Dilepas 24 Desember 2026 (D-242):** diagram PFD di layar memakai SVG dari server. |
| `@xyflow/svelte` (Svelte Flow) | 1.7.0 | 2026-09-24 | 2026-10-27 | npm | Terbaru. Peer svelte ^5.25.0. Dipakai di M4.10 (opsional). |
| elkjs | 0.12.0 | 2026-07-17 | 2026-10-27 | npm | Terbaru. |
| openapi-typescript | 7.13.0 | 2026-02-11 | 2026-10-28 | npm | Tidak dipakai. Uji M0.5: `npm install` gagal dengan ERESOLVE karena peer `typescript ^5.x` bentrok dengan TypeScript 6.0.3 (R-VER-03). Lihat Q-47 di `docs/evaluasi-desain.md`. |
| openapi-fetch | 0.17.0 | 2026-02-11 | 2026-10-27 | npm | Tidak dipakai (pasangan openapi-typescript). |
| `sv` (Svelte CLI) | 1.1.1 (alat bantu) | 2026-10-06 | 2026-10-28 | npm, tag GitHub sveltejs/cli | Tidak dipasang di proyek. Dipakai sekali di luar repo (`npx sv@1.1.1 create --template minimal --types ts`) sebagai acuan struktur proyek SvelteKit 3 di M0.4. Add-on Vitest dari `sv` 1.1.1 masih memasang Vitest 4, jadi proyek ini memasang Vitest 5.0.5 sendiri. |
| `@hey-api/openapi-ts` | 0.99.0 | 2026-06-22 | 2026-10-28 | npm | Dipakai sejak M0.5 untuk tipe TypeScript dari kontrak (Q-47, dipakai sementara sampai pemilik memutuskan). Hanya plugin `@hey-api/typescript`. Peer typescript >=5.5.3 atau >=6.0.0, cocok dengan 6.0.3. Engines Node >=22.18. Paket 0.x, lolos masa tunggu 14 hari (E-14). README-nya meminta versi dikunci tepat, karena setiap minor 0.x bisa membawa perubahan yang tidak kompatibel. Membaca `tsconfig.json`, jadi `svelte-kit sync` harus jalan lebih dulu (sudah ada di skrip `gen:api`). |

## Data pendukung

| Data | Versi | Dicek | Sumber | Catatan |
|---|---|---|---|---|
| Daftar password umum (`internal/auth/common_passwords.txt`) | SecLists commit 758fecf (2026-10-27), file `Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt` | 2026-10-28 | github.com/danielmiessler/SecLists (lisensi MIT) | Disaring ke panjang 15 sampai 128 karakter, huruf kecil, tanpa duplikat: 329 entri. Lihat E-23. |
| Standar keamanan untuk E-08 | OWASP Cheat Sheet Series commit 9d41c05 (2026-10-26); OWASP ASVS 5.0 commit 9ccce0e (folder `5.0/en`); NIST SP 800-63B-4 commit 4f2487b (2025-08-26) | 2026-10-28 | Repo GitHub OWASP/CheatSheetSeries, OWASP/ASVS, usnistgov/800-63-4 | Situs owasp.org dan pages.nist.gov tidak dibuka; teks dibaca dari sumber resmi di GitHub. |

## Alat desain dan pendukung

| Komponen | Versi yang dipakai | Tanggal rilis | Dicek | Sumber | Catatan |
|---|---|---|---|---|---|
| PlantUML | v1.2026.9 | 2026-10-17 | 2026-10-27 | Tag GitHub plantuml/plantuml | Terbaru. |
| C4-PlantUML | v2.14.0 | 2026-08-26 | 2026-10-27 | Tag GitHub plantuml-stdlib/C4-PlantUML | Terbaru. Sudah disalin ke `docs/uml/lib/`. |
| Caddy | v2.11.7 | 2026-10-03 | 2026-10-27 | proxy.golang.org | Terbaru. Dipakai di M8.3. |
| Gotenberg (PDF opsi A) | v8.39.0 | 2026-10-26 | 2026-10-28 | proxy.golang.org | Diperbarui dari v8.38.1 (E-13). Hanya dipakai bila uji S5 memilihnya. Dicek ulang saat S5. |
| ClamAV | 1.5.4 | 2026-08-06 | 2026-10-27 | Tag GitHub Cisco-Talos/clamav (`clamav-1.5.4`) | Terbaru. Dipakai di M8.2. |
| Image Docker untuk deploy (M8.3) | `golang:1.27.3-bookworm`, `node:24.22.1-bookworm-slim`, `debian:bookworm-slim`, `caddy:2.11.7`, `clamav/clamav:1.5.4` | | 2026-11-15 | `docker manifest inspect` terhadap Docker Hub | Semua tag ada. Tag bisa dibangun ulang untuk patch OS; digest belum dicatat. `debian:bookworm-slim` tanpa nomor rilis titik. |
| Spesifikasi OpenAPI | 3.0.4 | 2024-10-24 | 2026-10-27 | Tag GitHub OAI/OpenAPI-Specification | Versi spesifikasi terbaru 3.2.1 (2026-09-10). Tetap 3.0.4 (D-38). |

## Alat di komputer pengembang (tidak ada di brief bagian 7)

Dicatat sebagai info, bukan keputusan.

| Komponen | Versi | Dicek | Sumber | Catatan |
|---|---|---|---|---|
| Docker Engine (cloud) | 29.9.2 | 2026-10-27 | `docker --version` di container cloud | Versi yang dipakai untuk bukti M0.1 di cloud. |
| Docker Compose (cloud) | v5.6.1 | 2026-10-27 | `docker compose version` di container cloud | Sama. |
| Git (cloud) | 2.43.0 | 2026-10-27 | `git --version` | Bawaan Ubuntu 24.04. |
| Git for Windows | v2.56.0.windows.4 | 2026-10-27 | Tag GitHub git-for-windows/git (2026-10-26) | Rilis terbaru saat dicek, untuk komputer pemilik. |
| Docker Desktop untuk Windows | belum dicek | | docs.docker.com ditolak proxy | Pemilik memasang versi stabil terbaru, lalu menulis versinya di sini. |
