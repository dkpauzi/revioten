// Test logika panel urutan (M4.6, R-CMP-01).
import { describe, expect, it } from 'vitest';
import type { DocumentRow } from './api/gen/index.ts';
import { isEmptyRow, lastFilledRow, moveStep, stepsOf } from './order.ts';

const row = (id: string, process: string, operation = '', manual = false): DocumentRow => ({
	id,
	position: 0,
	version: 1,
	operation_manual: manual,
	detached: false,
	process_id: process || undefined,
	process_name: process ? `Process ${process}` : undefined,
	operation_number: operation || undefined,
	content: {}
});

// filled: baris tanpa proses yang sudah berisi.
const filled = (id: string): DocumentRow => ({ ...row(id, ''), content: { f: 'Solder joint' } });

const rows = [row('a', 'p1', '10'), row('b', 'p1', '10'), row('c', 'p2', '20'), filled('d'), row('e', 'p1', '45', true)];

describe('stepsOf', () => {
	it('baris berurutan dengan proses yang sama adalah satu langkah; tanpa proses berdiri sendiri', () => {
		expect(stepsOf(rows)).toEqual([
			{ rowIds: ['a', 'b'], processName: 'Process p1', current: '10', next: '10' },
			{ rowIds: ['c'], processName: 'Process p2', current: '20', next: '20' },
			{ rowIds: ['d'], processName: '', current: '', next: '30' },
			{ rowIds: ['e'], processName: 'Process p1', current: '45', next: '45' }
		]);
	});
});

// D-243: baris kosong.
describe('baris kosong', () => {
	it('kosong bila tanpa proses, tanpa nomor yang diketik, dan semua kolomnya kosong', () => {
		expect(isEmptyRow(row('a', ''))).toBe(true);
		expect(isEmptyRow({ ...row('a', ''), content: { f: ' ', g: null } })).toBe(true);
		// Nomor otomatis bukan ketikan penyusun.
		expect(isEmptyRow(row('a', '', '30'))).toBe(true);
		expect(isEmptyRow(row('a', '', '30', true))).toBe(false);
		expect(isEmptyRow(row('a', 'p1'))).toBe(false);
		expect(isEmptyRow(filled('a'))).toBe(false);
		expect(isEmptyRow({ ...row('a', ''), content: { f: 3 } })).toBe(false);
		expect(isEmptyRow({ ...row('a', ''), template_point_id: 'pt' })).toBe(false);
	});

	it('baris berisi yang paling bawah', () => {
		expect(lastFilledRow([row('a', 'p1'), row('b', ''), filled('c'), row('d', '')])).toBe(3);
		expect(lastFilledRow([row('a', ''), row('b', '')])).toBe(0);
		expect(lastFilledRow([])).toBe(0);
	});

	it('baris kosong berurutan menjadi satu butir tanpa nomor, dan tidak menghabiskan nomor', () => {
		const list = stepsOf([row('a', 'p1'), row('b', ''), row('c', ''), row('d', 'p2'), row('e', '')]);
		expect(list.map((s) => [s.rowIds.join(), s.next])).toEqual([
			['a', '10'],
			['b,c', ''],
			['d', '20'],
			['e', '']
		]);
	});
});

describe('moveStep', () => {
	it('memindahkan satu langkah beserta semua barisnya', () => {
		const moved = moveStep(rows, 1, 0);
		expect(moved.map((r) => r.id)).toEqual(['c', 'a', 'b', 'd', 'e']);
		expect(stepsOf(moved).map((s) => s.next)).toEqual(['10', '20', '30', '45']);
	});

	it('dua langkah proses yang sama yang menjadi bersebelahan bergabung', () => {
		const moved = moveStep(rows, 3, 1);
		expect(moved.map((r) => r.id)).toEqual(['a', 'b', 'e', 'c', 'd']);
		// Nomor yang diketik (45) tetap; baris lain di langkah itu mendapat 10.
		expect(stepsOf(moved)[0]).toEqual({ rowIds: ['a', 'b', 'e'], processName: 'Process p1', current: '10, 45', next: '10, 45' });
	});

	it('pindah ke luar batas tidak mengubah apa pun', () => {
		expect(moveStep(rows, 0, -1)).toBe(rows);
		expect(moveStep(rows, 3, 4)).toBe(rows);
	});
});