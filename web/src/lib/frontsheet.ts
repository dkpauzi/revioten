// Isi lembar depan QCPC di layar (sesi Q3, D-251): daftar part yang sedang
// diketik, dan tempelan dari form Excel. Aturan isinya diperiksa server
// (internal/document/frontsheet.go).
import type { DocumentRowInput, FormatField, FormatVersion, FrontSheetInput, FrontSheetPart } from './api/gen/index.ts';

// PartLine adalah satu baris daftar part di layar. key hanya dipakai layar,
// supaya isian tetap di barisnya saat baris dipindah atau dihapus.
export type PartLine = { key: number; section_key: string; number: string; name: string; material: string; sourcing: string; supplier: string };

let lastKey = 0;

export function blankLine(sectionKey: string): PartLine {
	return { key: ++lastKey, section_key: sectionKey, number: '', name: '', material: '', sourcing: '', supplier: '' };
}

export function partLines(parts: FrontSheetPart[]): PartLine[] {
	return parts.map((p) => ({ ...blankLine(p.section_key ?? ''), ...p }));
}

// frontInput menyiapkan isian untuk server: lambang yang dipilih dan daftar
// part tanpa baris kosong. keys memberi baris layar untuk setiap part yang
// dikirim, karena server menunjuk masalah menurut urutan kiriman.
export function frontInput(version: number, chosen: Record<string, string>, lines: PartLine[]): { input: FrontSheetInput; keys: number[] } {
	const parts: FrontSheetPart[] = [];
	const keys: number[] = [];
	for (const { key, section_key, ...cells } of lines) {
		const filled = Object.entries(cells)
			.map(([k, v]) => [k, v.trim()])
			.filter(([, v]) => v !== '');
		if (filled.length === 0) {
			continue;
		}
		parts.push({ ...(section_key ? { section_key } : {}), ...Object.fromEntries(filled) });
		keys.push(key);
	}
	return { input: { version, symbols: Object.entries(chosen).map(([row_id, symbol]) => ({ row_id, symbol })), parts }, keys };
}

// moveLine menukar satu baris dengan baris sebelum (-1) atau sesudahnya (1)
// di bagian yang sama.
export function moveLine(lines: PartLine[], key: number, delta: -1 | 1): PartLine[] {
	const from = lines.findIndex((l) => l.key === key);
	let to = from + delta;
	while (to >= 0 && to < lines.length && lines[to].section_key !== lines[from].section_key) {
		to += delta;
	}
	if (from < 0 || to < 0 || to >= lines.length) {
		return lines;
	}
	const out = [...lines];
	[out[from], out[to]] = [out[to], out[from]];
	return out;
}

// pasteFormat memberi kolom tujuan panel tempel, dengan judul dan urutan
// kolom yang sama dengan form QCPC, jadi tempelan dari form langsung cocok.
const pasteColumn = (id: string, label: string, position: number): FormatField => ({
	id, label, position, area: 'row', kind: 'text', required: false, hidden: false
});
export const pasteFormat: Pick<FormatVersion, 'fields' | 'symbols'> = {
	fields: [
		pasteColumn('number', 'NOMOR PART', 1),
		pasteColumn('name', 'NAMA PART', 2),
		pasteColumn('material', 'MATERIAL', 3),
		pasteColumn('in_plant', 'IN PLANT', 4),
		pasteColumn('out_plant', 'OUT PLANT', 5),
		pasteColumn('supplier', 'SUPPLIER', 6)
	],
	symbols: []
};

// pastedLines mengubah hasil panel tempel menjadi baris daftar part. Di form,
// IN PLANT atau OUT PLANT ditandai "O"; bila keduanya bertanda, pilihannya
// dikosongkan. Baris baru di dalam sel menjadi spasi.
export function pastedLines(rows: DocumentRowInput[], sectionKey: string): PartLine[] {
	return rows.map((r) => {
		const cell = (id: string) => String(r.content[id] ?? '').replace(/\s+/g, ' ').trim();
		const marked = (id: string) => cell(id) !== '' && cell(id) !== '-';
		const line = { ...blankLine(sectionKey), number: cell('number'), name: cell('name'), material: cell('material'), supplier: cell('supplier') };
		if (marked('in_plant') !== marked('out_plant')) {
			line.sourcing = marked('in_plant') ? 'in_plant' : 'out_plant';
		}
		return line;
	});
}

// flowSymbolName menulis kunci simbol PFD seperti namanya di format PFD,
// misalnya alternate_process menjadi Alternate Process.
export function flowSymbolName(key: string): string {
	return key.split('_').map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join(' ');
}
