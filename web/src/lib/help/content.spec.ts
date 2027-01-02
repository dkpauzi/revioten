import { describe, expect, it } from 'vitest';
import { isMessageKey, keysIn, parts, type HelpContent, type PathStep } from './content.ts';
import { helpEn } from './en.ts';
import { helpId } from './id.ts';

// stepTexts mengumpulkan teks satu langkah jalur yang bisa memuat penanda.
function stepTexts(s: PathStep): string[] {
	return [...s.actions, ...(s.ways ?? []).flatMap((w) => w.actions), s.result ?? '', s.back ?? ''];
}

// texts mengumpulkan semua teks panduan yang bisa memuat penanda.
function texts(content: HelpContent): string[] {
	return [
		content.intro,
		...content.chapters.flatMap((c) => [c.intro, ...c.steps, ...(c.tips ?? [])]),
		...content.paths.flatMap((p) => [p.intro, ...p.before, ...p.steps.flatMap(stepTexts), p.done])
	];
}

describe('parts', () => {
	it('mengganti kunci teks layar dan mencetak tebal teks bertanda', () => {
		const label = (key: string) => `<${key}>`;
		expect(parts('Tekan {customerSave}, lalu isi [[GR1]].', label)).toEqual([
			{ text: 'Tekan ', strong: false },
			{ text: '<customerSave>', strong: true },
			{ text: ', lalu isi ', strong: false },
			{ text: 'GR1', strong: true },
			{ text: '.', strong: false }
		]);
	});

	it('membiarkan teks tanpa penanda', () => {
		expect(parts('Teks biasa.', () => '')).toEqual([{ text: 'Teks biasa.', strong: false }]);
	});
});

describe('isi panduan', () => {
	it('punya bab, jumlah langkah, dan gambar yang sama di kedua bahasa', () => {
		const shape = (content: HelpContent) =>
			content.chapters.map((c) => ({ id: c.id, steps: c.steps.length, image: c.image, tips: c.tips?.length ?? 0 }));
		expect(shape(helpId)).toEqual(shape(helpEn));
		expect(helpEn.chapters.length).toBeGreaterThan(8);
	});

	it('punya id bab yang unik', () => {
		const ids = helpEn.chapters.map((c) => c.id);
		expect(new Set(ids).size).toBe(ids.length);
	});

	it('hanya memakai kunci teks layar yang ada di katalog', () => {
		for (const content of [helpEn, helpId]) {
			const unknown = texts(content).flatMap(keysIn).filter((key) => !isMessageKey(key));
			expect(unknown).toEqual([]);
		}
	});

	it('memakai kunci teks layar yang sama di langkah yang sama', () => {
		const keys = (content: HelpContent) => content.chapters.map((c) => c.steps.map((s) => keysIn(s).sort()));
		expect(keys(helpId)).toEqual(keys(helpEn));
	});

	it('menyebut tombol toolbar dokumen dengan teks yang tampil di tombolnya', () => {
		// Tombol toolbar memakai teks pendek (wbShort...); nama panjangnya adalah
		// judul panel. "Tekan" harus diikuti teks yang dilihat orang.
		const panels = ['pasteOpen', 'orderOpen', 'refFill', 'composeOpen', 'copyOpen', 'compareOpen', 'pfdComposeOpen', 'diagramOpen', 'sigTitle', 'subTitle', 'migrationTitle', 'excelCompareTitle', 'linkTitle'];
		const wrong = new RegExp(`(?:press|tekan) \\{(?:${panels.join('|')})\\}`, 'i');
		for (const content of [helpEn, helpId]) {
			expect(texts(content).filter((text) => wrong.test(text))).toEqual([]);
		}
	});

	it('memberi teks pengganti untuk setiap gambar', () => {
		for (const content of [helpEn, helpId]) {
			for (const c of content.chapters) {
				expect(Boolean(c.image), c.id).toBe(Boolean(c.imageAlt));
			}
		}
	});
});

describe('tiga jalur kerja (D-260)', () => {
	it('punya jalur dan langkah yang sama di kedua bahasa', () => {
		const shape = (content: HelpContent) =>
			content.paths.map((p) => ({
				id: p.id,
				before: p.before.length,
				beforeChapters: p.beforeChapters,
				steps: p.steps.map((s) => ({
					other: s.other ?? false,
					actions: s.actions.length,
					ways: s.ways?.map((w) => w.actions.length),
					result: Boolean(s.result),
					status: s.status,
					back: Boolean(s.back),
					chapters: s.chapters
				}))
			}));
		expect(shape(helpId)).toEqual(shape(helpEn));
		expect(helpEn.paths.map((p) => p.id)).toEqual(['path-new', 'path-revision', 'path-legacy']);
	});

	it('memakai kunci teks layar yang sama di langkah yang sama', () => {
		const keys = (content: HelpContent) => content.paths.map((p) => p.steps.map((s) => stepTexts(s).map((text) => keysIn(text).sort())));
		expect(keys(helpId)).toEqual(keys(helpEn));
	});

	it('hanya menautkan bab yang ada', () => {
		const ids = new Set(helpEn.chapters.map((c) => c.id));
		for (const path of helpEn.paths) {
			expect(ids.has(path.id), path.id).toBe(false);
			for (const id of [...path.beforeChapters, ...path.steps.flatMap((s) => s.chapters)]) {
				expect(ids.has(id), id).toBe(true);
			}
		}
	});

	it('menyuruh orang lain memverifikasi dan mencatat rilis', () => {
		for (const path of helpEn.paths) {
			expect(path.steps.some((s) => s.other), path.id).toBe(true);
			expect(path.steps.every((s) => s.who !== ''), path.id).toBe(true);
		}
	});
});
