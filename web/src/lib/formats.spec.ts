import { describe, expect, it } from 'vitest';
import type { FormatField, FormatTemplate, FormatVersion } from './api/gen/index.ts';
import { en } from './i18n/en.ts';
import {
	allowedMethodologies,
	allowedRiskMethods,
	automaticSymbolNames,
	fieldKinds,
	fieldsOf,
	findVersion,
	formatIntroText,
	kindText,
	mergeOptions,
	mergeSymbols,
	methodologyText,
	optionLines,
	ratingsOf,
	templateLabel
} from './formats.ts';

// field membuat satu field contoh.
function field(over: Partial<FormatField>): FormatField {
	return { id: 'f', area: 'row', kind: 'text', label: 'Label', position: 1, required: false, hidden: false, ...over };
}

describe('teks format template', () => {
	it('menulis jenis field beserta skala dan set rating', () => {
		expect(kindText(field({ kind: 'text' }))).toBe(en.formatKindText);
		expect(kindText(field({ kind: 'rating', rating_scale: 'severity', rating_set: 2 }))).toBe(
			en.formatKindRatingDetail.replace('{scale}', en.formatScaleSeverity).replace('{set}', en.formatSetResult)
		);
		expect(kindText(field({ kind: 'rpn', rating_set: 1 }))).toBe(en.formatKindRpnDetail.replace('{set}', en.formatSetCurrent));
		// Kolom AP dan nomor dokumen (form set langkah B dan C).
		expect(kindText(field({ kind: 'ap', rating_set: 2 }))).toBe(en.formatKindApDetail.replace('{set}', en.formatSetResult));
		expect(kindText(field({ kind: 'document_number' }))).toBe(en.formatKindDocumentNumber);
		expect(kindText(field({ kind: 'process_flow' }))).toBe(en.formatKindProcessFlow);
	});

	it('menulis template dengan jenis dokumen dan kode customer bila ada', () => {
		const ft: FormatTemplate = {
			id: 't',
			name: 'PFMEA SQAM',
			document_type: { id: 'd', key: 'pfmea', name: 'PFMEA' },
			methodology: 'sqam',
			customer_id: 'c',
			customer_code: 'KT',
			hidden: false,
			versions: [],
			created_at: '2026-10-31T00:00:00Z'
		};
		expect(templateLabel(ft)).toBe('PFMEA SQAM · PFMEA · KT');
		// D-218: template tersembunyi diberi tanda.
		expect(templateLabel({ ...ft, hidden: true })).toBe('PFMEA SQAM · PFMEA · KT · ' + en.hiddenMark);
		expect(methodologyText(ft.methodology)).toBe(en.formatMethodSqam);
		expect(methodologyText(undefined)).toBe('');
	});

	it('memilah field per area dan tabel skala per skala', () => {
		const v: FormatVersion = {
			id: 'v',
			template_id: 't',
			version: 1,
			status: 'draft',
			risk_method: 'rpn',
			print_form: 'standard',
			form_number: '',
			highlight_rpn_above: 100,
			highlight_severity_at_least: 8,
			fields: [field({ id: 'h', area: 'header' }), field({ id: 'r' })],
			ratings: [
				{ scale: 'severity', value: 1, criteria: '' },
				{ scale: 'detection', value: 1, criteria: 'Almost certain' }
			],
			symbols: [],
			ap_rules: [],
			created_at: '2026-10-31T00:00:00Z'
		};
		expect(fieldsOf(v, 'header').map((f) => f.id)).toEqual(['h']);
		expect(fieldsOf(v, 'row').map((f) => f.id)).toEqual(['r']);
		expect(ratingsOf(v, 'detection')).toEqual([{ scale: 'detection', value: 1, criteria: 'Almost certain' }]);
	});
});

describe('pilihan dan simbol dari kotak isian', () => {
	it('mempertahankan key pilihan lama menurut urutan, dan pilihan baru tanpa key', () => {
		const existing = [
			{ key: 'scrap', label: 'Scrap' },
			{ key: 'ncp', label: 'NCP' }
		];
		expect(optionLines(existing)).toBe('Scrap\nNCP');
		expect(mergeOptions(existing, 'Scrap\n  Nonconforming product \n\nRework\n')).toEqual([
			{ key: 'scrap', label: 'Scrap' },
			{ key: 'ncp', label: 'Nonconforming product' },
			{ label: 'Rework' }
		]);
	});

	it('menyebut simbol yang dipasang sistem', () => {
		const symbols = [
			{ key: 'critical_process', name: 'Critical Process', automatic: false },
			{ key: 'revision', name: 'Revision', automatic: true }
		];
		expect(automaticSymbolNames(symbols)).toBe('Revision');
		expect(automaticSymbolNames(symbols.slice(0, 1))).toBe('');
	});

	it('menyusun simbol dengan cara yang sama', () => {
		expect(mergeSymbols([{ key: 'revision', name: 'Revision' }], 'Revision Mark\nSafety')).toEqual([
			{ key: 'revision', name: 'Revision Mark' },
			{ name: 'Safety' }
		]);
	});
});

// K-8: form Add a format template hanya menawarkan pilihan yang cocok dengan
// jenis dokumen. AIAG 4th dan AIAG-VDA adalah manual FMEA, AIAG CP 2024 manual
// Control Plan, dan SQAM manual customer yang bisa mengatur semua form.
describe('pilihan form Add a format template', () => {
	it('PFD: hanya SQAM, tanpa RPN dan AP', () => {
		expect(allowedMethodologies('pfd')).toEqual(['sqam']);
		expect(allowedRiskMethods('pfd')).toEqual(['none']);
	});

	it('PFMEA: manual FMEA dan SQAM, semua metode risiko', () => {
		expect(allowedMethodologies('pfmea')).toEqual(['aiag_4th', 'aiag_vda', 'sqam']);
		expect(allowedRiskMethods('pfmea')).toEqual(['rpn', 'ap', 'none']);
	});

	it('CP: SQAM dan AIAG CP 2024', () => {
		expect(allowedMethodologies('cp')).toEqual(['sqam', 'aiag_cp_2024']);
		expect(allowedRiskMethods('cp')).toEqual(['rpn', 'ap', 'none']);
	});

	it('jenis belum dipilih: semua pilihan', () => {
		expect(allowedMethodologies(undefined)).toEqual(['aiag_4th', 'aiag_vda', 'sqam', 'aiag_cp_2024']);
		expect(allowedRiskMethods(undefined)).toEqual(['rpn', 'ap', 'none']);
	});
});

describe('jenis kolom yang ditawarkan (Tahap C, D-238)', () => {
	it('PFD: tanpa rating, simbol karakteristik, dan kolom otomatis milik CP', () => {
		expect(fieldKinds('pfd', 'row', 'none')).toEqual(['text', 'date', 'select', 'operation_number', 'process']);
	});

	it('PFMEA: rating dengan RPN atau AP, menurut metode risikonya', () => {
		expect(fieldKinds('pfmea', 'row', 'rpn')).toEqual(['text', 'date', 'select', 'symbol', 'rating', 'rpn', 'operation_number', 'process']);
		expect(fieldKinds('pfmea', 'row', 'ap')).toEqual(['text', 'date', 'select', 'symbol', 'rating', 'ap', 'operation_number', 'process']);
	});

	it('CP: Process Flow (D-122) dan nomor karakteristik (D-222)', () => {
		expect(fieldKinds('cp', 'row', 'none')).toEqual([
			'text',
			'date',
			'select',
			'symbol',
			'operation_number',
			'process',
			'process_flow',
			'product_char_number',
			'process_char_number'
		]);
	});

	it('field header: isian biasa dan nomor dokumen, untuk semua jenis', () => {
		for (const key of ['pfd', 'pfmea', 'cp']) {
			expect(fieldKinds(key, 'header', 'rpn')).toEqual(['text', 'date', 'select', 'document_number']);
		}
	});
});

describe('halaman Format templates (Tahap C, D-238)', () => {
	it('keterangan mengikuti jenis dokumen yang dipilih', () => {
		expect(formatIntroText('pfd')).toBe(en.formatIntroPfd);
		expect(formatIntroText('pfmea')).toBe(en.formatIntroPfmea);
		expect(formatIntroText('cp')).toBe(en.formatIntroCp);
		expect(formatIntroText(undefined)).toBe('');
	});

	it('mencari template dari id versinya, untuk tautan langsung ke satu versi', () => {
		const template = (id: string, versions: string[]): FormatTemplate => ({
			id,
			name: id,
			document_type: { id: 'd', key: 'pfd', name: 'PFD' },
			hidden: false,
			versions: versions.map((v, i) => ({ id: v, version: i + 1, status: 'draft', risk_method: 'none' })) as FormatTemplate['versions'],
			created_at: '2026-10-31T00:00:00Z'
		});
		const items = [template('a', ['a1']), template('b', ['b1', 'b2'])];
		expect(findVersion(items, 'b2')).toEqual({ template: items[1], version: items[1].versions[1] });
		expect(findVersion(items, 'x')).toBeNull();
	});
});
