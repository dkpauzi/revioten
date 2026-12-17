"""Sequence diagram U7 kelompok F (migrasi, ukuran, dan import): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py.

UC-64 (dasbor ukuran) milik semua pengguna internal, dan UC-66 (import akun)
milik Admin, jadi tidak digambar di sini. Petugas migrasi di U3 dipegang
PPAP Engineer sejak D-199 (hak E-10).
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


def excel(sub):
    """Lifeline berkas Excel di sisi pengguna."""
    return Peserta("xl", "Microsoft Excel", sub)


@diagram("U7-UC60-dokumen-lama")
def uc60(nama):
    peserta = [ppap("hak E-10", "Petugas migrasi"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        catatan("Admin lebih dulu menyalakan Migration mode\ndi Admin → Settings (R-MIG-06).", "ppap", "web"),
        pesan("ppap", "web", "Documents: Legacy documents; pilih customer"),
        pesan("web", "api", "`GET /api/v1/migration/overview?customer_id=", mulai=True),
        sendiri("api", "izin E-10 untuk customer itu"),
        pesan("api", "db", "mode migrasi, form set terbit, model belum EOL,\njumlah proses; papan dokumen lama customer"),
        balas("api", "web", "200: Ready to migrate? dan papan status\n(Empty, Waiting for check, Released (migrated))"),
        pesan("ppap", "web", "Enter one set: One set dicentang; ketik satu\nnomor (misalnya SH-TR-020-02), revisi, tanggal\nberlaku, nama penyusun dan approver di hardcopy"),
        pesan("web", "api", "`POST /api/v1/migration/sets\n`{customer_id, one_set, model_ids, part_number_ids,\n` documents: [{document_type_key, number,\n` revision, effective_date, ...}]}", mulai=True),
        sendiri("api", "izin E-10; setiap jenis paling banyak sekali;\nrevisi di akhir nomor pindah ke kolomnya;\nPFMEA dan CP mengikuti nomor berjalan (D-216)"),
        mulai("critical", "satu transaksi: semua atau tidak sama sekali", "api", "db"),
        pesan("api", "db", "mode migrasi harus menyala: bila mati 422"),
        pesan("api", "db", "nomor yang belum ada didaftarkan Released\ndalam satu batch (satu set, E-140)"),
        mulai("loop", "setiap dokumen set (PFD, PFMEA, CP)", "api", "db"),
        pesan("api", "db", "nomor belum dipakai dokumen dan bukan Void,\nObsolete, atau Skipped; customer dan model"),
        pesan("api", "db", "INSERT documents (asal migrasi) dan\ndocument_revisions draft di revisi hardcopy\n(R-REV-01); INSERT document_baselines"),
        pesan("api", "db", "model dan part number dokumen; nomor\nReserved menjadi In use; audit document.migrated"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "201: tiga dokumen baseline, urut PFD, PFMEA, CP"),
        pesan("ppap", "web", "buka dokumen: ketik atau rakit isi (UC-30,\nUC-32); Revision history from the legacy table"),
        pesan("web", "api", "`PUT /api/v1/documents/{documentId}/history\n`{entries: [{revision, date, description, ...}]}", mulai=True),
        sendiri("api", "izin E-10 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "mode migrasi menyala; baseline migrasi yang\nbelum diverifikasi dan masih draft"),
        pesan("api", "db", "ganti seluruh riwayat teks menurut urutan cetak\n(R-REV-05); audit document.history_changed;\nCOMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen dengan riwayatnya"),
        catatan(
            "Nomor tidak pernah diubah dan dokumen masuk di revisinya yang sekarang (R-MIG-03). Satu dokumen saja tanpa set memakai\nGET /api/v1/migration/numbers dan POST /api/v1/migration/documents dengan aturan yang sama (M7.1).\nDokumen menunggu dicocokkan dengan hardcopy oleh orang kedua (UC-63).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-60 · Masukkan dokumen lama sebagai baseline",
        "UC-60 · R-MIG-02, R-MIG-03, R-MIG-06, R-REV-01, R-REV-05, D-215, D-216, E-140",
        peserta,
        langkah,
        "Sumber kode: internal/document/migrate_set.go (MigrationOverview, MigrateSet), internal/document/migrate.go (migrateOne, SetHistory)",
    )


@diagram("U7-UC61-bandingkan-excel-lama")
def uc61(nama):
    peserta = [
        ppap("hak L-4", "Petugas migrasi"),
        excel("Excel lama dokumen itu"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "xl", "ambil berkas .xlsx lama dokumen itu"),
        pesan("ppap", "web", "dokumen baseline: Legacy document; Compare\nwith the legacy Excel; pilih berkas (dan sheet,\nkosong = sheet yang paling banyak cocok)"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/excel-comparison\n`(multipart: file, sheet)", mulai=True),
        pesan("api", "db", "dokumen (disaring RLS, L-4) dan versi formatnya"),
        sendiri("api", "baca paling besar 20 MB; buka dengan\nexcelize; bukan .xlsx: 422"),
        sendiri("api", "isi dokumen dan header sebagai kumpulan teks;\nlabel kolom dan judul grup form diabaikan"),
        mulai("loop", "setiap sheet (atau sheet terpilih)", "api", "api"),
        sendiri("api", "cari setiap isi dokumen di sheet, dan setiap\nteks sheet di dokumen; huruf besar-kecil dan\nspasi diabaikan; tidak memetakan kolom"),
        akhir(),
        balas("api", "web", "200: sheet terpilih dan dua daftar selisih\n(isi dokumen tidak ada di Excel; teks Excel\ntidak ada di dokumen), paling banyak 500"),
        pesan("ppap", "web", "periksa selisih; perbaiki isi dokumen\nbila perlu (UC-32)"),
        catatan(
            "Excel lama hanya dibandingkan: tidak ada yang diimpor, tidak ada yang ditulis ke database, dan berkasnya tidak disimpan\n(R-MIG-04, D-151). Form lama tidak seragam (sel gabung, judul bertingkat), jadi pembanding sengaja tidak memetakan kolom.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-61 · Bandingkan dengan Excel lama",
        "UC-61 · R-MIG-04, D-151, M7.3",
        peserta,
        langkah,
        "Sumber kode: internal/document/excelcompare.go (CompareExcel)",
    )


@diagram("U7-UC62-tautkan-baris")
def uc62(nama):
    peserta = [ppap("hak E-2", "Petugas migrasi"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "dokumen: Legacy document; Link rows to\nprocess templates"),
        pesan("web", "api", "`GET /api/v1/documents/{documentId}/link-suggestions", mulai=True),
        pesan("api", "db", "dokumen (disaring RLS, L-4); baris berproses\nyang belum tertaut"),
        mulai("loop", "setiap proses baris itu", "api", "db"),
        pesan("api", "db", "poin versi terbit terakhir process template\nproses itu, yang belum tertaut ke baris lain"),
        akhir(),
        sendiri("api", "nilai kemiripan teks 0 sampai 100; usulkan\nbila paling sedikit 60 (ASUMSI E-114);\npasangan termirip dulu, baris dan poin sekali"),
        balas("api", "web", "200: usulan pasangan baris dan poin"),
        pesan("ppap", "web", "periksa setiap usulan; centang yang benar;\nLink the checked rows"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/links\n`{links: [{row_id, point_id, version_id}]}", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen;\npaling sedikit satu pasangan"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen"),
        mulai("loop", "setiap pasangan", "api", "db"),
        pesan("api", "db", "baris milik dokumen ini, berproses, belum\ntertaut; poin dari versi terbit terakhir proses\nbaris itu; poin belum tertaut ke baris lain"),
        pesan("api", "db", "UPDATE document_rows: poin dan versi template\n(isi baris tidak berubah)"),
        akhir(),
        pesan("api", "db", "audit document.rows_linked; COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen terbaru, atau 422 untuk\npasangan yang ditolak"),
        catatan(
            "Sistem tidak pernah menautkan sendiri: hanya mengusulkan, manusia mengonfirmasi (R-MIG-05). Sesudah tertaut, isi yang\nberbeda dari template tampil sebagai perbedaan lokal (UC-35), dan versi template berikutnya bisa dipropagasi ke baris itu (M5.8).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-62 · Tautkan baris hasil tempel ke template",
        "UC-62 · R-MIG-05, RK-12, E-114, M7.4",
        peserta,
        langkah,
        "Sumber kode: internal/document/link.go (LinkSuggestions, LinkRows)",
    )


@diagram("U7-UC63-verifikasi-hardcopy")
def uc63(nama):
    peserta = [
        ppap("hak E-10", "Petugas migrasi kedua"),
        Peserta("hc", "Hardcopy", "bertanda tangan basah"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "hc", "cocokkan isi di layar dengan hardcopy\nbaris demi baris"),
        mulai("opt", "scan hardcopy sebagai bukti tambahan (D-186)", "ppap", "db"),
        pesan("ppap", "web", "Revisions: unggah scan"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/scan", mulai=True),
        balas("api", "web", "200: scan tersimpan; untuk baseline yang belum\ndiverifikasi izinnya E-10, bukan E-7 (pola U7-3)"),
        akhir(),
        pesan("ppap", "web", "Legacy document: Verify against the hard copy;\nmenit usaha (opsional)"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/migration/verify\n`{effort_minutes}", mulai=True),
        sendiri("api", "izin E-10 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "mode migrasi menyala; kunci dokumen;\nbaseline migrasi yang belum diverifikasi"),
        pesan("api", "db", "orang ini pernah memasukkan atau mengisi\ndraft dokumen ini? (PreparedDraft)"),
        mulai("alt", "ya", "api", "db"),
        balas("api", "web", "422: minta petugas migrasi lain\n(R-SEC-11, D-177)", selesai=False),
        lain("tidak"),
        sendiri("api", "menit usaha 1 sampai batasnya, atau kosong"),
        sendiri("api", "snapshot isi dokumen dan SHA-256-nya"),
        pesan("api", "db", "UPDATE document_revisions: Released (migrated),\ntanggal rilis = tanggal berlaku hardcopy,\nsnapshot, SHA-256, pemeriksa"),
        pesan("api", "db", "dokumen menjadi terbit; baseline diverifikasi\n(menit usaha); audit document.migration_verified\n(ada scan atau tidak); COMMIT"),
        balas("api", "web", "200: dokumen Released (migrated)"),
        akhir(),
        akhir(),
        catatan(
            "Sesudah diverifikasi, baseline dan revisinya tidak bisa diubah (trigger), sama seperti revisi terbit lain (R-REV-02). Perubahan berikutnya\nlewat permintaan perubahan biasa (UC-40). Menit usaha dipakai dasbor ukuran (UC-64, M7.6).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-63 · Verifikasi terhadap hardcopy bertanda tangan",
        "UC-63 · R-MIG-06, R-SEC-11, R-REV-02, D-177, D-186, M7.5, M7.6",
        peserta,
        langkah,
        "Sumber kode: internal/document/migrate.go (VerifyMigration, openBaseline), internal/printout/service.go (UploadScan)",
    )


@diagram("U7-UC65-laporan-kinerja")
def uc65(nama):
    peserta = [
        ppap("hak L-5", "Penyusun atau supervisor"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "web", "Documents: PPAP performance; pilih Week, Month,\natau Year, tanggal, saringan engineer dan customer"),
        pesan("web", "api", "`GET /api/v1/performance?period=week&date=\n`&customer_id=&person_id=", mulai=True),
        sendiri("api", "izin L-5 (untuk customer bila disaring)"),
        sendiri("api", "periode: minggu Jumat sampai Kamis, bulan,\natau tahun (zona WIB)"),
        mulai("loop", "periode ini dan periode sebelumnya", "api", "db"),
        pesan("api", "db", "permintaan perubahan per pemicu (kunci laporan\nsumber perubahan, D-202) dan per mekanisme"),
        pesan("api", "db", "yokoten dan keputusannya; perubahan yang\nmasih terbuka di akhir periode"),
        pesan("api", "db", "revisi terbit beserta waktu diterima, edit pertama,\nsiap cetak, cetak untuk tanda tangan, scan,\ndan rilis (audit log, print_logs)"),
        akhir(),
        sendiri("api", "median dan jumlah per tahap, total dan per\norang; tanpa siap cetak: sampai dicetak\n(ASUMSI E-130); tren beberapa periode"),
        balas("api", "web", "200: ringkasan, tahap, per orang, banding\nperiode sebelumnya, tren"),
        mulai("opt", "Download weekly report", "ppap", "db"),
        pesan("ppap", "web", "Download weekly report"),
        pesan("web", "api", "`GET /api/v1/performance/export?period=...", mulai=True),
        sendiri("api", "izin L-5; hitungan yang sama;\ntulis .xlsx dengan excelize"),
        balas("api", "web", "200: berkas Excel"),
        akhir(),
        catatan(
            "Semua angka dihitung dari kejadian yang tercatat; tidak ada angka yang diketik dan tidak ada target (D-201). Laporan hanya membaca:\ntidak ada tulisan ke database. Tanda siap cetak berasal dari tombol Ready to print di draft (UC-43, D-202).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-65 · Lihat laporan kinerja PPAP Engineer",
        "UC-65 · D-197, D-201, D-202, E-130",
        peserta,
        langkah,
        "Sumber kode: internal/metrics/performance.go (Performance, compute), internal/metrics/export.go",
    )


def langkah_import(endpoint_template, endpoint_import, hak, baca, baris, simpan, hasil):
    """Langkah bersama tiga import Excel: unduh template, isi, Preview, Import."""
    return [
        pesan("ppap", "web", "Download the template"),
        pesan("web", "api", f"`GET {endpoint_template}", mulai=True),
        sendiri("api", f"izin {hak}; tulis template .xlsx (excelize)"),
        balas("api", "web", "200: berkas template"),
        pesan("ppap", "xl", "isi sheet, satu baris per data; simpan"),
        pesan("ppap", "web", "pilih berkas; Preview"),
        pesan("web", "api", f"`POST {endpoint_import}?commit=false\n`(multipart)", mulai=True),
        sendiri("api", f"izin {hak}; {baca}"),
        mulai("loop", "setiap baris", "api", "db"),
        pesan("api", "db", baris),
        akhir(),
        balas("api", "web", "200: laporan per baris (new, existing,\ninvalid dengan alasan); tidak ada yang disimpan"),
        pesan("ppap", "web", "periksa laporan; Import"),
        pesan("web", "api", f"`POST {endpoint_import}?commit=true\n`(multipart, berkas yang sama)", mulai=True),
        mulai("loop", "setiap baris baru yang benar", "api", "db"),
        pesan("api", "db", simpan),
        akhir(),
        balas("api", "web", hasil),
    ]


@diagram("U7-UC67-import-customer-model")
def uc67(nama):
    peserta = [ppap("hak E-11"), excel("template impor"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [pesan("ppap", "web", "Master data: Import customers and models")] + langkah_import(
        "/api/v1/master-data/import-template",
        "/api/v1/master-data/import",
        "E-11",
        "berkas paling besar 5 MB,\nsheet Customers dan Models, paling banyak\n2000 baris per sheet",
        "baca master yang ada. Customers: customer yang\nsudah ada: existing; Project Group ditunjuk kodenya\natau akan dibuat. Models: group model, model, part\nnumber; boleh merujuk baris sebelumnya",
        "satu transaksi per baris lewat layanan master\ndata biasa: INSERT project_groups, customers,\nmodel_groups, models, part_numbers; audit\nsama dengan layar",
        "200: laporan dengan yang dibuat per baris",
    ) + [
        catatan(
            "Data yang sudah ada dilewati dan tidak diubah, jadi berkas yang sama aman diunggah lagi sesudah reset database. Import ini tidak butuh\nMigration mode. Aturan, hak, dan audit log sama dengan mengisi Customers dan Models satu per satu (UC-03).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-67 · Import customer dan model dari Excel",
        "UC-67 · R-DOC-08, D-209, I5",
        peserta,
        langkah,
        "Sumber kode: internal/masterimport/masterimport.go (Template, Import, customerRow, modelRow)",
    )


@diagram("U7-UC68-import-proses")
def uc68(nama):
    peserta = [ppap("hak E-6"), excel("template impor"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [pesan("ppap", "web", "Template library: Import processes")] + langkah_import(
        "/api/v1/process-imports/template",
        "/api/v1/process-imports",
        "E-6",
        "berkas paling besar 5 MB,\nsheet Processes (nama, alias dipisah titik\nkoma, paling banyak 20)",
        "nama tampilan sudah ada: existing (alias yang\nbelum dimilikinya hanya disebut); nama atau\nalias milik proses lain: invalid",
        "Create seperti layar Processes: INSERT processes\ndan process_names (ID tetap, D-06); audit\nprocess.created; satu transaksi per baris",
        "200: laporan dengan proses yang dibuat",
    ) + [
        catatan(
            "Proses yang sudah ada tidak diubah: alias baru untuk proses itu ditambahkan di layar Processes (UC-04), bukan diam-diam lewat import.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-68 · Import nama proses dan alias dari Excel",
        "UC-68 · R-DOC-04, D-06, D-64, I2",
        peserta,
        langkah,
        "Sumber kode: internal/process/import.go (ImportTemplate, Import, importRow)",
    )


@diagram("U7-UC69-import-isi-process-template")
def uc69(nama):
    peserta = [ppap("hak E-6"), excel("template impor isi"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        catatan("Nama proses di-import dulu (UC-68).", "ppap", "web"),
        pesan("ppap", "web", "Template library: Import process template content"),
    ] + langkah_import(
        "/api/v1/process-template-imports/template",
        "/api/v1/process-template-imports",
        "E-6",
        "berkas paling besar 10 MB,\nsheet PFMEA dan Control Plan; kolom isi\nmengikuti versi format yang berlaku",
        "proses ada; cakupan (customer, group model,\nmodel) ada; poin yang sama sudah ada: existing;\nversi tujuan: draft, new_version, atau new_template",
        "versi terakhir terbit: buat versi berikutnya\nsebagai salinan dulu; AddSubprocess dan AddPoint\nke versi draft; audit sama dengan layar",
        "200: laporan dengan poin dan versi yang dibuat",
    ) + [
        catatan(
            "Preview tidak menyimpan apa pun, termasuk versi draft baru. Versi terbit tidak pernah diubah (M3.4). PFD tidak punya poin template\n(D-214), dan varian poin tetap ditambah di layar. Sesudahnya PPAP Engineer menerbitkan versinya di Process templates (UC-22).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-69 · Import isi process template dari Excel",
        "UC-69 · D-129, D-146, D-214, M3.4, I3",
        peserta,
        langkah,
        "Sumber kode: internal/template/process_import.go (ContentImportTemplate, ImportContent)",
    )
