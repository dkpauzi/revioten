// Pilihan format saat membuat dokumen (D-248): penyusun memilih format PFD,
// PFMEA, dan Control Plan, lalu kombinasinya dicocokkan dengan form set. Form
// set tetap menjadi satu-satunya kombinasi yang boleh dipakai (D-133), jadi
// kombinasi yang belum terbit harus diajukan dan disetujui dulu (D-139).
import type { FormSet, FormSetList, FormSetVersion, FormatTemplate, NewFormSet } from './api/gen/index.ts';
import { findVersion } from './formats.ts';
import { sheetKeys, visibleItems, type SheetKey } from './formSets.ts';
import { latestVersion } from './versions.ts';

// FormatChoice adalah ID format template yang dipilih per sheet; '' berarti
// belum dipilih.
export type FormatChoice = Record<SheetKey, string>;

// ChoiceState menjawab apakah kombinasi yang dipilih bisa dipakai.
export type ChoiceState =
	| { kind: 'empty' }
	// Sudah terbit sebagai form set; dokumen bisa dibuat.
	| { kind: 'ready'; set: FormSet }
	// Sudah diajukan, menunggu penyetuju form.
	| { kind: 'waiting'; set: FormSet; waiting: string[] }
	// Ada format yang belum pernah terbit, jadi form set-nya belum bisa terbit.
	| { kind: 'unpublished'; formats: { name: string; versionId: string }[] }
	// Belum ada form set dengan kombinasi ini; input siap diajukan.
	| { kind: 'propose'; input: NewFormSet };

const publishedVersion = <V extends { id: string; version: number; status: 'draft' | 'published' }>(versions: V[]) =>
	latestVersion(versions.filter((v) => v.status === 'published'));

// formatOptions memberi format yang ditawarkan untuk satu sheet. Format
// tersembunyi tidak ditawarkan, kecuali yang sedang dipilih (D-218).
export function formatOptions(templates: FormatTemplate[], key: SheetKey, currentId: string): FormatTemplate[] {
	return visibleItems(templates.filter((f) => f.document_type.key === key), false, currentId);
}

function customerSet(list: FormSetList, customerId: string): FormSet | undefined {
	const chosen = list.customer_defaults.find((c) => c.customer_id === customerId)?.form_set_id;
	return list.items.find((s) => (chosen ? s.id === chosen : s.default));
}

function choiceOf(v: FormSetVersion, templates: FormatTemplate[]): FormatChoice {
	const idOf = (key: SheetKey) => findVersion(templates, v[key].format_version_id)?.template.id ?? '';
	return { pfd: idOf('pfd'), pfmea: idOf('pfmea'), cp: idOf('cp') };
}

// defaultChoice memberi isi awal: format form set customer, atau form set bawaan.
export function defaultChoice(list: FormSetList, templates: FormatTemplate[], customerId: string): FormatChoice {
	const versions = customerSet(list, customerId)?.versions ?? [];
	const v = publishedVersion(versions) ?? latestVersion(versions);
	return v ? choiceOf(v, templates) : { pfd: '', pfmea: '', cp: '' };
}

// combinationName menyusun nama form set baru dari nama formatnya.
export function combinationName(templates: FormatTemplate[], choice: FormatChoice): string {
	return sheetKeys.map((key) => templates.find((f) => f.id === choice[key])?.name ?? '').join(' + ');
}

// sheetsOfVersion memberi nama format satu versi form set, menurut urutan sheet.
export function sheetsOfVersion(list: FormSetList, versionId: string): string[] {
	const v = list.items.flatMap((s) => s.versions).find((x) => x.id === versionId);
	return v ? sheetKeys.map((key) => v[key].template_name) : [];
}

// choiceState mencari form set untuk kombinasi yang dipilih. Yang dilihat
// hanya versi terbit terakhir setiap form set, karena server memakai versi itu.
export function choiceState(list: FormSetList, templates: FormatTemplate[], choice: FormatChoice, customerId: string): ChoiceState {
	const chosen = sheetKeys.map((key) => templates.find((f) => f.id === choice[key]));
	if (chosen.some((f) => f === undefined)) {
		return { kind: 'empty' };
	}
	const formats = chosen as FormatTemplate[];
	const same = (v: FormSetVersion | null) => {
		if (v === null) return false;
		const other = choiceOf(v, templates);
		return sheetKeys.every((key) => other[key] === choice[key]);
	};
	// Form set customer didahulukan, lalu form set bawaan, lalu yang lain.
	const own = customerSet(list, customerId);
	const rank = (s: FormSet) => (s.id === own?.id ? 0 : s.default ? 1 : 2);
	const sets = list.items.filter((s) => !s.hidden || s.id === own?.id).sort((a, b) => rank(a) - rank(b));

	const ready = sets.find((s) => same(publishedVersion(s.versions)));
	if (ready) {
		return { kind: 'ready', set: ready };
	}
	const missing = formats.filter((f) => publishedVersion(f.versions) === null);
	if (missing.length > 0) {
		return { kind: 'unpublished', formats: missing.map((f) => ({ name: f.name, versionId: latestVersion(f.versions)?.id ?? '' })) };
	}
	for (const s of sets) {
		const last = latestVersion(s.versions);
		if (last?.status === 'draft' && same(last)) {
			return { kind: 'waiting', set: s, waiting: (last.pending_approvers ?? []).map((p) => p.person_name) };
		}
	}
	const [pfd, pfmea, cp] = formats.map((f) => publishedVersion(f.versions)?.id ?? '');
	return {
		kind: 'propose',
		input: { name: combinationName(templates, choice), pfd_format_version_id: pfd, pfmea_format_version_id: pfmea, cp_format_version_id: cp }
	};
}
