"""Sequence diagram U7 kelompok E (cetak dan rilis): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py.

UC-50 dan UC-52 sudah digambar di U7-3. UC-51 dan UC-55 belum dibangun
(usulan). UC-54, UC-56, dan UC-57 milik semua pengguna internal atau Viewer.
Tanda tangan digital (D-198), Form Control Submission (D-207), dan tanda siap
cetak (D-202) belum punya nomor UC sendiri (E-149), jadi tidak digambar di sini.
"""

from sequence_dasar import (
    BROWSER,
    DB,
    SERVER,
    Peserta,
    akhir,
    balas,
    catatan,
    gambar_uc,
    lain,
    mulai,
    p,
    pendaftar,
    pesan,
    ppap,
    sendiri,
)

DIAGRAM, diagram = pendaftar()


@diagram("U7-UC53-salinan-terkendali")
def uc53(nama):
    peserta = [
        ppap("hak E-9", "Dokumen kontrol"),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("pdf", "Chrome atau Edge", "headless, untuk PDF\n(PDF_BROWSER)"),
    ]
    langkah = [
        pesan("ppap", "web", "buka dokumen terbit; Print; pilih revisi\nyang berlaku, tujuan Controlled copy,\nlalu Excel atau PDF"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/print\n`{revision, purpose: \"controlled\", format}", mulai=True),
        pesan("api", "db", "dokumen (disaring RLS) dan revisi yang diminta;\ntanda tangan digital lengkap bila ada"),
        sendiri("api", "tujuan cocok dengan status: revisi terbit\nhanya Reference atau Controlled; draft: 422"),
        sendiri("api", "izin E-9 untuk customer dokumen"),
        sendiri("api", "isi dari snapshot revisi terbit dan\nSHA-256-nya (tidak dirakit ulang, R-REV-02);\nlogo yang dibekukan di snapshot (D-223)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "nomor salinan berikutnya untuk revisi ini\n(NextCopyNumber)"),
        sendiri("api", "watermark \"CONTROLLED COPY No. n\""),
        pesan("api", "db", "INSERT print_logs (revisi, tujuan, format,\nnomor salinan, SHA-256 isi, pencetak)"),
        pesan("api", "db", "audit document.printed (nomor, revisi,\ntujuan, format, salinan); COMMIT"),
        akhir(),
        mulai("alt", "format Excel", "api", "pdf"),
        sendiri("api", "rencana halaman yang sama dengan pratinjau;\ntulis .xlsx dengan excelize"),
        lain("format PDF"),
        pesan("api", "pdf", "cetak HTML rencana halaman ke PDF", mulai=True),
        balas("pdf", "api", "berkas PDF; tanpa Chrome atau Edge: 422,\nunduh Excel saja"),
        akhir(),
        balas("api", "web", "200: berkas <nomor><rev>-controlled-<n>"),
        pesan("ppap", "web", "Print log: daftar cetakan dokumen"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}/prints", mulai=True),
        pesan("api", "db", "catatan cetak terbaru lebih dulu (L-4)"),
        balas("api", "web", "200: cetakan beserta nomor salinannya"),
        catatan(
            "Nomor salinan berjalan per revisi dan tercatat sebelum berkas dibuat, jadi setiap salinan yang beredar bisa dilacak.\nDaftar salinan yang harus ditarik saat revisi baru rilis (UC-55, R-PRT-06) belum dibangun: catatan cetak sudah ada,\ntetapi layar penarikannya belum. Cetak untuk tanda tangan dan rilis ada di U7-3.",
            "ppap",
            "pdf",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-53 · Cetak salinan terkendali",
        "UC-53 · R-PRT-04, R-PRT-06, R-REV-02, D-223, M6.4, M6.6",
        peserta,
        langkah,
        "Sumber kode: internal/printout/service.go (Print, Logs), internal/printout/xlsx.go, internal/printout/pdf.go",
    )


@diagram("U7-UC58-review-berkala")
def uc58(nama):
    peserta = [
        ppap("hak E-3", "Penyusun"),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("verif", "orang kedua", "hak V-1, bukan pencatat", True),
    ]
    langkah = [
        pesan("ppap", "web", "Documents: 3-year review; tab Overdue and\ndue soon (saringan engineer, Show EOL models)"),
        pesan("web", "api", "`GET /api/v1/periodic-reviews/sets", mulai=True),
        sendiri("api", "izin L-2"),
        pesan("api", "db", "set dokumen terlihat (RLS): rilis terakhir per\ndokumen, review terkonfirmasi terakhir, model\nEOL (D-200), draft yang terbuka"),
        sendiri("api", "jatuh tempo per dokumen dari yang lebih baru:\nrilis atau review (D-202); siklus bawaan 36\nbulan; set jatuh tempo pada dokumen tertua"),
        balas("api", "web", "200: set dengan status overdue, due soon,\ndue within 1 year, atau EOL"),
        pesan("ppap", "web", "Start review pada satu set"),
        mulai("alt", "ada yang perlu diubah: Changes needed", "ppap", "verif"),
        sendiri("web", "buka Changes dengan customer, pemicu\nPeriodic review, dan dokumen set terisi"),
        catatan("Lalu permintaan perubahan biasa\n(UC-40), diverifikasi (UC-41), draft\nrevisi (UC-43). Rilisnya memulai\nlagi jam review.", "web", "api"),
        lain("tidak ada perubahan: Reviewed, no change"),
        pesan("ppap", "web", "isi tanggal review, peserta, kesimpulan,\ndan daftar periksa (8 butir, ASUMSI E-86)"),
        pesan("web", "api", "`POST /api/v1/periodic-reviews\n`{document_id, reviewed_on, participants,\n` conclusion, checklist}", mulai=True),
        sendiri("api", "izin E-3 untuk customer set; tanggal tidak\ndi masa depan; peserta dan kesimpulan wajib"),
        pesan("api", "db", "revisi terbit setiap dokumen set; tanpa revisi\nterbit: 422"),
        sendiri("api", "bekukan nomor, revisi, dan SHA-256 setiap\nrevisi yang direview"),
        pesan("api", "db", "INSERT periodic_reviews (submitted, PRV-nnnn);\naudit periodic_review.recorded; COMMIT"),
        balas("api", "web", "201: catatan menunggu konfirmasi, atau 409\nbila set itu sudah punya catatan terbuka"),
        pesan("verif", "web", "Confirm"),
        pesan("web", "api", "`POST /api/v1/periodic-reviews/{reviewId}/confirm", mulai=True),
        sendiri("api", "izin V-1; pencatat tidak boleh\nmengonfirmasi sendiri (R-SEC-11)"),
        pesan("api", "db", "revisi terbit set masih sama dengan yang\ndibekukan; bila sudah ada rilis baru: 422"),
        pesan("api", "db", "UPDATE periodic_reviews: confirmed (sekali);\naudit periodic_review.confirmed; COMMIT"),
        balas("api", "web", "200: jam review set mulai lagi"),
        akhir(),
        catatan(
            "Catatan terkonfirmasi tidak bisa diubah (trigger, SQLSTATE 55000). Peringatan yang sama tampil di Home, Dashboard, halaman\ndokumen, dan email ke penyusun customer (internal/notify memakai review.Compute tanpa pemeriksaan izin).\nDownload list (Excel): GET /api/v1/periodic-reviews/sets/export.",
            "ppap",
            "verif",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-58 · Review berkala set dokumen",
        "UC-58 · D-138, D-196, D-200, D-202, E-86, R-SEC-11",
        peserta,
        langkah,
        "Sumber kode: internal/review/review.go (Sets, Compute, Record, Confirm), web/src/routes/periodic-reviews/+page.svelte",
    )
