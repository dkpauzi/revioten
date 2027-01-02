// Teks layar untuk register nomor dokumen (Tahap 2).
import type { DocumentNumber, DocumentTypeRef, NumberImportLine, SequenceRange } from './api/gen/index.ts';
import { t, type MessageKey } from './i18n/index.ts';

const statusKeys: Record<DocumentNumber['status'], MessageKey> = {
	reserved: 'numberStatusReserved',
	in_use: 'numberStatusInUse',
	released: 'numberStatusReleased',
	obsolete: 'numberStatusObsolete',
	void: 'numberStatusVoid',
	skipped: 'numberStatusSkipped'
};

// skippedText menulis nomor yang dilewati saat daftar sebagai set (M2.4,
// ASUMSI E-64), dipisah koma, atau "" bila tidak ada.
export function skippedText(numbers: DocumentNumber[]): string {
	return numbers
		.filter((n) => n.status === 'skipped')
		.map((n) => n.number)
		.join(', ');
}

// statusLabel memberi nama tampilan status nomor (R-NUM-04).
export function statusLabel(status: DocumentNumber['status']): string {
	return t(statusKeys[status]);
}

// reservedDays menghitung berapa hari penuh nomor sudah Reserved, untuk
// melihat nomor yang terlalu lama dipesan tapi tidak dipakai (R-NUM-04,
// ASUMSI E-62: belum ada ambang dan pengingat otomatis).
export function reservedDays(createdAt: string, now: Date): number {
	const day = 24 * 60 * 60 * 1000;
	return Math.max(0, Math.floor((now.getTime() - new Date(createdAt).getTime()) / day));
}

// canVoid dan canObsolete mengikuti perubahan status yang boleh di Tahap 2
// (M2.3). Nomor Released juga boleh di-Void selama belum punya dokumen,
// misalnya nomor lama yang salah ketik (D-258). Server tetap memeriksanya.
export function canVoid(n: DocumentNumber): boolean {
	return n.status === 'reserved' || n.status === 'in_use' || (n.status === 'released' && !n.has_document);
}

export function canObsolete(n: DocumentNumber): boolean {
	return n.status === 'released';
}

// registeredText menulis nomor hasil pendaftaran, dipisah koma. Revisi awal
// ditulis di belakang nomor bila bukan 0, misalnya "SC-AB-001 (-04)" (M2.4).
export function registeredText(numbers: DocumentNumber[]): string {
	return numbers
		.filter((n) => n.status !== 'skipped')
		.map((n) => (n.initial_revision === 0 ? n.number : `${n.number} (${n.revision_label})`))
		.join(', ');
}

const lineResultKeys: Record<NumberImportLine['result'], MessageKey> = {
	imported: 'numberImportLineImported',
	existing: 'numberImportLineExisting',
	duplicate: 'numberImportLineDuplicate',
	customer_mismatch: 'numberImportLineMismatch',
	invalid: 'numberImportLineInvalid',
	type_repeated: 'numberImportLineTypeRepeated',
	unknown_customer: 'numberImportLineUnknownCustomer',
	inactive_customer: 'numberImportLineInactiveCustomer',
	invalid_status: 'numberImportLineInvalidStatus'
};

// lineResultText memberi teks hasil satu baris impor nomor lama (M2.5). Nomor
// ganda menunjuk baris tempat nomor itu pertama muncul.
export function lineResultText(line: NumberImportLine): string {
	return t(lineResultKeys[line.result], { line: String(line.first_line ?? '') });
}

// rangesText menulis rentang nomor berjalan dari laporan impor, misalnya
// "003–006, 010". Daftar kosong menjadi "".
export function rangesText(ranges: SequenceRange[]): string {
	return ranges.map((r) => (r.first === r.last ? r.first : `${r.first}–${r.last}`)).join(', ');
}

// typeNames menulis nama jenis dokumen, dipisah koma, misalnya "PFD, CP".
export function typeNames(types: DocumentTypeRef[]): string {
	return types.map((d) => d.name).join(', ');
}

// revisionLabel menulis revisi dengan jumlah digit dari master data, misalnya
// 5 menjadi -05 (R-REV-01). Tanpa revisi menjadi "".
export function revisionLabel(revision: number | undefined, digits: number): string {
	return revision === undefined ? '' : '-' + String(revision).padStart(digits, '0');
}
