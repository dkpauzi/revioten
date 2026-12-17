"""Sequence diagram U7 kelompok D (perubahan dan revisi): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py.

UC-41 (verifikasi) milik Verifikator, jadi tidak digambar sendiri; langkahnya
tampil sebagai bagian UC-43 dan sudah digambar di U7-2. UC-44 dan UC-45
(yokoten) ada di U7-6. UC-47 (riwayat dan diff) milik semua pengguna internal.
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


@diagram("U7-UC40-ajukan-perubahan")
def uc40(nama):
    peserta = [
        ppap("hak E-3", "Penyusun"),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("file", "Penyimpanan berkas", "folder ATTACHMENT_DIR\ndan ClamAV (clamd)"),
    ]
    langkah = [
        pesan("ppap", "web", "Documents: Changes; pilih customer; isi pemicu,\njenis perubahan, kategori 4M (opsional), alasan,\nrujukan; centang dokumen terdampak"),
        pesan("ppap", "web", "Submit the change"),
        pesan("web", "api", "`POST /api/v1/changes\n`{customer_id, trigger_source_id, change_type_id,\n` four_m_category_id, reason, source_reference,\n` document_ids}", mulai=True),
        sendiri("api", "izin E-3 untuk customer itu"),
        sendiri("api", "periksa isian: pemicu, jenis, dan\nkategori 4M dari master; alasan wajib"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "dokumen terdampak ada, milik customer itu,\ndan tidak ganda; bila tidak: 422"),
        pesan("api", "db", "INSERT changes (mekanisme manual, status\nSubmitted, pemohon); nomor CHG-nnnn dari\nurutan (ASUMSI E-98)"),
        pesan("api", "db", "INSERT change_documents per dokumen;\naudit change.created; COMMIT"),
        akhir(),
        balas("api", "web", "201: perubahan CHG-nnnn"),
        mulai("loop", "setiap lampiran pendukung (opsional)", "ppap", "file"),
        pesan("ppap", "web", "halaman perubahan: pilih berkas; Attach"),
        pesan("web", "api", "`POST /api/v1/changes/{changeId}/attachments\n`(multipart)", mulai=True),
        sendiri("api", "jenis berkas diizinkan (E-99);\nizin E-3 untuk customer perubahan"),
        pesan("api", "file", "tulis ke berkas sementara sambil menghitung\nSHA-256; paling besar 20 MB; pindai bila\nCLAMAV_ADDR diisi; simpan menurut hash", mulai=True),
        balas("file", "api", "hash dan ukuran, atau kosong, terlalu besar,\nterinfeksi, pemindai tidak terjangkau"),
        mulai("alt", "berkas diterima", "api", "db"),
        pesan("api", "db", "perubahan masih Submitted; INSERT\nchange_attachments; audit\nchange.attachment_added; COMMIT"),
        balas("api", "web", "200: perubahan dengan lampirannya", selesai=False),
        lain("ditolak"),
        balas("api", "web", "422: pesan tanpa nama temuan antivirus\n(nama temuan hanya di log server, R-API-13)"),
        akhir(),
        akhir(),
        catatan(
            "Berkas disimpan sebelum transaksi. Bila pencatatan gagal, berkas tanpa catatan tidak berbahaya: namanya hash dan tidak bisa\ndiunduh. Unduhan selalu lewat server yang memeriksa hak (L-4). Selama Submitted, pemohon masih bisa menambah atau melepas\ndokumen (POST, DELETE .../documents) dan lampiran; dokumen terakhir tidak bisa dilepas. Verifikasi menyusul (UC-41, U7-2).",
            "ppap",
            "file",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-40 · Ajukan permintaan perubahan",
        "UC-40 · R-CHG-01, R-CHG-02, D-113, E-98, E-99, R-API-13, M5.1, M5.2",
        peserta,
        langkah,
        "Sumber kode: internal/change/request.go (Create, AddDocument, RemoveDocument), internal/change/attachment.go (AddAttachment), internal/storage (PutScanned)",
    )


@diagram("U7-UC42-daftar-periksa-dampak")
def uc42(nama):
    peserta = [ppap("hak E-3", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "halaman perubahan: Impact checklist"),
        pesan("web", "api", "`GET /api/v1/changes/{changeId}\n`GET /api/v1/referenced-documents", mulai=True),
        pesan("api", "db", "perubahan dengan dokumen terdampak dan\ndaftar periksa; master dokumen terkait"),
        balas("api", "web", "200: daftar periksa yang tersimpan"),
        pesan("ppap", "web", "per baris: jenis (PFD, PFMEA, CP, WI, standar\ninspeksi, lainnya), dokumen dari master atau ditulis\nbebas, keputusan (Affected, Not affected), alasan"),
        pesan("ppap", "web", "Save the checklist"),
        pesan("web", "api", "`PUT /api/v1/changes/{changeId}/impacts\n`{items: [{kind, referenced_document_id,\n` document_reference, decision, reason}]}", mulai=True),
        sendiri("api", "periksa isian: jenis dan keputusan dari\ndaftar tetap; batas panjang teks"),
        mulai("opt", "baris memilih dokumen dari master", "api", "db"),
        pesan("api", "db", "baca nomor, revisi, dan judul dokumen terkait;\ntidak ada: 422"),
        sendiri("api", "rujukan disalin dari master:\n\"nomor rev x · judul\" (R-DOC-11, D-168)"),
        akhir(),
        sendiri("api", "izin E-3 untuk customer perubahan"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "perubahan harus Submitted atau Accepted"),
        pesan("api", "db", "DELETE baris lama, lalu INSERT seluruh daftar\nmenurut urutan (simpan utuh, bukan per baris)"),
        pesan("api", "db", "audit change.impacts_saved (jumlah baris dan\njumlah terdampak); COMMIT"),
        akhir(),
        balas("api", "web", "200: perubahan dengan daftar periksanya"),
        catatan(
            "Daftar ini mencatat keputusan, terdampak maupun tidak: tidak setiap perubahan PFMEA butuh revisi CP (R-CHG-05).\nDaftar tidak membuka draft sendiri; draft dibuka untuk dokumen terdampak saat perubahan diterima (UC-43).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-42 · Isi daftar periksa dampak",
        "UC-42 · R-CHG-05, R-DOC-11, D-168, M5.7",
        peserta,
        langkah,
        "Sumber kode: internal/change/impact.go (SaveImpacts, checkImpacts)",
    )


@diagram("U7-UC43-draft-revisi")
def uc43(nama):
    peserta = [
        ppap("hak E-2", "Penyusun"),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("verif", "Verifikator", "hak V-1 dan jabatan\nverifikator customer", True),
    ]
    langkah = [
        pesan("verif", "web", "Accept dengan catatan (UC-41, U7-2)"),
        pesan("web", "api", "`POST /api/v1/changes/{changeId}/verification\n`{accept: true, note}", mulai=True),
        sendiri("api", "izin V-1, jabatan verifikator, bukan\npemohon, catatan wajib (rincian di U7-2)"),
        mulai("critical", "satu transaksi bersama penerimaan", "api", "db"),
        pesan("api", "db", "UPDATE changes: Accepted, verifikator tercatat"),
        mulai("loop", "setiap dokumen terdampak, menurut urutan ID", "api", "db"),
        pesan("api", "db", "kunci dokumen; cari draft terbuka"),
        mulai("alt", "sudah ada draft terbuka", "api", "db"),
        pesan("api", "db", "perubahan masuk ke draft itu (merged)"),
        lain("belum ada draft"),
        pesan("api", "db", "INSERT document_revisions revisi terakhir + 1\nsebagai draft; dokumen menjadi Draft"),
        akhir(),
        pesan("api", "db", "UPDATE change_documents: draft_revision_id;\naudit document.draft_opened"),
        akhir(),
        pesan("api", "db", "audit change.accepted; COMMIT"),
        akhir(),
        balas("api", "web", "200: perubahan Accepted"),
        catatan("Revisi terbit tidak berubah: snapshot dan\nSHA-256-nya dijaga trigger (R-REV-02).\nViewer tetap melihat revisi itu (D-195).", "db"),
        pesan("ppap", "web", "buka dokumen draft revisi N\n(kotak Next step di kepala dokumen)"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}\n`GET /api/v1/documents/{documentId}/changes", mulai=True),
        pesan("api", "db", "dokumen, baris draft, dan perubahan yang\nmenyentuhnya (disaring RLS menurut akun)"),
        balas("api", "web", "200: draft dan perubahannya"),
        mulai("loop", "setiap pengubahan isi", "ppap", "db"),
        pesan("ppap", "web", "ubah sel, tambah atau hapus baris,\nrakit dari PFD (seperti UC-30, UC-32)"),
        pesan("web", "api", "`PUT, POST, DELETE /api/v1/documents/{documentId}/rows...", mulai=True),
        pesan("api", "db", "izin E-2; draft terbuka yang tidak sedang\nditandatangani; kunci optimistis versi baris;\naudit; COMMIT"),
        balas("api", "web", "200, atau 409 dan isi terbaru"),
        akhir(),
        pesan("ppap", "web", "Revisions: Ready to print"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/ready", mulai=True),
        sendiri("api", "izin E-2; dokumen harus Draft"),
        pesan("api", "db", "tandai draft siap cetak (waktu dan orang);\naudit document.marked_ready; COMMIT"),
        balas("api", "web", "200: daftar revisi"),
        catatan(
            "Tanda siap cetak hanya untuk laporan kinerja (D-202, UC-65): memisahkan \"edit sampai siap cetak\" dari \"menunggu cetak\".\nIsi masih boleh diubah sesudahnya; menandai lagi memperbarui waktunya. Lalu cetak untuk tanda tangan dan rilis (UC-50, UC-52, U7-3).",
            "ppap",
            "verif",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-43 · Kerjakan draft revisi",
        "UC-43 · R-CHG-03, R-REV-02, D-195, D-198, D-202, M5.4",
        peserta,
        langkah,
        "Sumber kode: internal/change/verify.go (Verify, openDrafts), internal/document/document.go (UpdateRow), internal/document/ready.go (MarkReady)",
    )


@diagram("U7-UC46-perubahan-surut-sqam")
def uc46(nama):
    peserta = [ppap("hak E-3", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Changes: pilih customer; Submit a retroactive\nSQAM change; isi rujukan revisi SQAM, tanggal\nberlaku, jenis perubahan, kategori 4M (opsional),\nalasan, jenis dokumen (kosong = semua, D-171)"),
        pesan("web", "api", "`POST /api/v1/sqam-changes\n`{customer_id, sqam_reference, effective_date,\n` change_type_id, four_m_category_id, reason,\n` document_type_ids}", mulai=True),
        sendiri("api", "izin E-3 untuk customer itu"),
        sendiri("api", "periksa isian: alasan, rujukan, dan tanggal\nwajib; jenis dan kategori 4M dari master"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "daftar dokumen aktif customer untuk jenis\nterpilih; nomor Obsolete dan Void tidak ikut"),
        mulai("alt", "ada dokumen aktif", "api", "db"),
        pesan("api", "db", "INSERT changes (mekanisme sqam, status\nSubmitted, rujukan dan tanggal berlaku)"),
        pesan("api", "db", "INSERT change_documents untuk setiap\ndokumen aktif; audit change.created\n(beserta nomor dokumen); COMMIT"),
        balas("api", "web", "201: perubahan CHG-nnnn dengan semua\ndokumen aktif", selesai=False),
        lain("tidak ada"),
        balas("api", "web", "422: customer tidak punya dokumen aktif\nuntuk jenis yang dipilih"),
        akhir(),
        akhir(),
        catatan(
            "Sesudah itu sama seperti perubahan biasa: diverifikasi orang lain (UC-41), lalu saat diterima setiap dokumen mendapat\ndraft baru atau masuk ke draft terbukanya (UC-43). Revisi terbit tidak pernah ditulis ulang (R-TPL-07); isi draft diubah\nmanual. Perubahan logo (POST /api/v1/logo-changes, D-223) memakai pola yang sama untuk semua dokumen aktif.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-46 · Terapkan perubahan surut SQAM",
        "UC-46 · R-CHG-01, R-TPL-07, D-118, D-171, D-223, M5.10",
        peserta,
        langkah,
        "Sumber kode: internal/change/sqam.go (SubmitSQAM), internal/change/logo.go",
    )
