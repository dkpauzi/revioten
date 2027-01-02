// Data tur. Semuanya karangan (D-234): customer, model, part number, nama
// orang, dan isi form. Tidak ada yang disalin dari dokumen perusahaan.
//
// Customer CH dan model C-1 sengaja sama dengan berkas contoh import set
// (e2e/fixtures/legacy-sets-import.xlsx), supaya tur bisa memakai berkas itu.

// Person adalah satu akun kerja di tur. Password-nya hanya dipakai di database
// uji revioten_e2e, yang dibuat ulang setiap kali tur dijalankan.
export type Person = { login: string; name: string; password: string };

export const people = {
	engineer: { login: 'contoh.penyusun', name: 'Contoh Penyusun', password: 'kopi pagi di pabrik' },
	control: { login: 'contoh.kontrol', name: 'Contoh Dokumen Kontrol', password: 'rilis oleh orang kedua' },
	supervisor: { login: 'contoh.supervisor', name: 'Contoh Supervisor', password: 'verifikasi dengan catatan' },
	leader: { login: 'contoh.leader', name: 'Contoh Project Leader', password: 'cek dulu baru tanda tangan' },
	npi: { login: 'contoh.npi', name: 'Contoh NPI Manager', password: 'setuju sesudah membaca' },
	qa: { login: 'contoh.qaqc', name: 'Contoh QA QC Manager', password: 'kualitas nomor satu' },
	requester: { login: 'contoh.pemohon', name: 'Contoh Pemohon Produksi', password: 'satu permintaan satu alasan' }
} satisfies Record<string, Person>;

export const projectGroup = { code: 'GR1', name: 'Contoh Project Group 1' };
export const customer = { code: 'CH', name: 'Contoh Customer CH' };
export const customerLabel = `${customer.code} · ${customer.name}`;

export const model = 'C-1';
export const part = { number: 'CH-1000-A', name: 'Contoh Main Board' };
// Model kedua, tujuan penyebaran perbaikan (yokoten) di jalur revisi.
export const otherModel = 'C-2';

// Step adalah satu langkah PFD: nomor, proses, simbol, dan tujuan NG.
export type Step = { operation: string; process: string; symbol: 'process' | 'decision'; ng?: 'scrap' | 'ncp' };

export const flow: Step[] = [
	{ operation: '1', process: 'Part Receiving', symbol: 'process' },
	{ operation: '2', process: 'IQC', symbol: 'decision', ng: 'ncp' },
	{ operation: '3', process: 'Kitting', symbol: 'process' },
	{ operation: '4.1', process: 'Solder Paste Printing', symbol: 'process' },
	{ operation: '4.2', process: 'SPI', symbol: 'decision', ng: 'scrap' },
	{ operation: '4.3', process: 'SMT Placement', symbol: 'process' },
	{ operation: '4.4', process: 'Reflow', symbol: 'process' },
	{ operation: '4.5', process: 'AOI', symbol: 'decision', ng: 'scrap' },
	{ operation: '5', process: 'ICT', symbol: 'decision', ng: 'scrap' },
	{ operation: '6', process: 'Final Visual Inspection', symbol: 'decision', ng: 'scrap' },
	{ operation: '7', process: 'Packing', symbol: 'process' }
];

// Alias proses, yaitu nama lain yang dipakai orang untuk proses yang sama.
export const aliases: Record<string, string> = {
	IQC: 'Incoming Quality Control',
	SPI: 'Solder Paste Inspection',
	ICT: 'In Circuit Test',
	'Final Visual Inspection': 'FVI'
};

// Dokumen lama di tur lebih pendek: empat langkah pertama saja.
export const legacyFlow = flow.slice(0, 4);

// Poin process template: jenis dokumen, teks, dan isi per kunci kolom form (D-146).
export type PointData = { type: 'pfmea' | 'cp'; text: string; content: Record<string, string | number> };

// Solder Paste Printing: poinnya dibuat di layar, lalu isinya dilengkapi.
export const printing = {
	process: 'Solder Paste Printing',
	subprocess: 'Printing',
	points: [
		{
			type: 'pfmea',
			text: 'Program printer salah',
			content: {
				requirement: 'Contoh: program sesuai model',
				failure_mode: 'Program printer salah',
				failure_effect: 'Contoh: solder kurang atau berlebih',
				severity: 7,
				failure_cause: 'Contoh: program lama belum diganti',
				prevention_control: 'Contoh: scan barcode model sebelum mulai',
				occurrence: 2,
				detection_control: 'Contoh: SPI 100%',
				detection: 3
			}
		},
		{
			type: 'cp',
			text: 'Cek jenis solder paste',
			content: {
				machine_tool: 'Contoh: printer solder paste',
				product_characteristic: 'Solder paste',
				product_specification: 'Contoh: jenis sesuai daftar material',
				control_method: 'Cek label',
				sample_frequency: 'Setiap ganti model',
				owner: 'Production'
			}
		}
	] as PointData[],
	// Varian khusus model C-1: yang paling spesifik menang.
	variant: {
		text: 'Cek jenis solder paste: tipe A',
		content: {
			machine_tool: 'Contoh: printer solder paste',
			product_characteristic: 'Solder paste',
			product_specification: 'Contoh: tipe A',
			control_method: 'Cek label',
			sample_frequency: 'Setiap ganti model',
			owner: 'Production'
		}
	}
};

// Template lain disiapkan sekaligus, supaya tur tidak mengulang langkah yang sama.
export const otherTemplates: { process: string; subprocess: string; points: PointData[] }[] = [
	{
		process: 'Part Receiving',
		subprocess: 'Receiving',
		points: [
			{
				type: 'pfmea',
				text: 'Part yang diterima salah',
				content: {
					requirement: 'Contoh: part sesuai surat jalan',
					failure_mode: 'Part yang diterima salah',
					failure_effect: 'Contoh: line berhenti',
					severity: 6,
					failure_cause: 'Contoh: label tidak dicocokkan',
					prevention_control: 'Contoh: cocokkan label dengan surat jalan',
					occurrence: 2,
					detection_control: 'Contoh: scan label 100%',
					detection: 4
				}
			},
			{
				type: 'cp',
				text: 'Cek label part',
				content: {
					machine_tool: 'Contoh: barcode scanner',
					process_characteristic: 'Label part',
					process_specification: 'Contoh: sama dengan surat jalan',
					control_method: 'Scan label',
					sample_frequency: 'Setiap kedatangan',
					owner: 'Warehouse'
				}
			}
		]
	},
	{
		process: 'IQC',
		subprocess: 'General',
		points: [
			{
				type: 'pfmea',
				text: 'Part NG lolos pemeriksaan',
				content: {
					requirement: 'Contoh: part sesuai gambar',
					failure_mode: 'Part NG lolos pemeriksaan',
					failure_effect: 'Contoh: assembly tidak bisa dirakit',
					severity: 7,
					failure_cause: 'Contoh: standar inspeksi tidak jelas',
					prevention_control: 'Contoh: standar inspeksi per part',
					occurrence: 2,
					detection_control: 'Contoh: ukur sampel per lot',
					detection: 5
				}
			},
			{
				type: 'cp',
				text: 'Ukur dimensi part',
				content: {
					machine_tool: 'Contoh: caliper',
					product_characteristic: 'Dimensi part',
					product_specification: 'Contoh: sesuai gambar',
					control_method: 'Ukur sampel',
					sample_frequency: 'Setiap lot',
					owner: 'IQC'
				}
			}
		]
	}
];

// Perubahan yang diminta di jalur revisi.
export const change = {
	reason: 'Contoh: jenis solder paste dicek setiap shift, tidak hanya saat ganti model',
	frequency: 'Setiap shift',
	file: 'contoh-laporan-8D.pdf'
};

// Dokumen lama: nomornya sengaja salah ketik dulu, lalu dibetulkan.
export const legacy = {
	typed: '620',
	running: '026',
	revisions: { PFD: '2', PFMEA: '3', CP: '4' },
	effective: '2025-03-10',
	prepared: 'Budi Santoso',
	approved: 'Siti Aminah',
	approvedFull: 'Siti Aminah, Agus Wijaya',
	history: [
		{ revision: '00', date: '2022-06-01', description: 'Contoh: rilis awal' },
		{ revision: '01', date: '2023-04-12', description: 'Contoh: tambah proses AOI' },
		{ revision: '02', date: '2024-08-20', description: 'Contoh: ganti jenis solder paste' },
		{ revision: '03', date: '2025-03-10', description: 'Contoh: ubah cara deteksi IQC' }
	],
	note: 'Contoh: di hardcopy, pencegahan baris pertama menyebut daftar part'
};
