// Test E2E sesi Q1 (D-247 sampai D-249): PPAP Engineer memilih format setiap
// dokumen. Kombinasi yang belum terbit diajukan sebagai form set, diterbitkan
// penyetuju form, lalu dipakai. Dokumen kedua di set yang sama mengikuti
// format dokumen pertama, dan QCPC Koito memakai rutenya sendiri. Sejak sesi Q2
// juga: nomor form diganti selama draft, dan pratinjau berbentuk lembar QCPC.
//
// Berjalan sesudah formsets.test.ts: PFD v1 dan PFMEA v1 sudah terbit.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { asMaster, createWorkAccount, ensureProjectGroup, fitsPhone, logIn, logInFirstTime, logOut, openFromMenu, openTool, tool } from './helpers.ts';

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
	expect(total).toBeGreaterThanOrEqual(3);
	// Halaman pertama lembar depan (sesi Q4), sesudahnya tabel. Kertasnya
	// berbeda: A4 mendatar, lalu A3 mendatar.
	const front = sheets.first();
	for (const text of ['DIAGRAM FLOW PROCESS', 'IDENTIFIKASI INPUT PROSES', 'F-UJI-001', `Page 1 of ${total}`]) {
		await expect(front.getByText(text, { exact: true })).toBeVisible();
	}
	const papers = page.locator('.preview .paper');
	expect([await papers.nth(0).evaluate((el) => (el as HTMLElement).style.width), await papers.nth(1).evaluate((el) => (el as HTMLElement).style.width)]).toEqual(['297mm', '420mm']);
	const first = sheets.nth(1);
	for (const text of ['QUALITY CONTROL PROCESS CHART', 'REVISION RECORD :', 'CHECK POINT', 'F-UJI-001', `Page 2 of ${total}`]) {
		await expect(first.getByText(text, { exact: true })).toBeVisible();
	}
	await expect(first.getByText(long, { exact: true }).first()).toBeVisible();
	await expect(sheets.nth(2).getByText('REVISION RECORD :', { exact: true })).toHaveCount(0);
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

// Sesi Q3 (D-251): tab Front sheet. Memakai set dokumen dari test di atas.
test('Q3: lambang langkah dan daftar part di lembar depan, lalu terbit', async ({ page }) => {
	test.slow();
	const logInAs = async (login: string, password: string) => {
		await page.goto('/login');
		await page.getByLabel(en.loginName).fill(login);
		await page.getByLabel(en.loginPassword).fill(password);
		await page.getByRole('button', { name: en.loginSubmit }).click();
		await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	};
	await logInAs('penyusun.qcpc.e2e', 'format dipilih per dokumen');
	const customer = (await api(page, 'GET', '/customers')).data.items.find((c: { code: string }) => c.code === 'QC');
	const documents = (await api(page, 'GET', `/documents?customer_id=${customer.id}`)).data.items as { id: string; number: string; document_type: { key?: string } }[];
	const cp = documents.find((d) => d.document_type.key === 'cp')!;
	const pfd = documents.find((d) => d.document_type.key === 'pfd')!;
	const pfdView = (await api(page, 'GET', `/documents/${pfd.id}`)).data;
	const symbol = (await api(page, 'GET', `/format-template-versions/${pfdView.format_version_id}`)).data.fields.find((f: { key?: string }) => f.key === 'flow_symbol').id;
	const steps = [['41', 'process', 'QCPC Receiving'], ['42', 'decision', 'QCPC Inspection'], ['43', 'process', 'QCPC Packing']];
	const rows = [];
	for (const [operation_number, key, name] of steps) {
		const process = await api(page, 'POST', '/processes', { name, aliases: [] });
		rows.push({ operation_number, process_id: process.data.id, content: { [symbol]: key } });
	}
	expect((await api(page, 'POST', `/documents/${pfd.id}/rows/batch`, { rows })).status).toBe(201);

	// Tabnya tampil dari dokumen mana pun di set, dan selalu membuka QCPC-nya.
	await page.goto(`/documents/view?id=${pfd.id}`);
	const tabs = page.getByRole('navigation', { name: en.documentSheets });
	await expect(tabs.getByRole('link')).toHaveText([en.sheetCover, 'PFD', en.frontTab, 'CP']);
	await tabs.getByRole('link', { name: en.frontTab }).click();
	await expect(page.getByRole('heading', { name: cp.number, level: 1 })).toBeVisible();
	await expect(tabs.getByRole('link', { name: en.frontTab })).toHaveAttribute('aria-current', 'page');
	await expect(tool(page, en.documentRowAdd)).toHaveCount(0);

	// Lambang awal mengikuti simbol PFD, dan gambarnya berganti saat dipilih.
	const stepRow = (n: number) => page.getByTestId('front-steps').locator('tbody tr').nth(n);
	const choose = (n: number) => stepRow(n).getByRole('combobox');
	await expect(choose(0)).toHaveValue('process');
	await expect(choose(1)).toHaveValue('quality');
	await expect(stepRow(1)).toContainText('QCPC Inspection');
	await expect(stepRow(1)).toContainText('Decision');
	await expect(choose(0).locator('option')).toHaveCount(8);
	const before = await stepRow(0).locator('svg').innerHTML();
	await choose(0).selectOption({ label: 'STORAGE' });
	expect(await stepRow(0).locator('svg').innerHTML()).not.toBe(before);

	// Daftar part: baris tanpa nomor dan nama ditolak di barisnya sendiri.
	const save = page.getByRole('button', { name: en.frontSave });
	const add = page.getByRole('button', { name: en.frontPartAdd });
	const part = (label: string, n: number) => page.getByLabel(`${label} ${n}`, { exact: true });
	await add.click();
	await part(en.frontMaterial, 1).fill('FR-4');
	await save.click();
	await expect(page.getByTestId('front-parts')).toContainText(en.frontPartRequired);
	await part(en.frontPartNumber, 1).fill('PCB-0001-A');
	await part(en.frontPartName, 1).fill('PCB 4 layer');
	await part(en.frontOutPlant, 1).check();
	await part(en.frontSupplier, 1).fill('PT. PCB CONTOH');
	await expect(page.getByTestId('front-unsaved')).toBeVisible();

	// Tindakan lain di toolbar memuat ulang dokumen, tetapi isian yang belum
	// disimpan tetap ada.
	await openTool(page, en.pfdComposeOpen);
	await page.getByRole('button', { name: en.pfdApply }).click();
	await expect(page.getByRole('status')).toHaveText(en.pfdDone.replace('{count}', '3'));
	await expect(part(en.frontPartNumber, 1)).toHaveValue('PCB-0001-A');
	await expect(page.getByTestId('front-unsaved')).toBeVisible();

	// Pindah tab dengan isian yang belum disimpan ditanyakan dulu.
	page.once('dialog', (dialog) => dialog.dismiss());
	await tabs.getByRole('link', { name: 'CP', exact: true }).click();
	await expect(part(en.frontPartNumber, 1)).toHaveValue('PCB-0001-A');
	await save.click();
	await expect(page.getByRole('status')).toHaveText(en.frontSaved);
	await expect(page.getByTestId('front-unsaved')).toHaveCount(0);
	await expect(save).toBeDisabled();

	// Tempel dari form Excel: IN PLANT dan OUT PLANT ditandai O.
	await page.getByRole('button', { name: en.pasteOpen }).click();
	await page.getByLabel(en.pasteText).fill('NO\tNOMOR PART\tNAMA PART\tMATERIAL\tIN PLANT\tOUT PLANT\tSUPPLIER\n1\t12A345-6789\tMAIN BOARD LH\t-\tO\t\tPT. PABRIK CONTOH\n2\tLED-0200-W\tLED white\t-\t\tO\tPT. LED CONTOH');
	await page.getByLabel(en.pasteHasHeader).check();
	await page.getByRole('button', { name: en.pastePreview, exact: true }).last().click();
	await page.getByRole('button', { name: en.pasteImport.replace('{rows}', '2') }).click();
	await expect(page.getByRole('status')).toHaveText(en.frontSaved);
	await expect(part(en.frontPartNumber, 2)).toHaveValue('12A345-6789');
	await expect(part(en.frontInPlant, 2)).toBeChecked();
	await page.getByRole('button', { name: en.frontPartUp.replace('{n}', '3') }).click();
	await expect(part(en.frontPartNumber, 2)).toHaveValue('LED-0200-W');
	await fitsPhone(page);

	// Orang lain menyimpan lebih dulu: isi terbaru ditampilkan (R-DOC-07).
	const latest = (await api(page, 'GET', `/documents/${cp.id}`)).data.front_sheet;
	expect(latest.parts).toHaveLength(3);
	await api(page, 'PUT', `/documents/${cp.id}/front-sheet`, {
		version: latest.version,
		symbols: latest.steps.filter((s: { chosen: boolean }) => s.chosen).map((s: { row_id: string; symbol: string }) => ({ row_id: s.row_id, symbol: s.symbol })),
		parts: latest.parts.slice(0, 2)
	});
	await save.click();
	await expect(page.getByRole('alert')).toHaveText(en.frontChanged);
	await expect(page.getByTestId('front-parts').locator('tbody tr')).toHaveCount(2);
	await logOut(page);

	// Terbit: isinya tampil di Released documents, hanya dibaca, dan tidak ikut
	// berubah saat PFD diubah sesudahnya.
	await logInAs('penyetuju.qcpc.e2e', 'form set diperiksa orang kedua');
	const released = await page.evaluate(async (id) => {
		const form = new FormData();
		form.append('file', new File(['%PDF-1.4 signed'], 'signed.pdf', { type: 'application/pdf' }));
		const scan = await fetch(`/api/v1/documents/${id}/scan`, { method: 'POST', body: form });
		const release = await fetch(`/api/v1/documents/${id}/release`, { method: 'POST' });
		return [scan.status, release.status];
	}, cp.id);
	expect(released).toEqual([201, 200]);
	await api(page, 'DELETE', `/documents/${pfd.id}/rows/${(await api(page, 'GET', `/documents/${pfd.id}`)).data.rows[2].id}`);
	await page.goto(`/documents/released/view?id=${cp.id}`);
	await page.getByRole('navigation', { name: en.documentSheets }).getByRole('link', { name: en.frontTab }).click();
	await expect(page.getByTestId('front-steps').locator('tbody tr')).toHaveCount(3);
	await expect(stepRow(0)).toContainText('STORAGE');
	await expect(stepRow(2)).toContainText('QCPC Packing');
	await expect(page.getByTestId('front-parts').locator('tbody tr').first()).toContainText('PCB-0001-A');
	await expect(page.getByRole('combobox')).toHaveCount(0);
	await expect(save).toHaveCount(0);
	await fitsPhone(page);
	// Draft sudah tidak ada, jadi tab di halaman dokumen juga hanya dibaca.
	await page.goto(`/documents/view?id=${cp.id}&sheet=front`);
	await expect(page.getByTestId('front-parts')).toBeVisible();
	await expect(page.getByTestId('front-steps').locator('tbody tr')).toHaveCount(3);
	await expect(save).toHaveCount(0);
});

// Sesi Q4 (D-252): cover QCPC dipilih per customer dan per cetakan. Memakai
// dokumen dari test di atas, yang sudah terbit.
test('Q4: lembar depan tercetak dan cover dipilih', async ({ page }) => {
	test.slow();
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill('penyusun.qcpc.e2e');
	await page.getByLabel(en.loginPassword).fill('format dipilih per dokumen');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	const customer = (await api(page, 'GET', '/customers')).data.items.find((c: { code: string }) => c.code === 'QC');
	const documents = (await api(page, 'GET', `/documents?customer_id=${customer.id}`)).data.items as { id: string; document_type: { key?: string } }[];
	const cp = documents.find((d) => d.document_type.key === 'cp')!;
	const pfd = documents.find((d) => d.document_type.key === 'pfd')!;

	// Bawaan customer di Print layouts.
	await openFromMenu(page, 'navPrintLayouts');
	const pick = page.getByLabel(en.layoutQcpcCover, { exact: true });
	await expect(pick).toHaveCount(0);
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'QC · Customer QC' });
	await expect(pick).toHaveValue('');
	await pick.selectOption({ label: en.printCover_qcpc });
	await expect(page.getByRole('status')).toHaveText(en.layoutQcpcCoverSaved);
	await fitsPhone(page);
	await page.reload();
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'QC · Customer QC' });
	await expect(pick).toHaveValue('qcpc');

	// Panel Print mulai dari bawaan itu, dan bisa diganti untuk satu cetakan.
	await page.goto(`/documents/view?id=${cp.id}&tool=print`);
	const cover = page.getByLabel(en.printCover, { exact: true });
	await expect(cover).toHaveValue('qcpc');
	const log = page.locator('section').filter({ has: page.getByRole('heading', { name: en.printLog }) }).locator('tbody tr');
	const print = async () => {
		const download = page.waitForEvent('download');
		await page.getByRole('button', { name: en.printExcel, exact: true }).click();
		expect((await download).suggestedFilename()).toMatch(/\.xlsx$/);
	};
	await print();
	await expect(log).toHaveCount(1);
	await expect(log.first()).toContainText(en.printCover_qcpc);
	await cover.selectOption({ label: en.printCover_internal_qcpc });
	await print();
	await expect(log).toHaveCount(2);
	await expect(log.filter({ hasText: en.printCover_internal_qcpc })).toHaveCount(1);
	await fitsPhone(page);

	// PFD di set yang sama memakai form biasa: tanpa pilihan cover.
	await page.goto(`/documents/view?id=${pfd.id}&tool=print`);
	await expect(page.getByLabel(en.printPurpose, { exact: true })).toBeVisible();
	await expect(cover).toHaveCount(0);
});
