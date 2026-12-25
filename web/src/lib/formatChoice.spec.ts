import { describe, expect, it } from 'vitest';
import type { FormSet, FormSetList, FormatTemplate } from './api/gen/index.ts';
import { choiceState, combinationName, defaultChoice, formatOptions, sheetsOfVersion, type FormatChoice } from './formatChoice.ts';

const at = '2026-12-25T00:00:00Z';
const format = (id: string, name: string, key: 'pfd' | 'pfmea' | 'cp', versions: ('draft' | 'published')[], extra: Partial<FormatTemplate> = {}): FormatTemplate => ({
	id, name, document_type: { id: 'dt-' + key, key, name: key.toUpperCase() }, hidden: false, created_at: at,
	versions: versions.map((status, i) => ({ id: `${id}-${i + 1}`, version: i + 1, status, risk_method: 'none' })), ...extra
});
const templates = [
	format('pfd1', 'PFD v1', 'pfd', ['published', 'draft']),
	format('fmea1', 'PFMEA v1', 'pfmea', ['published']),
	format('fmea2', 'PFMEA v2', 'pfmea', ['published']),
	format('cp1', 'Control Plan v1', 'cp', ['published']),
	format('cp2', 'Control Plan v2', 'cp', ['draft']),
	format('qcpc', 'QCPC Koito', 'cp', ['published'], { approval_route: { id: 'r-1', name: 'QCPC Koito' } }),
	format('old', 'CP lama', 'cp', ['published'], { hidden: true })
];
const sheet = (id: string, version: number, status: 'draft' | 'published' = 'published') => ({
	format_version_id: `${id}-${version}`, template_name: templates.find((f) => f.id === id)?.name ?? '', version, status
});
const set = (id: string, name: string, status: 'draft' | 'published', formats: [string, string, string], extra: Partial<FormSet> = {}): FormSet => ({
	id, key: id, name, default: false, hidden: false,
	versions: [{
		id: id + '-1', version: 1, status, pfd: sheet(formats[0], 1), pfmea: sheet(formats[1], 1), cp: sheet(formats[2], 1),
		pending_approvers: status === 'draft' ? [{ person_id: 'p-1', person_name: 'Penyetuju Karangan' }] : []
	}],
	...extra
});
const list = (...items: FormSet[]): FormSetList => ({
	items,
	customer_defaults: [
		{ customer_id: 'c-1', customer_code: 'AB', customer_name: 'Customer AB' },
		{ customer_id: 'c-2', customer_code: 'KT', customer_name: 'Customer KT', form_set_id: 'koito' }
	]
});
const aiag = set('aiag', 'AIAG 4th set', 'published', ['pfd1', 'fmea1', 'cp1'], { default: true });
const koito = set('koito', 'Koito set', 'published', ['pfd1', 'fmea2', 'qcpc']);
const koitoDraft = set('koito', 'Koito set', 'draft', ['pfd1', 'fmea2', 'qcpc']);
const choice = (pfd: string, pfmea: string, cp: string): FormatChoice => ({ pfd, pfmea, cp });

describe('defaultChoice', () => {
	it('memakai form set customer, atau form set bawaan', () => {
		expect(defaultChoice(list(aiag, koito), templates, 'c-1')).toEqual(choice('pfd1', 'fmea1', 'cp1'));
		expect(defaultChoice(list(aiag, koito), templates, 'c-2')).toEqual(choice('pfd1', 'fmea2', 'qcpc'));
	});

	it('memakai versi terbit terakhir, bukan draft yang lebih baru', () => {
		const next = { ...aiag, versions: [...aiag.versions, { ...koitoDraft.versions[0], id: 'aiag-2', version: 2 }] };
		expect(defaultChoice(list(next), templates, 'c-1')).toEqual(choice('pfd1', 'fmea1', 'cp1'));
	});
});

describe('formatOptions', () => {
	it('tidak menawarkan format tersembunyi kecuali yang sedang dipilih (D-218)', () => {
		expect(formatOptions(templates, 'cp', 'cp1').map((f) => f.name)).toEqual(['Control Plan v1', 'Control Plan v2', 'QCPC Koito']);
		expect(formatOptions(templates, 'cp', 'old').map((f) => f.name)).toContain('CP lama');
	});
});

describe('choiceState (D-248)', () => {
	it('ready bila kombinasinya sudah terbit sebagai form set', () => {
		expect(choiceState(list(aiag, koito), templates, choice('pfd1', 'fmea2', 'qcpc'), 'c-1')).toMatchObject({ kind: 'ready', set: { id: 'koito' } });
	});

	it('mendahulukan form set customer bila dua form set berisi kombinasi yang sama', () => {
		const twin = set('twin', 'Kembar', 'published', ['pfd1', 'fmea2', 'qcpc']);
		expect(choiceState(list(aiag, twin, koito), templates, choice('pfd1', 'fmea2', 'qcpc'), 'c-2')).toMatchObject({ kind: 'ready', set: { id: 'koito' } });
	});

	it('hanya melihat versi terbit terakhir, karena server memakai versi itu', () => {
		const moved = { ...aiag, versions: [...aiag.versions, { ...koito.versions[0], id: 'aiag-2', version: 2 }] };
		expect(choiceState(list(moved), templates, choice('pfd1', 'fmea1', 'cp1'), 'c-1').kind).toBe('propose');
	});

	it('waiting bila form set-nya masih draft, beserta yang ditunggu', () => {
		expect(choiceState(list(aiag, koitoDraft), templates, choice('pfd1', 'fmea2', 'qcpc'), 'c-1')).toMatchObject({
			kind: 'waiting', set: { id: 'koito' }, waiting: ['Penyetuju Karangan']
		});
	});

	it('unpublished bila salah satu format belum pernah terbit', () => {
		expect(choiceState(list(aiag), templates, choice('pfd1', 'fmea1', 'cp2'), 'c-1')).toEqual({
			kind: 'unpublished', formats: [{ name: 'Control Plan v2', versionId: 'cp2-1' }]
		});
	});

	it('propose memakai versi terbit terakhir setiap format', () => {
		expect(choiceState(list(aiag, koito), templates, choice('pfd1', 'fmea1', 'qcpc'), 'c-1')).toEqual({
			kind: 'propose',
			input: { name: 'PFD v1 + PFMEA v1 + QCPC Koito', pfd_format_version_id: 'pfd1-1', pfmea_format_version_id: 'fmea1-1', cp_format_version_id: 'qcpc-1' }
		});
	});

	it('tidak memakai form set tersembunyi (D-218)', () => {
		expect(choiceState(list(aiag, { ...koito, hidden: true }), templates, choice('pfd1', 'fmea2', 'qcpc'), 'c-1').kind).toBe('propose');
	});

	it('empty bila ada format yang belum dipilih', () => {
		expect(choiceState(list(aiag), templates, choice('pfd1', '', 'cp1'), 'c-1')).toEqual({ kind: 'empty' });
	});
});

describe('nama format', () => {
	it('menulis nama kombinasi dari nama formatnya', () => {
		expect(combinationName(templates, choice('pfd1', 'fmea2', 'qcpc'))).toBe('PFD v1 + PFMEA v2 + QCPC Koito');
	});

	it('memberi nama format satu versi form set', () => {
		expect(sheetsOfVersion(list(aiag, koito), 'koito-1')).toEqual(['PFD v1', 'PFMEA v2', 'QCPC Koito']);
		expect(sheetsOfVersion(list(aiag), 'koito-1')).toEqual([]);
	});
});
