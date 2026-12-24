import { afterEach, describe, expect, test } from 'vitest';
import type { InboxTask } from './api/gen/index.ts';
import { homeCards, othersText } from './home.ts';
import { language } from './i18n/language.svelte.ts';

// Tahap E (D-240): kartu dan daftar di Home.

const all = () => true;
const only = (...permissions: string[]) => (p: string) => permissions.includes(p);
const titles = (has: (p: string) => boolean, migrationMode = false) => homeCards(has, { migrationMode }).map((c) => c.title);

describe('homeCards', () => {
	test('urutannya mengikuti pekerjaan: nomor, dokumen, dokumen lama, revisi, cari, cetak', () => {
		expect(homeCards(all, { migrationMode: true }).map((c) => c.href)).toEqual([
			'/numbers',
			'/documents#make',
			'/migration',
			'/changes',
			'/documents/released',
			'/documents'
		]);
	});

	test('Legacy documents hanya tampil untuk E-10 selama Migration mode menyala', () => {
		expect(titles(all)).not.toContain('navLegacy');
		expect(titles(only('L-1'), true)).not.toContain('navLegacy');
		expect(titles(only('L-1', 'E-10'), true)).toContain('navLegacy');
	});

	test('setiap kartu mengikuti haknya', () => {
		expect(titles(only('L-1'))).toEqual(['homeFind']);
		expect(titles(only('E-1'))).toEqual(['homeRegister']);
		expect(titles(only('E-2'))).toEqual(['documentCreateTitle']);
		expect(titles(only('E-3', 'L-4'))).toEqual(['homeRevise']);
		expect(titles(only('E-5'))).toEqual(['homePrint']);
	});
});

describe('Home pemohon perubahan (D-244)', () => {
	test('dua kartu: mencari dokumen terbit dan mengajukan perubahan', () => {
		expect(homeCards(only('L-1', 'L-2', 'L-3', 'E-3'), { migrationMode: true }).map((c) => c.href)).toEqual(['/documents/released', '/requests/new']);
	});
});

describe('Waiting for others', () => {
	afterEach(() => {
		language.current = 'en';
	});
	const task = (kind: InboxTask['kind'], detail = 'AB'): InboxTask => ({ kind, title: 'X', detail, link: '/', days: 0 });

	test('menyebut apa yang ditunggu dari orang lain', () => {
		expect(othersText(task('sign', 'AB · Budi'))).toBe('Waits for a signature · AB · Budi');
		expect(othersText(task('verify'))).toBe('Change request waits for verification · AB');
		expect(othersText(task('confirm_review'))).toBe('Review with no change waits for confirmation · AB');
		expect(othersText(task('release'))).toBe('Signed · waits for someone else to record the release · AB');
		language.current = 'id';
		expect(othersText(task('legacy_verify'))).toBe('Siap diperiksa · menunggu pemeriksaan terhadap hardcopy · AB');
	});

	test('jenis yang tidak punya padanan tetap memberi keterangannya', () => {
		expect(othersText(task('yokoten', '1/2'))).toBe('1/2');
	});
});
