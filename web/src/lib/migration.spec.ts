import { describe, expect, it } from 'vitest';
import { emptyRows, fillNames, followingNumber, formSetGap, readySteps, setDocuments, splitLegacyNumber, type SetRow } from './migration.ts';
import type { FormSet, FormSetList, FormSetVersion } from '#lib/api/gen/index.ts';

describe('splitLegacyNumber (D-216)', () => {
	it('memisahkan akhiran revisi dari nomor seperti di nama berkas lama', () => {
		expect(splitLegacyNumber('SH-TR-020-02')).toEqual({ number: 'SH-TR-020', revision: 2 });
		expect(splitLegacyNumber(' sc-tr-020-04 ')).toEqual({ number: 'SC-TR-020', revision: 4 });
	});
	it('membiarkan nomor tanpa revisi', () => {
		expect(splitLegacyNumber('SH-TR-020')).toEqual({ number: 'SH-TR-020', revision: null });
		expect(splitLegacyNumber('SH-TR-A001')).toEqual({ number: 'SH-TR-A001', revision: null });
		expect(splitLegacyNumber('')).toEqual({ number: '', revision: null });
	});
});

describe('followingNumber', () => {
	it('mengganti awalan nomor sumber dengan awalan jenis lain', () => {
		expect(followingNumber('SH-TR-020', 'SH', 'SC')).toBe('SC-TR-020');
		expect(followingNumber('SH-TR-020', 'SF', 'SC')).toBe('');
		expect(followingNumber('', 'SH', 'SC')).toBe('');
	});
});

describe('setDocuments', () => {
	const filled = (): SetRow[] =>
		emptyRows().map((r, i) => ({ ...r, revision: String(i + 2), effectiveDate: '2025-10-23', preparedBy: 'Budi', approvedBy: 'Siti' }));

	it('satu set: ketiga dokumen dikirim, nomor kosong mengikuti di server', () => {
		const rows = filled();
		rows[0].number = 'SH-TR-020';
		const docs = setDocuments(rows, true);
		expect(docs.map((d) => [d.document_type_key, d.number, d.revision])).toEqual([
			['pfd', 'SH-TR-020', 2],
			['pfmea', '', 3],
			['cp', '', 4]
		]);
	});
	it('bukan satu set: hanya baris bernomor', () => {
		const rows = filled();
		rows[2].number = 'SC-TR-030';
		expect(setDocuments(rows, false).map((d) => d.number)).toEqual(['SC-TR-030']);
	});
	it('revisi dari input angka (number) juga terbaca', () => {
		const rows = filled();
		rows[0].number = 'SH-TR-020';
		rows[0].revision = 4;
		rows[1].revision = null;
		expect(setDocuments(rows, true).map((d) => d.revision)).toEqual([4, -1, 4]);
	});
	it('revisi kosong dikirim -1 supaya server menolaknya dengan pesan jelas', () => {
		const rows = filled();
		rows[0].number = 'SH-TR-020';
		rows[1].revision = ' ';
		expect(setDocuments(rows, true)[1].revision).toBe(-1);
	});
});

describe('fillNames', () => {
	it('menyalin nama baris pertama ke baris yang masih kosong', () => {
		const rows = emptyRows();
		rows[0].preparedBy = 'Budi';
		rows[0].approvedBy = 'Siti';
		rows[2].approvedBy = 'Agus';
		const out = fillNames(rows);
		expect(out.map((r) => [r.preparedBy, r.approvedBy])).toEqual([
			['Budi', 'Siti'],
			['Budi', 'Siti'],
			['Budi', 'Agus']
		]);
	});
});

describe('readySteps (D-215, Tahap D2)', () => {
	const complete = { migration_mode: true, form_set_published: true, models: 2, processes: 5 };

	it('lima langkah berurutan: mode, form set, model, proses, nomor lama', () => {
		expect(readySteps(complete, 3).map((s) => s.key)).toEqual(['mode', 'form_set', 'models', 'processes', 'numbers']);
		expect(readySteps(complete, 3).map((s) => s.state)).toEqual(['done', 'done', 'done', 'done', 'done']);
	});
	it('langkah yang belum terpenuhi ditandai sendiri-sendiri', () => {
		const states = readySteps({ migration_mode: false, form_set_published: true, models: 0, processes: 5 }, 0).map((s) => s.state);
		expect(states).toEqual(['open', 'done', 'open', 'done', 'optional']);
	});
	it('nomor lama opsional, karena Enter one set juga mendaftarkan nomor baru', () => {
		expect(readySteps(complete, 0).at(-1)).toEqual({ key: 'numbers', state: 'optional' });
	});
});

describe('formSetGap (E-158 opsi a, D-237)', () => {
	const version = (v: number, status: 'draft' | 'published', sheets: ('draft' | 'published')[], pending: string[] = []): FormSetVersion => {
		const sheet = (i: number, name: string) => ({ format_version_id: `f${i}`, template_name: name, version: 1, status: sheets[i] });
		return {
			id: `v${v}`,
			version: v,
			status,
			pfd: sheet(0, 'PFD v1'),
			pfmea: sheet(1, 'PFMEA v1'),
			cp: sheet(2, 'Control Plan v1'),
			pending_approvers: pending.map((name) => ({ person_id: name, person_name: name }))
		};
	};
	const set = (id: string, isDefault: boolean, versions: FormSetVersion[]): FormSet => ({ id, key: id, name: `Form set ${id}`, default: isDefault, hidden: false, versions });
	const list = (items: FormSet[], chosen?: string): FormSetList => ({
		items,
		customer_defaults: [{ customer_id: 'c1', customer_code: 'AB', customer_name: 'Customer AB', form_set_id: chosen }]
	});

	it('merinci sheet yang masih draft dan penyetuju yang ditunggu', () => {
		const gap = formSetGap(list([set('a', true, [version(1, 'draft', ['published', 'draft', 'draft'], ['Supervisor'])])]), 'c1');
		expect(gap).toEqual({
			id: 'a',
			name: 'Form set a',
			version: 1,
			sheets: [
				{ key: 'pfd', versionId: 'f0', name: 'PFD v1', version: 1, published: true },
				{ key: 'pfmea', versionId: 'f1', name: 'PFMEA v1', version: 1, published: false },
				{ key: 'cp', versionId: 'f2', name: 'Control Plan v1', version: 1, published: false }
			],
			sheetsReady: false,
			waiting: ['Supervisor']
		});
	});
	it('sheetsReady bila ketiga format sudah terbit dan tinggal form set-nya', () => {
		const gap = formSetGap(list([set('a', true, [version(1, 'draft', ['published', 'published', 'published'])])]), 'c1');
		expect(gap?.sheetsReady).toBe(true);
		expect(gap?.waiting).toEqual([]);
	});
	it('memakai form set pilihan customer, bukan bawaan', () => {
		const items = [set('a', true, [version(1, 'published', ['published', 'published', 'published'])]), set('b', false, [version(1, 'draft', ['draft', 'draft', 'draft'])])];
		expect(formSetGap(list(items, 'b'), 'c1')?.name).toBe('Form set b');
		expect(formSetGap(list(items), 'c1')).toBeNull();
	});
	it('kosong bila sudah ada versi terbit, walau versi berikutnya masih draft', () => {
		const items = [set('a', true, [version(2, 'draft', ['draft', 'draft', 'draft']), version(1, 'published', ['published', 'published', 'published'])])];
		expect(formSetGap(list(items), 'c1')).toBeNull();
	});
	it('kosong bila form set tidak ditemukan', () => {
		expect(formSetGap(list([]), 'c1')).toBeNull();
	});
});
