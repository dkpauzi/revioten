"""Menggambar sequence diagram U7 sebagai SVG dan PNG, tanpa PlantUML atau Mermaid.

Isi setiap diagram ditulis sebagai daftar langkah, diambil dari kode (D-80: UML
mengikuti kode), dengan rujukan aturan brief. Pesan menyebut endpoint (kontrak
U10) dan tabel (ERD U8), bukan nama fungsi Go, karena tim IT membangun versinya
sendiri (R-UML-02). Mesinnya di sequence_dasar.py.

- File ini: enam diagram alur utama (U7-1 sampai U7-6).
- u7_a.py sampai u7_f.py: satu diagram per use case yang dikerjakan peran
  PPAP Engineer (D-199), dikelompokkan seperti U3 (A sampai F).

Jalankan dari root repo:

    python docs/uml/tools/gambar_u7.py              # semua diagram
    python docs/uml/tools/gambar_u7.py U7-UC03      # hanya yang namanya diawali U7-UC03
    python docs/uml/tools/gambar_u7.py --tanpa-png  # SVG saja

Hasilnya di docs/uml/gambar/U7-*.svg dan .png.
"""

import importlib
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from sequence_dasar import (  # noqa: E402
    BROWSER,
    DB,
    SERVER,
    VERSI,
    FOLDER,
    Peserta,
    akhir,
    balas,
    catatan,
    gambar_sequence,
    ke_png,
    lain,
    mulai,
    p,
    pesan,
    sendiri,
)

KELOMPOK = ["u7_a", "u7_b", "u7_c", "u7_d", "u7_e", "u7_f"]

def u7_1():
    peserta = [Peserta("pen", "Penyusun", "pemegang E-1", True), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("pen", "web", "Numbers: pilih customer, jenis dokumen,\nrevisi awal; tekan Register"),
        sendiri("web", "buat Idempotency-Key baru (UUID)\nuntuk pendaftaran ini"),
        pesan("web", "api", "`POST /api/v1/document-numbers\n`Idempotency-Key: <uuid>", mulai=True),
        sendiri("api", "sesi dari cookie; periksa izin E-1 untuk\ncustomer ini (R-SEC-09); gagal: 403"),
        pesan("api", "db", "baca pengaturan nomor (pola, digit revisi);\ncek customer aktif, jenis dokumen, revisi, kunci"),
        balas("db", "api", "pengaturan; isian salah: 422", selesai=False),
        sendiri("api", "hash permintaan = SHA-256 dari\ncustomer, jenis, dan revisi awal"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris customer (SELECT ... FOR SHARE),\nbaca kode customer yang berlaku (R-POR-01)"),
        balas("db", "api", "kode customer; customer nonaktif ditolak", selesai=False),
        catatan("Kunci customer selalu langkah pertama,\nsupaya tidak deadlock dengan ganti kode\ncustomer (ASUMSI E-69).", "db"),
        pesan("api", "db", "INSERT number_batches (akun, kunci, hash)\nON CONFLICT (akun, kunci) DO NOTHING"),
        catatan("Permintaan kembar dengan kunci yang sama\nmenunggu di sini sampai yang pertama\nCOMMIT, lalu tidak mendapat baris.", "db"),
        mulai("alt", "baris batch tersimpan: kunci baru", "api", "db"),
        pesan("api", "db", "naikkan penghitung: INSERT number_counters\nON CONFLICT DO UPDATE SET last_value = last_value + 1"),
        balas("db", "api", "urutan berikutnya", selesai=False),
        catatan(
            "Baris penghitung terkunci sampai COMMIT, jadi pendaftaran\nlain untuk customer dan jenis yang sama menunggu: tidak ada\nnomor ganda. ROLLBACK mengembalikan penghitung: tidak ada\nlubang. Bukan sequence PostgreSQL (R-NUM-03).",
            "api",
            "db",
        ),
        sendiri("api", "bentuk nomor dari pola: awalan, kode\ncustomer, urutan (misalnya SC-KT-001);\nurutan sudah penuh: 409"),
        pesan("api", "db", "INSERT document_numbers (nomor sebagai teks,\nstatus Reserved, R-NUM-02); nomor kembar: 409"),
        pesan("api", "db", "catat audit log: kunci rantai, hash entri\nsebelumnya, INSERT audit_log (R-SEC-03)"),
        pesan("api", "db", "COMMIT"),
        lain("tidak ada baris: kunci sudah dipakai akun ini"),
        pesan("api", "db", "ROLLBACK (tidak ada yang berubah)"),
        akhir(),
        akhir(),
        mulai("alt", "kunci baru", "web", "api"),
        balas("api", "web", "201 Created: nomor baru (Reserved)", selesai=False),
        lain("kunci lama, hash sama (kirim ulang)"),
        balas("api", "web", "200 OK: nomor yang sama seperti dulu", selesai=False),
        lain("kunci lama, hash berbeda"),
        balas("api", "web", "422: kunci dipakai untuk permintaan lain"),
        akhir(),
        balas("web", "pen", "tampilkan nomor di register", selesai=False),
        catatan(
            "Daftar sebagai set (UC-11, POST /api/v1/document-numbers/sets) memakai alur\nyang sama: PFD, PFMEA, dan CP mendapat satu nomor berjalan, dan nomor yang\ndilewati dicatat Skipped (R-NUM-05). Kunci idempoten berlaku per akun (ASUMSI E-63).",
            "pen",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-1-alokasi-nomor",
        "U7-1 · Alokasi nomor dokumen",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-10, UC-11 · R-NUM-01 sampai R-NUM-05, R-POR-01, R-SEC-03, R-API-13",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/register.go, sql/queries (number_counters, number_batches), web/src/lib/api/client.ts (Idempotency-Key)",
    )


def u7_2():
    peserta = [
        Peserta("ppap", "PPAP Engineer", "pemegang E-6", True),
        Peserta("verif", "Verifikator", "pemegang V-1", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "web", "Process templates: pilih versi terbit;\nPropagate version N, lalu Preview"),
        pesan("web", "api", "`GET /api/v1/process-template-versions/{id}/propagation", mulai=True),
        sendiri("api", "periksa izin E-6"),
        pesan("api", "db", "baca versi (harus terbit) dan dokumen\nyang tertaut ke process template itu"),
        balas("db", "api", "versi dan dokumen tertaut", selesai=False),
        mulai("loop", "setiap dokumen tertaut", "api", "api"),
        sendiri("api", "rencanakan isi baru: baris ditambah, diubah,\ndihapus, dan konflik dengan perbedaan lokal"),
        akhir(),
        catatan("Dilewati: Detached, Pinned (kecuali\ncakupan all), tidak ada perubahan, atau\nsudah ada usulan yang sama (R-TPL-08).", "api"),
        balas("api", "web", "pratinjau dampak per dokumen"),
        pesan("ppap", "web", "pilih cakupan (following atau all), konflik\n(keep atau overwrite), alasan; Propagate"),
        catatan("Cakupan all wajib nomor revisi SQAM\ndan tanggal berlaku (R-TPL-09).", "ppap"),
        pesan("web", "api", "`POST /api/v1/process-template-versions/{id}/propagation", mulai=True),
        sendiri("api", "periksa izin E-6 dan isian"),
        mulai("critical", "satu transaksi", "api", "db"),
        sendiri("api", "ulangi pratinjau, kelompokkan\ndokumen per customer"),
        mulai("loop", "setiap customer", "api", "db"),
        pesan("api", "db", "INSERT changes (mekanisme template, Submitted)\ndan change_documents per dokumen terdampak"),
        pesan("api", "db", "audit change.created"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "satu perubahan per customer, menunggu verifikasi"),
        catatan("Belum ada dokumen yang berubah: hasil propagasi\nadalah perubahan, bukan edit langsung (R-TPL-06).", "ppap", "web"),
        pesan("verif", "web", "Changes: buka CHG-nnnn; tulis catatan;\nAccept atau Reject"),
        pesan("web", "api", "`POST /api/v1/changes/{id}/verification", mulai=True),
        sendiri(
            "api",
            "izin V-1 untuk customer; catatan wajib;\nbukan pemohon (R-SEC-11); memegang jabatan\nPE atau PL Project Group customer, atau\nAPQP/PPAP Controller (D-51, D-54)",
        ),
        mulai("critical", "satu transaksi", "api", "db"),
        mulai("alt", "Accept", "api", "db"),
        pesan("api", "db", "UPDATE changes: Accepted, verifikator, catatan"),
        mulai("loop", "setiap dokumen terdampak, urut ID", "api", "db"),
        pesan("api", "db", "kunci dokumen; ambil draft terbuka, atau buat\nrevisi berikutnya sebagai draft (R-CHG-03)"),
        sendiri("api", "terapkan isi template ke draft\n(keep atau overwrite)"),
        pesan("api", "db", "simpan baris draft dan hasil per dokumen; audit\nchange.template_applied, document.draft_opened"),
        akhir(),
        pesan("api", "db", "audit change.accepted"),
        lain("Reject"),
        pesan("api", "db", "UPDATE changes: Rejected; audit change.rejected"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "200: status perubahan dan draft yang dibuka"),
        catatan(
            "Revisi terbit tidak pernah ditulis ulang; isi baru hanya masuk ke draft (R-TPL-07).\nDraft lalu dicetak, ditandatangani, dan dirilis seperti biasa (U7-3).",
            "verif",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-2-propagasi-template",
        "U7-2 · Propagasi versi process template",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-23, UC-41, UC-43 · R-TPL-06 sampai R-TPL-09, R-CHG-03, D-51",
        peserta,
        langkah,
        "Sumber kode: internal/change/propagation.go (pratinjau dan propagasi), internal/change/verify.go (verifikasi dan draft), internal/document (rencana dan terapkan template)",
    )


def u7_3():
    peserta = [
        Peserta("pen", "Penyusun", "pemegang E-5", True),
        Peserta("dok", "Dokumen kontrol", "pemegang E-7", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("file", "Penyimpanan berkas", "folder ATTACHMENT_DIR\ndan ClamAV"),
    ]
    langkah = [
        pesan("pen", "web", "dokumen draft: Print; revisi draft,\ntujuan For signature, PDF"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/print\n`{revision, purpose: signature, format: pdf}", mulai=True),
        pesan("api", "db", "baca dokumen, info revisi, dan tanda tangan\ndigital revisi itu"),
        balas("db", "api", "revisi draft", selesai=False),
        sendiri("api", "izin menurut tujuan: For signature = E-5;\ndraft hanya Draft atau For signature (R-PRT-04)"),
        pesan("api", "db", "snapshot isi draft saat ini"),
        balas("db", "api", "snapshot dan SHA-256-nya", selesai=False),
        sendiri("api", "snapshot wajib punya rute approval,\nkalau tidak ditolak (R-APR-09, D-116)"),
        mulai("opt", "QR menyala (D-62, bawaannya mati)", "api", "api"),
        sendiri("api", "gambar QR berisi <alamat web>/verify?id=<revisi>"),
        akhir(),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "isi tanggal rilis = hari ini, WIB (D-59)"),
        pesan("api", "db", "INSERT print log (tujuan, SHA-256);\naudit document.printed; COMMIT"),
        akhir(),
        sendiri("api", "bangun cetakan: cover, kepala form, kotak tanda\ntangan dari rute; PDF lewat Chrome/Edge (R-PRT-01)"),
        balas("api", "web", "200: berkas PDF"),
        balas("web", "pen", "unduh, lalu cetak di kertas", selesai=False),
        catatan(
            "Di luar sistem: approver menandatangani cetakan basah,\nberurutan sesuai rute (D-49). Kertas bertanda tangan\ndiserahkan ke dokumen kontrol dan discan.",
            "pen",
            "dok",
        ),
        pesan("dok", "web", "Revisions: Upload the signed scan\n(PDF, PNG, atau JPEG)"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/scan (multipart)", mulai=True),
        sendiri("api", "izin E-7; dokumen harus draft;\njenis berkas diperiksa"),
        pesan("api", "file", "simpan berkas (paling besar 30 MB,\nASUMSI E-109) dan pindai antivirus", mulai=True),
        balas("file", "api", "SHA-256 berkas; terinfeksi atau\npemindai tidak tersedia: ditolak"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; simpan scan di draft terbuka;\naudit document.scan_uploaded; COMMIT"),
        akhir(),
        balas("api", "web", "201: scan tersimpan"),
        pesan("dok", "web", "Record release of revision N"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/release", mulai=True),
        sendiri("api", "periksa izin E-7"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; status harus draft; bukan baseline\nmigrasi yang belum diverifikasi"),
        sendiri("api", "pencatat bukan penyusun draft (R-SEC-11)"),
        pesan("api", "db", "baca draft terbuka; bentuk snapshot\ndan SHA-256-nya"),
        mulai("alt", "tanda tangan digital lengkap (D-198)", "api", "db"),
        sendiri("api", "SHA-256 isi yang ditandatangani\nharus sama dengan snapshot"),
        lain("tanda tangan basah"),
        sendiri("api", "scan wajib ada; kalau tidak:\n\"Upload the signed scan\""),
        akhir(),
        pesan("api", "db", "revisi menjadi Released (snapshot, SHA-256,\npencatat); dokumen Released; audit\ndocument.released; COMMIT"),
        akhir(),
        catatan("Revisi terbit tidak bisa diubah: trigger\nmenolak UPDATE (R-REV-02).", "db"),
        balas("api", "web", "200: revisi N terbit"),
    ]
    return gambar_sequence(
        "U7-3-cetak-rilis",
        "U7-3 · Cetak untuk tanda tangan, unggah scan, dan catat rilis",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-50, UC-52, UC-54 · R-REV-02, R-REV-06, R-APR-09, R-PRT-01, R-PRT-04, R-SEC-11, D-59",
        peserta,
        langkah,
        "Sumber kode: internal/printout/service.go (Print, UploadScan), internal/document/release.go (Release), internal/storage (PutScanned)",
    )


def u7_4():
    peserta = [Peserta("view", "Viewer", "akun mana pun\ndengan hak L-1", True), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        catatan("Hanya bila QR dinyalakan di Document settings\n(D-62). QR tercetak di cover setiap cetakan.", "view", "web"),
        pesan("view", "web", "pindai QR di cetakan; buka\n/verify?id=<revisi>"),
        pesan("web", "api", "`GET /api/v1/session", mulai=True),
        balas("api", "web", "200 sesi, atau 401 bila belum login"),
        mulai("opt", "belum login (401)", "view", "api"),
        sendiri("web", "pindah ke /login?next=/verify?id=..."),
        pesan("view", "web", "login"),
        pesan("web", "api", "`POST /api/v1/session", mulai=True),
        balas("api", "web", "200, cookie sesi"),
        sendiri("web", "kembali ke alamat next; hanya alamat\ndi dalam web ini yang diterima"),
        akhir(),
        pesan("web", "api", "`GET /api/v1/verify/{revisionId}", mulai=True),
        sendiri("api", "lepas row-level security untuk bacaan ini\n(status revisi customer mana pun, D-32);\nID harus UUID, kalau tidak 404"),
        pesan("api", "db", "baca revisi: nomor, jenis, customer, status\nnomor, revisi yang berlaku, tanggal rilis, SHA-256"),
        balas("db", "api", "data revisi, atau tidak ada: 404", selesai=False),
        sendiri("api", "periksa izin L-1 untuk customer revisi itu"),
        mulai("alt", "nomor Void atau Obsolete", "api", "api"),
        sendiri("api", "status = void atau obsolete"),
        lain("revisi belum terbit"),
        sendiri("api", "status = draft"),
        lain("revisi ini adalah revisi yang berlaku"),
        sendiri("api", "status = effective"),
        lain("sudah ada revisi yang lebih baru"),
        sendiri("api", "status = superseded"),
        akhir(),
        balas("api", "web", "200: nomor, jenis, kode customer, revisi,\nstatus, tanggal rilis, SHA-256"),
        balas("web", "view", "tampilkan status (berlaku, digantikan,\natau dibatalkan) dan sidik jari SHA-256", selesai=False),
    ]
    return gambar_sequence(
        "U7-4-verifikasi-qr",
        "U7-4 · Verifikasi cetakan lewat QR",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-56 · R-APR-03, R-APR-16, D-62, R-SEC-01",
        peserta,
        langkah,
        "Sumber kode: internal/printout/service.go (Verify), web/src/routes/verify, web/src/routes/+layout.svelte dan web/src/lib/navigation.ts (login lalu kembali)",
    )


def u7_5():
    peserta = [
        Peserta("app", "Aplikasi lain", "misalnya web ECR\n(token service account)"),
        Peserta("api", "Server", "API /integration/v1\ndan /api/v1"),
        p(DB),
        p(BROWSER),
        Peserta("verif", "Verifikator", "pemegang V-1", True),
    ]
    langkah = [
        pesan("app", "api", "`POST /integration/v1/changes\n`Authorization: Bearer <token>\n`Idempotency-Key: <kunci>", mulai=True),
        sendiri("api", "cek awalan token; hitung hash token; cari token;\nbandingkan dengan waktu konstan"),
        mulai("alt", "token salah, dicabut, kedaluwarsa, akun nonaktif, atau di luar jaringan", "app", "db"),
        pesan("api", "db", "audit service_token.refused (bila tokennya dikenal)"),
        balas("api", "app", "401", selesai=False),
        lain("token sah"),
        pesan("api", "db", "catat waktu token terakhir dipakai"),
        sendiri("api", "scope changes:propose; kunci wajib (maks 200);\ncek source_application, on_behalf_of, alasan,\nrujukan; hash isi permintaan (SHA-256)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; cari permintaan lama\n(service account, kunci)"),
        mulai("alt", "kunci sudah pernah dipakai", "app", "db"),
        balas("api", "app", "hash sama: 200 dengan status lama;\nhash berbeda: 409 (tidak ada yang berubah)", selesai=False),
        lain("kunci baru"),
        pesan("api", "db", "baca revisi yang berlaku; customer harus\ndiizinkan untuk token ini, kalau tidak 404"),
        sendiri("api", "base_revision harus sama dengan revisi yang\nberlaku, kalau tidak 409 (R-API-11); operasi\nbaris dicek terhadap snapshot"),
        pesan("api", "db", "INSERT changes (mekanisme integrasi, pemicu\nmisalnya ECR) dan change_documents (seluruh set\nbila include_set, D-193)"),
        pesan("api", "db", "INSERT usulan (operasi baris) dan permintaan\nintegrasi (kunci, hash); audit change.proposed; COMMIT"),
        balas("api", "app", "201: change_id, status Submitted"),
        akhir(),
        akhir(),
        akhir(),
        mulai("loop", "sampai ada keputusan", "app", "api"),
        pesan("app", "api", "`GET /integration/v1/changes/{changeId}", mulai=True),
        balas("api", "app", "status perubahan"),
        akhir(),
        pesan("verif", "web", "buka perubahan; tulis catatan; Accept"),
        pesan("web", "api", "`POST /api/v1/changes/{id}/verification", mulai=True),
        sendiri("api", "izin V-1; bukan pemohon; bukan orang di\non_behalf_of (cocok login atau nama, R-API-09);\nmemegang jabatan verifikator (D-51)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "Accepted; buka draft per dokumen; terapkan operasi\nbaris ke draft (tanpa operasi: hanya ditandai\nditerapkan, D-193); audit change.proposal_applied\ndan change.accepted; COMMIT"),
        akhir(),
        balas("api", "web", "200: perubahan Accepted, draft terbuka"),
        catatan(
            "Dokumen tidak berubah sampai verifikator menerima. Tidak ada verifikasi, approval,\natau rilis lewat API integrasi (R-API-07). Draft dirilis seperti biasa (U7-3).",
            "app",
            "verif",
        ),
    ]
    return gambar_sequence(
        "U7-5-usulan-api",
        "U7-5 · Usulan perubahan lewat API integrasi",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-82, UC-87, UC-41 · R-API-04, R-API-07, R-API-09, R-API-11, D-193",
        peserta,
        langkah,
        "Sumber kode: internal/integration (Authenticate, Propose), internal/change/verify.go (verifikasi dan terapkan usulan), api/integration.yaml",
    )


def u7_6():
    peserta = [
        Peserta("pen", "pembuat : Penyusun", "hak E-3, customer sumber", True),
        Peserta("tgt", "pemilik target : Penyusun", "hak E-3, customer target", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("pen", "web", "perubahan Accepted: Spread to other models;\npilih customer, group model, atau model;\nsaring proses atau teks; Find targets"),
        pesan("web", "api", "`POST /api/v1/yokoten-targets/search", mulai=True),
        sendiri("api", "izin E-3 untuk customer sumber; perubahan\nsumber harus Accepted; teks maks 200"),
        pesan("api", "db", "cari model target dan dokumennya: hanya customer\nyang boleh diajukan akun ini (D-118), tanpa model\nyang sudah ada di perubahan sumber"),
        balas("db", "api", "model dan dokumen target", selesai=False),
        balas("api", "web", "200: daftar target (tidak disimpan)"),
        pesan("pen", "web", "tulis alasan; buat yokoten"),
        pesan("web", "api", "`POST /api/v1/yokotens", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT yokoten (YKT-nnnn), target per model,\ndan dokumen per target; audit yokoten.created; COMMIT"),
        akhir(),
        balas("api", "web", "201: papan status yokoten"),
        catatan(
            "Yokoten memang lintas customer: row-level security dilepas untuk bacaan\nini, dan izin tetap diperiksa di setiap langkah (ASUMSI E-118).",
            "web",
            "db",
        ),
        pesan("tgt", "web", "Documents → Yokoten: pilih target;\nApply, Adapt, atau Not applicable"),
        pesan("web", "api", "`POST /api/v1/yokotens/{id}/targets/{targetId}/decision", mulai=True),
        sendiri("api", "izin E-3 untuk customer target; Not applicable\nwajib alasan (maks 500)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "baca target; keputusan harus masih kosong\n(keputusan tidak bisa diubah, ASUMSI E-106)"),
        mulai("opt", "Apply atau Adapt", "api", "db"),
        pesan("api", "db", "INSERT changes (mekanisme yokoten, rujukan\n\"YKT-nnnn · CHG-nnnn\") dan change_documents;\naudit change.created"),
        akhir(),
        pesan("api", "db", "simpan keputusan, orang, dan perubahannya;\naudit yokoten.decided; COMMIT"),
        akhir(),
        balas("api", "web", "200: papan status terbaru"),
        catatan(
            "Perubahan baru menunggu verifikasi (U7-2, bagian verifikasi), lalu draft dikerjakan dan dirilis (U7-3).\nPapan status per model: belum diputuskan, tidak berlaku, menunggu verifikasi, ditolak, di draft, terbit.",
            "pen",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-6-yokoten",
        "U7-6 · Yokoten ke model lain",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-44, UC-45 · R-CHG-04, D-40, D-118",
        peserta,
        langkah,
        "Sumber kode: internal/change/yokoten.go (CreateYokoten, Decide), web/src/lib/api/client.ts (searchYokotenTargets, createYokoten, decideYokotenTarget)",
    )


def semua_diagram():
    """Pasangan (nama berkas, fungsi) untuk semua diagram, urut seperti di daftar U7."""
    daftar = [
        ("U7-1-alokasi-nomor", u7_1),
        ("U7-2-propagasi-template", u7_2),
        ("U7-3-cetak-rilis", u7_3),
        ("U7-4-verifikasi-qr", u7_4),
        ("U7-5-usulan-api", u7_5),
        ("U7-6-yokoten", u7_6),
    ]
    for nama in KELOMPOK:
        modul = importlib.import_module(nama)
        daftar += modul.DIAGRAM
    return daftar


def main():
    os.makedirs(FOLDER, exist_ok=True)
    saring = [a for a in sys.argv[1:] if not a.startswith("--")]
    berkas = []
    for nama, buat in semua_diagram():
        if saring and not any(nama.startswith(s) for s in saring):
            continue
        berkas.append(buat())
    for b in berkas:
        print("SVG:", os.path.relpath(b))
    if "--tanpa-png" not in sys.argv:
        ke_png(berkas)


if __name__ == "__main__":
    main()
