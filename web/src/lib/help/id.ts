// Buku panduan pengguna, bahasa Indonesia (D-141). Bentuk dan penandanya
// dijelaskan di content.ts. Setiap perubahan di sini dibuat juga di en.ts.
import type { HelpContent } from './content.ts';
import { pathsId } from './paths-id.ts';

export const helpId: HelpContent = {
	title: 'Panduan pengguna',
	intro:
		'Pilih pekerjaan Anda. Langkahnya berurutan, dari awal sampai dokumen terbit, dan menyebut siapa yang mengerjakannya. Nama yang dicetak tebal adalah nama yang Anda lihat di layar. Penjelasan setiap layar ada di daftar isi sesudahnya.',
	pathsTitle: 'Pilih pekerjaan Anda',
	beforeTitle: 'Sebelum mulai',
	samePerson: 'Boleh orang yang sama',
	otherPerson: 'Harus orang lain',
	resultLabel: 'Hasil',
	detailsLabel: 'Rincian',
	doneTitle: 'Selesai bila',
	paths: pathsId,
	contentsTitle: 'Daftar isi',
	whoLabel: 'Siapa',
	tipsTitle: 'Perlu diketahui',
	print: 'Cetak panduan ini',
	chapters: [
		{
			id: 'login',
			title: 'Login dan mengganti kata sandi',
			who: 'Semua pengguna',
			intro: 'Semua halaman butuh login. Akun baru mendapat kata sandi sementara dari admin dan wajib menggantinya saat login pertama.',
			steps: [
				'Buka alamat sistem di browser. Halaman {loginTitle} tampil.',
				'Isi {loginName} dan {loginPassword}, lalu tekan {loginSubmit}. Tekan ikon mata ({loginShow}) di kotak kata sandi untuk memeriksa ketikan Anda.',
				'Saat login pertama, halaman {passwordTitle} terbuka sendiri. Isi {passwordCurrent} dengan kata sandi sementara.',
				'Isi {passwordNew} dan {passwordConfirm} dengan kata sandi Anda sendiri, minimal 8 karakter, lalu tekan {passwordSave}.',
				'Untuk mengganti kata sandi di lain waktu, tekan nama Anda di bilah atas, lalu {navAccount}.',
				'Bila sudah selesai, tekan {logout}.'
			],
			image: 'login',
			imageAlt: 'Halaman login dengan isian nama login dan kata sandi.',
			tips: [
				'Kalimat pendek mudah diingat dan sulit ditebak, misalnya empat kata sehari-hari.',
				'Kata sandi yang memuat nama login, nama Anda, atau kata sandi yang sangat umum akan ditolak.',
				'Setelah 10 kali salah kata sandi berturut-turut, akun dikunci 15 menit.'
			]
		},
		{
			id: 'screen',
			title: 'Layar: menu, bahasa, dan notifikasi',
			who: 'Semua pengguna',
			intro: 'Bilah atas sama di setiap halaman. Menu hanya menampilkan halaman yang boleh dibuka akun Anda.',
			steps: [
				'Kelompok menu mengikuti pekerjaan: {navGroupDocuments} untuk menyusun dan membaca dokumen, {navGroupChanges} dari permintaan sampai tanda tangan, {navGroupReports} untuk angka, {navGroupTemplates}, {navGroupMaster}, dan, untuk admin, {navGroupAdmin}. Tekan satu kelompok untuk melihat halamannya beserta keterangan pendeknya. Kelompok yang hanya berisi satu halaman untuk akun Anda langsung menampilkan nama halaman itu.',
				'Ungu berarti bisa ditekan. Tombol berbingkai ungu, atau ungu penuh untuk aksi utama. Teks ungu bergaris bawah membuka halaman lain. Teks hitam atau abu-abu, dan label bertitik seperti Draft atau Terbit, tidak bisa ditekan.',
				'Di HP atau tablet menu dilipat. Tekan {navMenu} untuk membukanya.',
				'Tekan [[EN]] atau [[ID]] di bilah atas untuk mengganti bahasa layar.',
				'Setelah Anda menyimpan sesuatu, pesan muncul di halaman dan sebagai pop-up di pojok kanan atas. Hijau berarti berhasil; merah berarti gagal. Klik pop-up untuk menutupnya.',
				'Tekan {navHelp} di bilah atas untuk membuka panduan ini.'
			]
		},
		{
			id: 'home',
			title: 'Beranda: mulai bekerja dan lihat apa yang menunggu',
			who: 'Semua pengguna (admin melihat Kesehatan web)',
			intro: 'Beranda menampilkan pekerjaan yang boleh dilakukan akun Anda, jadi kartu dua orang bisa berbeda.',
			steps: [
				'Tekan satu kartu untuk mulai: {homeRegister}, {documentCreateTitle}, {navLegacy}, {homeRevise}, {homeFind}, atau {homePrint}. {navLegacy} hanya tampil selama {settingsMigration} menyala.',
				'{documentCreateTitle} membuka halaman semua dokumen. Pilih customer, dan formulirnya langsung terbuka.',
				'{homeRevise} membuka {navChanges}, karena dokumen terbit hanya direvisi sesudah perubahannya diterima.',
				'{homePrint} membuka daftar dokumen. Pilih customer, lalu tekan {printTitle} di baris dokumennya.',
				'Menunggu Anda berisi pekerjaan yang bisa Anda kerjakan sekarang. Tekan {homeOpen} untuk membukanya.',
				'Menunggu orang lain berisi pekerjaan Anda sendiri yang sekarang menunggu orang lain: tanda tangan, verifikasi perubahan, konfirmasi review, pencatatan rilis dokumen yang sudah ditandatangani, atau pemeriksaan dokumen lama. Isinya hilang sesudah orang itu mengerjakannya.',
				'{homeRecent} menyimpan lima dokumen terakhir yang dibuka akun Anda, dengan statusnya saat ini. Isinya sama di komputer mana pun, dan hanya Anda yang melihatnya.'
			],
			image: 'home',
			imageAlt: 'Halaman Beranda dengan kartu, Menunggu Anda, dan Menunggu orang lain.',
			tips: ['Dokumen yang Anda susun sendiri tidak pernah meminta Anda mencatat rilisnya. Orang lain yang mencatatnya, jadi dokumen itu tampil di Menunggu orang lain.']
		},
		{
			id: 'accounts',
			title: 'Akun dan peran',
			who: 'Admin',
			intro: 'Setiap orang bekerja dengan akunnya sendiri. Peran menentukan apa yang boleh dilakukan sebuah akun; semua akun sudah bisa melihat.',
			steps: [
				'Buka {navGroupAdmin}, lalu {navAccounts}.',
				'Pilih {accountPersonNew} dan isi {accountPersonName}. Untuk orang yang sudah punya akun, pilih {accountPersonExisting}.',
				'Pilih {accountKindWork} untuk pekerjaan sehari-hari. Pilih {accountKindAdmin} hanya untuk tugas admin.',
				'Isi {accountLogin}, misalnya [[ppap.engineer]].',
				'Centang {accountRoles} orang itu dan pilih cakupan setiap peran: {scopeAll} atau {scopeOwnProjectGroup}.',
				'Tekan {accountCreate}.',
				'Kata sandi sementara tampil di bagian atas halaman dan di pop-up, dan otomatis disalin ke clipboard. Tempel di tempat Anda mengirimkannya ke orangnya, atau tekan {accountCopyPassword}.',
				'Di daftar akun, pakai {accountEditRoles}, {accountResetPassword}, atau {accountDisable} untuk akun yang sudah ada.'
			],
			image: 'accounts',
			imageAlt: 'Halaman Akun dengan kotak kata sandi sementara di atas formulir.',
			tips: [
				'{rolePpapEngineer}: menyusun, mencetak, mencatat rilis, mengelola template dan nomor, dan memasukkan dokumen lama. {rolePpapEngineerSupervisor}: sama, ditambah memverifikasi perubahan dan menerbitkan form set serta tabel AP.',
				'{roleProjectLeader}: menyusun, mencetak, memverifikasi perubahan, dan memeriksa dokumen lama untuk customer di Project Group sendiri; cakupannya terpilih otomatis. {roleManager}: menandatangani dan melihat laporan kinerja. [[Pemohon perubahan]]: membaca dokumen terbit, mengajukan perubahan, dan melacak permintaannya sendiri. Akun tanpa peran hanya membaca dokumen terbit dan register nomor.',
				'Admin menentukan isi setiap peran di {navRoles}, dan bisa menambah peran di sana.',
				'{roleProjectLeader} bawaannya dibatasi ke Project Group sendiri. Untuk Project Leader yang membantu Project Group lain, pilih {scopeAll}: orang itu lalu juga bisa menandatangani dan memverifikasi untuk Project Group itu.',
				'Kata sandi sementara hanya tampil satu kali. Bila hilang, atur ulang kata sandi akun itu.',
				'Akun admin tidak memegang peran kerja. Pemegangnya memakai akun kerja terpisah untuk pekerjaan sehari-hari.',
				'Akun tidak pernah dihapus, hanya dinonaktifkan.',
				'Untuk membuat banyak akun sekaligus, misalnya sesudah database direset, buka {navAccounts} dan tekan {accountsImportLink}. Tekan {accountImportTemplate}, isi berkas Excel-nya, pilih berkas itu, lalu tekan {accountImportPreview}. {accountImportPreview} bisa kapan saja; sebelum {accountImportRun}, nyalakan {settingsMigration} di {navSettings}. Login yang sudah ada dilewati. Setiap akun hasil import mendapat password sementara password123, wajib menggantinya saat login pertama, dan password itu kedaluwarsa 7 hari.'
			]
		},
		{
			id: 'customers',
			title: 'Project group, customer, dan model',
			who: 'PPAP Engineer',
			intro: 'Customer dan model dipakai di semua bagian lain, jadi dibuat lebih dulu. Project group harus ada sebelum customernya.',
			steps: [
				'Buka {navGroupMaster}, lalu {navCustomers}.',
				'Di bagian {projectGroupsTitle}, isi {projectGroupCode} (misalnya [[GR1]]) dan {projectGroupName}, lalu tekan {projectGroupAdd}.',
				'Di bagian {customerAddTitle}, isi {customerCode} dengan dua huruf, isi {customerName}, pilih {customerProjectGroup}, lalu tekan {customerSave}.',
				'Buka {navGroupMaster}, lalu {navModels}, dan pilih {modelsCustomer}.',
				'Isi {modelGroupName} dan tekan {modelGroupAdd}. Group model boleh tidak dibuat.',
				'Isi {modelName}, pilih {modelGroup} atau biarkan tanpa group, lalu tekan {modelAdd}.',
				'Untuk menambah part number, pilih modelnya, isi {partNumber}, lalu tekan {partNumberAdd}.'
			],
			image: 'customers',
			imageAlt: 'Halaman Customer dengan project group dan daftar customer.',
			tips: [
				'Kode customer menjadi bagian dari setiap nomor dokumen, misalnya SC-AB-001.',
				'Customer tidak pernah dihapus. Pakai {customerEdit} untuk menonaktifkannya, atau {customerChangeCode} untuk mengganti kodenya; kode lama tetap tercatat.',
				'Untuk menambah banyak customer dan model sekaligus, misalnya sesudah database direset, buka {navCustomers} dan tekan {customersImportLink}. Tekan {masterImportTemplate}, isi sheet Customers dan Models, pilih berkasnya, tekan {masterImportPreview}, lalu {masterImportRun}. Data yang sudah ada dilewati.'
			]
		},
		{
			id: 'positions',
			title: 'Jabatan dan rute approval',
			who: 'PPAP Engineer',
			intro: 'Jabatan mengikuti bagan organisasi. Rute approval berisi siapa yang menandatangani dokumen cetak, sesuai urutan tanda tangan.',
			steps: [
				'Buka {navGroupMaster}, lalu {navPositions}.',
				'Pilih {positionName} dan {holderPerson}. Untuk Project Leader dan Project Engineer pilih juga {holderGroup}. Lalu tekan {holderAdd}.',
				'Buka {navGroupMaster}, lalu {navApprovalRoutes}, untuk melihat rute. Tekan {routeEdit} untuk mengubah slot sebuah rute.',
				'Di halaman yang sama, pilih rute bawaan setiap customer.'
			],
			image: 'positions',
			imageAlt: 'Halaman Jabatan dengan jabatan dan pemegangnya.',
			tips: [
				'Akun dengan cakupan {scopeOwnProjectGroup} hanya bekerja untuk customer di project group tempat orangnya tercatat sebagai Project Leader atau Project Engineer.'
			]
		},
		{
			id: 'document-settings',
			title: 'Pengaturan dokumen',
			who: 'PPAP Engineer; semua akun bisa melihat',
			intro: 'Pengaturan untuk dokumen dan cetakan. Pengaman (mode migrasi dan aturan penyetujuan form) tetap di admin, di {navGroupAdmin}, lalu {navSettings}.',
			steps: [
				'Buka {navGroupMaster}, lalu {navDocumentSettings}.',
				'Centang {settingsSignDates} bila setiap slot tanda tangan butuh tanggalnya sendiri. Bawaannya hanya tanggal rilis yang dicatat.',
				'Centang {settingsQr} untuk mencetak QR yang membuka halaman verifikasi. Bawaannya mati.',
				'Isi {settingsSubmissionFormNumber}, misalnya [[QR-ENG-24-K015 (Rev.01)]].',
				'Tekan {settingsSave}.'
			],
			image: 'document-settings',
			imageAlt: 'Halaman Pengaturan dokumen dengan saklar tanggal tanda tangan, saklar QR, dan nomor form.',
			tips: ['Setiap perubahan tercatat di audit log beserta nilai lama dan barunya.']
		},
		{
			id: 'format-templates',
			title: 'Format template',
			who: 'PPAP Engineer',
			intro: 'Format template mengatur field header dan kolom form PFD, PFMEA, atau Control Plan. Sistem dimulai dengan form yang dipakai sekarang.',
			steps: [
				'Buka {navGroupTemplates}, lalu {navFormatTemplates}, dan pilih satu di {formatChoose}. Halaman ini hanya menampilkan bagian yang dipakai jenis dokumennya. PFD punya field header dan kolom. PFMEA dan Control Plan juga punya {formatSymbolsTitle}, dan PFMEA punya {formatRatingsTitle}.',
				'Tekan {formatEdit} pada satu field untuk mengganti labelnya, menyembunyikannya, atau memindahkannya. Field disembunyikan, tidak pernah dihapus.',
				'Di bagian {formatAddFieldTitle}, tambahkan field header atau kolom baru, lalu tekan {formatAddField}. {formatKind} hanya menawarkan jenis yang cocok untuk jenis dokumennya.',
				'Untuk PFMEA, isi kriteria severity, occurrence, dan detection dari form Anda di bagian {formatRatingsTitle}, lalu tekan {formatRatingsSave}.',
				'Template dengan metode risiko AP menampilkan {apTableTitle}. Pakai {apTryTitle} untuk melihat prioritas satu severity, occurrence, dan detection.',
				'Untuk membuat format baru, tekan {formatCreateTitle} di atas daftar. Pilih {formatCopyFrom} untuk memulai dari format yang sudah ada. Format template yang baru langsung terbuka sesudah ditambahkan.'
			],
			image: 'format-templates',
			imageAlt: 'Halaman Format template dengan kolom form PFMEA.',
			tips: [
				'Sistem dimulai dengan lima form: PFD v1, PFMEA v1 (AIAG 4th, RPN), dan Control Plan v1 (form yang dipakai sekarang), ditambah PFMEA v2 (AIAG-VDA, Action Priority) dan Control Plan v2 (AIAG 2024). Kelimanya bisa dipilih. Form yang tidak dipakai bisa disembunyikan dengan {formatHide}; centang {showHidden} untuk melihat form tersembunyi lagi.',
				'{formatHide} mengeluarkan template dari pilihan baru (sheet form set, sumber salinan). Dokumen yang sudah memakainya tidak berubah. {formatShow} mengembalikannya.',
				'Nomor operasi, nama proses, process flow, nomor dokumen, RPN, dan Action Priority diisi sistem dan tidak pernah diketik.',
				'Mengganti label tidak mengubah data dokumen, karena dokumen menunjuk ID tetap sebuah field.',
				'{formatCreateTitle} hanya menawarkan pilihan yang cocok dengan jenis dokumen: AIAG 4th dan AIAG-VDA untuk PFMEA, AIAG CP 2024 untuk Control Plan, dan SQAM untuk semua form. PFD tidak punya rating risiko dan simbol karakteristik, jadi metode risikonya selalu Tidak ada dan {formatSymbolsTitle} tidak tampil untuknya; simbol alurnya adalah pilihan kolom Flow Symbol.'
			]
		},
		{
			id: 'processes',
			title: 'Proses',
			who: 'PPAP Engineer',
			intro: 'Daftar proses adalah master nama proses. Dokumen menunjuk proses lewat ID tetapnya, jadi nama proses aman diganti.',
			steps: [
				'Buka {navGroupTemplates}, lalu {navProcesses}.',
				'Isi {processName} dengan nama yang dipakai di work instruction.',
				'Di {processAliases}, tulis nama lain proses yang sama, satu per baris. Ini boleh dikosongkan.',
				'Tekan {processAdd}.',
				'Tekan {processEdit} pada satu proses untuk mengganti nama atau aliasnya.'
			],
			tips: [
				'Untuk banyak proses sekaligus, misalnya sesudah database direset, buka {navProcesses} dan tekan {processesImportLink}. Tekan {processImportTemplate}, isi satu proses per baris dengan alias dipisah titik koma, pilih berkasnya, tekan {processImportPreview}, lalu {processImportRun}. Proses yang sudah ada dilewati; alias yang belum dimilikinya hanya dilaporkan.'
			],
			image: 'processes',
			imageAlt: 'Halaman Proses dengan daftar proses dan aliasnya.'
		},
		{
			id: 'process-templates',
			title: 'Process template: sub-proses, poin, dan varian',
			who: 'PPAP Engineer',
			intro: 'Process template berisi sub-proses satu proses dan poinnya untuk PFMEA dan Control Plan. Satu proses punya satu template. PFD tidak punya poin template: PFD diketik per dokumen.',
			steps: [
				'Buka {navGroupTemplates}, lalu {navProcessTemplates}, dan pilih {processTemplateChoose}.',
				'Bila proses itu belum punya template, tekan {processTemplateCreate}.',
				'Isi {subprocessName} dan tekan {subprocessAdd} untuk setiap sub-proses.',
				'Tekan {subprocessShowPoints} pada satu sub-proses untuk melihat dan menambah poinnya.',
				'Pilih {pointDocumentType}, isi {pointText}, dan pilih {pointScope}: {scopeGeneral} bila poin berlaku untuk semua model, atau customer, group model, atau model tertentu. Lalu tekan {pointAdd}.',
				'Bila satu customer atau model butuh teks berbeda, tekan {variantAdd} pada poinnya, pilih cakupan yang lebih sempit, isi {variantText}, dan tekan {variantAdd} lagi.',
'Tekan {pointContent} pada poin atau varian untuk mengisi apa yang ditulisnya ke setiap kolom form, misalnya failure mode, akibatnya, dan severity untuk poin PFMEA. Kolom yang dimiliki dua form cukup diisi sekali dan berlaku untuk keduanya. Nilai inilah yang menjadi isi awal baris dokumen saat poin dipakai di dokumen.',
				'Di bagian {previewTitle}, pilih customer dan model untuk melihat poin yang didapat model itu.'
			],
			image: 'process-templates',
			imageAlt: 'Halaman Process template dengan satu poin dan variannya untuk satu model.',
			tips: [
				'Teks yang paling spesifik menang: model, lalu group model, lalu customer, lalu umum.',
				'Cakupan poin tidak bisa diubah kemudian. Bila salah, sembunyikan poinnya dan tambahkan poin baru.',
				'Sub-proses dan poin disembunyikan, tidak pernah dihapus.',
				'Untuk banyak poin sekaligus, buka {navProcessTemplates} dan tekan {processTemplateImportLink}. Tekan {contentImportTemplate}, isi satu poin per baris di sheet PFMEA dan Control Plan, pilih berkasnya, tekan {contentImportPreview}, lalu {contentImportRun}. Poin masuk ke versi draft; periksa di sini lalu terbitkan versinya. Poin yang sudah ada dilewati.'
			]
		},
		{
			id: 'versions',
			title: 'Menerbitkan versi dan membuat versi baru',
			who: 'PPAP Engineer',
			intro: 'Template baru berstatus draft. Draft bebas diubah. Versi yang sudah terbit tidak bisa diubah lagi, jadi perubahan sesudahnya masuk ke versi baru.',
			steps: [
				'Buka templatenya dan lihat baris {versionChoose} di atas isinya.',
				'Tekan [[Terbitkan versi 1]] dan setujui. Labelnya berubah menjadi {versionStatusPublished}, dan tombol tambah serta ubah hilang.',
				'Untuk mengubah template yang sudah terbit, tekan {versionNew}. Sistem membuat draft berikutnya sebagai salinan versi terbit.',
				'Ubah draft itu, lalu terbitkan dengan cara yang sama.',
				'Pakai kotak {versionChoose} untuk membuka versi lama. Versi lama hanya bisa dibaca.'
			],
			image: 'versions',
			imageAlt: 'Baris versi process template yang sudah terbit, dengan tombol versi baru.',
			tips: [
				'Satu template paling banyak punya satu draft, jadi {versionNew} hanya muncul bila versi terakhir sudah terbit.',
				'Versi baru memakai ID field dan poin yang sama, jadi dokumen tetap tersambung.',
				'Sesudah versi process template terbit, {propagationPreview} di bagian propagasi menunjukkan dokumen mana yang memakai template itu, baris mana yang berubah, dan mana yang sudah diubah lokal. Propagasi membuat satu perubahan per customer yang menunggu verifikasi; isi baru masuk ke draft saat perubahan diterima.'
			]
		},
		{
			id: 'form-sets',
			title: 'Form set',
			who: 'PPAP Engineer, dan PPAP Engineer Supervisor untuk menerbitkan',
			intro: 'Form set adalah satu paket form untuk PFD, PFMEA, dan Control Plan. Sistem punya tiga: set AIAG 4th (PFD v1, PFMEA v1, Control Plan v1), set AIAG-VDA (PFD v1, PFMEA v2, Control Plan v2), dan Koito set (PFD v1, PFMEA v2, QCPC Koito). Dokumen baru satu customer mulai dengan form set yang dipilih untuk customer itu.',
			steps: [
				'Buka {navGroupTemplates}, lalu {navFormSets}.',
				'Setiap form set menampilkan tiga sheet-nya: {formSetSheetPfd}, {formSetSheetPfmea}, dan {formSetSheetCp}. PPAP Engineer mengganti sheet versi draft dan menekan {formSetSaveSheets}.',
				'Terbitkan dulu format template ketiga sheet itu. Nama sheet menaut ke format template-nya.',
				'{rolePpapEngineerSupervisor} membuka form set itu dan menekan [[Terbitkan versi 1]]. Orang yang menyusun draft tidak boleh menerbitkannya. Bawaannya semua pemegang hak itu harus setuju; daftarnya menampilkan {approvalsDone} dan {approvalsPending}. Admin bisa mengubah aturan ini di {navGroupAdmin}, lalu {navSettings}.',
				'Di bagian {formSetCustomersTitle}, PPAP Engineer memilih form set setiap customer. Tanpa pilihan, customer memakai form set bawaan.',
				'Untuk membuat paket baru, tekan {formSetCreateTitle} di atas daftar, isi namanya, lalu pilih format template setiap sheet.',
				'Form set yang tersembunyi tidak bisa dipilih untuk customer. Centang {showHidden} untuk melihatnya, lalu tekan tombol tampilkan. Form set bawaan dan form set yang dipakai customer tidak bisa disembunyikan.'
			],
			image: 'form-sets',
			imageAlt: 'Halaman Form set dengan form set dan form set per customer.',
			tips: [
				'Format PFMEA dengan Action Priority juga diterbitkan {rolePpapEngineerSupervisor}, karena tabel AP-nya menentukan prioritas tindakan.',
				'PPAP Engineer bisa mengubah tabel AP versi draft: tekan {apEdit} di format template, klik satu prioritas untuk mengubahnya, lalu tekan {apSave}.',
				'Setiap {rolePpapEngineerSupervisor} bisa menerbitkan. Supaya penyetujunya bertambah, centang V-3 untuk perannya di {navRoles}.'
			]
		},
		{
			id: 'numbers',
			title: 'Mendaftarkan nomor dokumen',
			who: 'PPAP Engineer, Project Leader',
			intro: 'Sistem yang memberi setiap nomor PFD, PFMEA, dan Control Plan. Nomor tidak pernah dipakai ulang atau dihapus. Satu-satunya pengecualian adalah salah ketik dokumen lama, lihat bab Membetulkan set dokumen lama.',
			steps: [
				'Buka {navGroupDocuments}, lalu {navNumbers}.',
				'Di bagian {numberRegisterTitle}, pilih {numberCustomer}.',
				'Biarkan kotak set tercentang untuk mendapat satu nomor berjalan bagi PFD, PFMEA, dan Control Plan sekaligus. Hilangkan centangnya untuk mendaftarkan satu nomor, lalu pilih {numberType}.',
				'Biarkan {numberInitialRevision} tetap 0, kecuali dokumen lama masuk di revisi yang lebih tinggi.',
				'Tekan {numberRegister}. Nomor baru muncul di register dengan status {numberStatusReserved}.',
				'Untuk mencari nomor, pakai {numberFilterStatus} atau {numberFilterSearch} di atas register, lalu tekan {numberFilterApply}.'
			],
			image: 'numbers',
			imageAlt: 'Halaman Nomor dokumen dengan formulir pendaftaran dan register.',
			tips: [
				'Bila satu set melewati satu nomor supaya ketiga dokumen tetap sejajar, nomor yang dilewati tetap ada di register sebagai {numberStatusSkipped}.'
			]
		},
		{
			id: 'format-choice',
			title: 'Memilih format satu set',
			who: 'PPAP Engineer, dan PPAP Engineer Supervisor untuk menerbitkan',
			intro: 'PFD, PFMEA, dan Control Plan satu set memakai satu kombinasi format, misalnya PFD v1, PFMEA v2, dan QCPC Koito. Kombinasinya dipilih saat membuat dokumen pertama set itu.',
			steps: [
				'Buka {navGroupDocuments}, lalu {navDocuments}, dan pilih {documentCustomer}. Di bagian {documentCreateTitle}, {formatChoiceTitle} berisi satu pilihan masing-masing untuk {formSetSheetPfd}, {formSetSheetPfmea}, dan {formSetSheetCp}. Isi awalnya form set customer.',
				'Ganti salah satunya bila set ini butuh format lain, misalnya QCPC Koito di {formSetSheetCp}. Baris di bawah pilihan menyebut apakah kombinasinya sudah terbit. {documentCreate} baru bisa ditekan bila sudah.',
				'Bila satu format belum punya versi terbit, namanya tampil sebagai tautan. Buka dan terbitkan dulu.',
				'Bila belum ada form set dengan kombinasi itu, tekan {formatChoicePropose}. Kombinasinya menjadi form set baru, dan {rolePpapEngineerSupervisor} selain Anda menerbitkannya di {navFormSets}. Ini cukup sekali per kombinasi.',
				'Buat dokumennya. Dokumen lain di set yang sama mengikuti formatnya, jadi tidak ditanya lagi.',
				'Dokumen lama punya tiga pilihan yang sama di {legacySetTitle}.'
			],
			image: 'format-choice',
			imageAlt: 'Formulir dokumen baru dengan pilihan format untuk PFD, PFMEA, dan Control Plan.',
			tips: [
				'QCPC Koito adalah Control Plan dengan kolom milik customer: satu kolom POINT dan satu kolom STANDARD. Saat Anda merakit, isinya diambil dari karakteristik produk atau proses beserta spesifikasinya di process template. Poin yang berisi kedua karakteristik menjadi dua baris.',
				'QCPC Koito punya rute approval sendiri dengan tiga penanda tangan, seperti kotak di form customer. PFD dan PFMEA set itu tetap memakai rute customer. Penanda tangannya diatur di {navApprovalRoutes}.',
				'{previewOpen}, PDF, dan Excel menampilkan QCPC Koito sebagai lembar milik customer: REVISION RECORD dan kotak persetujuan di halaman pertama, simbol di dalam kolom POINT, dan nomor form di bawah tabel. Nomor form bisa diganti di {navFormatTemplates} selama versinya draft.',
				'Di REVISION RECORD, TOT ITEM adalah jumlah baris yang ditambah, diubah, atau dihapus sejak revisi sebelumnya. APPROVAL hanya berisi nama bila revisi itu ditandatangani secara digital. Tabelnya memuat empat revisi terakhir; semuanya ada di cover internal.',
				'Set dengan QCPC Koito punya satu tab lagi, {frontTab}, untuk halaman pertama form customer. Isi PFD dulu: langkahnya tampil di sana dengan lambang form. Setiap langkah mulai dengan lambang yang cocok dengan PFD; pilih yang lain di {frontSymbol} bila perlu. PFD-nya sendiri tidak berubah.',
				'Di {frontParts}, tambahkan satu baris per part dengan {frontPartAdd}, atau buka {pasteOpen} dan tempel kolom NOMOR PART sampai SUPPLIER dari form customer. Tekan {frontSave} bila sudah selesai; baris part yang ditempel langsung disimpan. Dengan bagian per PCB, setiap PCB punya langkah dan part sendiri. {wbShortCopy} membawa lambangnya, tetapi tidak membawa daftar part.',
				'Lembar depan dicetak di depan tabelnya, juga di {previewOpen}. Di {printTitle}, pilih {printCover}: {printCover_internal_qcpc} atau {printCover_qcpc}. Pilihan awal setiap customer diatur di {navPrintLayouts}, pada {layoutQcpcCover}. Pilihan ini hanya mengubah cetakannya, bukan dokumennya, dan tampil di {printLog}.',
				'Alur yang lebih dari 30 langkah, atau daftar part yang lebih dari 39 baris, berlanjut di lembar depan kedua. Lompatan digambar sebagai garis bila jalurnya bebas; selain itu ditulis di samping lambangnya, misalnya OK → 12. Langkah atau part yang berubah sejak revisi sebelumnya diberi segitiga merah.',
				'Lembar depan punya 11 baris untuk riwayat revisi. Bila revisi lama tidak muat, baris pertamanya menyebut tempat mencarinya, misalnya “Revisions 0 to 2: see the internal cover”.'
			]
		},
		{
			id: 'documents',
			title: 'Dokumen',
			who: 'PPAP Engineer, Project Leader',
			intro: 'Dokumen adalah satu PFD, PFMEA, atau Control Plan dengan nomornya sendiri. Dokumen memakai form set customer-nya yang sudah terbit, jadi langkah terbit di bab Form set dikerjakan lebih dulu.',
			steps: [
				'Daftarkan dulu nomornya di {navNumbers}. Dokumen butuh nomor berstatus {numberStatusReserved}.',
				'Buka {navGroupDocuments}, lalu {navDocuments}, dan pilih {documentCustomer}.',
				'Di bagian {documentCreateTitle}, pilih {documentNumber}, periksa {formatChoiceTitle}, centang {documentModels} yang dicakup dokumen, lalu tekan {documentCreate}. Nomornya menjadi In use.',
				'Buka dokumen itu dari daftar. Dokumen tampil sebagai workbook: kotak {nextStepTitle} menunjukkan satu hal yang perlu dikerjakan berikutnya, kelompok toolbar ({wbGroupRows}, {wbGroupTemplate}, {wbGroupReview}, {wbGroupOutput}) membuka panelnya di samping lembar, dan tab di bawah berpindah antara {sheetCover}, PFD, PFMEA, Control Plan, dan {checkTab}. Set dengan QCPC Koito juga punya {frontTab}.',
				'Isi field header dan tekan {documentHeaderSave}.',
				'Tekan {wbShortPreview} di toolbar untuk melihat dokumen per halaman seperti cetakannya. Di Control Plan, kolom {previewFlow} digambar dari PFD: satu simbol per langkah dengan nomornya, panah antar langkah, dan konektor A, B, C di tempat alur berlanjut ke halaman berikutnya. NG lurus ke kiri, ke sebuah kotak: SCRAP dan NCP berbentuk predefined process (kotak bergaris ganda di sisi kiri dan kanan), REWORK kotak biasa. OK hanya ditulis di bawah inspeksi (belah ketupat). Lompatan digambar di kanan: lompatan maju di halaman yang sama berupa garis yang bergabung ke alur tepat di atas langkah tujuannya; lompatan mundur, lompatan ke halaman lain, atau lompatan yang garisnya akan memotong konektor atau garis lain, memakai konektor berhuruf. Beberapa lompatan ke langkah yang sama memakai satu huruf. Konektor halaman dan konektor lompatan mengambil hurufnya dari satu urutan A, B, C. Bila ada beberapa PCB, setiap PCB punya alurnya sendiri di bawah judulnya. Menambah atau menghapus baris menggesernya sendiri. PDF dan Excel mencetak halaman yang persis sama; di Excel alurnya digambar sebagai shape.',
				'PFD dicetak sebagai diagram di A4 tegak, seperti PFD referensi: legenda simbol, lalu satu kotak per langkah berisi nomor dan nama proses, inspeksi berupa belah ketupat berisi namanya, dan NG ke SCRAP, NCP, atau REWORK di kiri. Alur turun dalam dua kolom dan berlanjut lewat konektor A, B, C ke kolom atau halaman berikutnya. Lompatan antara dua langkah di kolom yang sama berupa garis di kanan, juga bila naik kembali; bila garisnya akan memotong garis lain, atau langkahnya ada di kolom yang berbeda, lompatan memakai konektor berhuruf. Setiap PCB mulai di kolom baru dengan namanya di atas. PFD tetap diisi di tabel.',
				'Tekan {documentRowAdd} di bawah tabel, atau di toolbar, untuk menambah baris kosong di akhir sheet. Di PFD Anda juga bisa mengisi perkiraan jumlah baris yang dibutuhkan di {documentRowCount}, lalu menekan {documentRowCountApply}: baris kosong ditambah sampai jumlah itu. Angka yang lebih kecil menghapus baris kosong paling bawah; baris yang berisi tidak pernah dihapus. Bila dokumen dibagi per PCB, angkanya untuk bagian yang sedang dibuka.',
'Bila satu model punya beberapa PCB dengan alur proses sendiri dalam satu nomor dokumen (misalnya PCB A, Heatsink Assy R/L, dan Base Assy R/L), tekan {sectionSplit} di atas tabel, beri PCB pertama nama dan part number-nya, lalu {sectionAdd} untuk PCB berikutnya. PFD, PFMEA, dan CP satu set mendapat bagian yang sama. Pilih bagian lewat tabnya di atas tabel: tabel, {documentRowAdd}, {wbShortCompose}, {wbShortOrder}, dan tab {checkTab} lalu berlaku untuk bagian itu saja, dan nomor operasi mulai lagi dari 10 di setiap bagian. Diagram dan cetakan menampilkan semua PCB, masing-masing dengan alurnya sendiri. Baris yang sudah ada masuk ke bagian pertama. Hanya bagian kosong yang bisa dihapus.',
'Untuk membawa baris dari file Excel, tekan {wbShortPaste} di toolbar. Salin sel di Excel, tempel di kotaknya, lalu tekan {pastePreview}. Centang {pasteHasHeader} bila baris judul ikut disalin; kolom lalu dicocokkan menurut judulnya. Di atas setiap kolom Anda memilih ke mana kolom itu masuk. Sel yang tidak cocok dengan kolomnya, misalnya severity yang bukan angka, ditandai dan dikosongkan; barisnya tetap ditambahkan. Belum ada yang disimpan sampai Anda menekan tombol Impor.',
'Di PFMEA atau Control Plan yang set-nya punya PFD, isi PFD dulu: satu baris per langkah dengan nomor langkah, proses, dan Flow Symbol. Lalu tekan {wbShortPfd} di toolbar. Setiap langkah PFD tampil bersama process template terbit untuk prosesnya dan apa yang akan didapat PFMEA dan Control Plan: {pfdStatePresent}, baris yang ditambah, atau {pfdStateNoTemplate} untuk langkah yang prosesnya tanpa template. Centang langkahnya dan tekan {pfdApply}. Baris mendapat nomor langkah dan proses dari PFD dan berurutan mengikuti PFD; baris yang sudah ada tidak diubah. Di bawah daftar, {pfdCheckTitle} menampilkan langkah PFD yang belum ada di satu dokumen dan nomor langkah yang tidak ada di PFD. Pemeriksaan yang sama tampil di atas halaman {wbShortPreview}. PFD sendiri diketik per dokumen dan tidak punya tombol rakit.',
'Untuk menyusun baris dari pustaka proses tanpa mengetiknya, tekan {wbShortCompose} di toolbar. Pilih proses di sebelah kiri dan centang sub-proses serta poin yang dipakai model ini; sebelah kanan menampilkan baris yang akan didapat setiap dokumen di set. Tekan {composeApply}. Poin yang dicentang menjadi baris di PFMEA atau CP yang tetap tertaut ke template. PFD tidak pernah dirakit dari template; PFD diketik per dokumen. Poin tanpa centang dicatat sebagai tidak dipakai, dan alasannya boleh ditulis di sebelahnya. Poin yang ditambahkan versi template yang lebih baru bertanda {composeUndecided} sampai Anda memutuskannya.',
'Kolom Relevant Document di Control Plan diisi dari daftar di {navGroupTemplates}, {navReferencedDocuments}. Di sana PPAP Engineer mencatat setiap WI, SOP, atau QEP sekali (nomor, judul, level, revisi) dan, lewat {refDocLinks}, menjadikannya bawaan proses yang memakainya, untuk semua model atau hanya untuk satu customer, group model, atau model. Saat Anda merakit, baris pertama setiap proses mendapat nomor-nomor itu, satu per baris. Sel yang sudah berisi tidak pernah ditimpa. Untuk baris yang Anda ketik sendiri, tekan {wbShortFill} di toolbar.',
'Model baru yang mirip model yang sudah ada tidak perlu mulai dari nol. Selama dokumen belum punya baris, tekan {wbShortCopy} di toolbar, pilih dokumen model yang serupa, lalu tekan {copyRun}. Baris, urutannya, dan poin yang tidak dipakai disalin untuk seluruh set (PFD, PFMEA, dan CP). Sesudah itu salinan berdiri sendiri: mengubahnya tidak mengubah model lain itu.',
'Baris yang dirakit dari process template tetap tertaut ke template itu. Tekan {wbShortCompare} di toolbar untuk melihat, baris demi baris, apakah baris masih sama dengan poin template-nya atau sudah diubah di dokumen ini; untuk baris yang diubah, kolom yang berbeda ditampilkan dengan nilai template dan nilai baris. Bila satu baris harus berdiri sendiri, tekan {compareDetach}, tulis alasannya, lalu konfirmasi. Baris yang tautannya diputus tetap ada di dokumen, tetapi tidak dibandingkan lagi.',
'Bila set dokumen punya PFMEA dan CP, tab sheet diakhiri {checkTab}. Tab ini menampilkan kedua dokumen berdampingan, satu proses demi satu proses, supaya Anda bisa memastikan setiap failure mode dan kontrol di PFMEA tercakup di CP. Sesudah itu PPAP Engineer menekan {checkMark}. Tanda itu menunjukkan siapa yang mengecek dan kapan, dan berlaku untuk revisi saat ini. Bila nanti ada baris proses itu yang ditambah, diubah, atau dihapus, tanda menyebut proses berubah sesudah dicek; cek lagi lalu tekan {checkMark} sekali lagi.',
'Inspeksi di PFD bisa menuju tempat lain selain langkah berikutnya. Isi Jump to dengan nomor langkah tujuannya (selnya menawarkan nomor langkah PFD ini) dan Jump label dengan OK, NG, Yes, atau No. Contoh: AOI dengan Jump to ICT dan Jump label OK, jadi NG turun ke VMI dan OK melewatinya; Finish 2nd side dengan Jump to Loading PCB dan Jump label No, jadi Yes lanjut dan No kembali. Garis lurus ke bawah mendapat label lawannya. Pakai Flow Symbol Decision untuk langkah yang melompat. {flowCheckTitle} di atas halaman {wbShortPreview} menampilkan lompatan ke langkah yang tidak ada, langkah yang melompat ke dirinya sendiri, dan lompatan di simbol lain.',
'Di PFD, tekan {wbShortDiagram} di toolbar untuk melihat alur proses di bawah tabel sambil mengisinya. Gambarnya sama dengan cetakan, dengan bentuk, warna, dan konektor yang sama. Baris dengan nomor langkah yang sama menjadi satu langkah, dan baris tanpa nomor langkah belum digambar. Diagram hanya untuk dilihat; ubah barisnya di tabel dan diagram ikut berubah.',
'Untuk mengubah urutan proses, tekan {wbShortOrder} di toolbar. Setiap butir adalah satu langkah: baris bersebelahan dengan proses yang sama. Seret langkah ke tempat barunya, atau pakai tombol panah, lalu tekan {orderSave}. Bila penomoran otomatis dicentang, langkah diberi nomor 10, 20, 30, dan seterusnya; nomor yang Anda ketik sendiri di tabel tidak diubah, dan baris kosong tidak diberi nomor. Untuk kembali ke nomor otomatis, kosongkan selnya lalu simpan urutan lagi.',
'Dua orang bisa bekerja di dokumen yang sama. Bila orang lain lebih dulu menyimpan baris yang sama, perubahan Anda tidak disimpan: pesan muncul, isi terbaru ditampilkan, dan Anda memasukkan lagi perubahan Anda.',
				'Klik satu sel lalu ketik, seperti di Excel. Tekan Enter atau klik di tempat lain, dan barisnya tersimpan. Di kolom nomor operasi dan proses, Anda memilih nilai milik baris itu sendiri.',
				'Tekan {documentRowDelete} pada satu baris untuk menghapusnya. Baris sesudahnya bergeser naik.',
				'Tab di bagian bawah layar membuka dokumen lain di set yang sama: PFD, PFMEA, dan Control Plan.'
			],
			tips: [
				'Nomor operasi dan nama proses adalah kolom yang diisi dari baris; keduanya tidak diketik di kolomnya sendiri.',
				'RPN dan Action Priority dihitung dan tidak bisa diketik.',
				'Kolom abu-abu diisi atau dihitung sistem dan tidak bisa diketik.'
			],
			image: 'documents',
			imageAlt: 'Dokumen PFD dengan toolbar, baris per langkah proses, dan tab lembar di bagian bawah.'
		},
		{
			id: 'document-control',
			title: 'Void, obsolete, dan nomor lama',
			who: 'PPAP Engineer',
			intro: 'PPAP Engineer mengubah status nomor dan memasukkan nomor dari register lama.',
			steps: [
				'Buka {navGroupDocuments}, lalu {navNumbers}.',
				'Pada baris nomornya, tekan {numberVoid} atau {numberObsolete}, isi alasannya, dan tekan {numberStatusConfirm}.',
				'Untuk memasukkan nomor lama, buka {navGroupDocuments}, lalu {navNumbers}, dan tekan {numberImportLink}.',
				'Pilih customer dan {numberImportStatus}, lalu tempel nomornya di {numberImportText}: sampai tiga kolom (PFD, PFMEA, CP), satu set per baris. Dengan {numberImportOneSet}, satu nomor di satu baris juga mendaftarkan dua nomor lainnya.',
				'Tekan {numberImportPreview} dan baca laporannya: baris mana yang akan diimpor, mana yang ditolak dan alasannya.',
				'Bila laporannya sudah benar, tekan {numberImportRun}.'
			],
			tips: [
				'Nomor yang dibatalkan tetap ada di register beserta alasannya. Nomor itu tidak pernah diberikan ke dokumen lain. Nomor Released hanya bisa di-Void selama belum dipakai dokumen, misalnya nomor lama yang salah diimpor.',
				'Untuk banyak customer sekaligus, misalnya sesudah database direset, pakai {numberImportFileTitle}: tekan {numberImportFileTemplate}, isi satu set per baris dengan kode customer dan Status (Released atau Reserved), pilih berkasnya, tekan {numberImportFilePreview}, lalu {numberImportFileRun}. Nomor yang sudah ada dilewati. Nomor boleh diakhiri revisinya, misalnya SC-KT-001-05: revisi itu mengisi kolom revisi di {navLegacy}, dan masih bisa diubah di sana.'
			],
			image: 'document-control',
			imageAlt: 'Halaman Impor nomor lama: nomor ditempel dari register, tombol Pratinjau dan Impor, lalu ringkasan laporannya.'
		},
		{
			id: 'changes',
			title: 'Perubahan',
			who: 'PPAP Engineer dan Project Leader mengajukan; Project Leader, Project Engineer, atau APQP/PPAP Controller memverifikasi',
			intro: 'Setiap revisi PFD, PFMEA, atau CP berangkat dari satu perubahan: pemicunya, jenis perubahan, alasannya, dan dokumen yang terdampak.',
			steps: [
				'Buka {navGroupChanges}, lalu {navChanges}, dan pilih customer.',
				'Isi {changeTrigger} (misalnya Customer claim), {changeType}, dan bila perlu {changeFourM} serta {changeReference}.',
				'Tulis {changeReason}, centang setiap dokumen terdampak di {changeDocuments}, lalu tekan {changeSubmit}.',
				'Perubahan mendapat nomor seperti [[CHG-0001]]. Buka perubahan itu untuk menambah atau melepas dokumen terdampak selama masih diajukan.',
				'Untuk revisi SQAM baru yang berlaku juga bagi dokumen yang sudah ada, pilih customer lalu tekan {sqamOpen}: tulis revisi SQAM, tanggal berlaku, jenis perubahan, dan alasannya. Perubahan ini mencakup semua dokumen aktif customer.',
				'Bila admin mengganti logo perusahaan dan memilih merevisi dokumen, customer menampilkan {logoChangeTitle}: pilih jenis perubahan, biarkan atau ubah alasannya, lalu tekan {logoChangeSubmit}. Perubahan ini mencakup semua dokumen aktif customer dan melewati verifikasi, tanda tangan, dan rilis seperti perubahan lain, jadi logo baru masuk ke riwayat revisi.',
				'Di {changeAttachments}, pilih berkas di {changeAttachmentAdd} lalu tekan {changeAttachmentUpload}, misalnya laporan 8D atau foto NG. Tekan nama berkas untuk mengunduhnya. Verifikator baru bisa menerima perubahan yang punya paling sedikit satu dokumen pendukung.',
				'Di {impactTitle}, catat untuk setiap dokumen terkait (PFD, PFMEA, CP, WI, standar inspeksi) apakah terdampak, dengan alasan bila tidak, lalu tekan {impactSave}. WI atau standar inspeksi dipilih dari master dokumen terkait, jadi nomornya sama persis dengan sumbernya; ketik sendiri hanya bila tidak ada di daftar. Daftar ini masih bisa dilengkapi sesudah perubahan diterima.',
				'Verifikator (Project Engineer atau Project Leader dari Project Group customer, atau APQP/PPAP Controller) membuka perubahan, menulis {changeVerifyNote}, lalu menekan {changeAccept} atau {changeReject}. {changeAccept} tidak aktif selama perubahan belum punya dokumen pendukung. Pemohon tidak bisa memverifikasi perubahannya sendiri.'
			],
			tips: ['Perubahan selalu menunjuk paling sedikit satu dokumen, jadi dokumen terakhir tidak bisa dilepas.', 'Perubahan dari yokoten, template, revisi SQAM, atau logo baru tidak butuh lampiran, karena sudah menyebut sumbernya.', 'Lampiran paling besar 20 MB. Lampiran yang dilepas tetap tercatat di audit log.', 'Saat perubahan diterima, setiap dokumen terdampak mendapat draft: dokumen yang sudah punya draft terbuka menerima perubahan itu ke draft-nya, dan dokumen yang sudah terbit membuka revisi berikutnya. Revisi yang berlaku tetap sampai draft itu terbit.', 'Sesudah revisi ditandatangani, di kertas atau secara digital, PPAP Engineer lain membuka dokumen, menekan {wbShortRevisions}, dan mencatat rilisnya. Isinya dibekukan dengan hash SHA-256; orang yang menyusun draft tidak bisa mencatat rilisnya.', 'Di {diffTitle}, pilih revisi terbit dan draft terbuka atau revisi terbit lain, dan bila perlu satu proses, untuk melihat setiap baris yang ditambah, dihapus, diubah, atau dipindah beserta isi sel sebelum dan sesudahnya.'],
			image: 'changes',
			imageAlt: 'Halaman Perubahan dengan daftar perubahan dan formulir perubahan baru.'
		},
		{
			id: 'requests',
			title: 'Mengajukan perubahan dan melacaknya',
			who: 'Pemohon perubahan, dan semua orang yang boleh mengajukan perubahan',
			intro: 'Akun yang hanya mengajukan perubahan melihat menu yang ringkas: {navHome}, {navReleasedDocuments}, dan {requestsTitle}. Akun itu membaca PFD, PFMEA, dan Control Plan yang sudah terbit, mengajukan perubahan, dan melacak permintaannya sendiri.',
			steps: [
				'Buka {navReleasedDocuments}, pilih customer, lalu tekan nomor dokumen yang perlu diubah.',
				'Tekan {requestNew}. Formulirnya terbuka dengan dokumen itu sudah tercentang. Anda juga bisa mulai dari kartu di {navHome}.',
				'Pilih {changeTrigger} dan {changeType}, lalu centang dokumen lain yang ikut terdampak. Hanya dokumen terbit yang tampil.',
				'Pilih satu atau beberapa berkas di {requestFiles}, tulis {changeReason}, lalu tekan {requestSend}. Permintaan mendapat nomor seperti [[CHG-0001]].',
				'Buka {requestsTitle} untuk melihat sudah sampai mana setiap permintaan. Tekan nomornya untuk melihat garis waktu, catatan verifikator, dan tahap setiap dokumen.'
			],
			tips: [
				'Tahapnya {stageSubmitted}, {stageDraft}, {stageSigning}, dan {stageReleased}, atau {stageRejected} beserta catatan verifikator. Sistem yang menghitungnya; tidak ada yang mengisinya.',
				'Permintaan dengan beberapa dokumen menampilkan tahap dokumen yang paling tertinggal.',
				'Selama belum diverifikasi, Anda masih bisa menambah berkas atau melepas dokumen. Paling sedikit satu berkas dan satu dokumen tetap ada.',
				'Anda hanya melihat permintaan Anda sendiri. Draft tidak pernah tampil; revisi yang terbit tetap berlaku sampai revisi barunya terbit.'
			],
			image: 'requests',
			imageAlt: 'Satu permintaan perubahan dengan garis waktu dan tahap setiap dokumen.'
		},
		{
			id: 'yokoten',
			title: 'Yokoten',
			who: 'PPAP Engineer, Project Leader',
			intro: 'Yokoten menyebarkan perbaikan yang sudah diterima ke model lain, dengan keputusan per model dan papan status.',
			steps: [
				'Buka perubahan yang sudah diterima, lalu tekan {yokotenSpread}.',
				'Pilih {yokotenTargets}: semua model customer, satu group model, atau model pilihan. Persempit dengan proses atau teks di baris, lalu tekan {yokotenSearch}.',
				'Periksa model dan dokumen yang ditemukan, tulis alasannya, lalu buat yokoten.',
				'Di papan status, pemilik setiap target menekan {yokotenDecision_apply}, {yokotenDecision_adapt}, atau {yokotenDecision_not_applicable} dengan alasan. Terapkan dan sesuaikan membuat perubahan untuk dokumen model itu, yang diverifikasi seperti perubahan lain.',
				'Ikuti kemajuan per model: menunggu verifikasi, dalam draft, terbit, atau tidak berlaku.'
			],
			tips: ['Model yang dokumennya sudah ada di perubahan sumber tidak ikut.', 'Setiap target hanya tampil untuk akun yang boleh melihat customer-nya.']
		},
		{
			id: 'printing',
			title: 'Cetak dan rilis',
			who: 'PPAP Engineer, Project Leader',
			intro: 'Cetakan berasal dari isi yang sama dengan layar, dalam Excel atau PDF, di A3 atau A4. Cover dan halaman PFD A4 tegak; halaman PFMEA dan Control Plan A3 mendatar, kecuali layoutnya diatur lain. Approval berupa tanda tangan basah di kertas, atau tanda tangan digital (lihat Tanda tangan digital).',
			steps: [
				'Buka dokumen dan tekan {wbShortPrint} di toolbar. Pilih revisi dan {printPurpose}, lalu tekan {printExcel} atau {printPdf}.',
				'Untuk approval di kertas, cetak {printPurpose_signature}. Tanggal rilis terisi, dan cover memuat slot approval dari rute.',
				'Setelah semua slot ditandatangani, PPAP Engineer menekan {wbShortRevisions}, mengunggah scan dengan {scanUploadButton}, lalu mencatat rilis. Orang itu bukan penyusun draft-nya. Rilis ditolak tanpa scan, kecuali dokumennya ditandatangani secara digital.',
				'Revisi terbit dicetak sebagai {printPurpose_reference} atau {printPurpose_controlled}. Salinan terkendali bernomor, dan setiap cetakan tampil di {printLog}.',
				'PPAP Engineer mengubah kertas, huruf, margin, dan lebar kolom di {navGroupTemplates}, lalu {navPrintLayouts}, dan bisa memberi satu customer layout lain. {layoutQcpcCover} untuk satu customer juga dipilih di sana.'
			],
			tips: [
				'Cover dan kepala form mengikuti dokumen TR-020. Cover memuat logo perusahaan, nomor dokumen, Customer, Model Name, Part Name, Part Number, Process or Line, riwayat revisi, INHOUSE APPROVAL, dan CUSTOMER APPROVAL. Kepala Control Plan punya tabel persetujuan di kanan; kepala PFMEA memuat Part Name, Key Date, FMEA NO., dan Prepared by; kepala PFD bertuliskan Process Flow Chart untuk model itu.',
				'Dua kolom No di Control Plan terisi sendiri: No di depan Product Characteristics menomori baris yang karakteristik produknya diisi, dan No di depan Process Characteristics menomori baris yang karakteristik prosesnya diisi, 1, 2, 3 di setiap proses. Karakteristik yang ditulis -- tercetak --.',
				'Part Name diambil dari part number dokumen (Master data, lalu Models). Process or Line, Core Team, Remark, Process Responsibility, dan Key Date adalah field header dokumen.',
				'Admin mengganti nama perusahaan dan logo di {navGroupAdmin}, lalu {navSettings}: {companyTitle}. Ganti logo menanyakan {companyLogoRevise}: dengan {companyLogoReviseYes}, setiap customer mendapat perubahan logo di {navChanges}. Revisi terbit selalu dicetak dengan logo saat revisi itu dirilis.',
				'Kolom Process Flow di Control Plan butuh paling sedikit 41 mm: kotak NG di kiri, lompatan di kanan. Layout bawaan memberi sekitar 41 mm di A3 landscape; kolom yang lebih sempit tampil di {flowCheckTitle}. Layout tidak dibekukan di revisi, jadi cetak ulang revisi terbit memakai layout yang berlaku sekarang.', 'Di Control Plan, baris pertama satu langkah tidak pernah menjadi baris terakhir halaman: baris itu pindah ke halaman berikutnya, dan baris di atasnya dipertinggi supaya halaman tetap penuh. Di atas halaman berikutnya, simbol langkah berada di bawah huruf konektor.', 'Draft selalu dicetak dengan UNCONTROLLED COPY.', 'Segitiga merah berisi nomor revisi menandai setiap sel yang berubah sejak revisi terbit sebelumnya. Di PFD segitiganya berada di samping langkah yang berubah. Baris baru mendapat satu segitiga, di sel pertamanya yang terisi.', 'PDF butuh Chrome atau Edge di komputer server; Excel selalu bisa.'],
			image: 'printing',
			imageAlt: 'Bagian Cetak sebuah dokumen dengan tujuan cetak dan tombol Excel dan PDF.'
		},
		{
			id: 'signatures',
			title: 'Tanda tangan digital',
			who: 'PPAP Engineer dan Project Leader mengirim; orang di rute menandatangani; PPAP Engineer lain mencatat rilis',
			intro: 'Penanda tangan rute approval menandatangani di sistem, bukan di kertas. Isi dibekukan saat dikirim, tanda tangan berurutan menurut rute, dan tanggal revisinya adalah tanggal dikirim.',
			steps: [
				'Buka draft dan tekan {wbShortSign} di toolbar. Pilih penanda tangan setiap slot: {sigPreparedHint} Untuk slot Engineer, {sigCheckedHint} Slot yang dipegang satu orang sudah terisi.',
				'Ketik password Anda lalu tekan {sigSend}. Draft terkunci dan penanda tangan pertama mendapat email dan tugas di {navHome}.',
				'Setiap penanda tangan membuka {navGroupChanges}, lalu {navSignatures}, menekan {sigOpenSign}, membaca dokumennya, mengetik password, lalu menekan {signButton}. {signReject} butuh alasan dan membuka draft lagi.',
				'Pengirim bisa menekan {sigWithdraw} selama tanda tangan belum lengkap.',
				'Bila semua slot sudah ditandatangani, PPAP Engineer lain membuka dokumen, menekan {wbShortRevisions}, dan mencatat rilisnya. Scan tidak perlu.'
			],
			tips: [
				'PPAP Engineer menentukan per customer di {navGroupMaster}, lalu {navCustomers}: {signatureModeDigital} atau {signatureModeWetOnly}. Customer wajib basah tetap memakai alur kertas di {printTitle}.',
				'Setiap dokumen, juga yang sudah ditandatangani digital, tetap bisa dicetak untuk tanda tangan basah. Tanggal revisi di cetakan tidak pernah menjadi tanggal cetak.',
				'Tanda tangan tidak bisa diubah atau dihapus, juga oleh admin.'
			],
			image: 'signatures',
			imageAlt: 'Panel Tanda tangan digital sebuah draft dengan penanda tangan yang dipilih untuk setiap slot.'
		},
		{
			id: 'submission-control',
			title: 'Form Control Submission',
			who: 'PPAP Engineer mengisi dan mengatur bawaannya; semua yang boleh melihat draft membaca',
			intro: 'Setiap dokumen punya daftar kontrolnya sendiri: PFD, PFMEA, dan Control Plan masing-masing satu, dengan satu baris per revisi. Daftar ini menggantikan Form Control Submission Document di kertas.',
			steps: [
				'Buka dokumen dan tekan {wbShortSubmission} di toolbar. Tombol di atas berpindah antara PFD, PFMEA, dan Control Plan satu set.',
				'{subReason}, {subStart}, {subFinish}, dan {subTopSign} diisi sistem dari perubahan, rilis, dan tanda tangan.',
				'Tekan {subEdit} pada satu revisi. Isi {subSubmittedOn}, {subPackage}, {subResultLabel}, {subResultOn}, dan {subRemarkLabel}, lalu tekan {subSave}. Unggah bukti persetujuan customer di {subScan} bila ada.',
				'Hilangkan centang {subNeedsSubmission} untuk revisi yang tidak dikirim ke customer, dan tulis alasannya.',
				'Tekan {subDownloadPdf} atau {subDownloadExcel} untuk mencetak form dokumen ini saja.'
			],
			tips: [
				'PPAP Engineer menentukan per customer apakah revisi perlu dikirim ({navGroupMaster}, lalu {navCustomers}, kolom {customerSubmission}), dan nomor form di {navGroupMaster}, lalu {navDocumentSettings}.',
				'Hilangkan centang {subShowAll} untuk menyembunyikan revisi yang tidak dikirim ke customer.'
			],
			image: 'submission-control',
			imageAlt: 'Bagian Submission control sebuah dokumen dengan satu baris per revisi dan tombol cetak.'
		},
		{
			id: 'migration',
			title: 'Dokumen lama',
			who: 'PPAP Engineer, Admin untuk saklarnya',
			intro: 'Dokumen yang sudah ada di kertas masuk di revisinya yang sekarang. Bila isinya sudah sama dengan hardcopy bertanda tangan, Anda menandainya siap diperiksa, lalu orang lain memeriksa dan menerbitkannya. Isinya tidak dirapikan saat masuk.',
			steps: [
				'Admin menyalakan {settingsMigration} di {navGroupAdmin}, lalu {navSettings}, mengetik lagi password-nya sendiri di {settingsMigrationPassword}, lalu menekan {settingsSave}. Mematikannya tidak butuh password.',
				'Buka {navGroupDocuments}, lalu {navLegacy}, dan pilih customer. {legacyReadyTitle} berisi lima langkah berurutan. Langkah bertanda {legacyStepOpen} menautkan ke halaman yang memperbaikinya; {legacyNumbersStep} boleh dilewati. Bila form set belum terbit, {documentFormSet} merinci format template mana yang masih draft dan siapa yang harus menerbitkan form set-nya. Ketiga format template dibutuhkan, juga bila Anda hanya memasukkan PFD.',
				'Di {legacySetTitle}, biarkan {legacyOneSet} tercentang bila PFD, PFMEA, dan CP memakai satu nomor berjalan, lalu ketik satu nomor, misalnya SH-TR-020. Revisi yang ikut diketik, seperti SH-TR-020-02, pindah ke {migrateRevision}. Hilangkan centangnya bila nomornya tidak sejajar, misalnya SC-TR-005, SF-TR-005, SH-TR-004, lalu ketik setiap nomor.',
				'Isi {migrateRevision}, {migrateEffectiveDate}, dan nama di hardcopy untuk setiap dokumen, centang modelnya, lalu tekan {legacySetSubmit}. Nomor yang belum ada di register didaftarkan berstatus Released, sebagai satu set. PFD set itu langsung terbuka; tanpa PFD, yang terbuka dokumen pertamanya.',
				'Untuk memasukkan banyak set sekaligus, tekan {legacyImportLink} di bagian atas halaman. Tekan {legacyImportTemplate}, isi satu set per baris di sheet Sets dengan revisi di belakang setiap nomor, misalnya SH-AB-010-02, pilih berkasnya, tekan {legacyImportPreview}, lalu {legacyImportRun}. Aturannya sama dengan satu set, dan setiap dokumen lalu menunggu isinya di {legacyBoardTitle}.',
				'Ketik atau rakit isinya sampai sama dengan hardcopy. Dokumen lain di set itu ada di tab bagian bawah, dan {legacyBack} kembali ke {legacyBoardTitle}.',
				'Tekan {wbShortBaseline} di toolbar dan ikuti langkahnya: periksa {legacyDataTitle}, dan tekan {legacyDataChange} untuk membetulkan salah ketik pada revisi, tanggal, nama, model, atau part number; di {historyTitle}, tekan {historyAdd} untuk setiap baris tabel riwayat lama, lalu {historySave}; tekan {previewOpen} untuk mencocokkan halamannya; dan unggah scan bila ingin menyimpannya.',
				'Untuk memeriksa ketikan, tekan {wbShortExcel} di toolbar, pilih berkas lamanya, lalu tekan {excelCompareButton}. Berkas hanya dibandingkan, tidak pernah diimpor.',
				'Untuk menautkan baris ke process template, tekan {wbShortLink} di toolbar, lalu {linkFind}. Centang pasangan yang benar, lalu tekan {linkConfirm}. Baris yang tertaut menerima pembaruan template berikutnya.',
				'Bila isi, header, dan riwayatnya sudah sama dengan hardcopy, tekan {legacyMarkButton} di langkah terakhir panel itu. Orang yang memverifikasi dokumen lama mendapat tugas di Menunggu Anda dan email; bagian mereka ada di bab Memeriksa dokumen lama.',
				'Bila dokumen kembali sebagai {legacyStateReturned}, tugas di Menunggu Anda dan {legacyChecksTitle} menampilkan catatannya. Perbaiki dokumen, lalu tekan {legacyMarkButton} lagi.'
			],
			tips: ['{legacyBoardTitle} menampilkan setiap dokumen lama sebagai {legacyStateEmpty}, {legacyStateDraft}, {legacyStateToVerify}, {legacyStateReturned}, atau {documentStatusReleasedMigrated}.', 'Perubahan apa pun pada dokumen sesudah {legacyMarkButton}, juga pada header atau riwayat, menghapus tandanya: tekan lagi bila isinya sudah benar.', 'Dokumen tanpa baris tidak bisa ditandai siap atau diverifikasi: isi dulu kontennya. Riwayat revisi saja belum dihitung sebagai isi.', 'Dokumen lama terbit lewat verifikasi, jadi {wbShortSign} dan {printPurpose_signature} tidak ditawarkan untuknya.', '{navLegacy} hanya tampil di menu selama {settingsMigration} menyala.', '{legacyImportPreview} bisa kapan saja, juga selama {settingsMigration} mati; {legacyImportRun} butuh mode itu menyala. Baris yang salah ditolak sendiri, dan set yang sudah masuk dilewati, jadi berkas yang sama bisa diunggah lagi.', 'Scan hardcopy opsional. Bila ingin menyimpannya sebagai bukti, unggah di {migrationTitle} sebelum verifikasi.', '{legacyDataChange} bisa dipakai sampai dokumen diverifikasi, dan menyimpan perubahan menghapus tanda {legacyMarkButton}. Nomor dokumen dan seluruh set dibetulkan lewat {legacyCorrect}; lihat bab Membetulkan set dokumen lama. Part number yang dipakai bagian per PCB tidak bisa dilepas: ubah bagiannya dulu.', 'Orang yang membetulkan data dihitung sebagai pengubah dokumen, jadi orang lain yang memeriksanya.', 'Sesudah diverifikasi, baseline dan riwayatnya tidak bisa diubah; perubahan berikutnya lewat permintaan perubahan biasa.', 'Matikan mode migrasi setelah migrasi selesai.'],
			image: 'migration',
			imageAlt: 'Halaman Dokumen lama dengan lima langkah bernomor, isian tiga nomor satu set, dan papan status.'
		},
		{
			id: 'legacy-correct',
			title: 'Membetulkan set dokumen lama',
			who: 'PPAP Engineer',
			intro: 'Salah ketik pada nomor, data hardcopy, model, atau part number satu set dokumen lama dibetulkan dalam satu formulir, selama dokumennya belum diverifikasi terhadap hardcopy.',
			steps: [
				'Buka {navGroupDocuments}, lalu {navLegacy}, dan pilih customer. Di {legacyBoardTitle}, tekan {legacyCorrect} di samping setnya.',
				'Biarkan {legacyOneSet} tercentang dan betulkan satu nomor: yang lain mengikuti. Revisi yang ikut diketik, seperti SH-AB-026-02, pindah ke {migrateRevision}. Hilangkan centangnya untuk membetulkan setiap nomor sendiri-sendiri.',
				'Betulkan revisi, tanggal, nama, model, dan part number yang salah. Isian yang Anda ubah ditandai, dengan isi sebelumnya di bawahnya.',
				'Baca {legacyCorrectChanges}, lalu tekan {legacyCorrectSave}. Semuanya disimpan sekaligus, atau tidak sama sekali bila satu isian ditolak.',
				'Tandai lagi setiap dokumen {legacyMarkButton} bila sudah sama dengan hardcopy. Orang lain yang memverifikasinya.'
			],
			tips: [
				'Nomor salah yang masuk register bersama set ini bebas lagi, dan nomor baru berlanjut sesudah nomor terbesar yang tersisa.',
				'Bila nomor yang benar sudah ada di register tanpa dokumen, misalnya karena nomor lama diimpor lebih dulu, dokumennya pindah ke nomor itu. Nomor yang ditinggalkan dan sudah ada di register sebelum set ini tetap di sana, menunggu dokumennya sendiri. Tidak ada yang otomatis menjadi Void.',
				'Nomor yang dipakai dokumen lain ditolak. Betulkan set yang lain itu dulu.',
				'Dokumen yang sudah diverifikasi terkunci: isinya tetap, dan dokumen lain di set itu masih bisa dibetulkan.',
				'Customer tidak bisa dibetulkan di sini. Bila set itu berasal dari {legacyImportLink}, betulkan juga berkas Excel-nya; kalau tidak, import berikutnya memasukkan nomor yang salah lagi.'
			],
			image: 'legacy-correct',
			imageAlt: 'Formulir satu set dokumen lama dengan nomor yang dibetulkan, nomor sebelumnya di bawahnya, dan daftar yang akan berubah.'
		},
		{
			id: 'legacy-check',
			title: 'Memeriksa dokumen lama',
			who: 'PPAP Engineer, PPAP Engineer Supervisor, Project Leader, dan Project Engineer customer itu',
			intro: 'Dokumen lama terbit bila orang selain yang memasukkannya mencocokkannya dengan hardcopy bertanda tangan. Hak untuk ini adalah {permV4}.',
			steps: [
				'Buka Beranda. Dokumen lama yang siap diperiksa tampil di Menunggu Anda sebagai {homeKindLegacyVerify}; tekan {homeOpen}.',
				'Tekan {wbShortBaseline} di toolbar. {legacyChecksTitle} menampilkan siapa yang memasukkan dokumen, siapa yang menandainya siap, dan pengembalian sebelumnya.',
				'Cocokkan isi, header, dan {historyTitle} dengan hardcopy bertanda tangan. {previewOpen} di panel itu menampilkan halamannya seperti cetakan, dan scan, bila ada, bisa diunduh di sana.',
				'Bila sama, isi {migrationEffort} bila mau, lalu tekan {migrationVerify}. Statusnya menjadi {documentStatusReleasedMigrated}.',
				'Bila ada yang berbeda, tulis bedanya di {legacyReturnNote}, lalu tekan {legacyReturnButton}. Orang yang menandai dokumen menerimanya kembali bersama catatan Anda.'
			],
			tips: ['{migrationVerify} dan {legacyReturnButton} baru tampil sesudah dokumen ditandai siap diperiksa.', 'Orang yang memasukkan atau mengubah dokumen tidak bisa memeriksanya. Minta orang lain yang memegang {permV4}.', 'Project Leader atau Project Engineer hanya memeriksa customer di Project Group sendiri, kecuali akunnya bercakupan {scopeAll}.', '{legacyReturnButton} tidak mengirim email; catatannya menunggu di Menunggu Anda.'],
			image: 'legacy-check',
			imageAlt: 'Panel Dokumen lama untuk dokumen yang sudah ditandai siap diperiksa, dengan Verifikasi dan catatan untuk pengembalian.'
		},
		{
			id: 'refill-after-reset',
			title: 'Mengisi ulang data sesudah database direset',
			who: 'Admin, lalu PPAP Engineer',
			intro: 'Sesudah database direset, data dikembalikan dari berkas Excel dengan urutan tetap, karena setiap import membutuhkan data dari import sebelumnya. Setiap import melewati data yang sudah ada, jadi berkas boleh diunggah lagi dengan aman.',
			steps: [
				'Orang yang menjalankan server membuat akun admin pertama dengan perintah [[create-admin]] (lihat panduan reset docs/panduan/reset-database.md), lalu login dengannya.',
				'Admin: nyalakan {settingsMigration} di {navGroupAdmin}, lalu {navSettings}, dengan mengetik lagi password Anda. Lalu buka {navAccounts}, tekan {accountsImportLink}, unggah berkas akun, tekan {accountImportPreview}, lalu {accountImportRun}. Setiap akun mendapat password sementara yang wajib diganti saat login pertama.',
				'PPAP Engineer: buka {navGroupMaster}, lalu {navCustomers}, tekan {customersImportLink}, dan impor customer dan model.',
				'Buka {navGroupTemplates}, lalu {navProcesses}, tekan {processesImportLink}, dan impor nama proses beserta aliasnya.',
				'Buka {navProcessTemplates}, tekan {processTemplateImportLink}, dan impor poin PFMEA dan Control Plan. Lalu kembali ke {navProcessTemplates}, periksa poin setiap proses, dan tekan {versionPublish} pada draft-nya.',
				'Buka {navGroupDocuments}, lalu {navNumbers}, tekan {numberImportLink}, dan impor nomor lama di bagian {numberImportFileTitle}.',
				'Lanjutkan di {navLegacy}: {legacyReadyTitle} menunjukkan yang masih kurang, misalnya form set yang belum diterbitkan di {navFormSets}.',
				'Tekan {legacyImportLink} dan impor set dokumen lama, beserta data hardcopy setiap dokumen. Isi setiap dokumen lalu diketik atau dirakit di halaman dokumen.'
			],
			tips: [
				'Simpan berkas Excel yang memuat nama asli di komputer sendiri atau di folder data, jangan di repositori.',
				'Setiap langkah punya bab sendiri di panduan ini: akun, customer, proses, process template, nomor lama, dan dokumen lama.',
				'Sesudah semua dokumen lama masuk, admin mematikan {settingsMigration} lagi.'
			]
		},
		{
			id: 'dashboard',
			title: 'Dasbor',
			who: 'Semua orang',
			intro: 'Dasbor menghitung baris yang mengikuti template, dokumen per status, target yokoten, waktu revisi, dan usaha migrasi. Semua angka berasal dari data pada saat itu.',
			steps: [
				'Buka {navGroupReports}, lalu {navDashboard}.',
				'Pilih customer, atau biarkan {dashboardAllCustomers}.',
				'Baca {dashboardRows}: bagian baris yang tertaut ke poin template.',
				'Baca {dashboardRevision} dan {dashboardMigration} untuk angka waktu.'
			],
			tips: ['Waktu revisi hanya menghitung revisi yang dibuka perubahan yang diterima.', 'Menit migrasi adalah angka yang diketik saat verifikasi.'],
			image: 'dashboard',
			imageAlt: 'Dasbor dengan kartu baris, dokumen, yokoten, waktu revisi, dan migrasi.'
		},
		{
			id: 'released-documents',
			title: 'Dokumen terbit',
			who: 'Semua orang, juga akun Viewer (internal audit, QA, QC, produksi)',
			intro: 'Baca revisi yang berlaku dari PFD, PFMEA, atau Control Plan yang sudah terbit, persis seperti yang ditandatangani. Draft tidak pernah tampil di sini.',
			steps: [
				'Buka {navGroupDocuments}, lalu {navReleasedDocuments}.',
				'Pilih customer, lalu ketik nomor atau model di {releasedSearch} untuk mempersempit daftar.',
				'Tekan nomor untuk membaca dokumennya. Tab membuka dokumen lain di set yang sama.',
				'Tekan {checkTab} untuk membaca PFMEA dan CP terbit berdampingan, beserta tanda dicek.'
			],
			tips: ['Tidak ada yang bisa diubah di halaman ini.', 'Dokumen yang sedang direvisi tetap menampilkan revisi terbitnya sampai revisi baru terbit.'],
			image: 'released-documents',
			imageAlt: 'Halaman Dokumen terbit dengan daftar dokumen terbit satu customer.'
		},
		{
			id: 'periodic-review',
			title: 'Review 3 tahun',
			who: 'PPAP Engineer mencatat, verifikator mengonfirmasi; semua orang melihat peringatannya',
			intro: 'Set PFD, PFMEA, dan Control Plan yang 3 tahun tidak direvisi harus direview. Peringatannya muncul di {navHome}, di dasbor, di halaman dokumen, di {navPeriodicReviews}, dan sebagai email ke penyusun customer itu: kuning 90 hari sebelum jatuh tempo, merah sesudahnya.',
			steps: [
				'Buka {navGroupChanges}, lalu {navPeriodicReviews}. Kartu menghitung set yang lewat jatuh tempo, segera jatuh tempo, jatuh tempo dalam setahun, dan sudah direview tahun ini.',
				'Pilih {reviewTabDue}, {reviewTabYear}, atau {reviewTabAll}. Saring menurut customer atau engineer, dan centang {reviewShowEol} untuk melihat model end of life. {reviewDownload} menyimpan daftarnya.',
				'Tekan {reviewStart} pada satu set. Pilih {reviewChangesNeeded} lalu tekan {reviewOpenChange}: permintaan perubahan terbuka dengan pemicu Periodic review dan dokumen set itu.',
				'Atau pilih {reviewNoChange}, isi {reviewDate}, {reviewParticipants}, setiap butir daftar periksa, dan {reviewConclusion}, lalu tekan {reviewSave}. Orang kedua yang memegang hak V-1, misalnya {rolePpapEngineerSupervisor}, menekan {reviewConfirm} di {reviewWaitingTitle}; jam lalu mulai lagi.'
			],
			tips: ['Setiap dokumen punya jamnya sendiri: rilis terakhirnya, atau review terakhir set-nya yang dikonfirmasi.', 'PPAP Engineer atau Project Leader menandai model EOL di Master data → Models ({modelEolMark}). Set-nya keluar dari review.', 'Orang yang mencatat review tidak bisa mengonfirmasinya. Review yang dikonfirmasi tidak bisa diubah.'],
			image: 'periodic-review',
			imageAlt: 'Halaman Review 3 tahun dengan kartu jumlah dan satu set dokumen beserta jatuh temponya.'
		},
		{
			id: 'performance',
			title: 'Kinerja PPAP',
			who: 'PPAP Engineer, supervisor, dan manager',
			intro: 'Angka mingguan, bulanan, atau tahunan pekerjaan PPAP, dihitung dari perubahan, cetakan, scan bertanda tangan, dan rilis yang tercatat. Satu minggu dari Jumat sampai Kamis, jadi laporan hari Jumat memuat minggu yang baru selesai.',
			steps: [
				'Buka {navGroupReports}, lalu {navPerformance}.',
				'Pilih {performanceWeek}, {performanceMonth}, atau {performanceYear}. Tombol panah berpindah satu periode; pilih engineer atau customer untuk mempersempit. Tombol unduh menyimpan laporan sebagai Excel.',
				'Baca {performanceReceived}, {performanceReleased}, dan {performanceApprovedToReleased}, masing-masing dibandingkan dengan periode sebelumnya.',
				'Baca {performanceWhere}: {performanceStageEdit}, {performanceStageWaiting}, {performanceStagePrint}, dan {performanceStageRelease}; lalu pemicu, tren, yokoten, dan {performancePeopleTitle}.'
			],
			tips: ['Tidak ada target: laporan hanya mengumpulkan lamanya setiap tahap.', 'Tekan {wbShortRevisions}, lalu {revisionReady} pada draft yang sudah selesai, supaya {performanceStageWaiting} bisa diukur.'],
			image: 'performance',
			imageAlt: 'Laporan kinerja satu minggu dengan jumlah perubahan dan waktu per tahap.'
		},
		{
			id: 'roles',
			title: 'Peran dan hak',
			who: 'Admin',
			intro: 'Peran adalah kumpulan hak. Katalog hak tetap; admin menentukan hak mana yang dipegang setiap peran kerja, dan bisa menambah peran, jadi akses bisa berubah tanpa mengubah program.',
			steps: [
				'Buka {navGroupAdmin}, lalu {navRoles}. Setiap kolom adalah satu peran dan setiap baris satu hak; di bawah nama peran tampil jumlah akun pemegangnya.',
				'Centang atau hilangkan centang satu hak di kolom peran kerja, lalu tekan {rolesSave} di bawah kolom itu.',
				'Untuk menambah peran, isi {rolesNameEn} dan {rolesNameId} di {rolesAddTitle}, pilih {rolesCopyFrom} untuk mulai dari peran lain, lalu tekan {rolesAdd}.',
				'Tekan {rolesRename} di bawah kolom untuk mengganti nama. Tekan {rolesDeactivate} bila tidak ada lagi akun yang memegang peran itu; centang {rolesShowInactive} untuk melihatnya lagi.',
				'Berikan peran ke orang lewat {navAccounts}. Perubahan langsung berlaku untuk semua akun yang memegang peran itu.'
			],
			tips: [
				'Ajukan perubahan adalah hak E-3: hilangkan centangnya untuk mencabut dari satu peran, atau centang untuk memberikannya ke peran lain. Akun dengan E-3 tanpa L-4 hanya melihat permintaannya sendiri.',
				'G-1 (catatan genba) sudah bisa diatur, tetapi layarnya belum ada.',
				'Peran tidak pernah dihapus, supaya audit log tetap terbaca. Peran lama yang sudah digabung ke peran sekarang nonaktif.',
				'Peran Admin dan Viewer tetap, dan hak admin (A-1 sampai A-4) tidak bisa diberikan ke peran kerja.',
				'Hak dasar L-1 sampai L-3 selalu tercentang.',
				'Beberapa aturan tidak bisa dimatikan peran mana pun: pemohon tidak memverifikasi permintaannya sendiri, dan penyusun draft tidak mencatat rilisnya.',
				'Dokumen customer di luar Project Group Anda tidak tampil sama sekali, dan alamatnya menjawab "tidak ada".'
			],
			image: 'roles',
			imageAlt: 'Halaman Peran dengan satu kolom per peran dan satu baris per hak.'
		},
		{
			id: 'service-accounts',
			title: 'Aplikasi lain (API integrasi)',
			who: 'Admin',
			intro: 'Aplikasi lain, misalnya MES, bisa membaca dokumen terbit dan mengusulkan perubahan lewat API integrasi. Aplikasi itu tidak pernah mengubah dokumen secara langsung: usulannya menjadi perubahan yang diterima atau ditolak verifikator seperti biasa.',
			steps: [
				'Buka {navGroupAdmin}, lalu {navServiceAccounts}. Di {serviceAccountAdd}, isi nama, tim pemilik, kontak, dan tujuan.',
				'Centang hanya scope yang dibutuhkan aplikasi itu, dan customer yang dokumennya boleh dilihat. Tekan {serviceAccountCreate}.',
				'Tekan {serviceTokenIssue}. Token tampil sekali dan disalin ke clipboard. Berikan ke tim pemilik lewat jalur yang aman.',
				'Untuk mengganti token, terbitkan token baru, tunggu tim pindah ke token itu, lalu tekan {serviceTokenRevoke} pada token lama.',
				'Bila aplikasi tidak dipakai lagi, tekan {serviceAccountDisable}. Semua tokennya langsung ditolak.'
			],
			tips: [
				'Token kedaluwarsa sesudah 90 hari, kecuali Anda memilih masa berlaku lain.',
				'Aplikasi hanya melihat revisi terbit, tidak pernah draft.',
				'Usulan dari aplikasi tampil di {navChanges} dengan nama aplikasi sebagai pemohon. Verifikatornya tidak boleh orang yang disebut aplikasi itu.',
				'Kontrak untuk tim lain adalah berkas api/integration.yaml.'
			],
			image: 'service-accounts',
			imageAlt: 'Halaman Service account dengan satu aplikasi, scope, customer, dan tokennya.'
		},
		{
			id: 'notifications',
			title: 'Email notifikasi',
			who: 'Semua orang untuk alamat sendiri, Admin untuk pengaturan',
			intro: 'Sistem mengirim email bila ada yang menunggu seseorang: perubahan untuk diverifikasi, keputusan atas perubahan Anda, tanda tangan digital yang ditunggu, dokumen bertanda tangan yang siap dirilis, dokumen lama yang siap diperiksa, yokoten yang perlu diputuskan, dan lainnya. Email hanya memberi tahu; pekerjaannya selalu dilakukan di sistem ini.',
			steps: [
				'Isi alamat Anda sendiri: tekan nama Anda di bilah atas, lalu {navAccount}, isi {accountEmailTitle}, lalu tekan {accountEmailSave}. Admin juga bisa mengisinya di {navAccounts} dengan {accountEmail}.',
				'Admin membuka {navGroupAdmin}, lalu {navNotifications}, untuk melihat cara email dikirim dan menyalakan atau mematikan setiap peristiwa.',
				'Tekan {notifyTest} untuk memastikan email sampai ke alamat Anda.',
				'{notifyOutbox} menampilkan setiap email beserta statusnya. {notifyStatus_skipped} dengan {notifyReason_no_email} berarti orang itu belum punya alamat.'
			],
			tips: [
				'IT mengatur server email (Microsoft 365) di pengaturan server. Sebelum itu email tercatat tetapi tidak dikirim.',
				'Anda tidak pernah mendapat email atas aksi Anda sendiri.',
				'Email tidak pernah memuat password atau token.'
			],
			image: 'notifications',
			imageAlt: 'Halaman Email notifikasi dengan server email, daftar peristiwa, dan kotak keluar.'
		},
		{
			id: 'admin-health',
			title: 'Kesehatan web (admin)',
			who: 'Admin',
			intro: 'Beranda akun admin menampilkan kondisi aplikasi web dan di mana pekerjaan tertahan. Isi dokumen tidak tampil.',
			steps: [
				'Login dengan akun admin. Beranda menampilkan kartu: tanda tangan tertahan, error server, laporan masalah, email, akun, backup terakhir, dan rantai audit log.',
				'Baca {adminTopSignatures}: lima tanda tangan digital yang paling lama tertahan, beserta orang yang ditunggu.',
				'Buka {navGroupAdmin}, lalu {navAdminHealth} untuk semua tanda tangan tertahan, semua error server dengan request ID-nya, dan semua laporan masalah.',
				'Untuk laporan masalah, pilih {adminStatus}, tulis {adminNote}, lalu tekan {adminSave}.',
				'{adminProcessed} menghitung revisi yang terbit minggu laporan ini dan bulan ini, per pemicu.'
			],
			tips: [
				'Error server menampilkan request ID yang sama dengan yang dilihat pengguna di layar.',
				'Lama tertahan dihitung sejak tanda tangan sebelumnya, atau sejak dokumen dikirim bila slot pertama yang ditunggu.'
			],
			image: 'admin-health',
			imageAlt: 'Beranda akun admin dengan kartu kesehatan dan tanda tangan yang paling lama tertahan.'
		},
		{
			id: 'audit',
			title: 'Audit log',
			who: 'Admin',
			intro: 'Setiap perubahan data dicatat: siapa, kapan, dan apa. Tidak ada yang bisa mengubah atau menghapus catatan ini.',
			steps: [
				'Buka {navGroupAdmin}, lalu {navAuditLog}.',
				'Baca daftarnya dari entri terbaru. Setiap entri menampilkan akun dan orang pemegangnya.',
				'Tekan {auditVerify} untuk memeriksa bahwa tidak ada entri yang diubah.'
			],
			image: 'audit',
			imageAlt: 'Halaman Audit log dengan daftar entri.'
		},
		{
			id: 'problems',
			title: 'Bila ada masalah',
			who: 'Semua pengguna',
			intro: 'Sebagian besar masalah punya salah satu penyebab berikut.',
			steps: [
				'Menu atau tombol tidak ada: akun Anda tidak punya peran itu. Minta admin menambahkan perannya.',
				'Lupa kata sandi, atau akun terkunci: minta admin menekan {accountResetPassword} untuk akun Anda.',
				'Pesan merah muncul di bawah satu isian: betulkan isian itu dan simpan lagi. Belum ada yang tersimpan.',
				'Pesan menyebut versi tidak bisa diubah: versinya sudah terbit. Tekan {versionNew} dan ubah draft barunya.',
				'Halaman terlihat lama setelah pembaruan: muat ulang halaman di browser.',
				'Hal lain: tekan {reportProblem} di bilah atas dan ceritakan masalahnya. Admin melihat halaman dan request ID terakhir.'
			]
		}
	]
};
