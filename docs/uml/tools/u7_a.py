"""Sequence diagram U7 kelompok A (akses dan pengaturan): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py.
"""

from sequence_dasar import (
    BROWSER,
    DB,
    SERVER,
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


@diagram("U7-UC03-customer-model")
def uc03(nama):
    peserta = [ppap("hak E-11 (D-209)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Customers: Add a customer\n(kode dua huruf, nama, Project Group)"),
        pesan("web", "api", "`POST /api/v1/customers", mulai=True),
        sendiri("api", "sesi dari cookie; izin E-11 (D-209);\ngagal: 403"),
        pesan("api", "db", "cek kode bukan kode khusus (special_codes,\nmisalnya ZZ, E-12) dan Project Group ada"),
        balas("db", "api", "isian salah: 422, semua masalah sekaligus", selesai=False),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci advisory kode nomor: kode customer dan\nkode khusus berbagi posisi di nomor (E-12)"),
        pesan("api", "db", "INSERT customers, lalu INSERT customer_codes\n(kode pertama, berlaku sejak sekarang)"),
        catatan("Kode yang sedang atau pernah dipakai\ncustomer lain melanggar UNIQUE: 409\n(E-31, D-109).", "db"),
        pesan("api", "db", "audit customer.created; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created: customer beserta riwayat kode"),
        mulai("opt", "Change code", "ppap", "db"),
        pesan("ppap", "web", "ketik kode baru; Change code"),
        pesan("web", "api", "`POST /api/v1/customers/{customerId}/code", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris customer (FOR NO KEY UPDATE);\nkode sama dengan yang berlaku: 422"),
        pesan("api", "db", "kunci advisory kode nomor; tutup kode lama\n(valid_until = sekarang); INSERT kode baru;\nUPDATE customers.code"),
        pesan("api", "db", "audit customer.code_changed\n(sebelum, sesudah); COMMIT"),
        akhir(),
        balas("api", "web", "200: kode baru; kode lama tetap di riwayat"),
        catatan(
            "Nomor dokumen lama yang memakai kode lama tetap\ncocok dengan customer ini lewat riwayat kodenya (R-NUM-02).",
            "web",
            "db",
        ),
        akhir(),
        pesan("ppap", "web", "Models: pilih customer; tambah group model,\nmodel, lalu part number"),
        pesan("web", "api", "`POST /api/v1/model-groups\n`POST /api/v1/models\n`POST /api/v1/part-numbers", mulai=True),
        sendiri("api", "izin E-11; customer harus aktif; group\nharus milik customer yang sama (D-42)"),
        mulai("critical", "satu transaksi per permintaan", "api", "db"),
        pesan("api", "db", "INSERT model_groups / models / part_numbers;\naudit; COMMIT"),
        catatan("Nama group, nama model, dan part number\nunik per customer: 409 bila sudah dipakai.", "db"),
        akhir(),
        balas("api", "web", "201 Created"),
        catatan(
            "Customer, group, model, dan part number tidak pernah dihapus: ubah lewat PUT,\nnonaktifkan customer lewat PUT /api/v1/customers/{customerId} (E-09). Hanya field yang\nberubah yang dicatat di audit log. Melihat master data cukup hak L-2 (E-24, D-103).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-03 · Kelola customer, Project Group, group model, model, dan part number",
        "UC-03 · R-DOC-08, R-NUM-02, D-42, D-209, E-12, E-31",
        peserta,
        langkah,
        "Sumber kode: internal/customer/service.go (Create, ChangeCode), internal/product/service.go, sql/queries/numbering.sql (LockNumberCodes)",
    )


@diagram("U7-UC04-master-proses")
def uc04(nama):
    peserta = [ppap("hak E-6 (D-64)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Processes: Add a process\n(nama, alias satu per baris)"),
        pesan("web", "api", "`POST /api/v1/processes", mulai=True),
        sendiri("api", "izin E-6; nama wajib, paling panjang\n200 karakter; paling banyak 20 alias"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT processes: hanya ID tetap (uuidv7),\ntanpa nama (D-06, R-DOC-02)"),
        pesan("api", "db", "INSERT process_names: nama tampilan,\nlalu setiap alias"),
        catatan(
            "Kunci utama process_names adalah nama dalam huruf\nkecil: satu nama hanya menunjuk satu proses, sebagai\nnama atau alias, untuk semua customer (E-32, D-110).\nNama yang sudah dipakai: 409.",
            "db",
        ),
        pesan("api", "db", "audit process.created; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created: proses beserta alias"),
        mulai("opt", "Rename (ganti nama atau alias)", "ppap", "db"),
        pesan("ppap", "web", "ubah nama dan alias; Save"),
        pesan("web", "api", "`PUT /api/v1/processes/{processId}", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris proses; baca nama dan alias lama"),
        pesan("api", "db", "hapus alias lama, ganti nama tampilan,\npasang alias baru (urutan ini membuat nama\ndan alias bisa bertukar dalam satu perubahan)"),
        pesan("api", "db", "audit process.updated, hanya bila ada\nyang berubah; COMMIT"),
        akhir(),
        balas("api", "web", "200: nama baru"),
        akhir(),
        catatan(
            "Baris PFD, PFMEA, CP, dan process template menunjuk ID proses, jadi nama baru langsung tampil di mana-mana.\nProses tidak pernah dihapus (role aplikasi tanpa DELETE di processes). Import dari Excel: UC-68.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-04 · Kelola master proses",
        "UC-04 · R-DOC-04, R-DOC-02, D-06, D-64, E-32 (D-110)",
        peserta,
        langkah,
        "Sumber kode: internal/process/service.go (Create, Update), sql/migrations/00006_create_processes.sql",
    )


@diagram("U7-UC05-jenis-dokumen-perubahan")
def uc05(nama):
    peserta = [ppap("hak E-11 (D-209)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Document types: ubah kode pabrik,\npola nomor, atau digit revisi; Save"),
        pesan("web", "api", "`PUT /api/v1/number-settings", mulai=True),
        sendiri("api", "izin E-11; kode pabrik satu huruf; pola memuat\n{prefix}, {customer}, {seq} masing-masing\nsekali; digit revisi 1 sampai 3; salah: 422"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris number_settings; UPDATE;\naudit number_settings.updated; COMMIT"),
        akhir(),
        balas("api", "web", "200: pengaturan baru"),
        catatan("Hanya untuk nomor baru: nomor yang sudah\nterdaftar disimpan sebagai teks dan tidak\ndihitung ulang (R-NUM-02, D-111).", "api"),
        pesan("ppap", "web", "tambah jenis dokumen (nama, huruf),\nmisalnya Work Instruction"),
        pesan("web", "api", "`POST /api/v1/document-types", mulai=True),
        pesan("api", "db", "INSERT document_types; audit\ndocument_type.created; COMMIT"),
        balas("api", "web", "201: awalan = kode pabrik + huruf (SH, SF, SC)"),
        pesan("ppap", "web", "tambah kode khusus (dua atau tiga huruf),\nmisalnya ZZ untuk dokumen umum"),
        pesan("web", "api", "`POST /api/v1/special-codes", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci advisory kode nomor (sama dengan\nUC-03); kode pernah dipakai customer: 409"),
        pesan("api", "db", "INSERT special_codes; audit; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created"),
        pesan("ppap", "web", "Change types: ganti nama jenis perubahan,\ntambah atau matikan sumber perubahan,\nganti nama kategori 4M"),
        pesan("web", "api", "`PUT /api/v1/change-types/{changeTypeId}\n`POST /api/v1/change-sources\n`PUT /api/v1/change-sources/{changeSourceId}\n`PUT /api/v1/four-m-categories/{fourMCategoryId}", mulai=True),
        sendiri("api", "izin E-11; sumber milik mekanisme sistem\n(misalnya Yokoten) tidak bisa dimatikan:\n422 (E-36, D-113)"),
        pesan("api", "db", "simpan; audit hanya bila ada yang berubah;\nCOMMIT"),
        balas("api", "web", "200 atau 201"),
        catatan(
            "Jenis perubahan tetap tiga (isi, layout saja, administratif, R-TPL-10): hanya namanya yang diganti.\nSumber perubahan nonaktif tetap tampil, karena perubahan lama masih menunjuknya (R-CHG-06).\nRute approval per jenis perubahan diatur di UC-06.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-05 · Kelola jenis dokumen, jenis perubahan, dan sumber perubahan",
        "UC-05 · R-NUM-01, R-NUM-02, R-TPL-10, R-CHG-06, D-111, E-12, E-36",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/service.go (UpdateSettings, CreateDocumentType, CreateSpecialCode), internal/change/service.go",
    )


@diagram("U7-UC06-rute-approval")
def uc06(nama):
    peserta = [ppap("hak E-11 (D-209)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Positions: catat pemegang jabatan\n(orang, dan Project Group bila per group)"),
        pesan("web", "api", "`POST /api/v1/positions/{positionId}/holders", mulai=True),
        sendiri("api", "izin E-11; orang dari daftar kandidat\n(akun kerja aktif); Project Group wajib\nuntuk Project Leader dan Project Engineer"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris jabatan (E-38, D-115); jabatan\nsatu pemegang yang sudah terisi: 409"),
        pesan("api", "db", "INSERT position_holders; audit\nposition.holder_added; COMMIT"),
        akhir(),
        balas("api", "web", "201: pemegang tercatat"),
        catatan("Pemegang jabatan Project Group menentukan\ncakupan hak Project Leader dan Project\nEngineer (D-71) dan siapa Verifikator (D-51).", "api"),
        pesan("ppap", "web", "Approval routes: tambah atau ubah rute\n(nama, slot berurutan, judul cetak,\njabatan per slot)"),
        pesan("web", "api", "`POST /api/v1/approval-routes\n`PUT /api/v1/approval-routes/{approvalRouteId}", mulai=True),
        sendiri("api", "satu Prepared, lalu satu Checked, lalu satu\natau lebih Approved; paling banyak 10 slot;\nsetiap slot punya jabatan yang ada; salah: 422"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "PUT: kunci rute, hapus slot lama;\nINSERT route_slots dan route_slot_positions\nmenurut urutan; audit; COMMIT"),
        akhir(),
        balas("api", "web", "200 atau 201: rute dengan slot"),
        catatan("Snapshot revisi hanya menyimpan ID dan nama\nrute; slot dan pemegangnya dibaca saat dicetak.\nPembekuan rute (R-APR-11) belum dibangun (E-110).", "api"),
        pesan("ppap", "web", "Customers: pilih rute default customer;\nChange types: rute per jenis perubahan"),
        pesan("web", "api", "`PUT /api/v1/customers/{customerId}/default-route\n`PUT /api/v1/change-types/{changeTypeId}/approval-route", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris; rute tidak ada: 422; simpan ID rute;\naudit customer.default_route_changed atau\nchange_type.route_changed; COMMIT"),
        akhir(),
        balas("api", "web", "200"),
        catatan(
            "Dokumen memakai rutenya sendiri, dipilih saat dokumen dibuat: rute default customer, atau rute lain dengan alasan\n(R-APR-09, D-116). Rute per jenis perubahan disimpan (D-112), tetapi belum dipakai saat cetak, karena urutan\nprioritasnya masih [OPEN] (E-35). Customer menunjuk ID rute, jadi nama rute boleh diganti (D-47).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-06 · Kelola rute approval",
        "UC-06 · R-APR-08, R-APR-09, R-APR-11, R-APR-15, E-110, D-47, D-54, D-112, D-116, D-209",
        peserta,
        langkah,
        "Sumber kode: internal/approval/service.go (AddHolder, CreateRoute, UpdateRoute), internal/customer/service.go (SetDefaultRoute), internal/change/service.go (SetApprovalRoute)",
    )


@diagram("U7-UC09-dokumen-terkait")
def uc09(nama):
    peserta = [ppap("hak E-6 (ASUMSI E-96)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Referenced documents: tambah dokumen\n(nomor, judul, level, revisi, tanggal revisi)"),
        pesan("web", "api", "`POST /api/v1/referenced-documents", mulai=True),
        sendiri("api", "izin E-6; nomor hanya huruf, angka, dan\nstrip (misalnya SW-ZZ-103); salah: 422"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT referenced_documents; nomor sudah\nada di daftar: 409; audit; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created"),
        pesan("ppap", "web", "Processes: jadikan bawaan satu proses,\numum atau per customer, group model, model"),
        pesan("web", "api", "`POST /api/v1/referenced-documents/{refDocId}/links", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; proses harus ada; INSERT\nreferenced_document_links; tautan kembar\nuntuk cakupan yang sama: 409; audit; COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen beserta tautannya"),
        catatan(
            "Saat CP dirakit (UC-30), kolom Relevant Document baris pertama setiap proses diisi nomor yang tertaut ke\nproses itu dan berlaku untuk model dokumen, dijumlahkan dari semua cakupan (D-129, D-156).",
            "ppap",
            "db",
        ),
        mulai("opt", "baris diketik sendiri atau master diubah", "ppap", "db"),
        pesan("ppap", "web", "di dokumen: Fill relevant documents"),
        pesan("web", "api", "`POST /api/v1/documents/{documentId}/references", mulai=True),
        sendiri("api", "izin E-2 untuk customer dokumen"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; isi sel kosong baris pertama\nsetiap proses, per bagian PCB (D-155);\nsel yang berisi tidak ditimpa"),
        pesan("api", "db", "audit document.references_filled\n(jumlah baris); COMMIT"),
        akhir(),
        balas("api", "web", "200: dokumen terbaru"),
        akhir(),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-09 · Kelola master dokumen terkait",
        "UC-09 · R-DOC-11, D-129, D-130, D-155, D-156",
        peserta,
        langkah,
        "Sumber kode: internal/template/refdoc.go (Create, AddLink, ReferencedNumbers), internal/document/refs.go (FillReferences)",
    )
