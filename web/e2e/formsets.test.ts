// Test E2E form set langkah D (D-133, D-139): PPAP Engineer menyusun form set
// dan tabel AP (E-11, D-209), penyetuju form (V-3) menerbitkannya, dan PPAP
// Engineer memilih form set untuk setiap customer. Aturan "penyetuju bukan penyusun" dibuktikan test Go
// TestSeparationOfDuties.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { createWorkAccount, ensureProjectGroup, fitsPhone, logIn, logInAsMaster, logInFirstTime, logOut, openFromMenu } from './helpers.ts';

// acceptNextDialog menyetujui kotak konfirmasi berikutnya.
function acceptNextDialog(page: Page): void {
	page.once('dialog', (dialog) => dialog.accept());
}

// publishFormat menerbitkan versi terakhir satu format template lewat API,
// sebagai akun yang sedang login.
async function publishFormat(page: Page, name: string): Promise<void> {
	const status = await page.evaluate(async (name) => {
		const list = await (await fetch('/api/v1/format-templates')).json();
		const ft = list.items.find((x: { name: string }) => x.name === name);
		const last = ft.versions[ft.versions.length - 1];
		if (last.status === 'published') {
			return 200;
		}
		return (await fetch(`/api/v1/format-template-versions/${last.id}/publish`, { method: 'POST' })).status;
	}, name);
	expect(status, name).toBe(200);
}

test('PPAP Engineer menyusun, penyetuju form menerbitkan, lalu form set dipilih per customer', async ({ page }) => {
	// Admin membuat akun penyetuju; master data dan form set diurus PPAP Engineer (D-209).
	await logIn(page);
	const temporary = await createWorkAccount(page, 'PPAP Supervisor E2E', 'ppap.supervisor.e2e', ['ppap_engineer_supervisor']);
	await logOut(page);
	await logInAsMaster(page);
	await ensureProjectGroup(page, 'GR1');
	await page.evaluate(async () => {
		const groups = await (await fetch('/api/v1/project-groups')).json();
		const group = groups.items.find((g: { code: string }) => g.code === 'GR1');
		await fetch('/api/v1/customers', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ code: 'FS', name: 'Customer FS', project_group_id: group.id })
		});
	});

	// Ketiga format set AIAG 4th diterbitkan PPAP Engineer dulu; form set baru bisa
	// terbit setelah isinya tidak bisa berubah lagi.
	for (const name of ['PFD v1', 'PFMEA v1', 'Control Plan v1']) {
		await publishFormat(page, name);
	}

	await openFromMenu(page, en.navGroupTemplates, en.navFormSets);
	await expect(page.getByRole('heading', { name: en.formSetsTitle, level: 1 })).toBeVisible();
	const oldSet = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG 4th set/ }) });
	await expect(oldSet.getByRole('heading', { name: /^AIAG 4th set/ })).toContainText(en.formSetDefault);
	// PPAP Engineer menyusun, tetapi tidak menerbitkan form set (V-3).
	await expect(oldSet.getByRole('button', { name: en.versionPublish.replace('{version}', '1') })).toHaveCount(0);
	await expect(oldSet.getByRole('button', { name: en.formSetSaveSheets })).toBeVisible();

	// D-228: set AIAG-VDA tampil sejak awal (dulu tersembunyi, D-218). Set
	// bawaan tidak punya tombol sembunyikan. Set tersembunyi tidak bisa dipilih
	// customer, jadi set AIAG-VDA disembunyikan lalu ditampilkan lagi.
	const customerChoice = page.getByLabel(en.formSetCustomerChoose.replace('{code}', 'FS'));
	await expect(customerChoice.locator('option', { hasText: 'AIAG-VDA set' })).toHaveCount(1);
	await expect(oldSet.getByRole('button', { name: en.formSetHideFor.replace('{name}', 'AIAG 4th set') })).toHaveCount(0);
	const vdaSection = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG-VDA set/ }) });
	await vdaSection.getByRole('button', { name: en.formSetHideFor.replace('{name}', 'AIAG-VDA set') }).click();
	await expect(page.getByRole('status')).toHaveText(en.formSetHidden.replace('{name}', 'AIAG-VDA set'));
	await expect(customerChoice.locator('option', { hasText: 'AIAG-VDA set' })).toHaveCount(0);
	await page.getByRole('checkbox', { name: en.showHidden }).check();
	const hiddenSet = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG-VDA set/ }) });
	await expect(hiddenSet.getByRole('heading')).toContainText(en.hiddenMark);
	await hiddenSet.getByRole('button', { name: en.formSetShowFor.replace('{name}', 'AIAG-VDA set') }).click();
	await expect(page.getByRole('status')).toHaveText(en.formSetShown.replace('{name}', 'AIAG-VDA set'));

	// Form set customer: FS memakai AIAG-VDA set.
	await page.getByLabel(en.formSetCustomerChoose.replace('{code}', 'FS')).selectOption({ label: 'AIAG-VDA set' });
	await expect(page.getByRole('status')).toHaveText(en.formSetCustomerSaved.replace('{code}', 'FS'));
	await expect(page.getByLabel(en.formSetCustomerChoose.replace('{code}', 'FS'))).toHaveValue(/.+/);

	// Penyetuju form login dan menerbitkan set AIAG 4th.
	await logOut(page);
	await logInFirstTime(page, 'ppap.supervisor.e2e', temporary, 'tanda tangan basah tetap di kertas');
	await openFromMenu(page, en.navGroupTemplates, en.navFormSets);
	const approverView = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG 4th set/ }) });
	// Tunggu bagiannya termuat dulu. Pemeriksaan lama "tanpa Save sheets" hanya
	// lulus bila berjalan sebelum halaman selesai dimuat: sejak D-199 dan D-209
	// PPAP Engineer Supervisor juga memegang E-11, jadi ia juga bisa menyusun sheet.
	await expect(approverView.getByRole('heading', { name: /^AIAG 4th set/ })).toBeVisible();
	await expect(approverView.getByRole('button', { name: en.formSetSaveSheets })).toBeVisible();
	acceptNextDialog(page);
	await approverView.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.formSetPublished.replace('{version}', '1').replace('{name}', 'AIAG 4th set'));
	await expect(approverView.getByRole('row', { name: new RegExp(`^${en.formSetSheetPfmea} PFMEA v1`) })).toContainText(
		en.versionStatusPublished
	);
	// Penyetuju form hanya melihat pilihan customer.
	await expect(page.getByRole('row', { name: /^FS · Customer FS/ })).toContainText('AIAG-VDA set');

	// Set AIAG-VDA belum bisa terbit: format di dalamnya masih draft.
	const vdaSet = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG-VDA set/ }) });
	acceptNextDialog(page);
	await vdaSet.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('alert').first()).toHaveText(en.formSetSheetsNotPublished);

	// E-158 opsi a (D-237): menu migrasi merinci apa yang belum terbit untuk
	// customer FS, yaitu dua format draft dan form set-nya, beserta penyetujunya.
	await page.goto('/migration');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'FS · Customer FS' });
	await expect(page).toHaveURL(/\/migration\?customer=/);
	const formSetStep = page.getByTestId('migration-ready').locator(':scope > li').nth(1);
	await expect(formSetStep).toHaveAttribute('data-state', 'open');
	const gap = page.getByTestId('form-set-gap').getByRole('listitem');
	await expect(gap).toHaveCount(4);
	await expect(gap.nth(0)).toHaveText(en.legacyGapPublished.replace('{name}', 'PFD v1').replace('{version}', '1'));
	await expect(gap.nth(1)).toHaveText(en.legacyGapDraft.replace('{name}', 'PFMEA v2').replace('{version}', '1'));
	await expect(gap.nth(2)).toHaveText(en.legacyGapDraft.replace('{name}', 'Control Plan v2').replace('{version}', '1'));
	await expect(gap.nth(3)).toContainText(en.legacyGapSet.replace('{right}', en.permV3));
	await expect(gap.nth(3)).toContainText('PPAP Supervisor E2E');
	await fitsPhone(page);
	// Tautannya langsung membuka versi draft itu, dan form set-nya (D-238).
	await gap.nth(1).getByRole('link').click();
	await expect(page).toHaveURL(/\/format-templates\?version=/);
	await expect(page.getByLabel(en.formatChoose).locator('option:checked')).toHaveText(/^PFMEA v2/);
	await page.goBack();
	await gap.nth(3).getByRole('link').click();
	await expect(page.getByRole('heading', { name: /^AIAG-VDA set/ })).toBeInViewport();
});

test('PPAP Engineer mengubah tabel AP, dan hanya penyetuju form yang menerbitkannya', async ({ page }) => {
	await logIn(page);
	const temporary = await createWorkAccount(page, 'Penyetuju AP E2E', 'penyetuju.ap.e2e', ['ppap_engineer_supervisor']);
	await logOut(page);
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	await page.getByRole('link', { name: en.formatCreateTitle, exact: true }).click();
	await page.getByLabel(en.formatName, { exact: true }).fill('PFMEA AP ubah');
	await page.getByLabel(en.formatDocumentType, { exact: true }).selectOption({ index: 2 });
	await page.getByLabel(en.formatRiskMethod, { exact: true }).selectOption({ label: en.formatRiskAp });
	await page.getByRole('button', { name: en.formatCreate }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatCreated.replace('{name}', 'PFMEA AP ubah'));

	// Kotak S 9–10, O 1, D 7–10 dari L menjadi H: klik dua kali (L → H).
	await page.getByRole('button', { name: en.apEdit }).click();
	const cell = page.getByRole('button', { name: en.apCellLabel.replace('{s}', '9–10').replace('{o}', '1').replace('{d}', '7–10').replace('{ap}', 'L') });
	await cell.click();
	await expect(page.getByRole('button', { name: en.apCellLabel.replace('{s}', '9–10').replace('{o}', '1').replace('{d}', '7–10').replace('{ap}', 'H') })).toBeVisible();
	await page.getByRole('button', { name: en.apSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.apSaved);
	await expect(page.getByRole('row', { name: /^9–10 1 H L L L$/ })).toBeVisible();
	// PPAP Engineer tanpa V-3 tidak mendapat tombol terbitkan untuk versi bermetode AP.
	await expect(page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') })).toHaveCount(0);

	await logOut(page);
	await logInFirstTime(page, 'penyetuju.ap.e2e', temporary, 'tabel AP diperiksa orang kedua');
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	const choose = page.getByLabel(en.formatChoose);
	const value = await choose.locator('option', { hasText: 'PFMEA AP ubah' }).getAttribute('value');
	await choose.selectOption(value ?? '');
	// Aturan bawaan (D-139): semua penyetuju form harus setuju. Penyetuju dari
	// test sebelumnya (PPAP Supervisor E2E) masih ditunggu.
	acceptNextDialog(page);
	await page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.approvalRecorded);
	await expect(page.getByText(en.approvalsPending)).toBeVisible();
	await expect(page.locator('.approvals')).toContainText('PPAP Supervisor E2E');
	// Supervisor juga memegang E-11 sejak D-209, jadi boleh mengubah tabel AP.
	// Pemisahan tugas dijaga saat terbit: yang terakhir mengubah tidak menerbitkan (D-139).
	await expect(page.getByRole('button', { name: en.apEdit })).toBeVisible();

	// Penyetuju kedua menyetujui: sekarang versi itu terbit.
	await logOut(page);
	await page.getByLabel(en.loginName).fill('ppap.supervisor.e2e');
	await page.getByLabel(en.loginPassword).fill('tanda tangan basah tetap di kertas');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	const again = page.getByLabel(en.formatChoose);
	await again.selectOption((await again.locator('option', { hasText: 'PFMEA AP ubah' }).getAttribute('value')) ?? '');
	acceptNextDialog(page);
	await page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.versionPublished.replace('{version}', '1'));
	await expect(page.getByText(en.approvalsPending)).toHaveCount(0);
});

test('Tahap C (D-238): form set baru dibuat di halaman sendiri, dan setiap sheet menaut ke formatnya', async ({ page }) => {
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormSets);
	await page.getByRole('link', { name: en.formSetCreateTitle, exact: true }).click();
	await expect(page.getByRole('heading', { name: en.formSetCreateTitle, level: 1 })).toBeVisible();
	await fitsPhone(page);
	// Pesan masalah tampil di formulir ini.
	await page.getByRole('button', { name: en.formSetCreate }).click();
	await expect(page.getByText(en.formSetNameRequired)).toBeVisible();

	await page.getByLabel(en.formSetName, { exact: true }).fill('Set uji E2E');
	for (const [sheet, name] of [[en.formSetSheetPfd, 'PFD v1'], [en.formSetSheetPfmea, 'PFMEA v1'], [en.formSetSheetCp, 'Control Plan v1']]) {
		const choice = page.getByLabel(sheet, { exact: true });
		await choice.selectOption((await choice.locator('option', { hasText: name }).first().getAttribute('value')) ?? '');
	}
	await page.getByRole('button', { name: en.formSetCreate }).click();
	await expect(page).toHaveURL(/\/form-sets#set-/);
	await expect(page.getByRole('status')).toHaveText(en.formSetCreated.replace('{name}', 'Set uji E2E'));
	const section = page.locator('section').filter({ has: page.getByRole('heading', { name: 'Set uji E2E' }) });
	await expect(section.getByRole('heading')).toBeInViewport();

	await section.getByRole('link', { name: en.formSetOpenSheet.replace('{name}', 'Control Plan v1') }).click();
	await expect(page.getByLabel(en.formatChoose).locator('option:checked')).toHaveText(/^Control Plan v1/);
	await expect(page.getByText(en.formatIntroCp)).toBeVisible();
});

test('admin melihat dan mengubah aturan persetujuan form di Settings', async ({ page }) => {
	await logIn(page);
	await openFromMenu(page, en.navGroupAdmin, en.navSettings);
	const all = page.getByLabel(en.settingsFormApprovalAll);
	await expect(all).toBeChecked();
	await page.getByLabel(en.settingsFormApprovalAny).check();
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
	await page.reload();
	await expect(page.getByLabel(en.settingsFormApprovalAny)).toBeChecked();
	// Kembalikan ke bawaan, supaya test lain tidak terpengaruh.
	await all.check();
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
});
