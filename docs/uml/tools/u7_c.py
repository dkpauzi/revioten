"""Sequence diagram U7 kelompok C (dokumen dan perakitan): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py.

UC-37 (lihat diagram PFD) milik semua pengguna internal, jadi tidak digambar di
sini. UC-38 belum punya kode sendiri: dokumen seperti SC-ESD-K001 dicatat
sebagai dokumen terkait (UC-09, D-89); titik masuk dan keluar (R-DOC-10) belum
dibangun.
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


@diagram("U7-UC30-rakit-dokumen")
def uc30(nama):
    peserta = [ppap("hak E-2", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Documents: pilih customer, nomor Reserved,\nmodel, part number (rute lain wajib alasan);\nMake document"),
        pesan("web", "api", "`POST /api/v1/documents", mulai=True),
        sendiri("api", "izin E-2 untuk customer nomor itu"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "baca nomor; sudah dipakai dokumen atau bukan\nReserved: 422; model dan part number milik\ncustomer itu; form set customer terbit"),
        pesan("api", "db", "INSERT documents (versi format dari form set,\nrute default customer atau rute lain dengan\nalasan, D-47) dan document_revisions draft"),
        pesan("api", "db", "INSERT model dan part number dokumen;\nnomor menjadi In use (R-NUM-04);\naudit document.created; COMMIT"),
        akhir(),
        balas("api", "web", "201: dokumen draft"),
        catatan("Sejak D-214 PFD diisi langsung per dokumen,\ntanpa process template.", "web", "api"),
        pesan("ppap", "web", "PFD: tambah langkah (nomor langkah, proses,\nFlow Symbol, NG Disposition), isi header"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/rows\n`PUT  /api/v1/documents/{documentId}/header", mulai=True),
        pesan("api", "db", "kunci dokumen; draft yang tidak sedang\nditandatangani; isi divalidasi terhadap versi\nformat (R-DOC-01); INSERT; audit; COMMIT"),
        balas("api", "web", "200: dokumen terbaru"),
        pesan("ppap", "web", "buka PFMEA atau CP satu set;\nFrom PFD (Compose from PFD)"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}/pfd-composition", mulai=True),
        pesan("api", "db", "baca langkah PFD set, dokumen tujuan, dan versi\nterbit terakhir process template setiap proses\n(varian customer dan model diterapkan, R-TPL-03)"),
        balas("api", "web", "langkah PFD dengan template dan keadaannya;\nproses di dua nomor langkah diberi peringatan\n(D-213)"),
        pesan("ppap", "web", "centang langkah; Compose the chosen steps"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/pfd-composition", mulai=True),
        sendiri("api", "izin E-2 untuk customer set"),
        mulai("critical", "satu transaksi untuk seluruh set", "api", "db"),
        pesan("api", "db", "kunci PFMEA dan CP set menurut urutan ID;\nhanya draft terbuka yang tidak ditandatangani"),
        mulai("loop", "setiap langkah terpilih yang belum punya baris", "api", "db"),
        pesan("api", "db", "INSERT baris dari poin template dengan nomor\nlangkah dan proses dari PFD, tertaut ke poin;\ntanpa template: satu baris \"--\" (E-136)"),
        akhir(),
        pesan("api", "db", "urutkan baris menurut PFD; isi Relevant\nDocument baris pertama setiap proses (D-156);\naudit document.composed; COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen terbaru"),
        catatan(
            "Baris yang sudah ada tidak diubah isinya. Satu poin hanya tertaut ke satu baris per bagian PCB: proses yang sama di dua\nlangkah mendapat baris kedua tanpa tautan (ASUMSI E-138). Rakit langsung dari satu process template (tanpa PFD) memakai\nGET dan PUT /api/v1/documents/{documentId}/composition dengan kotak centang yang sama (R-CMP-01, R-CMP-02, M4.5).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-30 · Rakit dokumen baru dari template",
        "UC-30 · R-CMP-01, R-CMP-02, R-DOC-01, R-NUM-04, D-47, D-211, D-213, D-214, E-136",
        peserta,
        langkah,
        "Sumber kode: internal/document/document.go (Create, AddRow, SetHeader), internal/document/compose_pfd.go (PFDComposition, ComposeFromPFD)",
    )


@diagram("U7-UC31-salin-model-lain")
def uc31(nama):
    peserta = [ppap("hak E-2", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "dokumen baru yang masih kosong:\nCopy from another model; pilih dokumen sumber"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/copy", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen tujuan"),
        mulai("critical", "satu transaksi untuk seluruh set", "api", "db"),
        pesan("api", "db", "kunci dokumen tujuan satu set menurut urutan ID"),
        pesan("api", "db", "pasangkan per jenis: PFD dari PFD, PFMEA dari\nPFMEA, CP dari CP; sumber harus customer,\njenis, dan versi format yang sama"),
        catatan("Tujuan yang sudah punya baris atau bagian\nPCB ditolak: 422. Sumber tanpa dokumen\njenis itu dilewati.", "db"),
        mulai("loop", "setiap pasangan", "api", "db"),
        pesan("api", "db", "buat bagian PCB dengan nama dan urutan sumber\n(part number tidak disalin, D-155)"),
        pesan("api", "db", "salin baris dengan ID baru (CopyDocumentRows)\ndan poin yang dikecualikan"),
        akhir(),
        pesan("api", "db", "audit document.copied; COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen dengan baris salinan"),
        catatan(
            "Salinan menjadi dokumen mandiri: ID baris baru, jadi mengubahnya tidak mengubah sumber (R-CMP-05).\nTautan ke poin template ikut tersalin, jadi perbedaan dan propagasi tetap berjalan.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-31 · Mulai dari komposisi model lain",
        "UC-31 · R-CMP-05, D-155, M4.7",
        peserta,
        langkah,
        "Sumber kode: internal/document/copy.go (CopyFrom)",
    )


@diagram("U7-UC32-edit-baris")
def uc32(nama):
    peserta = [
        ppap("hak E-2", "Penyusun"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "web", "ubah satu sel di tabel (Tabulator)"),
        pesan("web", "api", "`PUT /api/v1/documents/{documentId}/rows/{rowId}\n`{process_id, operation_number, content, version}", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; harus draft terbuka yang tidak\nsedang atau sudah ditandatangani (D-198): 422"),
        pesan("api", "db", "baca baris; isi divalidasi terhadap versi format\n(kolom ber-ID tetap, R-DOC-01); proses ada"),
        mulai("alt", "versi sama dengan yang dibaca", "api", "db"),
        pesan("api", "db", "UPDATE document_rows ... WHERE version =\nversi lama; versi naik; nomor operasi yang\ndiketik menjadi manual"),
        pesan("api", "db", "audit document.row_changed; COMMIT"),
        lain("versi berbeda (orang lain di browser lain lebih dulu menyimpan)"),
        pesan("api", "db", "ROLLBACK"),
        akhir(),
        akhir(),
        mulai("alt", "tersimpan", "web", "api"),
        balas("api", "web", "200: dokumen terbaru", selesai=False),
        lain("konflik"),
        balas("api", "web", "409: \"Someone else changed this row\""),
        sendiri("web", "muat isi terbaru; minta penyusun\nmengetik ulang perubahannya"),
        akhir(),
        catatan(
            "Penguncian optimistik (R-DOC-07): versi diperiksa dua kali, di layanan dan di perintah UPDATE, jadi dua orang yang\nmenyimpan bersamaan tidak saling menimpa. Tambah baris: POST .../rows; hapus baris: DELETE .../rows/{rowId}\n(baris tertaut yang dihapus berarti poinnya dikecualikan, R-CMP-03).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-32 · Edit baris di editor tabel",
        "UC-32 · R-DOC-01, R-DOC-07, R-CMP-03, D-198, M4.2, M4.3",
        peserta,
        langkah,
        "Sumber kode: internal/document/document.go (UpdateRow, edit, checkRow, requireDraft), web/src/routes/documents/view/+page.svelte",
    )


@diagram("U7-UC33-tempel-excel")
def uc33(nama):
    peserta = [
        ppap("hak E-2", "Penyusun"),
        Peserta("xl", "Microsoft Excel", "dokumen lama"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "xl", "pilih blok sel; Copy"),
        balas("xl", "ppap", "teks clipboard: kolom dipisah tab, baris\ndipisah baris baru", selesai=False),
        pesan("ppap", "web", "Rows → Paste from Excel; tempel"),
        sendiri("web", "pecah teks menjadi sel (sel berkutip Excel\ndibaca utuh); buang baris kosong"),
        sendiri("web", "tebak kolom tujuan: dengan baris judul menurut\nlabel, tanpa itu menurut urutan"),
        balas("web", "ppap", "pratinjau dengan pemetaan kolom; sel janggal\n(misalnya tanggal 03/04/2026) ditandai", selesai=False),
        pesan("ppap", "web", "periksa, ubah pemetaan bila perlu; Import"),
        sendiri("web", "sel janggal dikosongkan, barisnya tetap\nmasuk (ASUMSI E-91)"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/rows/batch", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; draft terbuka; periksa setiap\nbaris terhadap versi format (proses yang sama\nhanya diperiksa sekali, D-228)"),
        pesan("api", "db", "INSERT semua baris lewat satu query di akhir\ndokumen; audit document.rows_pasted; COMMIT"),
        akhir(),
        mulai("alt", "semua baris sah", "web", "api"),
        balas("api", "web", "200: dokumen terbaru", selesai=False),
        lain("satu baris ditolak"),
        balas("api", "web", "422 dengan field rows[i].<id kolom>;\ntidak ada baris yang masuk"),
        akhir(),
        catatan(
            "Baris hasil tempel belum tertaut ke template. Menautkannya: UC-62. Fitur ini ada, tetapi dikesampingkan untuk alur\nutama (D-151); dokumen lama dimasukkan lewat menu migrasi (UC-60).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-33 · Tempel blok sel dari Excel",
        "UC-33 · R-MIG-02, D-151, D-228, ASUMSI E-91, M4.4",
        peserta,
        langkah,
        "Sumber kode: web/src/lib/paste.ts (parseClipboard, guessMapping, buildRows), internal/document/document.go (AddRows)",
    )


@diagram("U7-UC34-urutan-nomor-operasi")
def uc34(nama):
    peserta = [ppap("hak E-2", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Order and operation numbers: geser baris\n(drag and drop), centang nomor otomatis; Save"),
        pesan("web", "api", "`PUT /api/v1/documents/{documentId}/order\n`{section_id, row_ids, number_operations}", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; draft terbuka; setiap baris\nbagian itu dikirim tepat sekali: bila tidak, 422"),
        pesan("api", "db", "simpan urutan baru memakai posisi yang sudah\nditempati bagian itu (bagian lain tidak bergeser)"),
        mulai("opt", "nomor otomatis diminta", "api", "db"),
        sendiri("api", "baris berurutan dengan proses yang sama =\nsatu langkah; nomor 10, 20, 30 (ASUMSI E-94)"),
        pesan("api", "db", "UPDATE nomor operasi, kecuali nomor yang\ndiketik penyusun (operation_manual)"),
        akhir(),
        pesan("api", "db", "audit document.rows_reordered; COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen terbaru"),
        catatan(
            "Nomor operasi tetap bisa diubah di sel (UC-32): nomor yang diganti menjadi manual, nomor yang dikosongkan\nkembali otomatis. Di PFMEA dan CP yang dirakit dari PFD, nomor dan urutan mengikuti PFD (D-211).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-34 · Atur urutan proses dan nomor operasi",
        "UC-34 · R-CMP-01, D-155, D-211, ASUMSI E-94, M4.6",
        peserta,
        langkah,
        "Sumber kode: internal/document/order.go (Reorder, operationNumbers, isManual)",
    )


@diagram("U7-UC35-perbedaan-putus-tautan")
def uc35(nama):
    peserta = [ppap("hak E-2", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Template → Compare with template"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}/differences", mulai=True),
        sendiri("api", "izin L-4"),
        pesan("api", "db", "baca baris tertaut dan versi template yang dipakai\nmerakit (poin dengan varian untuk model dokumen)"),
        balas("db", "api", "baris dan poin", selesai=False),
        mulai("loop", "setiap baris tertaut", "api", "api"),
        sendiri("api", "bandingkan kolom ber-key dan proses\n(D-146); perbedaan tidak disimpan"),
        akhir(),
        balas("api", "web", "baris yang berbeda beserta kolom dan nilainya"),
        mulai("opt", "baris memang ingin berdiri sendiri", "ppap", "db"),
        pesan("ppap", "web", "Detach pada satu baris; tulis alasan"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/rows/{rowId}/detach", mulai=True),
        sendiri("api", "izin E-2; alasan wajib, paling panjang\n500 karakter (R-CMP-04)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; draft terbuka; tandai baris putus\n(poin asal tetap diingat); audit\ndocument.row_detached; COMMIT"),
        akhir(),
        balas("api", "web", "200: baris tidak lagi dibandingkan"),
        akhir(),
        catatan(
            "Mode tautan per process template (Follow, Pinned, Detached) diatur di bagian Process templates dokumen,\nlewat PUT /api/v1/documents/{documentId}/templates/{processTemplateId}, dan menentukan propagasi (UC-23, R-TPL-08).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-35 · Tandai perbedaan lokal atau putus tautan",
        "UC-35 · R-CMP-04, R-TPL-08, D-146, M4.8",
        peserta,
        langkah,
        "Sumber kode: internal/document/difference.go (Differences, compare, Detach), internal/document/propagate.go",
    )


@diagram("U7-UC36-cek-pfmea-cp")
def uc36(nama):
    peserta = [ppap("hak V-2 (D-65)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "buka tab Check di workbook dokumen"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}/pfmea-cp", mulai=True),
        sendiri("api", "izin L-4; cari PFMEA dan CP satu set"),
        pesan("api", "db", "baca baris PFMEA dan CP serta tanda di\npfmea_cp_checks untuk revisi kedua dokumen"),
        balas("db", "api", "baris dan tanda", selesai=False),
        sendiri("api", "kelompokkan per bagian PCB dan proses;\nsidik jari = SHA-256 dari ID dan versi\nsetiap baris; beda dengan saat dicek: perlu\ndicek ulang"),
        balas("api", "web", "PFMEA dan CP berdampingan per proses"),
        pesan("ppap", "web", "periksa konsistensi dengan mata;\ncentang \"checked by, date\" satu proses"),
        pesan("web", "api", "`PUT /api/v1/documents/{documentId}/pfmea-cp\n`{section_key, process_id, checked}", mulai=True),
        sendiri("api", "izin V-2 untuk customer; section_key wajib\nbila set punya bagian (D-155)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "simpan atau cabut tanda dengan sidik jari saat\nini, orang, dan waktu; audit\ndocument.pfmea_cp_checked; COMMIT"),
        akhir(),
        balas("api", "web", "200: tampilan terbaru"),
        catatan(
            "Konsistensi diperiksa orang, bukan mesin aturan (R-DOC-06). Baris proses itu yang ditambah, diubah, atau\ndihapus sesudah dicek membuat tandanya tampil \"perlu dicek ulang\". PFD berdampingan masih usulan (UX-04).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-36 · Cek PFMEA dan CP berdampingan",
        "UC-36 · R-DOC-06, D-65, D-155, M4.9",
        peserta,
        langkah,
        "Sumber kode: internal/document/comparison.go (Comparison, groupComparison, fingerprint, MarkChecked)",
    )
