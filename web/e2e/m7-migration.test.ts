// Test E2E Tahap 7: mode migrasi, dokumen lama di revisi -04, riwayat teks,
// pemeriksaan hardcopy (Tahap D: Ready for check, Return dengan catatan,
// verifikasi oleh pemegang V-4), dan dasbor.
// Berjalan sesudah m5-changes.test.ts: customer CH dan model C-1 sudah ada.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from './account.mjs';
import { createWorkAccount, fitsPhone, logIn, logInFirstTime, logOut, openFromMenu, openTool, tool, wrongShapes } from './helpers.ts';

// logInAs masuk lagi dengan akun kerja yang passwordnya sudah diganti.
async function logInAs(page: Page, login: string, password: string) {
	await page.goto('/login');
	await page.getByLabel(en.loginName, { exact: true }).fill(login);
	await page.getByLabel(en.loginPassword, { exact: true }).fill(password);
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
}

test('M7: dokumen lama masuk di revisi 4, diverifikasi orang lain, dan tampil di dasbor', async ({ page }) => {
	// Test ini mengikuti satu dokumen lama lewat enam kali login (Tahap D1), jadi batas waktunya dilonggarkan.
	test.slow();
	// Admin menyalakan mode migrasi dan membuat dua petugas migrasi.
	await logIn(page);
	await openFromMenu(page, 'navSettings');
	await page.getByLabel(en.settingsMigration, { exact: true }).check();
	// Menyalakan mode migrasi butuh password admin, diketik lagi (D-255).
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('alert')).toHaveText(en.passwordConfirmRequired);
	const password = page.getByLabel(en.settingsMigrationPassword, { exact: true });
	await password.fill('bukan password admin');
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('alert')).toHaveText(en.passwordIncorrect);
	await password.fill(admin.password);
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
	await expect(password).toHaveCount(0);
	const first = await createWorkAccount(page, 'Petugas migrasi satu', 'migrasi1.e2e', ['ppap_engineer']);
	const second = await createWorkAccount(page, 'Petugas migrasi dua', 'migrasi2.e2e', ['ppap_engineer']);
	// Project Leader ikut memeriksa dokumen lama (V-4, D-230, D-231). Cakupan
	// semua customer (D-206), supaya pemegang jabatan GR1 dari test lain tidak
	// diubah; cakupan per Project Group diuji di test Go.
	const leader = await createWorkAccount(page, 'Project Leader migrasi', 'leader.migrasi.e2e', ['project_leader']);
	await logOut(page);

	// Petugas pertama membuka menu Legacy documents (D-215) dan memasukkan CP lama di revisi 4.
	await logInFirstTime(page, 'migrasi1.e2e', first, 'dokumen lama masuk apa adanya');
	await openFromMenu(page, 'navLegacy');
	await expect(page.getByRole('heading', { name: en.legacyTitle, level: 1 })).toBeVisible();
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	// Lima langkah prasyarat berurutan (Tahap D2); nomor lama opsional.
	const steps = page.getByTestId('migration-ready').locator(':scope > li');
	await expect(steps.locator('strong')).toHaveText([en.settingsMigration, en.documentFormSet, en.documentModels, en.navProcesses, en.legacyNumbersStep]);
	for (const at of [0, 1, 2]) {
		await expect(steps.nth(at)).toHaveAttribute('data-state', 'done');
	}
	await expect(steps.first()).toContainText(en.legacyReadyModeOn);
	const set = page.getByTestId('migration-set');
	const row = (type: string) => set.locator('tr').filter({ has: page.getByRole('rowheader', { name: type, exact: true }) });

	// Bukan satu set: hanya CP. Revisi kosong ditolak per kolom.
	await page.getByRole('checkbox', { name: en.legacyOneSet }).uncheck();
	await row('CP').getByLabel(en.legacyNumberOf.replace('{type}', 'CP')).fill('SC-CH-050');
	await page.getByRole('checkbox', { name: 'C-1' }).check();
	await page.getByRole('button', { name: en.legacySetSubmit }).click();
	await expect(row('CP').locator('.error').first()).toBeVisible();
	await row('CP').getByLabel(en.legacyRevisionOf.replace('{type}', 'CP')).fill('4');
	await row('CP').getByLabel(en.legacyDateOf.replace('{type}', 'CP')).fill('2025-03-10');
	await row('CP').getByLabel(en.legacyPreparedOf.replace('{type}', 'CP')).fill('Budi Santoso');
	await row('CP').getByLabel(en.legacyApprovedOf.replace('{type}', 'CP')).fill('Siti Aminah, Agus Wijaya');
	await page.getByRole('button', { name: en.legacySetSubmit }).click();
	// Set tanpa PFD membuka dokumen pertamanya, dan pesannya ikut terbawa (Tahap D2).
	await expect(page.getByRole('heading', { name: 'SC-CH-050', level: 1 })).toBeVisible();
	await expect(page.getByRole('status')).toHaveText(en.legacySetDone.replace('{numbers}', 'SC-CH-050'));

	// Kembali ke menu migrasi: customer yang sama sudah terpilih.
	await page.getByRole('link', { name: en.legacyBack }).click();
	await expect(page.getByLabel(en.documentCustomer, { exact: true }).locator('option:checked')).toHaveText('CH · Customer CH');
	const board = page.getByTestId('migration-board');
	await expect(board.getByRole('row', { name: /SC-CH-050/ })).toContainText(en.legacyStateEmpty);

	// Satu set (bawaan): nomor PFD dengan revisinya; PFMEA dan CP mengikuti nomor berjalan 060.
	await page.getByRole('checkbox', { name: 'C-1' }).check();
	const pfdNumber = row('PFD').getByLabel(en.legacyNumberOf.replace('{type}', 'PFD'));
	await pfdNumber.fill('SH-CH-060-02');
	await pfdNumber.blur();
	await expect(pfdNumber).toHaveValue('SH-CH-060');
	await expect(row('PFD').getByLabel(en.legacyRevisionOf.replace('{type}', 'PFD'))).toHaveValue('2');
	await expect(row('CP').getByLabel(en.legacyNumberOf.replace('{type}', 'CP'))).toHaveAttribute('placeholder', 'SC-CH-060');
	for (const [type, revision] of [['PFD', '2'], ['PFMEA', '3'], ['CP', '4']]) {
		await row(type).getByLabel(en.legacyRevisionOf.replace('{type}', type)).fill(revision);
		await row(type).getByLabel(en.legacyDateOf.replace('{type}', type)).fill('2025-10-23');
	}
	await row('PFD').getByLabel(en.legacyPreparedOf.replace('{type}', 'PFD')).fill('Budi Santoso');
	await row('PFD').getByLabel(en.legacyApprovedOf.replace('{type}', 'PFD')).fill('Siti Aminah');
	await page.getByRole('button', { name: en.legacySetSubmit }).click();
	// PFD langsung terbuka sesudah satu set masuk (Tahap D2).
	await expect(page.getByRole('heading', { name: 'SH-CH-060', level: 1 })).toBeVisible();
	await expect(page.getByRole('status')).toHaveText(en.legacySetDone.replace('{numbers}', 'SH-CH-060, SF-CH-060, SC-CH-060'));
	await expect(page.getByText(en.nextFillPfd, { exact: true })).toBeVisible();

	// Panel baseline berisi lima langkah berurutan. Scan hardcopy diunggah di
	// sini (opsional), bukan lagi di Revisions.
	await openTool(page, en.migrationTitle);
	const panel = page.getByTestId('legacy-steps');
	await expect(panel.locator(':scope > li > h3:first-of-type')).toHaveText([en.legacyDataTitle, en.historyTitle, en.sheetPreviewTitle, en.legacyScanTitle, en.legacyMarkTitle]);
	await panel.getByRole('button', { name: en.previewOpen }).click();
	await expect(page.locator('#preview-h')).toBeVisible();
	await panel.getByLabel(en.scanUpload).setInputFiles({ name: 'hardcopy.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 hardcopy') });
	await panel.getByRole('button', { name: en.scanUploadButton }).click();
	await expect(panel.getByRole('link', { name: 'hardcopy.pdf' })).toBeVisible();
	await openTool(page, en.revisions);
	const history = page.locator('section', { has: page.getByRole('heading', { name: en.revisions, exact: true }) });
	await expect(history.getByLabel(en.scanUpload)).toHaveCount(0);
	// Nama scan ada di bawah judul kolomnya sendiri (K-13).
	const titles = await history.getByRole('columnheader').allTextContents();
	await expect(history.getByRole('row').nth(1).getByRole('cell').nth(titles.indexOf(en.scanTitle))).toHaveText('hardcopy.pdf');

	await page.getByRole('link', { name: en.legacyBack }).click();
	await expect(board.getByRole('row')).toHaveCount(5);
	const number = { number: 'SC-CH-050' };

	// Halaman dokumen: riwayat teks, pembanding Excel, dan scan hardcopy.
	await page.getByRole('link', { name: number.number, exact: true }).click();
	await openTool(page, en.migrationTitle);
	const baseline = page.locator('section', { has: page.getByRole('heading', { name: en.migrationTitle, exact: true }) });
	await expect(baseline).toContainText('Budi Santoso');
	// Approver yang terlewat saat set dimasukkan ditambahkan sebelum diverifikasi (D-254).
	await baseline.getByRole('button', { name: en.legacyDataChange }).click();
	const dataForm = baseline.getByTestId('legacy-data-form');
	await expect(dataForm.getByLabel(en.migrateRevision, { exact: true })).toHaveValue('4');
	await dataForm.getByLabel(en.migrateApprovedBy, { exact: true }).fill('Siti Aminah, Agus Wijaya, Rina Kartika');
	await dataForm.getByRole('button', { name: en.legacyDataSave }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyDataSaved.replace('{number}', 'SC-CH-050'));
	await expect(dataForm).toHaveCount(0);
	await expect(baseline.locator('dl.facts')).toContainText('Siti Aminah, Agus Wijaya, Rina Kartika');
	await baseline.getByRole('button', { name: en.historyAdd }).click();
	await baseline.getByLabel(`${en.historyRevision} 1`).fill('-00');
	await baseline.getByLabel(`${en.historyDate} 1`).fill('2023-01-05');
	await baseline.getByLabel(`${en.historyDescription} 1`).fill('Initial release');
	await baseline.getByRole('button', { name: en.historySave }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.historySaved);

	// Dokumen lama kosong: langkah berikutnya mengisi, bukan verifikasi (K-1).
	// Draft ini terbit lewat verifikasi, jadi tidak ada tombol tanda tangan
	// (K-2) dan tidak ada cetak untuk tanda tangan (K-3).
	await expect(page.getByText(en.nextCompose, { exact: true })).toBeVisible();
	await expect(tool(page, en.sigTitle)).toHaveCount(0);
	await openTool(page, en.printTitle);
	await expect(page.getByLabel(en.printPurpose, { exact: true }).locator('option')).toHaveText([en.printPurpose_draft]);

	// Isi diketik seperti hardcopy. Dokumen tanpa baris tidak bisa diverifikasi (D-229).
	await tool(page, en.documentRowAdd).click();
	await expect(page.locator('.workbook .tabulator-row')).toHaveCount(1);
	await expect(page.getByText(en.nextMarkReady, { exact: true })).toBeVisible();

	await openTool(page, en.excelCompareTitle);
	const compare = page.locator('section', { has: page.getByRole('heading', { name: en.excelCompareTitle }) });
	await compare.getByLabel(en.excelCompareFile).setInputFiles({ name: 'old.xlsx', mimeType: 'application/octet-stream', buffer: Buffer.from('bukan excel') });
	await compare.getByRole('button', { name: en.excelCompareButton }).click();
	await expect(compare.getByRole('alert')).toBeVisible();

	// Scan hardcopy tidak diunggah: untuk baseline migrasi scan opsional (D-186).
	await openTool(page, en.revisions);
	const revisions = page.locator('section', { has: page.getByRole('heading', { name: en.revisions, exact: true }) });
	// Baseline tidak punya tombol rilis biasa.
	await expect(revisions.getByRole('button', { name: en.revisionRelease.replace('{revision}', '4') })).toHaveCount(0);

	// D-232: petugas menandai Ready for check. Penandanya tidak memeriksa
	// sendiri, jadi Verify dan Return tidak tampil untuknya.
	await openTool(page, en.migrationTitle);
	await expect(baseline.getByRole('button', { name: en.migrationVerify })).toHaveCount(0);
	await baseline.getByRole('button', { name: en.legacyMarkButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyMarkDone.replace('{number}', number.number));
	await expect(page.getByText(en.nextWaitingCheck, { exact: true })).toBeVisible();
	await expect(baseline.getByRole('button', { name: en.migrationVerify })).toHaveCount(0);
	await expect(baseline.getByTestId('legacy-checks')).toContainText(en.legacyCheckReady.replace('{name}', 'Petugas migrasi satu'));
	await logOut(page);

	// D-233: Project Leader mendapat tugas di Waiting for you, mencocokkan
	// dengan hardcopy, lalu mengembalikan dengan catatan (catatan wajib).
	const note = 'Baris 2 di hardcopy belum diketik.';
	await logInFirstTime(page, 'leader.migrasi.e2e', leader, 'pemeriksa dokumen lama');
	await page.goto('/');
	const verifyTask = page.locator('.tasks li', { hasText: `${number.number} rev 04` });
	await expect(verifyTask).toContainText(en.homeTaskLegacyVerify.replace('{detail}', 'CH · Petugas migrasi satu'));
	await verifyTask.getByRole('link', { name: en.homeOpen }).click();
	await expect(page.getByText(en.nextCheckLegacy, { exact: true })).toBeVisible();
	await openTool(page, en.migrationTitle);
	await baseline.getByRole('button', { name: en.legacyReturnButton }).click();
	await expect(baseline.getByRole('alert')).toHaveText(en.legacyReturnNoteRequired);
	await baseline.getByLabel(en.legacyReturnNote, { exact: true }).fill(note);
	await baseline.getByRole('button', { name: en.legacyReturnButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyReturnDone.replace('{number}', number.number));
	await expect(baseline.getByRole('button', { name: en.migrationVerify })).toHaveCount(0);
	await logOut(page);

	// Petugas pertama menerima dokumennya kembali, membaca catatan, memperbaiki,
	// lalu menandai lagi. Papan status menulis Returned beserta catatannya.
	await logInAs(page, 'migrasi1.e2e', 'dokumen lama masuk apa adanya');
	await page.goto('/');
	const returnedTask = page.locator('.tasks li', { hasText: `${number.number} rev 04` });
	await expect(returnedTask).toContainText(en.homeTaskLegacyReturned.replace('{note}', note));
	await openFromMenu(page, 'navLegacy');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	await expect(board.getByRole('row', { name: /SC-CH-050/ })).toContainText(en.legacyStateReturned);
	await expect(board.getByRole('row', { name: /SC-CH-050/ })).toContainText(note);
	await page.goto('/');
	await returnedTask.getByRole('link', { name: en.homeOpen }).click();
	await expect(page.getByText(en.nextFixReturned, { exact: true })).toBeVisible();
	await tool(page, en.documentRowAdd).click();
	await expect(page.locator('.workbook .tabulator-row')).toHaveCount(2);
	await openTool(page, en.migrationTitle);
	await expect(baseline.getByTestId('legacy-checks')).toContainText(note);
	await baseline.getByRole('button', { name: en.legacyMarkButton }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.legacyMarkDone.replace('{number}', number.number));
	await logOut(page);

	// Project Leader memverifikasi dan mencatat menit usahanya (D-231).
	await logInAs(page, 'leader.migrasi.e2e', 'pemeriksa dokumen lama');
	await page.goto('/');
	await verifyTask.getByRole('link', { name: en.homeOpen }).click();
	await openTool(page, en.migrationTitle);
	await baseline.getByLabel(en.migrationEffort, { exact: true }).fill('30');
	page.once('dialog', (dialog) => dialog.accept());
	await baseline.getByRole('button', { name: en.migrationVerify }).click();
	await expect(baseline.getByRole('status')).toHaveText(en.migrationVerified.replace('{number}', number.number));
	await expect(page.locator('.wb-sub .badge[data-status]')).toHaveText(en.documentStatusReleasedMigrated);
	await expect(baseline).toContainText('-00');
	await expect(baseline.getByTestId('legacy-checks')).toContainText(en.legacyCheckVerified.replace('{name}', 'Project Leader migrasi'));
	await logOut(page);
	await logInFirstTime(page, 'migrasi2.e2e', second, 'hardcopy selalu jadi acuan');

	// PFD lama yang belum diisi tidak bisa ditandai siap, jadi juga tidak bisa
	// diverifikasi (D-229, E-151); server menolaknya juga.
	await openFromMenu(page, 'navLegacy');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	await expect(board.getByRole('row', { name: /SC-CH-050/ })).toContainText(en.documentStatusReleasedMigrated);
	await page.getByTestId('migration-board').getByRole('link', { name: 'SH-CH-060', exact: true }).click();
	await openTool(page, en.migrationTitle);
	await expect(baseline.getByRole('button', { name: en.legacyMarkButton })).toBeDisabled();
	await expect(baseline.getByRole('button', { name: en.migrationVerify })).toHaveCount(0);
	await expect(page.locator('.wb-sub .badge[data-status]')).toHaveText(en.versionStatusDraft);

	// Dasbor menghitung dokumen migrasi dan menitnya.
	await openFromMenu(page, 'navDashboard');
	await expect(page.getByRole('heading', { name: en.dashboardTitle, level: 1 })).toBeVisible();
	const migration = page.locator('section', { has: page.getByRole('heading', { name: en.dashboardMigration, exact: true }) });
	await expect(migration).toContainText(en.dashboardMinutes.replace('{minutes}', '30'));
	const documents = page.locator('section', { has: page.getByRole('heading', { name: en.dashboardDocuments }) });
	await expect(documents).toContainText(en.documentStatusReleasedMigrated);
});

test('D-258: nomor, revisi, dan nama satu set dokumen lama dibetulkan dalam satu formulir', async ({ page }) => {
	await logInAs(page, 'migrasi1.e2e', 'dokumen lama masuk apa adanya');
	// Set yang salah ketik: 700, padahal di hardcopy 070.
	const entered = await page.evaluate(async () => {
		const customers = await (await fetch('/api/v1/customers')).json();
		const customer = customers.items.find((c: { code: string }) => c.code === 'CH').id as string;
		const models = await (await fetch(`/api/v1/models?customer_id=${customer}`)).json();
		const common = { revision: 2, effective_date: '2025-03-10', prepared_by: 'Budi Santoso', approved_by: 'Siti Aminah' };
		const response = await fetch('/api/v1/migration/sets', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				customer_id: customer,
				one_set: true,
				model_ids: [models.items[0].id],
				documents: [
					{ document_type_key: 'pfd', number: 'SH-CH-700', ...common },
					{ document_type_key: 'pfmea', number: '', ...common },
					{ document_type_key: 'cp', number: '', ...common }
				]
			})
		});
		return response.status;
	});
	expect(entered).toBe(201);

	await openFromMenu(page, 'navLegacy');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	const board = page.getByTestId('migration-board');
	await expect(board).toContainText('SC-CH-700');
	// Satu tombol per set, dan tidak ada tombol untuk set yang sudah diverifikasi.
	await expect(board.getByRole('link', { name: `${en.legacyCorrect}: SC-CH-050` })).toHaveCount(0);
	await board.getByRole('link', { name: `${en.legacyCorrect}: SH-CH-700, SF-CH-700, SC-CH-700` }).click();

	await expect(page.getByRole('heading', { name: en.legacyCorrectTitle, level: 1 })).toBeVisible();
	const form = page.getByTestId('correct-set');
	const number = (type: string) => form.getByLabel(en.legacyNumberOf.replace('{type}', type));
	const revision = (type: string) => form.getByLabel(en.legacyRevisionOf.replace('{type}', type));
	const save = form.getByRole('button', { name: en.legacyCorrectSave });
	const changes = page.getByTestId('correct-changes');
	await expect(number('PFD')).toHaveValue('SH-CH-700');
	await expect(changes).toContainText(en.legacyCorrectNothing);
	await expect(save).toBeDisabled();
	expect(await wrongShapes(page)).toEqual([]);

	// Nomor yang dipakai dokumen lain ditolak di samping isiannya.
	await number('PFD').fill('SH-CH-060');
	await expect(number('CP')).toHaveValue('SC-CH-060');
	await save.click();
	await expect(form.getByRole('row', { name: /PFD/ }).locator('.error')).toContainText('SH-CH-060');
	await expect(form.getByRole('row', { name: /CP/ }).locator('.error')).toContainText('SC-CH-060');

	// Nomor yang benar, dengan revisinya; dua nomor lain mengikuti.
	await number('PFD').fill('SH-CH-070-03');
	await number('PFD').blur();
	await expect(number('PFD')).toHaveValue('SH-CH-070');
	await expect(revision('PFD')).toHaveValue('3');
	await expect(number('PFMEA')).toHaveValue('SF-CH-070');
	await form.getByLabel(en.legacyApprovedOf.replace('{type}', 'CP')).fill('Siti Aminah, Agus Wijaya');
	await expect(changes).toContainText('SH-CH-700 → SH-CH-070');
	await expect(changes).toContainText('2 → 3');
	await expect(changes).toContainText('Siti Aminah → Siti Aminah, Agus Wijaya');
	await fitsPhone(page);
	await save.click();

	// Kembali ke papan customer yang sama, dengan nomor yang benar.
	await expect(page.getByRole('status')).toHaveText(en.legacyCorrectDone.replace('{numbers}', 'SH-CH-070, SF-CH-070, SC-CH-070'));
	await expect(board).toContainText('SC-CH-070');
	await expect(board).not.toContainText('CH-700');
	await expect(board.getByRole('row', { name: /SH-CH-070/ }).getByRole('cell').nth(2)).toHaveText('3');
});
