// Tiga jalur kerja halaman Bantuan, bahasa Indonesia (D-260). Bentuk dan
// penandanya dijelaskan di content.ts. Setiap perubahan di sini dibuat juga
// di paths-en.ts. Nomor dokumennya karangan (D-234).
import type { HelpPath, PathStep } from './content.ts';

// Meminta tanda tangan sama untuk dokumen baru dan revisi.
const signing: PathStep = {
	title: 'Minta tanda tangan',
	who: 'PPAP Engineer atau Project Leader, lalu penanda tangan di rute approval',
	actions: ['Dikerjakan per dokumen: PFD, PFMEA, dan CP masing-masing. Cara yang dipakai mengikuti pengaturan customer.'],
	ways: [
		{
			name: 'Digital',
			actions: [
				'Di toolbar dokumen, tekan {wbShortSign}. Pilih penanda tangannya, ketik password Anda, lalu tekan {sigSend}.',
				'Setiap penanda tangan membuka {navGroupChanges}, lalu {navSignatures}, dan menekan {sigOpenSign}. Urutannya mengikuti rute.'
			]
		},
		{
			name: 'Di kertas',
			actions: [
				'Di toolbar dokumen, tekan {wbShortRevisions}, lalu {revisionReady}.',
				'Tekan {wbShortPrint}, pilih {printPurpose_signature}, lalu tekan {printPdf}.',
				'Sesudah kertasnya lengkap ditandatangani, PPAP Engineer mengunggah scan-nya di {wbShortRevisions} dengan {scanUploadButton}.'
			]
		}
	],
	back: 'Bila penanda tangan digital menolak, draft terbuka lagi beserta alasannya. Perbaiki, lalu kirim ulang.',
	chapters: ['signatures', 'printing']
};

const submission: PathStep = {
	title: 'Catat pengiriman ke customer',
	who: 'PPAP Engineer, bila customer memintanya',
	actions: ['Di toolbar dokumen, tekan {wbShortSubmission}, lalu {subEdit} pada revisinya. Isi tanggal kirim dan hasilnya.'],
	chapters: ['submission-control']
};

export const pathsId: HelpPath[] = [
	{
		id: 'path-new',
		name: 'Membuat dokumen baru',
		when: 'Model belum punya PFD, PFMEA, dan CP',
		intro: 'Dari nomor sampai revisi 0 terbit, untuk satu set PFD, PFMEA, dan CP.',
		before: [
			'Customer, model, dan part number sudah ada di {navGroupMaster}.',
			'Pemegang jabatan dan rute approval customer sudah dicatat di {navGroupMaster}.',
			'Form set customer sudah terbit. Yang menerbitkan PPAP Engineer Supervisor.',
			'Proses sudah ada di {navGroupTemplates}. Process template boleh menyusul, tetapi langkah tanpa template harus diisi sendiri.'
		],
		beforeChapters: ['customers', 'positions', 'form-sets', 'processes', 'process-templates'],
		steps: [
			{
				title: 'Daftarkan nomornya',
				who: 'PPAP Engineer atau Project Leader',
				actions: ['Buka {navGroupDocuments}, lalu {navNumbers}, dan pilih customer.', 'Biarkan pilihan satu set tercentang, lalu tekan {numberRegister}.'],
				result: 'Tiga nomor dengan nomor berjalan yang sama, misalnya SH-AB-030, SF-AB-030, dan SC-AB-030.',
				status: 'numberStatusReserved',
				chapters: ['numbers']
			},
			{
				title: 'Buat ketiga dokumennya',
				who: 'PPAP Engineer atau Project Leader',
				actions: [
					'Buka {navGroupDocuments}, lalu {navDocuments}, dan pilih customer.',
					'Di {documentCreateTitle}, pilih nomor PFD, format, model, dan part number, lalu tekan {documentCreate}.',
					'Ulangi untuk nomor PFMEA dan CP. Formatnya mengikuti dokumen pertama.'
				],
				result: 'Tiga dokumen di revisi 0.',
				status: 'versionStatusDraft',
				chapters: ['format-choice', 'documents']
			},
			{
				title: 'Isi PFD lebih dulu',
				who: 'PPAP Engineer atau Project Leader',
				actions: [
					'Isi satu baris per langkah: nomor langkah, proses, Flow Symbol, dan tujuan NG.',
					'Tekan {wbShortDiagram} di toolbar untuk memeriksa alurnya sambil mengisi.'
				],
				result: 'Alur proses lengkap. PFMEA dan CP dirakit dari sini.',
				chapters: ['documents']
			},
			{
				title: 'Rakit PFMEA dan CP dari PFD',
				who: 'PPAP Engineer atau Project Leader',
				actions: [
					'Buka PFMEA atau CP lewat tab di bagian bawah layar, lalu tekan {wbShortPfd} di toolbar.',
					'Centang langkahnya dan tekan {pfdApply}.',
					'Lengkapi sel yang masih kosong atau berisi [[--]].'
				],
				result: 'Baris PFMEA dan CP mengikuti nomor dan urutan langkah PFD.',
				chapters: ['documents']
			},
			{
				title: 'Cek PFMEA terhadap CP, lalu lihat hasil cetaknya',
				who: 'PPAP Engineer',
				actions: [
					'Di tab {checkTab}, bandingkan keduanya satu proses demi satu proses dan tekan {checkMark}.',
					'Tekan {wbShortPreview} untuk melihat halamannya seperti cetakan.'
				],
				result: 'Setiap proses mencatat siapa yang mengecek dan kapan.',
				chapters: ['documents']
			},
			signing,
			{
				title: 'Catat rilisnya',
				who: 'PPAP Engineer lain, bukan penyusun draft itu',
				other: true,
				actions: ['Buka dokumen, tekan {wbShortRevisions}, lalu [[Catat rilis revisi 0]].'],
				result: 'Revisi 0 berlaku dan tampil di Dokumen terbit. Isinya tidak bisa diubah lagi.',
				status: 'documentStatusReleased',
				chapters: ['printing']
			},
			submission
		],
		done: 'Ketiga dokumen berstatus {documentStatusReleased}. Perubahan berikutnya lewat jalur Merevisi dokumen.'
	},
	{
		id: 'path-revision',
		name: 'Merevisi dokumen',
		when: 'Dokumen sudah terbit dan isinya harus berubah',
		intro: 'Dokumen terbit tidak bisa langsung diubah. Setiap revisi berangkat dari permintaan perubahan yang diterima.',
		before: [
			'Dokumennya berstatus {documentStatusReleased} atau {documentStatusReleasedMigrated}.',
			'Ada dokumen pendukung, misalnya ECR, laporan 8D, atau foto NG.',
			'Orang yang memverifikasi sudah dicatat di {navPositions}: Project Leader atau Project Engineer Project Group customer, atau APQP/PPAP Controller.'
		],
		beforeChapters: ['released-documents', 'positions'],
		steps: [
			{
				title: 'Ajukan perubahannya',
				who: 'Pemohon perubahan, PPAP Engineer, atau Project Leader',
				actions: [
					'Buka {navReleasedDocuments}, pilih customer, buka dokumennya, lalu tekan {requestNew}.',
					'Isi pemicu, jenis perubahan, dan alasan. Centang semua dokumen yang terdampak.',
					'Lampirkan dokumen pendukung, lalu tekan {requestSend}.'
				],
				result: 'Permintaan bernomor, misalnya CHG-0012. Pemohon melacaknya di halaman permintaan itu.',
				status: 'stageSubmitted',
				chapters: ['requests']
			},
			{
				title: 'Verifikasi permintaannya',
				who: 'Project Leader atau Project Engineer customer itu, atau APQP/PPAP Controller. Bukan pemohonnya',
				other: true,
				actions: [
					'Buka {navHome}. Permintaannya tampil di Menunggu Anda; tekan {homeOpen}.',
					'Baca lampirannya, tulis {changeVerifyNote}, lalu tekan {changeAccept} atau {changeReject}.'
				],
				result: 'Setiap dokumen terdampak mendapat draft revisi berikutnya. Revisi lama tetap berlaku.',
				status: 'stageDraft',
				back: 'Bila ditolak, jalurnya berhenti di sini. Pemohon membaca catatannya dan bisa mengajukan permintaan baru.',
				chapters: ['changes']
			},
			{
				title: 'Ubah draft-nya',
				who: 'PPAP Engineer atau Project Leader',
				actions: [
					'Buka dokumennya dari halaman permintaan itu, lalu ubah sel yang perlu.',
					'Di permintaan, isi {impactTitle} untuk PFD, PFMEA, CP, WI, dan standar inspeksi, lalu tekan {impactSave}.'
				],
				result: 'Isi baru ada di draft dan belum berlaku.',
				chapters: ['changes', 'documents']
			},
			{
				title: 'Periksa bedanya',
				who: 'PPAP Engineer',
				actions: [
					'Tekan {wbShortRevisions} dan lihat {diffTitle}: revisi terbit terhadap draft, per baris dan per sel.',
					'Di tab {checkTab}, tekan lagi {checkMark} untuk proses yang berubah.',
					'Tekan {wbShortPreview} dan pastikan segitiga merah ada di setiap sel yang berubah.'
				],
				result: 'Hanya bagian yang diminta yang berubah.',
				chapters: ['changes', 'documents', 'printing']
			},
			signing,
			{
				title: 'Catat rilisnya',
				who: 'PPAP Engineer lain, bukan penyusun draft itu',
				other: true,
				actions: ['Buka dokumen, tekan {wbShortRevisions}, lalu [[Catat rilis revisi 1]], sesuai nomor revisinya.'],
				result: 'Revisi baru menggantikan revisi lama, dan pemohon melihatnya di permintaannya.',
				status: 'documentStatusReleased',
				chapters: ['printing']
			},
			submission,
			{
				title: 'Sebarkan ke model lain',
				who: 'PPAP Engineer atau Project Leader, bila perbaikannya juga berlaku di sana',
				actions: ['Buka permintaan yang sudah diterima, lalu tekan {yokotenSpread}.'],
				result: 'Setiap model tujuan mendapat permintaannya sendiri dan mengikuti jalur ini dari langkah 2.',
				chapters: ['yokoten']
			}
		],
		done: 'Revisi baru berstatus {documentStatusReleased}, dan permintaannya juga bertahap {stageReleased}.'
	},
	{
		id: 'path-legacy',
		name: 'Memasukkan dokumen lama',
		when: 'Dokumen sudah ada dan ditandatangani di kertas',
		intro: 'Dokumen masuk di revisinya yang sekarang, dengan isi yang sama seperti hardcopy. Perbaikan isi menyusul lewat jalur revisi.',
		before: [
			'Admin menyalakan {settingsMigration} di {navGroupAdmin}, lalu {navSettings}, dengan password akunnya sendiri.',
			'Hardcopy bertanda tangan ada di tangan Anda.',
			'Ada dua orang: satu memasukkan, satu memeriksa.'
		],
		beforeChapters: ['migration', 'form-sets', 'customers', 'processes'],
		steps: [
			{
				title: 'Periksa kesiapannya',
				who: 'PPAP Engineer',
				actions: ['Buka {navGroupDocuments}, lalu {navLegacy}, dan pilih customer.', 'Di {legacyReadyTitle}, selesaikan langkah yang belum selesai lewat tautannya.'],
				result: 'Mode migrasi, form set, model, dan proses sudah siap.',
				chapters: ['migration']
			},
			{
				title: 'Masukkan set-nya',
				who: 'PPAP Engineer',
				actions: [
					'Satu set: di {legacySetTitle}, ketik nomornya beserta revisinya, misalnya SH-AB-026-02. Isi tanggal berlaku, nama di hardcopy, dan model, lalu tekan {legacySetSubmit}.',
					'Banyak set sekaligus: tekan {legacyImportLink}.'
				],
				result: 'Dokumennya sudah masuk, isinya belum ada.',
				status: 'legacyStateEmpty',
				back: 'Salah ketik nomor, revisi, tanggal, nama, atau model? Tekan {legacyCorrect} di papan status. Bisa dilakukan sampai dokumennya diverifikasi.',
				chapters: ['migration', 'legacy-correct']
			},
			{
				title: 'Isi dokumennya',
				who: 'PPAP Engineer',
				actions: [
					'Ketik atau rakit isinya sampai sama dengan hardcopy. PFD dulu, supaya PFMEA dan CP bisa dirakit darinya.',
					'Jangan memperbaiki isi yang lama di sini.'
				],
				result: 'Isi di layar sama dengan hardcopy.',
				status: 'legacyStateDraft',
				chapters: ['documents']
			},
			{
				title: 'Lengkapi, lalu tandai siap diperiksa',
				who: 'PPAP Engineer',
				actions: [
					'Di toolbar dokumen, tekan {wbShortBaseline} dan ikuti urutannya: data di hardcopy, riwayat revisi lama, pratinjau, lalu scan bila ingin disimpan.',
					'Tekan {legacyMarkButton}.'
				],
				result: 'Pemeriksa mendapat tugas di Beranda dan email.',
				status: 'legacyStateToVerify',
				chapters: ['migration']
			},
			{
				title: 'Cocokkan dengan hardcopy',
				who: 'Orang lain: PPAP Engineer, PPAP Engineer Supervisor, atau Project Leader dan Project Engineer customer itu',
				other: true,
				actions: [
					'Buka {navHome}, lalu tekan {homeOpen} di Menunggu Anda.',
					'Cocokkan isi, header, dan riwayatnya. Bila sama, tekan {migrationVerify}.'
				],
				result: 'Dokumen berlaku di revisinya yang sekarang.',
				status: 'documentStatusReleasedMigrated',
				back: 'Bila ada yang berbeda, tulis bedanya dan tekan {legacyReturnButton}. Dokumen kembali ke langkah 3.',
				chapters: ['legacy-check']
			}
		],
		done: 'Semua dokumen customer berstatus {documentStatusReleasedMigrated}. Sesudah semua customer selesai, admin mematikan {settingsMigration}. Perubahan berikutnya lewat jalur Merevisi dokumen.'
	}
];
