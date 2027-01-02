// Jalur "Membuat dokumen baru": dari nomor sampai revisi 0 terbit. Urutannya
// sama dengan jalur path-new di halaman Bantuan (paths-id.ts).
import { expect, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { openFromMenu, openTool, tool } from '../e2e/helpers.ts';
import { customerLabel, flow, model, part, people, projectGroup } from './data.ts';
import {
	chooseCustomer,
	choosePurpose,
	download,
	enter,
	expectAllTold,
	fillSteps,
	onDocument,
	openDocument,
	panel,
	pickCell,
	recordRelease,
	sheet,
	tableRows,
	tell,
	typeCell,
	uploadScan
} from './stage.ts';

const path = 'path-new';
export const numbers = { pfd: 'SH-CH-001', pfmea: 'SF-CH-001', cp: 'SC-CH-001' };

export async function newDocument(page: Page): Promise<void> {
	await enter(page, people.engineer);
	await register(page);
	await make(page);
	await fillPfd(page);
	await compose(page);
	await check(page);
	await sign(page);
	await release(page);
	await submit(page);
	expectAllTold(path);
}

async function register(page: Page): Promise<void> {
	await openFromMenu(page, 'navNumbers');
	await tell(page, path, 1, 'Documents > Numbers. Pilih customer dan biarkan pilihan satu set tercentang: PFD, PFMEA, dan CP mendapat nomor berjalan yang sama.');
	// Saringan register juga punya kotak "Customer", jadi tunggu formulir daftarnya.
	await expect(page.getByRole('button', { name: en.numberRegister, exact: true })).toBeVisible();
	await page.getByLabel(en.numberCustomer, { exact: true }).first().selectOption({ label: customerLabel });
	await page.getByRole('button', { name: en.numberRegister, exact: true }).click();
	await expect(page.getByRole('status')).toContainText(numbers.pfd);
	await tell(page, path, 1, `${numbers.pfd}, ${numbers.pfmea}, dan ${numbers.cp} terdaftar berstatus Reserved. Nomor dibuat server, jadi dua orang tidak mungkin mendapat nomor yang sama.`);
}

async function make(page: Page): Promise<void> {
	await openFromMenu(page, 'navDocuments');
	await chooseCustomer(page);
	await tell(page, path, 2, 'Documents > All documents, bagian Make a document. Pilih nomor, format, model, dan part number.');

	// Pilihan format (D-248): isi awalnya form set customer.
	const choice = page.getByTestId('format-choice-state');
	const control = page.getByLabel(en.formSetSheetCp, { exact: true });
	await expect(choice).toHaveAttribute('data-state', 'ready');
	await control.selectOption({ label: 'QCPC Koito' });
	await expect(choice).toHaveAttribute('data-state', 'unpublished');
	await tell(page, path, 2, 'Formats of this set berisi tiga pilihan format. Format lain, misalnya QCPC Koito, baru bisa dipakai sesudah formatnya terbit dan kombinasinya disetujui. Layar menyebut apa yang masih kurang.', choice);
	await control.selectOption({ label: 'Control Plan v1' });
	await expect(choice).toHaveAttribute('data-state', 'ready');

	for (const [number, type] of [
		[numbers.pfd, 'PFD'],
		[numbers.pfmea, 'PFMEA'],
		[numbers.cp, 'CP']
	]) {
		await page.getByLabel(en.documentNumber, { exact: true }).selectOption({ label: `${number} · ${type}` });
		await page.getByRole('checkbox', { name: model, exact: true }).check();
		await page.getByLabel(`${part.number} · ${part.name}`).check();
		await page.getByRole('button', { name: en.documentCreate }).click();
		await expect(page.getByRole('status')).toHaveText(en.documentCreated.replace('{number}', number));
	}
	await tell(page, path, 2, 'Tiga dokumen dibuat di revisi 0, berstatus Draft. PFMEA dan CP mengikuti format dokumen pertama, jadi satu set tidak bisa bercampur.', panel(page, en.documentsListTitle));
}

async function fillPfd(page: Page): Promise<void> {
	await page.getByRole('link', { name: numbers.pfd, exact: true }).click();
	await onDocument(page, numbers.pfd);
	await tell(page, path, 3, 'Kotak Next step menyebut apa yang dikerjakan berikutnya. PFD diisi lebih dulu, satu baris per langkah.', panel(page, en.nextStepTitle));
	const bar = page.getByTestId('row-count');
	await bar.getByLabel(en.documentRowCount, { exact: true }).fill(String(flow.length));
	await bar.getByRole('button', { name: en.documentRowCountApply, exact: true }).click();
	await expect(page.getByRole('status')).toHaveText(en.documentRowCountAdded.replace('{count}', String(flow.length)));
	await tell(page, path, 3, 'Number of rows di bawah tabel menyiapkan baris kosong sekaligus. Add row menambah satu baris.', bar);
	const first = tableRows(page).first();
	await typeCell(page, first, '_operation', flow[0].operation);
	await pickCell(page, first, '_process', flow[0].process);
	await tell(page, path, 3, 'Nomor langkah diketik, prosesnya dipilih dari daftar. Simbol dan tujuan NG juga dipilih. Setiap sel langsung tersimpan saat ditinggalkan.', first);
	await fillSteps(page, flow);
	await tool(page, en.diagramOpen).click();
	await expect(page.getByTestId('pfd-diagram').locator('g[data-step]')).toHaveCount(flow.length);
	await tell(page, path, 3, `${flow.length} langkah sudah terisi. Diagram digambar otomatis dari baris itu, sama dengan cetakannya. Langkah inspeksi berbentuk ketupat, dengan NG ke SCRAP atau NCP.`, page.getByTestId('pfd-diagram'));
}

async function compose(page: Page): Promise<void> {
	await sheet(page, 'CP').click();
	await onDocument(page, numbers.cp);
	await openTool(page, en.pfdComposeOpen);
	await tell(page, path, 4, 'From PFD menampilkan setiap langkah PFD beserta process template prosesnya. Langkah tanpa template mendapat satu baris berisi "--" untuk diisi sendiri.', page.getByTestId('pfd-steps'));
	await page.getByRole('button', { name: en.pfdApply }).click();
	await expect(page.getByRole('status')).toHaveText(en.pfdDone.replace('{count}', String(flow.length)));
	await expect(tableRows(page).first()).toBeVisible();
	await tell(page, path, 4, 'PFMEA dan CP terisi bersamaan, dengan nomor dan urutan langkah PFD. Sekarang lengkapi sel yang masih kosong.');
	await typeCell(page, tableRows(page).first(), 'reaction_plan', 'Contoh: pisahkan part dan lapor ke PPIC');
	await tool(page, en.compareOpen).click();
	await expect(page.locator('.compare tbody tr').first()).toContainText(en.compareDifferent);
	await tell(page, path, 4, 'Compare with template menunjukkan sel yang berbeda dari template. Barisnya tetap tertaut ke template.', page.locator('.compare'));
}

async function check(page: Page): Promise<void> {
	await sheet(page, en.checkTab).click();
	await expect(page.getByRole('heading', { name: en.checkTitle, level: 1 })).toBeVisible();
	await tell(page, path, 5, 'Tab Check: PFMEA dan CP berdampingan per proses. Bandingkan, lalu beri tanda.');
	const first = flow[0].process;
	await page.getByRole('button', { name: en.checkMarkFor.replace('{process}', first) }).click();
	await expect(page.getByRole('status')).toHaveText(en.checkMarked.replace('{process}', first));
	await tell(page, path, 5, 'Tandanya mencatat siapa dan kapan. Bila barisnya berubah lagi, tab ini meminta dicek ulang.');
	await sheet(page, 'CP').click();
	await onDocument(page, numbers.cp);
	await tool(page, en.previewOpen).click();
	await expect(page.getByRole('group', { name: /^Page 1 of \d+$/ })).toBeVisible();
	await tell(page, path, 5, 'Preview menampilkan halaman seperti cetakannya. Kolom Process Flow digambar dari PFD.', page.getByRole('group', { name: /^Page 1 of \d+$/ }));
	await tool(page, en.previewOpen).click();
}

async function sign(page: Page): Promise<void> {
	// Di kertas: Control Plan.
	await openTool(page, en.revisions);
	await page.getByRole('button', { name: en.revisionReady, exact: true }).click();
	await expect(page.getByText(en.revisionReadyDone.replace('{revision}', '0')).first()).toBeVisible();
	await openTool(page, en.printTitle);
	const print = panel(page, en.printTitle);
	await choosePurpose(print, 'signature');
	await tell(page, path, 6, 'Cara pertama, di kertas: tekan Ready to print di Revisions, lalu cetak dengan tujuan For signature. Contohnya Control Plan ini.', print);
	expect(await download(page, () => print.getByRole('button', { name: en.printPdf, exact: true }).click())).toMatch(/-signature\.pdf$/);

	// Digital: PFMEA.
	await openDocument(page, numbers.pfmea);
	await openTool(page, en.sigTitle);
	const signing = page.locator('section', { has: page.getByRole('heading', { name: en.sigTitle, level: 2 }) });
	await tell(page, path, 6, 'Cara kedua, digital, bila customer mengizinkan: pilih penanda tangannya, ketik password, lalu kirim. Contohnya PFMEA ini.', signing);
	const slot = (name: string) => page.getByLabel(en.sigSlotChoose.replace('{slot}', name), { exact: true });
	await slot('Process. Eng').selectOption({ label: `${people.engineer.name} · PPAP Engineer` });
	await slot('Engineer').selectOption({ label: `${people.leader.name} · Project Leader ${projectGroup.code}` });
	await page.locator('#sig-password').fill(people.engineer.password);
	await signing.getByRole('button', { name: en.sigSend }).click();
	await expect(page.getByText(en.sigLockedWaiting)).toBeVisible();
	await tell(page, path, 6, 'Draft terkunci selama menunggu tanda tangan. Penanda tangan berikutnya mendapat tugas di Home dan email.', signing);
	for (const [who, name] of [
		[people.leader, 'Engineer'],
		[people.npi, 'NPI Manager'],
		[people.qa, 'QA / QC Mgr.']
	] as const) {
		await enter(page, who);
		await openFromMenu(page, 'navSignatures');
		await page.getByRole('link', { name: en.sigOpenSign }).first().click();
		await expect(page.getByRole('heading', { name: en.signAs.replace('{slot}', name) })).toBeVisible();
		await tell(page, path, 6, `${who.name} membuka Changes > Signatures, membaca dokumennya, lalu menandatangani slot ${name.replace(/\.$/, '')}. Urutan rute tidak bisa dilompati.`);
		await page.locator('#sign-password').fill(who.password);
		await page.getByRole('button', { name: en.signButton, exact: true }).click();
		await expect(page.getByRole('status').first()).toHaveText(en.signDone.replace('{slot}', name));
	}
}

async function release(page: Page): Promise<void> {
	await enter(page, people.control);
	await openDocument(page, numbers.pfmea);
	await openTool(page, en.revisions);
	await expect(page.getByText(en.revisionSignedDigitally)).toBeVisible();
	await tell(page, path, 7, 'PPAP Engineer lain mencatat rilisnya, karena penyusun tidak bisa merilis draftnya sendiri. PFMEA sudah ditandatangani digital, jadi tidak butuh scan.', page.getByText(en.revisionSignedDigitally));
	await recordRelease(page, '0');

	await openDocument(page, numbers.cp);
	await uploadScan(page, `${numbers.cp}-00-signed.pdf`);
	await tell(page, path, 7, 'Control Plan ditandatangani di kertas, jadi scan-nya diunggah dulu. Tanpa scan, rilis ditolak.', page.getByRole('link', { name: `${numbers.cp}-00-signed.pdf` }));
	await recordRelease(page, '0');
	await openDocument(page, numbers.pfd);
	await uploadScan(page, `${numbers.pfd}-00-signed.pdf`);
	await recordRelease(page, '0');
	await tell(page, path, 7, 'PFD dengan cara yang sama. Ketiganya sekarang Released: isinya dibekukan dan tidak bisa diubah lagi.', panel(page, en.revisions));
}

async function submit(page: Page): Promise<void> {
	await openDocument(page, numbers.pfmea);
	await openTool(page, en.subTitle);
	const list = page.locator('section', { has: page.getByRole('heading', { name: en.subTitle, level: 2 }) });
	await tell(page, path, 8, 'Panel Submission: satu baris per revisi. Tanggal dan tanda tangan terisi sendiri; yang diketik hanya pengiriman ke customer dan hasilnya.');
	const today = new Date().toISOString().slice(0, 10);
	await list.getByRole('button', { name: en.subEditFor.replace('{revision}', '0') }).click();
	await list.getByLabel(en.subSubmittedOn, { exact: true }).fill(today);
	await list.getByLabel(en.subPackage, { exact: true }).fill('Contoh: cover + PFMEA');
	await list.getByLabel(en.subResultLabel, { exact: true }).selectOption('approved');
	await list.getByLabel(en.subResultOn, { exact: true }).fill(today);
	await list.getByLabel(en.subRemarkLabel, { exact: true }).fill('Contoh: disetujui customer');
	await list.getByRole('button', { name: en.subSave }).click();
	await expect(page.getByText(en.subSaved.replace('{revision}', '0'))).toBeVisible();
	await tell(page, path, 8, 'Download PDF atau Excel mencetak Form Control Submission dokumen ini. Jalur dokumen baru selesai; perubahan berikutnya lewat jalur revisi.', panel(page, en.subPrintTitle));
}
