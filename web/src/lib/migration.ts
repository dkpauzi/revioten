// Logika menu migrasi (D-215, D-216). Nomor lama diketik seperti di
// hardcopy atau nama berkasnya, misalnya SH-TR-020-02; layar memisahkan
// nomor (SH-TR-020) dan revisinya (2). Bawaannya satu set: cukup satu nomor,
// dan dua lainnya mengikuti nomor berjalan yang sama di server.
import type { FormSetList, LegacySetDocument, MigrationOverview } from '#lib/api/gen/index.ts';

export type TypeKey = LegacySetDocument['document_type_key'];

export const typeKeys: TypeKey[] = ['pfd', 'pfmea', 'cp'];

// SetRow adalah satu baris isian: satu dokumen lama.
export type SetRow = {
	key: TypeKey;
	number: string;
	// Isian angka: input type=number memberi number, atau '' / null bila kosong.
	revision: string | number | null;
	effectiveDate: string;
	preparedBy: string;
	approvedBy: string;
};

export function emptyRows(): SetRow[] {
	return typeKeys.map((key) => ({ key, number: '', revision: '', effectiveDate: '', preparedBy: '', approvedBy: '' }));
}

// splitLegacyNumber memisahkan akhiran revisi (D-217): nomor dengan
// pola {prefix}-{customer}-{seq} punya dua tanda hubung, jadi segmen angka
// keempat adalah revisi. Huruf diubah ke huruf besar.
export function splitLegacyNumber(text: string): { number: string; revision: number | null } {
	const value = text.trim().toUpperCase();
	const parts = value.split('-');
	if (parts.length >= 4 && /^\d{1,3}$/.test(parts[parts.length - 1])) {
		return { number: parts.slice(0, -1).join('-'), revision: Number(parts[parts.length - 1]) };
	}
	return { number: value, revision: null };
}

// followingNumber menulis nomor yang mengikuti nomor sumber, untuk contoh di
// layar: awalan sumber diganti awalan jenis lain. Server yang menentukan.
export function followingNumber(source: string, sourcePrefix: string, targetPrefix: string): string {
	if (source === '' || !source.startsWith(sourcePrefix + '-')) {
		return '';
	}
	return targetPrefix + source.slice(sourcePrefix.length);
}

// setDocuments menyusun baris isian untuk POST /api/v1/migration/sets. Satu
// set: ketiga dokumen; bukan satu set: hanya baris yang bernomor.
export function setDocuments(rows: SetRow[], oneSet: boolean): LegacySetDocument[] {
	return rows
		.filter((r) => oneSet || r.number.trim() !== '')
		.map((r) => ({
			document_type_key: r.key,
			number: r.number.trim(),
			// Revisi kosong dikirim -1, supaya server menolaknya dengan pesan yang jelas.
			revision: revisionText(r.revision) === '' ? -1 : Number(r.revision),
			effective_date: r.effectiveDate,
			prepared_by: r.preparedBy,
			approved_by: r.approvedBy
		}));
}

// revisionText menulis isian revisi sebagai teks tanpa spasi.
export function revisionText(value: SetRow['revision']): string {
	return value === null || value === undefined ? '' : String(value).trim();
}

// fillNames menyalin nama penyusun dan approver baris pertama ke baris yang
// masih kosong; biasanya ketiga hardcopy ditandatangani orang yang sama.
export function fillNames(rows: SetRow[]): SetRow[] {
	const [first] = rows;
	return rows.map((r) => ({
		...r,
		preparedBy: r.preparedBy.trim() === '' ? first.preparedBy : r.preparedBy,
		approvedBy: r.approvedBy.trim() === '' ? first.approvedBy : r.approvedBy
	}));
}

// ReadyStep adalah satu langkah prasyarat di menu migrasi (Tahap D2). done:
// terpenuhi; open: harus dibereskan dulu; optional: boleh dilewati.
export type ReadyStep = {
	key: 'mode' | 'form_set' | 'models' | 'processes' | 'numbers';
	state: 'done' | 'open' | 'optional';
};

// readySteps menyusun kelima langkah prasyarat berurutan. freeNumbers adalah
// jumlah nomor terdaftar yang belum punya dokumen. Langkah nomor lama
// opsional, karena Enter one set juga mendaftarkan nomor baru (D-216).
export function readySteps(
	o: Pick<MigrationOverview, 'migration_mode' | 'form_set_published' | 'models' | 'processes'>,
	freeNumbers: number
): ReadyStep[] {
	const state = (ok: boolean): ReadyStep['state'] => (ok ? 'done' : 'open');
	return [
		{ key: 'mode', state: state(o.migration_mode) },
		{ key: 'form_set', state: state(o.form_set_published) },
		{ key: 'models', state: state(o.models > 0) },
		{ key: 'processes', state: state(o.processes > 0) },
		{ key: 'numbers', state: freeNumbers > 0 ? 'done' : 'optional' }
	];
}

// FormSetGap merinci form set yang belum terbit (E-158 opsi a, D-237): status
// format setiap sheet, dan nama penyetuju yang masih ditunggu.
export type FormSetGap = {
	id: string;
	name: string;
	version: number;
	sheets: { key: TypeKey; versionId: string; name: string; version: number; published: boolean }[];
	sheetsReady: boolean; // ketiga format sudah terbit; tinggal form set-nya
	waiting: string[];
};

// formSetGap membaca kekurangan form set satu customer: form set pilihannya,
// atau form set bawaan. null bila form set itu sudah punya versi terbit.
export function formSetGap(list: FormSetList, customerId: string): FormSetGap | null {
	const chosen = list.customer_defaults.find((c) => c.customer_id === customerId)?.form_set_id;
	const set = list.items.find((s) => (chosen ? s.id === chosen : s.default));
	if (!set || set.versions.length === 0 || set.versions.some((v) => v.status === 'published')) {
		return null;
	}
	const latest = set.versions.reduce((a, b) => (b.version > a.version ? b : a));
	const sheets = typeKeys.map((key) => ({
		key,
		versionId: latest[key].format_version_id,
		name: latest[key].template_name,
		version: latest[key].version,
		published: latest[key].status === 'published'
	}));
	return {
		id: set.id,
		name: set.name,
		version: latest.version,
		sheets,
		sheetsReady: sheets.every((s) => s.published),
		waiting: (latest.pending_approvers ?? []).map((p) => p.person_name)
	};
}
