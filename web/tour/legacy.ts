// Jalur "Memasukkan dokumen lama": dokumen yang sudah ditandatangani di kertas
// masuk di revisinya yang sekarang. Urutannya sama dengan jalur path-legacy di
// halaman Bantuan.
import { fileURLToPath } from 'node:url';
import { expect, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from '../e2e/account.mjs';
import { openFromMenu, openTool } from '../e2e/helpers.ts';
import { customer, legacy, legacyFlow, model, people } from './data.ts';
import {
	accept,
	chooseCustomer,
	enter,
	expectAllTold,
	fillSteps,
	onDocument,
	openHome,
	openTask,
	panel,
	pdf,
	say,
	sheet,
	tableRows,
	task,
	tell,
	typeCell
} from './stage.ts';

const path = 'path-legacy';
const importFile = fileURLToPath(new URL('../e2e/fixtures/legacy-sets-import.xlsx', import.meta.url));

type Kind = 'PFD' | 'PFMEA' | 'CP';
const prefixes: Record<Kind, string> = { PFD: 'SH', PFMEA: 'SF', CP: 'SC' };
const kinds = Object.keys(prefixes) as Kind[];
const numberOf = (kind: Kind, running: string) => `${prefixes[kind]}-${customer.code}-${running}`;
const allNumbers = (running: string) => kinds.map((kind) => numberOf(kind, running)).join(', ');
const pfmea = numberOf('PFMEA', legacy.running);

export async function legacyDocuments(page: Page): Promise<void> {
	await setMigrationMode(page, true);
	await ready(page);
	await enterSet(page);
	await correct(page);
	await importSets(page);
	await fillContent(page);
	await complete(page);
	await check(page);
	await setMigrationMode(page, false);
	expectAllTold(path);
}

async function setMigrationMode(page: Page, on: boolean): Promise<void> {
	const label = on ? 'Memasukkan dokumen lama · Sebelum mulai' : 'Memasukkan dokumen lama · Sesudah selesai';
	await enter(page, admin);
	await openFromMenu(page, 'navSettings');
	const box = page.getByLabel(en.settingsMigration, { exact: true });
	if (on) {
		await box.check();
		await page.getByLabel(en.settingsMigrationPassword, { exact: true }).fill(admin.password);
		await say(page, label, 'Admin > Settings. Mode migrasi dinyalakan admin dengan mengetik lagi password akunnya sendiri.', page.getByLabel(en.settingsMigrationPassword, { exact: true }));
	} else {
		await box.uncheck();
		await say(page, label, 'Sesudah semua customer selesai, admin mematikan mode migrasi. Mematikannya tidak butuh password, dan menu Legacy documents hilang lagi.');
	}
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
}

async function ready(page: Page): Promise<void> {
	await enter(page, people.engineer);
	await openFromMenu(page, 'navLegacy');
	await chooseCustomer(page);
	await expect(page.getByTestId('migration-ready')).toBeVisible();
	await tell(page, path, 1, 'Documents > Legacy documents. Ready to migrate? memeriksa mode migrasi, form set, model, dan proses. Yang belum siap punya tautan ke halamannya.', page.getByTestId('migration-ready'));
}

async function enterSet(page: Page): Promise<void> {
	const set = page.getByTestId('migration-set');
	const row = (kind: Kind) => set.locator('tr').filter({ has: page.getByRole('rowheader', { name: kind, exact: true }) });
	const field = (kind: Kind, label: string) => row(kind).getByLabel(label.replace('{type}', kind));
	const number = field('PFD', en.legacyNumberOf);
	await number.fill(`${numberOf('PFD', legacy.typed)}-0${legacy.revisions.PFD}`);
	await number.blur();
	await expect(number).toHaveValue(numberOf('PFD', legacy.typed));
	await tell(page, path, 2, 'Nomor diketik seperti di hardcopy, beserta revisinya. Revisinya pindah sendiri ke kolomnya, dan nomor PFMEA dan CP mengikuti.', number);
	for (const kind of kinds) {
		await field(kind, en.legacyRevisionOf).fill(legacy.revisions[kind]);
		await field(kind, en.legacyDateOf).fill(legacy.effective);
	}
	await field('PFD', en.legacyPreparedOf).fill(legacy.prepared);
	await field('PFD', en.legacyApprovedOf).fill(legacy.approved);
	await page.getByRole('checkbox', { name: model }).check();
	await tell(page, path, 2, 'Revisi, tanggal berlaku, nama di hardcopy, dan modelnya. Nama cukup diketik di baris PFD; baris lain mengikutinya.', field('PFD', en.legacyPreparedOf));
	await page.getByRole('button', { name: en.legacySetSubmit }).click();
	await onDocument(page, numberOf('PFD', legacy.typed));
	await expect(page.getByRole('status')).toHaveText(en.legacySetDone.replace('{numbers}', allNumbers(legacy.typed)));
	await tell(page, path, 2, `Set sudah masuk dan PFD-nya langsung terbuka. Ternyata nomornya salah ketik: ${legacy.typed}, padahal di hardcopy ${legacy.running}.`);
}

async function correct(page: Page): Promise<void> {
	await page.getByRole('link', { name: en.legacyBack }).click();
	const board = page.getByTestId('migration-board');
	await board.getByRole('link', { name: `${en.legacyCorrect}: ${allNumbers(legacy.typed)}` }).click();
	const form = page.getByTestId('correct-set');
	const number = form.getByLabel(en.legacyNumberOf.replace('{type}', 'PFD'));
	await number.fill(numberOf('PFD', legacy.running));
	await number.blur();
	await expect(page.getByTestId('correct-changes')).toContainText(`${numberOf('PFD', legacy.typed)} → ${numberOf('PFD', legacy.running)}`);
	await tell(page, path, 2, 'Correct this set membetulkan nomor, revisi, tanggal, nama, dan model satu set sekaligus. Yang akan berubah ditampilkan dulu sebelum disimpan.', page.getByTestId('correct-changes'));
	await form.getByRole('button', { name: en.legacyCorrectSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.legacyCorrectDone.replace('{numbers}', allNumbers(legacy.running)));
	await expect(board).toContainText(pfmea);
	await tell(page, path, 2, `Nomornya sekarang ${legacy.running}, dan nomor ${legacy.typed} bebas dipakai lagi. Pembetulan ini bisa dilakukan sampai dokumennya diverifikasi.`, board);
}

async function importSets(page: Page): Promise<void> {
	await page.getByRole('link', { name: en.legacyImportLink, exact: true }).click();
	await expect(page.getByRole('heading', { name: en.legacyImportTitle, level: 1 })).toBeVisible();
	await page.getByLabel(en.legacyImportFile).setInputFiles(importFile);
	await page.getByRole('button', { name: en.legacyImportPreview }).click();
	await expect(page.locator('tr[data-import="new"]')).toHaveCount(2);
	await expect(page.locator('tr[data-import="invalid"]')).toHaveCount(1);
	await tell(page, path, 2, 'Banyak set sekaligus: Import sets from Excel, satu baris per set. Preview memeriksa dulu tanpa menyimpan. Di berkas contoh ini satu baris salah, karena modelnya belum terdaftar.', page.locator('tr[data-import="invalid"]'));
	await page.getByRole('button', { name: en.legacyImportRun }).click();
	await expect(page.getByRole('status')).toHaveText(
		en.legacyImportDoneSummary.replace('{new}', '2').replace('{existing}', '0').replace('{invalid}', '1')
	);
	await tell(page, path, 2, 'Dua set masuk dan baris yang salah dilewati. Sesudah berkasnya dibetulkan, unggah lagi; set yang sudah masuk tidak dobel.', page.getByRole('status'));
	await page.getByRole('link', { name: en.legacyImportBack }).click();
	await chooseCustomer(page);
}

async function fillContent(page: Page): Promise<void> {
	await page.getByTestId('migration-board').getByRole('link', { name: numberOf('PFD', legacy.running), exact: true }).click();
	await onDocument(page, numberOf('PFD', legacy.running));
	await tell(page, path, 3, 'Isi PFD lebih dulu, persis seperti di hardcopy. Di papan status, dokumen yang belum terisi bertanda Empty.');
	await fillSteps(page, legacyFlow);
	await sheet(page, 'PFMEA').click();
	await onDocument(page, pfmea);
	await openTool(page, en.pfdComposeOpen);
	await page.getByRole('button', { name: en.pfdApply }).click();
	await expect(page.getByRole('status')).toHaveText(en.pfdDone.replace('{count}', String(legacyFlow.length)));
	await tell(page, path, 3, 'PFMEA dan CP boleh dirakit dari PFD, lalu disamakan dengan hardcopy. Jangan memperbaiki isi lama di sini; perbaikan menyusul lewat jalur revisi.');
}

async function complete(page: Page): Promise<void> {
	await openTool(page, en.migrationTitle);
	const baseline = panel(page, en.migrationTitle);
	await tell(page, path, 4, 'Panel Baseline berisi langkahnya berurutan. Pertama data di hardcopy; salah ketik dibetulkan dengan Change the data.', baseline.getByRole('button', { name: en.legacyDataChange }));
	await baseline.getByRole('button', { name: en.legacyDataChange }).click();
	const form = baseline.getByTestId('legacy-data-form');
	await form.getByLabel(en.migrateApprovedBy, { exact: true }).fill(legacy.approvedFull);
	await form.getByRole('button', { name: en.legacyDataSave }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyDataSaved.replace('{number}', pfmea));
	for (const [i, line] of legacy.history.entries()) {
		await baseline.getByRole('button', { name: en.historyAdd }).click();
		await baseline.getByLabel(`${en.historyRevision} ${i + 1}`).fill(line.revision);
		await baseline.getByLabel(`${en.historyDate} ${i + 1}`).fill(line.date);
		await baseline.getByLabel(`${en.historyDescription} ${i + 1}`).fill(line.description);
	}
	await baseline.getByRole('button', { name: en.historySave }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.historySaved);
	await tell(page, path, 4, 'Riwayat revisi lama disalin dari tabel di hardcopy, satu baris per revisi.', baseline.getByRole('button', { name: en.historySave }));
	await baseline.getByLabel(en.scanUpload).setInputFiles(pdf('contoh-hardcopy.pdf'));
	await baseline.getByRole('button', { name: en.scanUploadButton }).click();
	await expect(baseline.getByRole('link', { name: 'contoh-hardcopy.pdf' })).toBeVisible();
	await baseline.getByRole('button', { name: en.legacyMarkButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyMarkDone.replace('{number}', pfmea));
	await tell(page, path, 4, 'Scan hardcopy boleh disimpan, tetapi tidak wajib. Ready for check memberi tahu pemeriksa lewat Home dan email.', baseline.getByRole('link', { name: 'contoh-hardcopy.pdf' }));
}

async function check(page: Page): Promise<void> {
	const baseline = panel(page, en.migrationTitle);
	const readyTask = `${pfmea} rev 0${legacy.revisions.PFMEA}`;

	await enter(page, people.control);
	await openHome(page);
	await tell(page, path, 5, 'Orang lain yang memeriksa. Tugasnya tampil di Waiting for you.', task(page, readyTask));
	await openTask(page, readyTask);
	await openTool(page, en.migrationTitle);
	await baseline.getByLabel(en.legacyReturnNote, { exact: true }).fill(legacy.note);
	await tell(page, path, 5, 'Bila ada yang berbeda dari hardcopy, tulis bedanya dan tekan Return with a note.', baseline.getByLabel(en.legacyReturnNote, { exact: true }));
	await baseline.getByRole('button', { name: en.legacyReturnButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyReturnDone.replace('{number}', pfmea));

	await enter(page, people.engineer);
	await openHome(page);
	await tell(page, path, 5, 'Dokumennya kembali ke penyusun beserta catatannya. Ia membetulkan isinya, lalu menandai siap diperiksa lagi.', task(page, readyTask));
	await openTask(page, readyTask);
	await onDocument(page, pfmea);
	await typeCell(page, tableRows(page).first(), 'prevention_control', 'Contoh: cocokkan label dengan daftar part');
	await openTool(page, en.migrationTitle);
	await baseline.getByRole('button', { name: en.legacyMarkButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyMarkDone.replace('{number}', pfmea));

	await enter(page, people.control);
	await openHome(page);
	await openTask(page, readyTask);
	await openTool(page, en.migrationTitle);
	await baseline.getByLabel(en.migrationEffort, { exact: true }).fill('25');
	await tell(page, path, 5, 'Sekarang sama dengan hardcopy. Isi menit kerjanya bila perlu, lalu Verify against the hard copy.', baseline.getByLabel(en.migrationEffort, { exact: true }));
	accept(page);
	await baseline.getByRole('button', { name: en.migrationVerify }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.migrationVerified.replace('{number}', pfmea));
	await openFromMenu(page, 'navLegacy');
	await chooseCustomer(page);
	const done = page.getByTestId('migration-board').getByRole('row', { name: new RegExp(`^${pfmea} `) });
	await expect(done).toContainText(en.documentStatusReleasedMigrated);
	await tell(page, path, 5, `${pfmea} berstatus Released (migrated) di revisi 0${legacy.revisions.PFMEA}. PFD dan CP diperiksa dengan cara yang sama.`, done);
}
