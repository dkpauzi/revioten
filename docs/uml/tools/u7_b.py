"""Sequence diagram U7 kelompok B (penomoran dan template): use case PPAP Engineer.

Satu diagram per use case. Isinya diambil dari kode (D-80) dan ditulis dengan
mesin di sequence_dasar.py. Dijalankan lewat gambar_u7.py. UC-10 dan UC-23
digambar di gambar_u7.py (U7-1 dan U7-2).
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


@diagram("U7-UC11-nomor-set")
def uc11(nama):
    peserta = [ppap("hak E-1", "Penyusun"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Numbers: pilih customer dan revisi awal;\nRegister as a set (sudah dicentang); Register"),
        sendiri("web", "buat Idempotency-Key baru (UUID)"),
        pesan("web", "api", "`POST /api/v1/document-numbers/sets\n`Idempotency-Key: <uuid>", mulai=True),
        sendiri("api", "izin E-1 untuk customer ini; customer aktif;\nrevisi awal sesuai digit revisi; salah: 422"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci customer (FOR SHARE), baca kode berlaku;\nINSERT number_batches ON CONFLICT DO NOTHING"),
        catatan("Kunci yang sudah dipakai: alur kirim ulang\nseperti U7-1 (200 bila sama, 422 bila beda).", "db"),
        mulai("loop", "PFD, PFMEA, CP menurut urutan ID jenis", "api", "db"),
        pesan("api", "db", "kunci penghitung: INSERT number_counters\nON CONFLICT DO UPDATE ... RETURNING last_value"),
        balas("db", "api", "nilai terakhir jenis itu", selesai=False),
        akhir(),
        sendiri("api", "nomor berjalan set = nilai terakhir\ntertinggi + 1"),
        mulai("loop", "setiap jenis", "api", "db"),
        pesan("api", "db", "INSERT document_numbers status Skipped untuk\nnomor yang dilewati penghitung yang tertinggal"),
        pesan("api", "db", "INSERT nomor set (Reserved, revisi awal);\npenghitung = nomor set (tidak pernah turun);\naudit document_number.registered"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "201 Created: tiga nomor dengan nomor berjalan sama"),
        catatan(
            "Contoh: penghitung PFD 005, PFMEA 007, CP 007. Set mendapat 008; PFD 006 dan 007 dicatat Skipped, jadi register tetap tanpa lubang\n(R-NUM-03) dan nomor itu tidak pernah diberikan lagi (ASUMSI E-64). Urutan kunci sama dengan impor (UC-14), supaya tidak deadlock.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-11 · Daftarkan nomor sebagai set",
        "UC-11 · R-NUM-03, R-NUM-05, R-POR-01, ASUMSI E-63, E-64",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/set.go (RegisterSet), sql/queries/document_numbers.sql (LockCounter, SetCounter)",
    )


@diagram("U7-UC13-status-nomor")
def uc13(nama):
    peserta = [ppap("hak E-8", "Dokumen kontrol"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Numbers: saring register; pada satu nomor\ntekan Void (alasan wajib) atau Make obsolete"),
        mulai("alt", "Void", "web", "db"),
        pesan("web", "api", "`POST /api/v1/document-numbers/{documentNumberId}/void", mulai=True),
        lain("Make obsolete"),
        pesan("web", "api", "`POST /api/v1/document-numbers/{documentNumberId}/obsolete"),
        akhir(),
        pesan("api", "db", "baca nomor beserta customernya"),
        balas("db", "api", "nomor; tidak ada: izin diperiksa dulu, lalu 404", selesai=False),
        sendiri("api", "izin E-8 untuk customer nomor itu: 403;\nalasan wajib untuk Void, paling panjang\n500 karakter (ASUMSI E-68): 422"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris document_numbers; baca status terkini"),
        catatan("Void hanya dari Reserved atau In use.\nObsolete hanya dari Released.\nStatus lain: 409.", "db"),
        pesan("api", "db", "UPDATE status, alasan, dan waktu perubahan"),
        pesan("api", "db", "audit document_number.voided atau\ndocument_number.obsoleted; COMMIT"),
        akhir(),
        balas("api", "web", "200: nomor dengan status baru"),
        balas("web", "ppap", "register diperbarui", selesai=False),
        catatan(
            "Nomor tidak pernah dihapus atau dipakai ulang: role aplikasi tidak punya DELETE di document_numbers, dan penghitung\ntidak pernah turun (R-NUM-04). Melihat register (UC-12) cukup hak L-2.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-13 · Ubah status nomor (Void, Obsolete)",
        "UC-13 · R-NUM-04, ASUMSI E-68",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/registry.go (Void, MakeObsolete, changeStatus)",
    )


@diagram("U7-UC14-impor-nomor-lama")
def uc14(nama):
    peserta = [
        ppap("hak E-8", "Dokumen kontrol"),
        Peserta("xl", "Microsoft Excel", "register lama atau\ntemplate impor"),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        mulai("alt", "tempel kolom nomor dari register Excel", "ppap", "db"),
        pesan("ppap", "web", "Import legacy numbers: pilih customer dan status\n(Released atau Reserved); tempel tiga kolom\nPFD, PFMEA, CP (satu set per baris); Preview"),
        pesan("web", "api", "`POST /api/v1/document-number-imports\n`(dry_run: true, one_set)", mulai=True),
        lain("berkas Excel (I4, boleh beberapa customer)"),
        pesan("ppap", "web", "Download the template\n(GET .../document-number-imports/template)"),
        pesan("ppap", "xl", "isi sheet Numbers: Customer code, PFD,\nPFMEA, CP, Status per baris; simpan"),
        pesan("ppap", "web", "pilih berkas; Preview the file"),
        pesan("web", "api", "`POST /api/v1/document-number-imports/file?commit=false"),
        sendiri("api", "baca sheet Numbers (excelize),\nkelompokkan baris per customer"),
        akhir(),
        sendiri("api", "izin E-8 untuk customer; paling banyak 5000\nbaris (ASUMSI E-65); urai nomor menurut pola:\nrevisi di akhir nomor menjadi revisi awal (D-225)"),
        mulai("critical", "satu transaksi per customer", "api", "db"),
        pesan("api", "db", "kunci kode customer (kode lama dan baru);\nkode customer lain dilaporkan (R-POR-01)"),
        pesan("api", "db", "kunci penghitung menurut kode lalu ID jenis;\ntandai nomor yang sudah ada (dilewati)"),
        pesan("api", "db", "INSERT document_numbers dengan teks asli,\nsatu batch per baris (D-216); audit\ndocument_number.imported per nomor"),
        pesan("api", "db", "naikkan penghitung ke nomor tertinggi;\nsusun laporan: lubang, ganda, set tidak sejajar"),
        mulai("alt", "Preview atau tidak ada nomor baru", "api", "db"),
        pesan("api", "db", "ROLLBACK: laporan tetap dikirim"),
        lain("Import"),
        pesan("api", "db", "COMMIT"),
        akhir(),
        akhir(),
        balas("api", "web", "200: laporan per baris dan per jenis"),
        pesan("ppap", "web", "periksa laporan; Import (atau Import the file)"),
        catatan(
            "Import mengulang permintaan yang sama dengan dry_run false atau commit=true. Nomor yang sudah ada dilewati, jadi berkas\nyang sama aman diunggah lagi. Lubang dan ganda hanya dilaporkan, tidak dinomori ulang, karena nomor lama mungkin\nsudah dipegang customer (R-NUM-06, RK-24). Nomor ganda masuk sekali dari baris pertamanya (ASUMSI E-66).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-14 · Impor nomor lama",
        "UC-14 · R-NUM-06, R-POR-01, D-216, D-225, ASUMSI E-65, E-66, E-67",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/import.go (Import, importRows), internal/numbering/import_file.go",
    )


@diagram("U7-UC20-format-template")
def uc20(nama):
    peserta = [ppap("hak E-11 (D-209)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Format templates: Add a format template\n(jenis dokumen, metodologi, metode risiko,\nkosong atau salinan versi lain)"),
        pesan("web", "api", "`POST /api/v1/format-templates", mulai=True),
        sendiri("api", "izin E-11; hanya PFD, PFMEA, CP (R-TPL-01);\nmetode risiko RPN, AP, atau none; salinan\nharus dari jenis dokumen yang sama"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT format_templates dan versi 1 draft;\nsalinan: setiap field mendapat ID baru\nmilik template baru; RPN dan AP: skala 1 sampai 10"),
        pesan("api", "db", "audit format_template.created; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created: template dengan versi 1 draft"),
        pesan("ppap", "web", "ubah versi draft: label kolom, wajib,\nsembunyikan, urutan, tambah kolom,\nteks tabel skala, simbol, aturan sorot"),
        pesan("web", "api", "`POST .../format-template-versions/{formatVersionId}/fields\n`PUT  .../fields/{formatFieldId}\n`PUT  .../rating-criteria\n`PUT  .../symbols\n`PUT  /api/v1/format-template-versions/{formatVersionId}", mulai=True),
        mulai("critical", "satu transaksi per perubahan", "api", "db"),
        pesan("api", "db", "kunci versi; versi terbit: 409 (buat versi baru)"),
        pesan("api", "db", "simpan perubahan; audit hanya bila ada\nyang berubah; COMMIT"),
        akhir(),
        balas("api", "web", "200: versi lengkap"),
        catatan(
            "Kolom punya ID tetap; label hanya tampilan (R-TPL-02). Area dan jenis kolom tidak bisa diubah, jadi isi baris yang\nsudah ada tetap sah. Simbol tidak dihapus, karena baris bisa memakainya (R-TPL-11). Kolom nomor operasi, proses,\nProcess Flow, dan nomor karakteristik terisi otomatis (D-122, D-222). Versi bermetode AP: tabel AP diubah lewat\nPUT .../ap-rules (D-134). Menerbitkan versi: UC-22.",
            "ppap",
            "db",
        ),
        mulai("opt", "Hide", "ppap", "db"),
        pesan("ppap", "web", "Hide (atau Show this template)"),
        pesan("web", "api", "`PUT /api/v1/format-templates/{formatTemplateId}/hidden", mulai=True),
        pesan("api", "db", "kunci template; simpan; audit; COMMIT"),
        balas("api", "web", "200: tidak ditawarkan untuk pilihan baru (D-218)"),
        akhir(),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-20 · Kelola format template",
        "UC-20 · R-TPL-01, R-TPL-02, R-TPL-11, D-122, D-134, D-218, D-222",
        peserta,
        langkah,
        "Sumber kode: internal/template/service.go (CreateFormatTemplate, editVersion, SetFormatTemplateHidden)",
    )


@diagram("U7-UC21-process-template")
def uc21(nama):
    peserta = [ppap("hak E-6 (D-64)"), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("ppap", "web", "Process templates: pilih proses (dari UC-04);\nAdd process template"),
        pesan("web", "api", "`POST /api/v1/process-templates", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT process_templates dan versi 1 draft\nkosong; satu proses hanya satu template\n(D-129, E-72): 409; audit; COMMIT"),
        akhir(),
        balas("api", "web", "201 Created"),
        pesan("ppap", "web", "tambah sub-proses; pada satu sub-proses\ntekan Points: teks poin, jenis dokumen,\nUse point for (cakupan), isi kolom"),
        pesan("web", "api", "`POST .../process-template-versions/{processVersionId}/subprocesses\n`POST .../process-template-versions/{processVersionId}/points", mulai=True),
        sendiri("api", "izin E-6; poin hanya untuk PFMEA atau CP,\nkarena PFD diisi per dokumen (D-214): 422;\nbatas jumlah sub-proses dan poin"),
        mulai("critical", "satu transaksi per perubahan", "api", "db"),
        pesan("api", "db", "kunci versi; versi terbit: 409"),
        pesan("api", "db", "cek cakupan: umum, customer, group model,\natau model (D-129); INSERT subprocess\natau point (isi JSONB); audit; COMMIT"),
        akhir(),
        balas("api", "web", "200: versi lengkap"),
        mulai("opt", "Add variant (teks khusus cakupan lebih sempit)", "ppap", "db"),
        pesan("ppap", "web", "pada satu poin: Add variant\n(customer, group model, atau model)"),
        pesan("web", "api", "`POST .../points/{pointId}/variants", mulai=True),
        pesan("api", "db", "varian harus lebih sempit dan di dalam\ncakupan poin asal; satu cakupan satu varian;\nINSERT; audit; COMMIT"),
        balas("api", "web", "200"),
        akhir(),
        pesan("ppap", "web", "Points for one model: pilih customer dan model"),
        pesan("web", "api", "`GET .../process-template-versions/{processVersionId}/resolved?model_id=", mulai=True),
        sendiri("api", "izin L-2 untuk customer model; varian\nyang paling spesifik menang (R-TPL-03)"),
        balas("api", "web", "poin yang berlaku untuk model itu"),
        catatan(
            "Sub-proses, poin, dan varian bisa diganti nama, dipindah, dan disembunyikan lewat PUT, tetapi tidak dihapus,\nkarena dokumen menunjuk ID-nya (R-TPL-04). Menerbitkan versi: UC-22. Import isi dari Excel: UC-69.",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-21 · Kelola process template",
        "UC-21 · R-TPL-03, R-TPL-04, D-39, D-64, D-129, D-214",
        peserta,
        langkah,
        "Sumber kode: internal/template/process_service.go (CreateProcessTemplate, AddSubprocess, AddPoint, AddVariant, ResolvePoints)",
    )


@diagram("U7-UC22-terbitkan-versi")
def uc22(nama):
    peserta = [
        ppap("hak E-6 atau E-11"),
        Peserta("sup", "PPAP Engineer\nSupervisor", "hak V-3 (D-139)", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "web", "Format templates atau Process templates:\nPublish version N; jawab OK"),
        mulai("alt", "process template, atau format tanpa metode AP", "ppap", "db"),
        pesan("web", "api", "`POST /api/v1/process-template-versions/{processVersionId}/publish\n`POST /api/v1/format-template-versions/{formatVersionId}/publish", mulai=True),
        sendiri("api", "izin E-6 (process) atau E-11 (format);\npenyusun draft boleh menerbitkan sendiri (D-143)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci versi (kunci yang sama dengan edit,\njadi edit yang berjalan selesai dulu)"),
        pesan("api", "db", "status bukan draft: 409; UPDATE status\npublished; audit ..version_published; COMMIT"),
        akhir(),
        balas("api", "web", "200: versi terbit, hanya bisa dibaca"),
        lain("format bermetode AP (membawa tabel AP)"),
        pesan("sup", "web", "Publish version N"),
        pesan("web", "api", "`POST /api/v1/format-template-versions/{formatVersionId}/publish", mulai=True),
        sendiri("api", "izin V-3; orang yang terakhir mengubah\nversi tidak boleh menerbitkan: 409"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci versi; catat persetujuan orang ini"),
        mulai("alt", "aturan persetujuan belum terpenuhi", "api", "db"),
        pesan("api", "db", "audit format_template.version_approved\n(sisa yang menunggu); COMMIT"),
        lain("terpenuhi (bawaan: semua pemegang V-3, D-148)"),
        pesan("api", "db", "UPDATE status published; audit; COMMIT"),
        akhir(),
        akhir(),
        balas("api", "web", "200"),
        akhir(),
        catatan(
            "Versi terbit dijaga trigger database (migrasi 00016): UPDATE pada isi versi terbit ditolak dengan SQLSTATE 55000,\njuga bila layanan dilewati. Satu template paling banyak punya satu draft.",
            "ppap",
            "db",
        ),
        pesan("ppap", "web", "New version"),
        pesan("web", "api", "`POST /api/v1/process-templates/{processTemplateId}/versions\n`POST /api/v1/format-templates/{formatTemplateId}/versions", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci template; versi terakhir masih draft: 409;\nsalin isi versi terbit terakhir dengan ID yang\nsama (R-TPL-02, R-TPL-04); audit; COMMIT"),
        akhir(),
        balas("api", "web", "201: draft versi N+1"),
        catatan(
            "ID yang sama membuat dokumen yang menunjuk kolom atau poin tetap tersambung. Versi terbit process template\nlalu bisa dipropagasikan ke dokumen (UC-23, U7-2).",
            "ppap",
            "db",
        ),
    ]
    return gambar_uc(
        nama,
        "U7 · UC-22 · Terbitkan versi template",
        "UC-22 · R-TPL-02, R-TPL-04, R-TPL-05, D-139, D-143, D-148",
        peserta,
        langkah,
        "Sumber kode: internal/template/version.go (PublishFormatVersion, PublishProcessVersion, NewFormatVersion, NewProcessVersion), sql/migrations/00016",
    )
