// Test isi lembar depan QCPC di layar (sesi Q3). Data part di sini karangan.
import { describe, expect, it } from 'vitest';
import { blankLine, flowSymbolName, frontInput, moveLine, partLines, pasteFormat, pastedLines } from './frontsheet.ts';
import { buildRows, guessMapping, parseClipboard, pasteTargets } from './paste.ts';

describe('partLines dan frontInput', () => {
	it('mengirim isi tanpa baris kosong dan mengingat asal setiap baris', () => {
		const lines = [...partLines([{ number: 'PCB-0001', sourcing: 'out_plant' }]), blankLine('a'), { ...blankLine('a'), name: ' Solder paste ' }];
		const { input, keys } = frontInput(3, { 'row-1': 'storage' }, lines);
		expect(input).toEqual({
			version: 3,
			symbols: [{ row_id: 'row-1', symbol: 'storage' }],
			parts: [{ number: 'PCB-0001', sourcing: 'out_plant' }, { section_key: 'a', name: 'Solder paste' }]
		});
		expect(keys).toEqual([lines[0].key, lines[2].key]);
	});

	it('memberi kunci berbeda untuk setiap baris', () => {
		const lines = partLines([{ number: 'A' }, { number: 'A' }]);
		expect(lines[0].key).not.toBe(lines[1].key);
	});
});

describe('moveLine', () => {
	const lines = [
		{ ...blankLine('a'), number: '1' },
		{ ...blankLine('b'), number: '2' },
		{ ...blankLine('a'), number: '3' }
	];
	const numbers = (list: typeof lines) => list.map((l) => l.number).join('');

	it('menukar baris dengan tetangganya di bagian yang sama', () => {
		expect(numbers(moveLine(lines, lines[2].key, -1))).toBe('321');
		expect(numbers(moveLine(lines, lines[0].key, 1))).toBe('321');
	});

	it('membiarkan baris paling tepi', () => {
		expect(numbers(moveLine(lines, lines[0].key, -1))).toBe('123');
		expect(numbers(moveLine(lines, lines[1].key, 1))).toBe('123');
	});
});

describe('tempel daftar part dari form QCPC', () => {
	const paste = (text: string, header: boolean) => {
		const cells = parseClipboard(text);
		const targets = pasteTargets(pasteFormat);
		const mapping = guessMapping(header ? cells[0] : null, targets, cells[0].length);
		return pastedLines(buildRows(header ? cells.slice(1) : cells, mapping, pasteFormat, []).rows, 's');
	};

	it('membaca judul kolom form, juga dengan kolom NO di depan', () => {
		const lines = paste('NO\tNOMOR PART\tNAMA PART\tMATERIAL\tIN PLANT\tOUT PLANT\tSUPPLIER\n1\tPCB-0001\tPCB\tFR-4\t\tO\tPT. CONTOH\n2\tMAIN-01\t"MAIN BOARD\nLH"\t\tO\t\t', true);
		expect(lines.map(({ key: _, ...l }) => l)).toEqual([
			{ section_key: 's', number: 'PCB-0001', name: 'PCB', material: 'FR-4', sourcing: 'out_plant', supplier: 'PT. CONTOH' },
			{ section_key: 's', number: 'MAIN-01', name: 'MAIN BOARD LH', material: '', sourcing: 'in_plant', supplier: '' }
		]);
	});

	it('tanpa judul mengikuti urutan kolom form', () => {
		expect(paste('LED-0200\tLED\t-\t\tO\tPT. LED', false)[0]).toMatchObject({ number: 'LED-0200', material: '-', sourcing: 'out_plant', supplier: 'PT. LED' });
	});

	it('mengosongkan pilihan bila kedua kolom berisi atau hanya tanda hubung', () => {
		expect(paste('A\t\t\tO\tO\t', false)[0].sourcing).toBe('');
		expect(paste('A\t\t\t-\tO\t', false)[0].sourcing).toBe('out_plant');
	});
});

it('flowSymbolName menulis simbol PFD seperti di format', () => {
	expect(flowSymbolName('alternate_process')).toBe('Alternate Process');
	expect(flowSymbolName('decision')).toBe('Decision');
	expect(flowSymbolName('')).toBe('');
});
