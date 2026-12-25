// Test E2E sesi Q1 (D-247 sampai D-249): PPAP Engineer memilih format setiap
// dokumen. Kombinasi yang belum terbit diajukan sebagai form set, diterbitkan
// penyetuju form, lalu dipakai. Dokumen kedua di set yang sama mengikuti
// format dokumen pertama, dan QCPC Koito memakai rutenya sendiri. Sejak sesi Q2
// juga: nomor form diganti selama draft, dan pratinjau berbentuk lembar QCPC.
//
// Berjalan sesudah formsets.test.ts: PFD v1 dan PFMEA v1 sudah terbit.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { asMaster, createWorkAccount, ensureProjectGroup, fitsPhone, logIn, logInFirstTime, logOut, openFromMenu, tool } from './helpers.ts';

const combination = 'PFD v1 + PFMEA v1 + QCPC Koito';

// api memanggil satu endpoint sebagai akun yang sedang login.
async function api(page: Page, method: string, path: string, body?: object): Promise<{ status: number; data: any }> {
	return page.evaluate(
		async ({ method, path, body }) => {
			const response = await fetch('/api/v1' + path, {
				method,
				headers: { 'Content-Type': 'application/json', 'Idempotency-Key': crypto.randomUUID() },
				body: body ? JSON.stringify(body) : undefined
			});
			return { status: response.status, data: await response.json() };
		},
		{ method, path, body }
	);
}

test('Q1: kombinasi PFD v1, PFMEA v1, dan QCPC Koito diajukan, diterbitkan, lalu dipakai', async ({ page }) => {
	// Empat kali login dan dua dokumen, jadi batas waktunya dilonggarkan.
	test.slow();
	await logIn(page);
	// Satu penyetuju cukup, supaya test ini tidak menunggu penyetuju dari test
	// lain (D-148). Aturan semula dikembalikan di akhir.
	const mode = (await api(page, 'GET', '/system-settings')).data.form_approval_mode as string;
	expect((await api(page, 'PUT', '/system-settings', { form_approval_mode: 'any' })).status).toBe(200);
	const supervisor = await createWorkAccount(page, 'Penyetuju QCPC E2E', 'penyetuju.qcpc.e2e', ['ppap_engineer_supervisor']);
	const engineer = await createWorkAccount(page, 'Penyusun QCPC E2E', 'penyusun.qcpc.e2e', ['ppap_engineer']);
	await asMaster(page, async (m) => {
		await ensureProjectGroup(m, 'GR1');
		const groups = (await api(m, 'GET', '/project-groups')).data;
		const group = groups.items.find((g: { code: string }) => g.code === 'GR1');
		const customer = (await api(m, 'POST', '/customers', { code: 'QC', name: 'Customer QC', project_group_id: group.id })).data;
		await api(m, 'POST', '/models', { customer_id: customer.id, name: 'Q-100' });
	});
	await logOut(page);

	// Penyusun mendaftarkan satu set nomor, lalu membuka formulirnya.
	await logInFirstTime(page, 'penyusun.qcpc.e2e', engineer, 'format dipilih per dokumen');
	const customers = (await api(page, 'GET', '/customers')).data;
	const customer = customers.items.find((c: { code: string }) => c.code === 'QC');
	const set = (await api(page, 'POST', '/document-numbers/sets', { customer_id: customer.id })).data;
	const numberOf = (type: string) =>
		set.items.find((n: { status: string; document_type: { key?: string } }) => n.status === 'reserved' && n.document_type.key === type).number as string;
	const openForm = async () => {
		await openFromMenu(page, 'navDocuments');
		await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'QC · Customer QC' });
	};
	const state = page.getByTestId('format-choice-state');
	const create = page.getByRole('button', { name: en.documentCreate });
	const cpFormat = page.getByLabel(en.formSetSheetCp, { exact: true });

	// Isi awalnya form set bawaan, dan langsung bisa dipakai.
	await openForm();
	await expect(state).toHaveAttribute('data-state', 'ready');
	await expect(state).toHaveText(en.formatChoiceReady.replace('{name}', 'AIAG 4th set'));
	await expect(create).toBeEnabled();

	// QCPC Koito belum terbit: kombinasinya belum bisa dipakai.
	await cpFormat.selectOption({ label: 'QCPC Koito' });
	await expect(state).toHaveAttribute('data-state', 'unpublished');
	await expect(state.getByRole('link')).toHaveText(['QCPC Koito']);
	await expect(page.getByText(en.formatChoiceRoute.replace('{format}', 'QCPC Koito').replace('{route}', 'QCPC Koito'))).toBeVisible();
	await expect(create).toBeDisabled();
	await fitsPhone(page);

	// Penyusun membuka format itu dari tautannya dan menerbitkannya.
	await state.getByRole('link', { name: 'QCPC Koito' }).click();
	await expect(page.getByLabel(en.formatChoose).locator('option:checked')).toHaveText(/^QCPC Koito/);
	await expect(page.locator('dt', { hasText: en.formatRoute }).locator('+ dd')).toHaveText('QCPC Koito');
	await expect(page.locator('dt', { hasText: en.formatPrintForm }).locator('+ dd')).toHaveText(en.formatPrintFormQcpc);
	await expect(page.locator('dt', { hasText: en.formatPrintLayout }).locator('+ dd')).toHaveText('QCPC Koito');
	// Nomor form bisa diganti selama versinya draft (sesi Q2).
	await expect(page.getByLabel(en.formatFormNumber)).toHaveValue('F-PIK-QA-022');
	await page.getByLabel(en.formatFormNumber).fill('F-UJI-001');
	await page.getByRole('button', { name: en.formatFormNumberSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatFormNumberSaved);
	await fitsPhone(page);
	page.once('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.versionPublished.replace('{version}', '1'));
	await expect(page.getByLabel(en.formatFormNumber)).toHaveCount(0);
	await expect(page.locator('dt', { hasText: en.formatFormNumber }).locator('+ dd')).toHaveText('F-UJI-001');

	// Sekarang kombinasinya bisa diajukan, lalu menunggu penyetuju form.
	await openForm();
	await cpFormat.selectOption({ label: 'QCPC Koito' });
	await expect(state).toHaveAttribute('data-state', 'propose');
	await page.getByRole('button', { name: en.formatChoicePropose }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatChoiceProposed.replace('{name}', combination));
	await expect(state).toHaveAttribute('data-state', 'waiting');
	await expect(state).toContainText('Penyetuju QCPC E2E');
	await expect(create).toBeDisabled();
	await logOut(page);

	// Penyetuju form menerbitkan form set-nya.
	await logInFirstTime(page, 'penyetuju.qcpc.e2e', supervisor, 'form set diperiksa orang kedua');
	await openFromMenu(page, 'navFormSets');
	const proposed = page.locator('section').filter({ has: page.getByRole('heading', { name: combination }) });
	page.once('dialog', (dialog) => dialog.accept());
	await proposed.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.formSetPublished.replace('{version}', '1').replace('{name}', combination));
	await logOut(page);

	// Penyusun membuat Control Plan berformat QCPC Koito.
	await page.getByLabel(en.loginName).fill('penyusun.qcpc.e2e');
	await page.getByLabel(en.loginPassword).fill('format dipilih per dokumen');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	await openForm();
	await cpFormat.selectOption({ label: 'QCPC Koito' });
	await expect(state).toHaveText(en.formatChoiceReady.replace('{name}', combination));
	await page.getByLabel(en.documentNumber, { exact: true }).selectOption({ label: `${numberOf('cp')} · CP` });
	await page.getByLabel('Q-100').check();
	await create.click();
	await expect(page.getByRole('status')).toHaveText(en.documentCreated.replace('{number}', numberOf('cp')));

	// PFD di set yang sama mengikuti form set itu dan tidak ditanya lagi.
	await page.getByLabel(en.documentNumber, { exact: true }).selectOption({ label: `${numberOf('pfd')} · PFD` });
	await expect(cpFormat).toHaveCount(0);
	await expect(page.getByTestId('format-choice')).toContainText(
		en.formatChoiceFollow.replace('{number}', numberOf('cp')).replace('{name}', combination).replace('{formats}', 'PFD v1, PFMEA v1, QCPC Koito')
	);
	await page.getByLabel('Q-100').check();
	await create.click();
	await expect(page.getByRole('status')).toHaveText(en.documentCreated.replace('{number}', numberOf('pfd')));
	const documents = (await api(page, 'GET', `/documents?customer_id=${customer.id}`)).data.items;
	expect(documents.map((d: { form_set_name: string }) => d.form_set_name)).toEqual([combination, combination]);

	// Dokumen QCPC: kolomnya POINT dan STANDARD, dan rutenya milik QCPC Koito.
	await page.getByRole('link', { name: numberOf('cp'), exact: true }).click();
	await expect(page.getByRole('heading', { name: numberOf('cp'), level: 1 })).toBeVisible();
	const grid = page.locator('.workbook');
	for (const label of ['POINT', 'STANDARD', 'DATA RECORD']) {
		await expect(grid.locator('.tabulator-col', { hasText: new RegExp(`^${label}$`) }).first()).toBeVisible();
	}
	const view = (await api(page, 'GET', `/documents/${documents.find((d: { document_type: { key?: string } }) => d.document_type.key === 'cp').id}`)).data;
	expect(view.route.name).toBe('QCPC Koito');
	await tool(page, en.documentRowAdd).click();
	await expect(grid.locator('.tabulator-row')).toHaveCount(1);
	await fitsPhone(page);

	// Pratinjau berbentuk lembar QCPC (sesi Q2), dengan gaya yang sama dengan PDF.
	const cp = view as { id: string; format_version_id: string; rows: { id: string; version: number }[] };
	const fields = (await api(page, 'GET', `/format-template-versions/${cp.format_version_id}`)).data.fields as { id: string; label: string; key?: string }[];
	const field = (key: string) => fields.find((f) => f.key === key)!.id;
	const long = 'Same as the limit sample <b>and</b> the drawing';
	await api(page, 'POST', `/documents/${cp.id}/rows/batch`, {
		rows: Array.from({ length: 30 }, (_, i) => ({ operation_number: String(i + 1), content: { [field('control_point')]: `Point ${i + 1}`, [field('reaction_plan')]: long } }))
	});
	await page.reload();
	await tool(page, en.previewOpen).click();
	const sheets = page.getByTestId('qcpc-sheet');
	await expect(sheets.first()).toBeVisible();
	const total = await sheets.count();
	expect(total).toBeGreaterThanOrEqual(2);
	const first = sheets.first();
	for (const text of ['QUALITY CONTROL PROCESS CHART', 'REVISION RECORD :', 'CHECK POINT', 'F-UJI-001', `Page 1 of ${total}`]) {
		await expect(first.getByText(text, { exact: true })).toBeVisible();
	}
	await expect(first.getByText(long, { exact: true }).first()).toBeVisible();
	await expect(sheets.nth(1).getByText('REVISION RECORD :', { exact: true })).toHaveCount(0);
	const look = await first.evaluate((el) => {
		const css = (selector: string) => getComputedStyle(el.querySelector(selector)!);
		return { cell: css('.qc-t tbody tr:nth-child(2) td').borderTopStyle, head: css('.qc-t thead tr th.qc-d').borderBottomStyle, logo: css('.qc-logo').content.startsWith('url('), fits: el.scrollHeight <= el.clientHeight + 1 };
	});
	expect(look).toEqual({ cell: 'dotted', head: 'double', logo: true, fits: true });
	await fitsPhone(page);
	await logOut(page);

	await logIn(page);
	expect((await api(page, 'PUT', '/system-settings', { form_approval_mode: mode })).status).toBe(200);
});
