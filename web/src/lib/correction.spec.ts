import { describe, expect, it } from 'vitest';
import type { Document } from '#lib/api/gen/index.ts';
import { changesOf, correctionInput, correctionRows, follow, scopeOf, scopeToSend, sharesRunningNumber, splitRevision } from './correction.ts';

const prefixes = { pfd: 'SH', pfmea: 'SF', cp: 'SC' };

// legacy membuat satu dokumen lama; hanya field yang dipakai formulir yang diisi.
function legacy(key: 'pfd' | 'pfmea' | 'cp', number: string, over: { verified?: boolean; ready?: boolean; model?: string; part?: string } = {}): Document {
	return {
		id: `doc-${key}`,
		number,
		document_type: { id: `t-${key}`, key, name: key === 'pfd' ? 'PFD' : key === 'pfmea' ? 'PFMEA' : 'CP' },
		models: [{ id: over.model ?? 'm-1', name: over.model ?? 'm-1' }],
		part_numbers: over.part ? [{ id: over.part, number: over.part }] : [],
		baseline: {
			revision: 2,
			effective_date: '2025-03-10',
			prepared_by: 'Budi Santoso',
			approved_by: 'Siti Aminah',
			ready: over.ready ?? false,
			verified_at: over.verified ? '2026-01-05T00:00:00Z' : undefined
		}
	} as unknown as Document;
}

const wrongSet = () => [legacy('pfd', 'SH-AB-260'), legacy('pfmea', 'SF-AB-260', { ready: true }), legacy('cp', 'SC-AB-260')];

describe('nomor yang mengikuti (D-258)', () => {
	it('membetulkan satu nomor ikut membetulkan dua lainnya', () => {
		const rows = correctionRows(wrongSet());
		expect(sharesRunningNumber(rows, prefixes)).toBe(true);
		rows[0].number = 'sh-ab-026';
		expect(follow(rows, 'pfd', prefixes).map((r) => r.number)).toEqual(['sh-ab-026', 'SF-AB-026', 'SC-AB-026']);
	});

	it('tidak mengubah dokumen yang terkunci, dan membiarkan nomor lain saat awalannya salah', () => {
		const rows = correctionRows([legacy('pfd', 'SH-AB-026', { verified: true }), legacy('pfmea', 'SF-AB-260'), legacy('cp', 'SC-AB-260')]);
		expect(rows[0].locked).toBe(true);
		expect(sharesRunningNumber(rows, prefixes)).toBe(true);
		rows[1].number = 'SF-AB-027';
		expect(follow(rows, 'pfmea', prefixes).map((r) => r.number)).toEqual(['SH-AB-026', 'SF-AB-027', 'SC-AB-027']);
		rows[1].number = 'XX-AB-028';
		expect(follow(rows, 'pfmea', prefixes)[2].number).toBe('SC-AB-260');
	});

	it('mengunci dokumen baru di set yang sama, dengan alasan yang berbeda', () => {
		const fresh = { ...legacy('pfd', 'SH-AB-026'), baseline: undefined } as Document;
		const [newRow, verified] = correctionRows([fresh, legacy('cp', 'SC-AB-026', { verified: true })]);
		expect([newRow.locked, newRow.legacy]).toEqual([true, false]);
		expect([verified.locked, verified.legacy]).toEqual([true, true]);
	});

	it('mengenali set yang nomornya memang tidak sejajar', () => {
		expect(sharesRunningNumber(correctionRows([legacy('pfd', 'SH-AB-004'), legacy('cp', 'SC-AB-005')]), prefixes)).toBe(false);
	});

	it('memindahkan revisi yang ikut diketik ke kolom revisi', () => {
		const [row] = correctionRows([legacy('pfd', 'SH-AB-260')]);
		row.number = 'sh-ab-026-03';
		expect(splitRevision(row)).toMatchObject({ number: 'SH-AB-026', revision: '3' });
		row.number = 'SH-AB-026';
		expect(splitRevision(row)).toMatchObject({ number: 'SH-AB-026', revision: '2' });
	});
});

describe('model dan part number satu set', () => {
	it('kosong bila dokumennya berbeda, supaya tidak ada yang tertimpa diam-diam', () => {
		const same = [legacy('pfd', 'SH-AB-026', { part: 'p-1' }), legacy('cp', 'SC-AB-026', { part: 'p-1' })];
		expect(scopeOf(same)).toEqual({ models: ['m-1'], parts: ['p-1'], same: true });
		const mixed = [legacy('pfd', 'SH-AB-026', { model: 'm-2' }), legacy('cp', 'SC-AB-026')];
		expect(scopeOf(mixed)).toEqual({ models: [], parts: [], same: false });
	});

	it('mengabaikan dokumen yang terkunci', () => {
		expect(scopeOf([legacy('pfd', 'SH-AB-026', { verified: true, model: 'm-2' }), legacy('cp', 'SC-AB-026')])).toEqual({ models: ['m-1'], parts: [], same: true });
	});

	it('dikirim hanya bila pilihannya berubah', () => {
		const same = scopeOf([legacy('pfd', 'SH-AB-026')]);
		expect(scopeToSend(same, ['m-1'], [])).toBeUndefined();
		expect(scopeToSend(same, ['m-2'], [])).toEqual({ model_ids: ['m-2'], part_number_ids: [] });
		// Semua centang dilepas: tetap dikirim, supaya server menolaknya dengan pesan.
		expect(scopeToSend(same, [], [])).toEqual({ model_ids: [], part_number_ids: [] });
		const mixed = { models: [], parts: [], same: false };
		expect(scopeToSend(mixed, [], [])).toBeUndefined();
		expect(scopeToSend(mixed, ['m-1'], ['p-1'])).toEqual({ model_ids: ['m-1'], part_number_ids: ['p-1'] });
	});
});

describe('yang akan berubah', () => {
	const names = { models: { 'm-1': 'K-125', 'm-2': 'K-126' }, parts: { 'p-1': '10A-0001' } };

	it('menulis isi lama dan baru per dokumen, dan hanya untuk yang berubah', () => {
		const docs = wrongSet();
		const rows = correctionRows(docs);
		expect(changesOf(rows, undefined, names)).toEqual([]);
		rows[1].number = 'SF-AB-026';
		rows[1].revision = 3;
		rows[2].approvedBy = '';
		expect(changesOf(rows, undefined, names)).toEqual([
			{ type: 'PFMEA', ready: true, items: [{ field: 'number', from: 'SF-AB-260', to: 'SF-AB-026' }, { field: 'revision', from: '2', to: '3' }] },
			{ type: 'CP', ready: false, items: [{ field: 'approvedBy', from: 'Siti Aminah', to: '' }] }
		]);
	});

	it('mencakup model dan part number, kecuali dokumen yang terkunci', () => {
		const rows = correctionRows([legacy('pfd', 'SH-AB-026', { verified: true }), legacy('cp', 'SC-AB-026')]);
		expect(changesOf(rows, { model_ids: ['m-2'], part_number_ids: ['p-1'] }, names)).toEqual([
			{ type: 'CP', ready: false, items: [{ field: 'models', from: 'm-1', to: 'K-126' }, { field: 'parts', from: '', to: '10A-0001' }] }
		]);
	});
});

describe('correctionInput', () => {
	it('mengirim semua dokumen yang belum diverifikasi', () => {
		const rows = correctionRows([legacy('pfd', 'SH-AB-026', { verified: true }), legacy('cp', 'SC-AB-260')]);
		rows[1].number = ' SC-AB-026 ';
		rows[1].revision = null;
		expect(correctionInput(rows, undefined)).toEqual({
			documents: [{ document_id: 'doc-cp', number: 'SC-AB-026', revision: -1, effective_date: '2025-03-10', prepared_by: 'Budi Santoso', approved_by: 'Siti Aminah' }],
			scope: undefined
		});
	});
});
