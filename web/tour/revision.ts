// Jalur "Merevisi dokumen": dari permintaan perubahan sampai revisi 1 terbit
// dan perbaikannya disebarkan. Urutannya sama dengan jalur path-revision di
// halaman Bantuan. Memakai Control Plan yang terbit di jalur dokumen baru.
import { expect, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { mainMenu, openFromMenu, openTool, tool } from '../e2e/helpers.ts';
import { change, customer, otherModel, people, printing } from './data.ts';
import { numbers } from './new-document.ts';
import {
	chooseCustomer,
	choosePurpose,
	download,
	enter,
	expectAllTold,
	onDocument,
	openDocument,
	openHome,
	openTask,
	panel,
	pdf,
	recordRelease,
	sheet,
	tableRows,
	task,
	tell,
	typeCell,
	uploadScan
} from './stage.ts';

const path = 'path-revision';
const ref = 'CHG-0001';
const timeline = (page: Page) => page.getByTestId('stage-timeline').locator('[aria-current="step"]');

export async function revision(page: Page): Promise<void> {
	await request(page);
	await verify(page);
	await edit(page);
	await compare(page);
	await sign(page);
	await release(page);
	await submit(page);
	await spread(page);
	await track(page);
	expectAllTold(path);
}

async function request(page: Page): Promise<void> {
	await enter(page, people.requester);
	await openHome(page);
	await tell(page, path, 1, 'Akun Change requester, misalnya dari produksi, hanya melihat dokumen terbit dan permintaannya sendiri.');
	await mainMenu(page).getByRole('link', { name: en.navReleasedDocuments }).click();
	await chooseCustomer(page);
	await page.getByRole('link', { name: numbers.cp, exact: true }).click();
	await page.getByRole('link', { name: en.requestNew }).click();
	await expect(page.getByRole('checkbox', { name: new RegExp(numbers.cp) })).toBeChecked();
	await tell(page, path, 1, 'Permintaan dimulai dari dokumen yang terbit, dan dokumennya langsung tercentang. Isi pemicu, jenis perubahan, dan alasannya.');
	await page.getByLabel(en.changeTrigger, { exact: true }).selectOption({ label: 'Customer claim' });
	await page.getByLabel(en.changeType, { exact: true }).selectOption({ index: 1 });
	await page.getByLabel(en.changeReason, { exact: true }).fill(change.reason);
	await page.getByLabel(en.requestFiles).setInputFiles(pdf(change.file));
	await tell(page, path, 1, 'Dokumen pendukung wajib dilampirkan, misalnya laporan 8D atau foto NG.', page.getByLabel(en.requestFiles));
	await page.getByRole('button', { name: en.requestSend }).click();
	await expect(page).toHaveURL(/\/changes\/view\?id=/);
	await expect(page.getByRole('heading', { name: ref, level: 1 })).toBeVisible();
	await expect(timeline(page)).toContainText(en.stageSubmitted);
	await tell(page, path, 1, `Permintaan mendapat nomor ${ref}. Garis waktunya menunjukkan sudah sampai mana: sekarang menunggu verifikasi.`, page.getByTestId('stage-timeline'));
}

async function verify(page: Page): Promise<void> {
	await enter(page, people.supervisor);
	await openHome(page);
	await tell(page, path, 2, 'Supervisor memegang jabatan APQP/PPAP Controller, jadi permintaannya tampil di Waiting for you. Pemohon tidak bisa memverifikasi permintaannya sendiri.', task(page, ref));
	await openTask(page, ref);
	await expect(page.getByRole('heading', { name: en.changeVerify })).toBeVisible();
	await page.getByLabel(en.changeVerifyNote).fill('Contoh: laporan 8D sudah dibaca, perubahannya perlu');
	await tell(page, path, 2, 'Baca lampirannya, tulis catatan verifikasi, lalu Accept atau Reject. Tanpa dokumen pendukung, Accept tidak aktif.', panel(page, en.changeVerify));
	await page.getByRole('button', { name: en.changeAccept, exact: true }).click();
	await expect(page.getByRole('status')).toHaveText(en.changeAccepted.replace('{ref}', ref));
	await tell(page, path, 2, 'Diterima. Control Plan mendapat draft revisi 1, dan revisi 0 tetap berlaku sampai revisi 1 terbit.', panel(page, en.changeDocuments));
}

async function edit(page: Page): Promise<void> {
	await enter(page, people.engineer);
	await openFromMenu(page, 'navChanges');
	await chooseCustomer(page);
	await page.getByRole('link', { name: ref, exact: true }).click();
	await expect(page.getByRole('heading', { name: en.impactTitle })).toBeVisible();
	await tell(page, path, 3, 'Impact checklist: untuk PFD, PFMEA, CP, WI, dan standar inspeksi, catat terdampak atau tidak. Yang tidak terdampak perlu alasan.', panel(page, en.impactTitle));
	for (const [line, reason] of [
		['1', 'Contoh: alurnya tetap'],
		['2', 'Contoh: failure mode tetap'],
		['4', 'Contoh: WI sudah menyebut setiap shift'],
		['5', 'Contoh: tidak ada standar baru']
	]) {
		await page.getByLabel(en.impactDecisionFor.replace('{line}', line)).selectOption('not_affected');
		await page.getByLabel(en.impactReasonFor.replace('{line}', line)).fill(reason);
	}
	await page.getByRole('button', { name: en.impactSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.impactSaved.replace('{ref}', ref));

	await openDocument(page, numbers.cp);
	const row = tableRows(page).filter({ hasText: printing.process }).first();
	await typeCell(page, row, 'sample_frequency', change.frequency);
	await tell(page, path, 3, `Draft revisi 1 diubah langsung di tabel: frekuensi cek solder paste menjadi "${change.frequency}". Isi ini belum berlaku.`, row);
}

async function compare(page: Page): Promise<void> {
	await openTool(page, en.revisions);
	await page.getByLabel(en.diffFrom, { exact: true }).selectOption('0');
	await page.getByLabel(en.diffTo, { exact: true }).selectOption('draft');
	await page.getByRole('button', { name: en.diffCompare, exact: true }).click();
	await expect(page.locator('table.diff [data-diff="changed"]')).toHaveCount(1);
	await page.locator('table.diff').scrollIntoViewIfNeeded();
	await tell(page, path, 4, 'Compare revisions di panel Revisions: hanya satu sel yang berbeda antara revisi 0 dan draft.', page.locator('table.diff'));
	await sheet(page, en.checkTab).click();
	await page.getByRole('button', { name: en.checkMarkFor.replace('{process}', printing.process) }).click();
	await expect(page.getByRole('status')).toHaveText(en.checkMarked.replace('{process}', printing.process));
	await sheet(page, 'CP').click();
	await onDocument(page, numbers.cp);
	await tool(page, en.previewOpen).click();
	const mark = page.getByRole('group', { name: /^Page \d+ of \d+$/ }).locator('svg.rv, svg.rn').first();
	await expect(mark).toContainText('01');
	await mark.scrollIntoViewIfNeeded();
	await tell(page, path, 4, 'Proses yang berubah dicek lagi di tab Check. Di Preview, segitiga merah berisi nomor revisi menandai sel yang berubah.', mark);
	await tool(page, en.previewOpen).click();
}

async function sign(page: Page): Promise<void> {
	await openTool(page, en.revisions);
	await page.getByRole('button', { name: en.revisionReady, exact: true }).click();
	await expect(page.getByText(en.revisionReadyDone.replace('{revision}', '1')).first()).toBeVisible();
	await openTool(page, en.printTitle);
	const print = panel(page, en.printTitle);
	await choosePurpose(print, 'signature');
	await tell(page, path, 5, 'Sama seperti dokumen baru: di kertas atau digital. Di sini dicetak untuk ditandatangani di kertas.', print);
	expect(await download(page, () => print.getByRole('button', { name: en.printPdf, exact: true }).click())).toMatch(/-signature\.pdf$/);
}

async function release(page: Page): Promise<void> {
	await enter(page, people.control);
	await openDocument(page, numbers.cp);
	await uploadScan(page, `${numbers.cp}-01-signed.pdf`);
	await tell(page, path, 6, 'PPAP Engineer lain mengunggah scan bertanda tangan, lalu mencatat rilis revisi 1.', page.getByRole('link', { name: `${numbers.cp}-01-signed.pdf` }));
	await recordRelease(page, '1');
	await openTool(page, en.printTitle);
	const print = panel(page, en.printTitle);
	await choosePurpose(print, 'controlled');
	expect(await download(page, () => print.getByRole('button', { name: en.printExcel, exact: true }).click())).toMatch(/-controlled-1\.xlsx$/);
	await tell(page, path, 6, 'Revisi 1 menggantikan revisi 0. Cetakan untuk lini memakai tujuan Controlled copy, dan setiap cetakan tercatat di Print log.', print);
}

async function submit(page: Page): Promise<void> {
	await openTool(page, en.subTitle);
	const list = page.locator('section', { has: page.getByRole('heading', { name: en.subTitle, level: 2 }) });
	await list.getByRole('button', { name: en.subEditFor.replace('{revision}', '1') }).click();
	await list.getByLabel(en.subSubmittedOn, { exact: true }).fill(new Date().toISOString().slice(0, 10));
	await list.getByLabel(en.subResultLabel, { exact: true }).selectOption('waiting');
	await tell(page, path, 7, 'Bila customer memintanya, catat tanggal kirim revisi 1. Hasilnya diisi sesudah customer menjawab.');
	await list.getByRole('button', { name: en.subSave }).click();
	await expect(page.getByText(en.subSaved.replace('{revision}', '1'))).toBeVisible();
}

async function spread(page: Page): Promise<void> {
	await enter(page, people.engineer);
	await makeOtherSet(page);
	await openFromMenu(page, 'navChanges');
	await chooseCustomer(page);
	await page.getByRole('link', { name: ref, exact: true }).click();
	await page.getByRole('link', { name: en.yokotenSpread }).click();
	await expect(page.getByRole('heading', { name: en.yokotenNew })).toBeVisible();
	await tell(page, path, 8, `Bila perbaikannya juga berlaku di model lain, tekan Spread to other models di permintaan itu. Model ${otherModel} sudah punya set dokumennya sendiri.`);
	await page.getByRole('button', { name: en.yokotenSearch }).click();
	const row = page.getByRole('row', { name: new RegExp(otherModel) });
	await expect(row).toBeVisible();
	await page.getByRole('button', { name: en.yokotenCreate.replace('{count}', '1') }).click();
	await expect(page.getByRole('heading', { name: 'YKT-0001', level: 1 })).toBeVisible();
	await page.getByRole('button', { name: en.yokotenApplyFor.replace('{model}', otherModel) }).click();
	await expect(row.locator('[data-yokoten="waiting_verification"]')).toBeVisible();
	await tell(page, path, 8, 'Pemilik model memilih Apply, Adapt, atau Not applicable. Yang dipilih Apply mendapat permintaannya sendiri dan mengikuti jalur ini dari langkah 2.');
}

// makeOtherSet membuat satu set dokumen untuk model kedua lewat API. Caranya
// sudah ditunjukkan di jalur dokumen baru.
async function makeOtherSet(page: Page): Promise<void> {
	const made = await page.evaluate(
		async ({ code, model }) => {
			const post = (path: string, body: object, headers: Record<string, string> = {}) =>
				fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json', ...headers }, body: JSON.stringify(body) });
			const customers = await (await fetch('/api/v1/customers')).json();
			const customerId = customers.items.find((c: { code: string }) => c.code === code).id as string;
			const models = await (await fetch(`/api/v1/models?customer_id=${customerId}`)).json();
			const modelId = models.items.find((m: { name: string }) => m.name === model).id as string;
			const set = await (await post('/api/v1/document-numbers/sets', { customer_id: customerId }, { 'Idempotency-Key': crypto.randomUUID() })).json();
			let count = 0;
			for (const n of set.items as { id: string; status: string }[]) {
				if (n.status === 'reserved' && (await post('/api/v1/documents', { document_number_id: n.id, model_ids: [modelId] })).ok) count++;
			}
			return count;
		},
		{ code: customer.code, model: otherModel }
	);
	expect(made).toBe(3);
}

// Penutup: pemohon melihat hasil permintaannya.
async function track(page: Page): Promise<void> {
	await enter(page, people.requester);
	await mainMenu(page).getByRole('link', { name: en.requestsTitle }).click();
	await page.getByRole('link', { name: ref, exact: true }).click();
	// Sesudah terbit, semua tahap selesai dan tidak ada lagi tahap berjalan.
	const last = page.getByTestId('stage-timeline').getByRole('listitem').last();
	await expect(last).toContainText(en.stageReleased);
	await expect(last).toHaveAttribute('data-state', 'done');
	await tell(page, path, 8, `Pemohon membuka My requests: ${ref} sudah terbit, lengkap dengan catatan verifikasi dan tahap dokumennya. Jalur revisi selesai.`, page.getByTestId('stage-timeline'));
}
