// Logika formulir Betulkan set ini (D-258): nomor, data hardcopy, model, dan
// part number satu set dokumen lama yang belum diverifikasi. Server tetap
// memeriksa semuanya; di sini hanya isian, nomor yang mengikuti, dan daftar
// "Yang akan berubah".
import type { Document, SetCorrection, SetCorrectionScope } from '#lib/api/gen/index.ts';
import { followingNumber, revisionText, splitLegacyNumber, type SetRow, type TypeKey } from '#lib/migration.ts';

// CorrectionRow adalah isian satu dokumen beserta isi sebelumnya.
export type CorrectionRow = SetRow & {
	id: string;
	type: string; // nama jenis dokumen, misalnya PFMEA
	legacy: boolean; // dokumen lama; dokumen baru di set yang sama selalu terkunci
	locked: boolean; // bukan dokumen lama, atau sudah diverifikasi terhadap hardcopy
	ready: boolean; // sudah ditandai Ready for check
	before: Omit<SetRow, 'key'>;
	models: string[];
	modelNames: string[];
	parts: string[];
	partNames: string[];
};

export type Prefixes = Record<string, string>;

export function correctionRows(docs: Document[]): CorrectionRow[] {
	return docs.map((d) => {
		const before = {
			number: d.number,
			revision: String(d.baseline?.revision ?? ''),
			effectiveDate: d.baseline?.effective_date ?? '',
			preparedBy: d.baseline?.prepared_by ?? '',
			approvedBy: d.baseline?.approved_by ?? ''
		};
		return {
			...before,
			before,
			id: d.id,
			key: d.document_type.key as TypeKey,
			type: d.document_type.name,
			legacy: d.baseline !== undefined,
			locked: d.baseline === undefined || d.baseline.verified_at !== undefined,
			ready: d.baseline?.ready === true,
			models: d.models.map((m) => m.id),
			modelNames: d.models.map((m) => m.name),
			parts: d.part_numbers.map((p) => p.id),
			partNames: d.part_numbers.map((p) => p.number)
		};
	});
}

// sharesRunningNumber: nomor dokumen yang belum terkunci memakai nomor
// berjalan yang sama. Ini isi awal centang One set.
export function sharesRunningNumber(rows: CorrectionRow[], prefixes: Prefixes): boolean {
	const open = rows.filter((r) => !r.locked);
	return open.every((r) => r === open[0] || r.number === followingNumber(open[0].number, prefixes[open[0].key] ?? '', prefixes[r.key] ?? ''));
}

// follow menyamakan nomor berjalan dokumen lain dengan nomor yang baru
// diketik. Nomor yang awalannya salah tidak diikuti.
export function follow(rows: CorrectionRow[], source: TypeKey, prefixes: Prefixes): CorrectionRow[] {
	const from = rows.find((r) => r.key === source);
	if (!from) {
		return rows;
	}
	const typed = splitLegacyNumber(from.number).number;
	return rows.map((r) => {
		const number = followingNumber(typed, prefixes[source] ?? '', prefixes[r.key] ?? '');
		return r.key === source || r.locked || number === '' ? r : { ...r, number };
	});
}

// splitRevision memindahkan akhiran revisi yang ikut diketik ke kolom revisi.
// Kolom revisi di formulir ini selalu berisi, jadi yang diketik yang menang.
export function splitRevision(row: CorrectionRow): CorrectionRow {
	const { number, revision } = splitLegacyNumber(row.number);
	return { ...row, number, revision: revision === null ? row.revision : String(revision) };
}

// Scope adalah isi awal pilihan model dan part number. same false berarti
// dokumennya berbeda-beda, dan pilihannya dimulai kosong.
export type Scope = { models: string[]; parts: string[]; same: boolean };

export function scopeOf(docs: Document[]): Scope {
	const open = correctionRows(docs).filter((r) => !r.locked);
	const same = open.every((r) => sameItems(r.models, open[0].models) && sameItems(r.parts, open[0].parts));
	return same && open.length > 0 ? { models: [...open[0].models], parts: [...open[0].parts], same: true } : { models: [], parts: [], same: false };
}

// scopeToSend: undefined berarti setiap dokumen mempertahankan model dan part
// number-nya.
export function scopeToSend(before: Scope, models: string[], parts: string[]): SetCorrectionScope | undefined {
	const untouched = before.same ? sameItems(models, before.models) && sameItems(parts, before.parts) : models.length === 0;
	return untouched ? undefined : { model_ids: models, part_number_ids: parts };
}

export function sameItems(a: string[], b: string[]): boolean {
	return a.length === b.length && a.every((x) => b.includes(x));
}

export type ChangedField = keyof CorrectionRow['before'] | 'models' | 'parts';
export type DocumentChange = { type: string; ready: boolean; items: { field: ChangedField; from: string; to: string }[] };

const textFields = ['number', 'revision', 'effectiveDate', 'preparedBy', 'approvedBy'] as const;

// isChanged: isian berbeda dengan isi sebelumnya.
export function isChanged(row: CorrectionRow, field: (typeof textFields)[number]): boolean {
	return textOf(row, field) !== textOf(row.before, field);
}

function textOf(row: Omit<SetRow, 'key'>, field: (typeof textFields)[number]): string {
	return field === 'revision' ? revisionText(row.revision) : row[field].trim();
}

// changesOf menyusun daftar "Yang akan berubah": satu entri per dokumen yang
// berubah, dengan isi lama dan barunya. names menerjemahkan ID model dan part
// number.
export function changesOf(rows: CorrectionRow[], scope: SetCorrectionScope | undefined, names: { models: Record<string, string>; parts: Record<string, string> }): DocumentChange[] {
	return rows
		.filter((r) => !r.locked)
		.map((r) => {
			const items: DocumentChange['items'] = textFields.filter((f) => isChanged(r, f)).map((field) => ({ field, from: textOf(r.before, field), to: textOf(r, field) }));
			if (scope && !sameItems(scope.model_ids, r.models)) {
				items.push({ field: 'models', from: r.modelNames.join(', '), to: scope.model_ids.map((id) => names.models[id] ?? id).join(', ') });
			}
			if (scope && !sameItems(scope.part_number_ids, r.parts)) {
				items.push({ field: 'parts', from: r.partNames.join(', '), to: scope.part_number_ids.map((id) => names.parts[id] ?? id).join(', ') });
			}
			return { type: r.type, ready: r.ready, items };
		})
		.filter((c) => c.items.length > 0);
}

// correctionInput menyusun isi PUT /api/v1/documents/{id}/migration/set.
// Semua dokumen yang belum terkunci dikirim, juga yang tidak berubah: server
// hanya mencatat yang berubah.
export function correctionInput(rows: CorrectionRow[], scope: SetCorrectionScope | undefined): SetCorrection {
	return {
		documents: rows
			.filter((r) => !r.locked)
			.map((r) => ({
				document_id: r.id,
				number: r.number.trim(),
				// Revisi kosong dikirim -1, supaya server menolaknya dengan pesan yang jelas.
				revision: revisionText(r.revision) === '' ? -1 : Number(r.revision),
				effective_date: r.effectiveDate,
				prepared_by: r.preparedBy,
				approved_by: r.approvedBy
			})),
		scope
	};
}
