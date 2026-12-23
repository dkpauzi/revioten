// Teks dan bantuan layar format template (M3.1, R-TPL-01, R-TPL-02).
import type {
	FieldOption,
	FormatField,
	FormatSymbol,
	FormatTemplate,
	FormatVersion,
	RatingCriterion
} from './api/gen/index.ts';
import { t, type MessageKey } from './i18n/index.ts';

const kindKeys: Record<FormatField['kind'], MessageKey> = {
	text: 'formatKindText',
	date: 'formatKindDate',
	select: 'formatKindSelect',
	symbol: 'formatKindSymbol',
	rating: 'formatKindRating',
	rpn: 'formatKindRpn',
	ap: 'formatKindAp',
	operation_number: 'formatKindOperationNumber',
	process: 'formatKindProcess',
	process_flow: 'formatKindProcessFlow',
	document_number: 'formatKindDocumentNumber',
	product_char_number: 'formatKindProductCharNo',
	process_char_number: 'formatKindProcessCharNo'
};

const scaleKeys: Record<RatingCriterion['scale'], MessageKey> = {
	severity: 'formatScaleSeverity',
	occurrence: 'formatScaleOccurrence',
	detection: 'formatScaleDetection'
};

const methodologyKeys: Record<NonNullable<FormatTemplate['methodology']>, MessageKey> = {
	aiag_4th: 'formatMethodAiag4th',
	aiag_vda: 'formatMethodAiagVda',
	sqam: 'formatMethodSqam',
	aiag_cp_2024: 'formatMethodAiagCp2024'
};

const riskKeys: Record<FormatVersion['risk_method'], MessageKey> = {
	rpn: 'formatRiskRpn',
	ap: 'formatRiskAp',
	none: 'formatRiskNone'
};

// kindText menulis jenis field. Rating dan RPN menyebut skala dan setnya,
// misalnya "Rating: Severity, action results".
export function kindText(f: FormatField): string {
	if (f.kind === 'rating' && f.rating_scale) {
		return t('formatKindRatingDetail', { scale: scaleText(f.rating_scale), set: setText(f.rating_set) });
	}
	if (f.kind === 'rpn') {
		return t('formatKindRpnDetail', { set: setText(f.rating_set) });
	}
	if (f.kind === 'ap') {
		return t('formatKindApDetail', { set: setText(f.rating_set) });
	}
	return t(kindKeys[f.kind]);
}

// kindName memberi nama jenis field untuk pilihan di formulir.
export function kindName(kind: FormatField['kind']): string {
	return t(kindKeys[kind]);
}

// scaleText memberi nama skala rating.
export function scaleText(scale: RatingCriterion['scale']): string {
	return t(scaleKeys[scale]);
}

function setText(set?: number): string {
	return set === 2 ? t('formatSetResult') : t('formatSetCurrent');
}

// methodologyText memberi nama metodologi; kosong untuk form yang dipakai sekarang.
export function methodologyText(methodology?: FormatTemplate['methodology']): string {
	return methodology ? t(methodologyKeys[methodology]) : '';
}

type Methodology = NonNullable<FormatTemplate['methodology']>;

// methodologyTypes: jenis dokumen yang cocok untuk setiap metodologi (K-8).
// AIAG 4th dan AIAG-VDA adalah manual FMEA, AIAG CP 2024 manual Control Plan.
// SQAM adalah manual customer yang bisa mengatur semua form (glosarium U1).
const methodologyTypes: Record<Methodology, string[] | 'all'> = {
	aiag_4th: ['pfmea'],
	aiag_vda: ['pfmea'],
	sqam: 'all',
	aiag_cp_2024: ['cp']
};

// allowedMethodologies memberi metodologi yang ditawarkan untuk jenis dokumen
// itu (kunci pfd, pfmea, atau cp). Selama jenis belum dipilih, semuanya.
export function allowedMethodologies(typeKey: string | undefined): Methodology[] {
	return (Object.keys(methodologyTypes) as Methodology[]).filter((m) => {
		const types = methodologyTypes[m];
		return typeKey === undefined || types === 'all' || types.includes(typeKey);
	});
}

// allowedRiskMethods memberi metode risiko yang ditawarkan. PFD tidak punya
// rating risiko, jadi hanya None (K-8); server menolak RPN dan AP untuk PFD.
export function allowedRiskMethods(typeKey: string | undefined): FormatVersion['risk_method'][] {
	return typeKey === 'pfd' ? ['none'] : ['rpn', 'ap', 'none'];
}

// riskText memberi nama metode risiko.
export function riskText(risk: FormatVersion['risk_method']): string {
	return t(riskKeys[risk]);
}

// templateLabel menulis satu format template untuk daftar pilihan, misalnya
// "PFMEA v1 · PFMEA" atau "PFMEA SQAM · PFMEA · KT". Template tersembunyi
// diberi tanda Hidden (D-218).
export function templateLabel(ft: FormatTemplate): string {
	return [ft.name, ft.document_type.name, ft.customer_code, ft.hidden ? t('hiddenMark') : ''].filter((part) => part).join(' · ');
}

// fieldsOf mengambil field satu area menurut urutan.
export function fieldsOf(v: FormatVersion, area: FormatField['area']): FormatField[] {
	return v.fields.filter((f) => f.area === area);
}

// ratingsOf mengambil kriteria satu skala, nilai 1 sampai 10.
export function ratingsOf(v: FormatVersion, scale: RatingCriterion['scale']): RatingCriterion[] {
	return v.ratings.filter((r) => r.scale === scale);
}

// lines memecah teks kotak isian menjadi baris yang tidak kosong.
function lines(text: string): string[] {
	return text
		.split('\n')
		.map((line) => line.trim())
		.filter((line) => line !== '');
}

// optionLines menulis label pilihan, satu per baris, untuk kotak isian.
export function optionLines(options: FieldOption[] = []): string {
	return options.map((o) => o.label).join('\n');
}

// mergeOptions menyusun pilihan dari kotak isian: baris ke-i mengganti label
// pilihan lama ke-i (key-nya tetap), dan baris sesudahnya menjadi pilihan
// baru tanpa key. Pilihan tidak bisa dihapus; server menolak daftar yang
// lebih pendek dari pilihan lama.
export function mergeOptions(existing: FieldOption[], text: string): FieldOption[] {
	return lines(text).map((label, i) => (i < existing.length ? { key: existing[i].key, label } : { label }));
}

// automaticSymbolNames menulis nama simbol yang dipasang sistem, misalnya
// Revision pada baris yang berubah (R-REV-09), dipisah koma; kosong bila tidak ada.
export function automaticSymbolNames(symbols: FormatSymbol[]): string {
	return symbols
		.filter((s) => s.automatic)
		.map((s) => s.name)
		.join(', ');
}

// symbolLines dan mergeSymbols bekerja seperti optionLines dan mergeOptions,
// untuk simbol karakteristik (R-TPL-11).
export function symbolLines(symbols: FormatSymbol[]): string {
	return symbols.map((s) => s.name).join('\n');
}

export function mergeSymbols(existing: FormatSymbol[], text: string): FormatSymbol[] {
	return lines(text).map((name, i) => (i < existing.length ? { key: existing[i].key, name } : { name }));
}

// introKeys: keterangan halaman menurut jenis dokumen template yang dipilih.
const introKeys: Record<string, MessageKey> = { pfd: 'formatIntroPfd', pfmea: 'formatIntroPfmea', cp: 'formatIntroCp' };

// formatIntroText menjelaskan bagian yang dipunyai form jenis dokumen itu
// (Tahap C, D-238). Kosong bila jenisnya tidak dikenal.
export function formatIntroText(typeKey: string | undefined): string {
	const key = introKeys[typeKey ?? ''];
	return key ? t(key) : '';
}

// fieldKinds memberi jenis field yang ditawarkan di "Add a header field or
// column" (Tahap C, D-238): sesuai area, metode risiko, dan jenis dokumennya.
// PFD tidak punya simbol karakteristik (K-5). Process Flow (D-122) dan nomor
// karakteristik (D-222) milik CP. Server menolak yang lain dengan aturan yang
// sama (D-239): cleanNewField di internal/template/template.go.
export function fieldKinds(typeKey: string | undefined, area: FormatField['area'], risk: FormatVersion['risk_method']): FormatField['kind'][] {
	const typed: FormatField['kind'][] = ['text', 'date', 'select'];
	if (area === 'header') {
		return [...typed, 'document_number'];
	}
	const kinds = [...typed];
	if (typeKey !== 'pfd') {
		kinds.push('symbol');
	}
	if (risk !== 'none') {
		kinds.push('rating', risk);
	}
	kinds.push('operation_number', 'process');
	if (typeKey === 'cp') {
		kinds.push('process_flow', 'product_char_number', 'process_char_number');
	}
	return kinds;
}

// findVersion mencari template dan versinya dari id versi, misalnya untuk
// tautan /format-templates?version=<id>. null bila tidak ada.
export function findVersion(
	templates: FormatTemplate[],
	versionId: string
): { template: FormatTemplate; version: FormatTemplate['versions'][number] } | null {
	for (const template of templates) {
		const version = template.versions.find((v) => v.id === versionId);
		if (version) {
			return { template, version };
		}
	}
	return null;
}
