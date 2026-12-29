// Test E2E I6 (D-256): PPAP Engineer mengimpor set dokumen lama dari berkas
// Excel. Preview melaporkan setiap baris tanpa menyimpan, Import memasukkan
// set yang benar, baris yang salah dilaporkan, dan berkas yang sama diunggah
// lagi dilewati. Customer CH dan model C-1 dari m5-changes.test.ts; nomor dan
// nama di fixture karangan.
import { expect, test, type Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from './account.mjs';
import { logIn, logInAsMaster, logOut, openFromMenu, openImport } from './helpers.ts';

const fixture = fileURLToPath(new URL('./fixtures/legacy-sets-import.xlsx', import.meta.url));

function summary(text: string, counts: { new: number; existing: number; invalid: number }): string {
	return text.replace('{new}', String(counts.new)).replace('{existing}', String(counts.existing)).replace('{invalid}', String(counts.invalid));
}

// setMigrationMode menyalakan atau mematikan Migration mode lewat akun admin (D-255).
async function setMigrationMode(page: Page, on: boolean) {
	await logOut(page);
	await logIn(page);
	await openFromMenu(page, 'navSettings');
	const box = page.getByLabel(en.settingsMigration, { exact: true });
	if (on) await box.check();
	else await box.uncheck();
	if (on) await page.getByLabel(en.settingsMigrationPassword, { exact: true }).fill(admin.password);
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
	await logOut(page);
	await logInAsMaster(page);
}

// openSetImport membuka halaman import lewat tombol di halaman Dokumen lama.
// Menu Dokumen lama hanya tampil selama Migration mode menyala (K-10), jadi
// saat mode mati halamannya dibuka langsung.
async function openSetImport(page: Page, modeOn: boolean) {
	if (modeOn) {
		await openImport(page, 'navLegacy', 'legacyImportLink');
	} else {
		await page.goto('/migration/import');
	}
	await expect(page.getByRole('heading', { name: en.legacyImportTitle, level: 1 })).toBeVisible();
}

test('I6: set dokumen lama dari Excel, dan berkas yang sama aman diunggah lagi', async ({ page }) => {
	await logInAsMaster(page);
	await page.goto('/migration/import');
	const wasOff = await page.locator('[data-migration="off"]').isVisible();

	// Template bisa diunduh.
	const download = page.waitForEvent('download');
	await page.getByRole('link', { name: en.legacyImportTemplate }).click();
	expect((await download).suggestedFilename()).toBe('legacy-sets-import-template.xlsx');

	const status = page.getByRole('status');
	if (wasOff) {
		// Mode mati: Preview tetap bisa, tombol Import nonaktif.
		await page.getByLabel(en.legacyImportFile).setInputFiles(fixture);
		await page.getByRole('button', { name: en.legacyImportPreview }).click();
		await expect(status).toHaveText(summary(en.legacyImportPreviewSummary, { new: 2, existing: 0, invalid: 1 }));
		await expect(page.getByRole('button', { name: en.legacyImportRun })).toBeDisabled();
		await setMigrationMode(page, true);
	}

	await openSetImport(page, true);
	await page.getByLabel(en.legacyImportFile).setInputFiles(fixture);
	await page.getByRole('button', { name: en.legacyImportPreview }).click();
	await expect(status).toHaveText(summary(en.legacyImportPreviewSummary, { new: 2, existing: 0, invalid: 1 }));
	await expect(page.locator('tr[data-import="new"]').first()).toContainText('SH-CH-080, SF-CH-080, SC-CH-080');
	await expect(page.locator('tr[data-import="invalid"]')).toContainText('Models: C-99 is not a model of CH.');

	await page.getByRole('button', { name: en.legacyImportRun }).click();
	await expect(status).toHaveText(summary(en.legacyImportDoneSummary, { new: 2, existing: 0, invalid: 1 }));
	await expect(page.locator('tr[data-import="new"]')).toHaveCount(2);
	await expect(page.locator('tr[data-import="new"]').first()).toContainText(en.legacyImportStatusEntered);

	// Berkas yang sama diunggah lagi: set yang sudah masuk dilewati.
	await page.getByRole('button', { name: en.legacyImportPreview }).click();
	await expect(status).toHaveText(summary(en.legacyImportPreviewSummary, { new: 0, existing: 2, invalid: 1 }));
	await expect(page.locator('tr[data-import="existing"]').first()).toContainText(en.legacyImportStatusExisting);

	// Papan Dokumen lama: setiap dokumen masuk di revisi dari nomornya.
	await page.getByRole('link', { name: en.legacyImportBack }).click();
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	for (const [number, revision] of [['SH-CH-080', '2'], ['SF-CH-080', '3'], ['SC-CH-080', '5'], ['SH-CH-081', '1']]) {
		const row = page.getByRole('row').filter({ has: page.getByRole('link', { name: number, exact: true }) });
		await expect(row.getByRole('cell').nth(2)).toHaveText(revision);
	}

	// Kembalikan Migration mode seperti semula, supaya test lain tidak terpengaruh.
	if (wasOff) {
		await setMigrationMode(page, false);
	}
});
