// Logika panel urutan dan nomor operasi (M4.6, R-CMP-01). Aturannya sama
// dengan server (internal/document/order.go): baris berurutan dengan proses
// yang sama adalah satu langkah, dan nomor otomatis berjarak 10. Baris yang
// masih kosong bukan langkah dan tidak diberi nomor (D-243).
import type { DocumentRow } from './api/gen/index.ts';

const operationStep = 10;

// Step adalah satu langkah proses di panel urutan.
export type Step = {
	rowIds: string[];
	processName: string; // '' untuk baris tanpa proses
	current: string; // nomor operasi sekarang; beberapa nomor dipisah koma
	next: string; // nomor sesudah penomoran otomatis; '' untuk baris kosong
};

// isEmptyRow melaporkan apakah baris belum diisi penyusun, dengan aturan yang
// sama dengan empty di internal/document/rowcount.go.
export function isEmptyRow(r: DocumentRow): boolean {
	const blank = (v: unknown) => v === undefined || v === null || (typeof v === 'string' && v.trim() === '');
	return !r.process_id && !r.operation_manual && !r.template_point_id && Object.values(r.content).every(blank);
}

// lastFilledRow memberi nomor urut baris berisi yang paling bawah; 0 bila
// semua baris kosong.
export function lastFilledRow(rows: DocumentRow[]): number {
	return rows.findLastIndex((r) => !isEmptyRow(r)) + 1;
}

const join = (numbers: string[]) => [...new Set(numbers.filter((n) => n !== ''))].join(', ');

// stepsOf mengelompokkan baris menjadi langkah, menurut urutannya. Baris
// kosong yang berurutan menjadi satu butir, supaya daftarnya tetap pendek.
export function stepsOf(rows: DocumentRow[]): Step[] {
	const groups: DocumentRow[][] = [];
	rows.forEach((r, i) => {
		const previous = rows[i - 1];
		const bothEmpty = i > 0 && isEmptyRow(r) && isEmptyRow(previous);
		if (i === 0 || (!bothEmpty && (!r.process_id || r.process_id !== previous.process_id))) {
			groups.push([r]);
		} else {
			groups[groups.length - 1].push(r);
		}
	});
	let step = 0;
	return groups.map((group) => {
		const empty = isEmptyRow(group[0]);
		if (!empty) {
			step++;
		}
		const auto = empty ? '' : String(step * operationStep);
		return {
			rowIds: group.map((r) => r.id),
			processName: group[0].process_name ?? '',
			current: join(group.map((r) => r.operation_number ?? '')),
			// Nomor yang diketik penyusun tidak ditimpa penomoran otomatis.
			next: join(group.map((r) => (r.operation_manual ? (r.operation_number ?? '') : auto)))
		};
	});
}

// moveStep memindahkan langkah ke-from ke tempat ke-to (mulai 0) beserta
// semua barisnya, dan mengembalikan urutan baris yang baru. Di luar batas,
// daftar yang sama dikembalikan.
export function moveStep(rows: DocumentRow[], from: number, to: number): DocumentRow[] {
	const steps = stepsOf(rows);
	if (from === to || from < 0 || to < 0 || from >= steps.length || to >= steps.length) {
		return rows;
	}
	const byId = new Map(rows.map((r) => [r.id, r]));
	const [moving] = steps.splice(from, 1);
	steps.splice(to, 0, moving);
	return steps.flatMap((s) => s.rowIds.map((id) => byId.get(id)!));
}