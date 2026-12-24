// Test E2E D-244: akun pemohon perubahan melihat dokumen terbit, mengajukan
// permintaan dengan dokumen pendukung, dan melacak sudah sampai mana.
// Berjalan sesudah released.test.ts: CP customer CH terbit di revisi 0, dan
// verifikator.e2e (m5-changes) memegang jabatan APQP/PPAP Controller.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { id } from '../src/lib/i18n/id.ts';
import { createWorkAccount, fitsPhone, logIn, logInFirstTime, logOut, mainMenu } from './helpers.ts';

const timeline = (page: Page) => page.getByTestId('stage-timeline');

// verify menerima satu permintaan sebagai verifikator di jendela terpisah.
async function verify(page: Page, changeId: string, note: string) {
	const context = await page.context().browser()!.newContext({ baseURL: test.info().project.use.baseURL });
	const verifier = await context.newPage();
	await verifier.goto('/login');
	const status = await verifier.evaluate(
		async ({ changeId, note }) => {
			const post = (path: string, body: object) =>
				fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then((r) => r.status);
			await post('/api/v1/session', { login: 'verifikator.e2e', password: 'verifikasi selalu dengan catatan' });
			return post(`/api/v1/changes/${changeId}/verification`, { decision: 'accept', note });
		},
		{ changeId, note }
	);
	expect(status).toBe(200);
	await context.close();
}

test('D-244: pemohon mengajukan perubahan dari dokumen terbit dan melacaknya', async ({ page }) => {
	await logIn(page);
	const temporary = await createWorkAccount(page, 'Produksi E2E', 'produksi.e2e', ['change_requester']);
	await logOut(page);
	await logInFirstTime(page, 'produksi.e2e', temporary, 'satu permintaan satu alasan');
	await page.goto('/');

	// Menu dan Home yang ringkas.
	await expect(mainMenu(page).getByRole('link')).toHaveText([en.navHome, en.navReleasedDocuments, en.requestsTitle]);
	await expect(mainMenu(page).getByRole('button')).toHaveCount(0);
	await expect(page.getByTestId('home-cards').locator('.action-title')).toHaveText([en.homeFind, en.requestNew]);
	await expect(page.getByTestId('review-summary')).toHaveCount(0);
	await expect(page.locator('#home-waiting')).toHaveCount(0);
	await fitsPhone(page);

	// Dari dokumen terbit: formulir sudah berisi customer dan dokumennya.
	await mainMenu(page).getByRole('link', { name: en.navReleasedDocuments }).click();
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	const row = page.getByRole('row').filter({ has: page.getByRole('cell', { name: 'CP', exact: true }) }).first();
	const number = (await row.getByRole('link').textContent()) ?? '';
	await row.getByRole('link').click();
	await page.getByRole('link', { name: en.requestNew }).click();
	await expect(page).toHaveURL(/\/requests\/new\?document=/);
	await expect(page.getByLabel(en.documentCustomer, { exact: true }).locator('option:checked')).toHaveText('CH · Customer CH');
	const document = page.getByRole('checkbox', { name: new RegExp(number) });
	await expect(document).toBeChecked();
	await expect(mainMenu(page).getByRole('link', { name: en.requestsTitle })).toHaveAttribute('data-active', 'true');
	await fitsPhone(page);

	// Isian kosong dan tanpa dokumen pendukung ditolak di isiannya masing-masing.
	await page.getByRole('button', { name: en.requestSend }).click();
	await expect(page.getByText(en.changeTriggerRequired)).toBeVisible();
	await page.getByLabel(en.changeTrigger, { exact: true }).selectOption({ label: 'Customer claim' });
	await page.getByLabel(en.changeType, { exact: true }).selectOption({ index: 1 });
	await page.getByLabel(en.changeReason, { exact: true }).fill('Check the solder temperature every shift');
	await page.getByRole('button', { name: en.requestSend }).click();
	await expect(page.getByText(en.requestFilesRequired)).toBeVisible();
	await page.getByLabel(en.requestFiles).setInputFiles([
		{ name: 'claim.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 claim') },
		{ name: 'measurement.csv', mimeType: 'text/csv', buffer: Buffer.from('shift,temperature\n1,245\n') }
	]);
	await page.getByRole('button', { name: en.requestSend }).click();

	// Rincian: menunggu verifikasi, kedua berkas ikut, tanpa daftar periksa dampak.
	await expect(page).toHaveURL(/\/changes\/view\?id=/);
	await expect(page.getByRole('status')).toContainText('CHG-');
	const ref = (await page.getByRole('heading', { level: 1 }).textContent()) ?? '';
	await expect(timeline(page).locator('[aria-current="step"]')).toContainText(en.stageSubmitted);
	await expect(page.getByRole('link', { name: 'claim.pdf' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'measurement.csv' })).toBeVisible();
	await expect(page.getByRole('heading', { name: en.impactTitle })).toHaveCount(0);
	await expect(page.getByRole('row', { name: new RegExp(number) }).getByRole('link')).toHaveAttribute('href', /^\/documents\/released\/view/);
	await fitsPhone(page);

	// Home menyebutnya di Waiting for others.
	await page.goto('/');
	await expect(page.locator('section', { has: page.locator('#home-others') })).toContainText(ref);

	// Sesudah diterima verifikator: draft dikerjakan, dengan catatannya.
	const changeId = await page.evaluate(async () => (await (await fetch('/api/v1/change-requests')).json()).items[0].id as string);
	await verify(page, changeId, 'Agreed, once per shift');
	await mainMenu(page).getByRole('link', { name: en.requestsTitle }).click();
	const mine = page.getByRole('row', { name: new RegExp(ref) });
	await expect(mine.locator('.badge')).toHaveText(en.stageDraft);
	await fitsPhone(page);
	// Di HP tahapnya terlihat tanpa menggeser ke samping.
	await page.setViewportSize({ width: 375, height: 812 });
	const badge = await page.locator('[data-stage]').boundingBox();
	expect(badge!.x + badge!.width).toBeLessThanOrEqual(375);
	await page.setViewportSize({ width: 1280, height: 720 });
	await mine.getByRole('link', { name: ref }).click();
	await expect(timeline(page).locator('[aria-current="step"]')).toContainText(en.stageDraft);
	await expect(page.getByText('Agreed, once per shift')).toBeVisible();
	// Yang sudah diterima tidak bisa diubah lagi.
	await expect(page.getByLabel(en.changeAttachmentAdd)).toHaveCount(0);

	// Permintaan orang lain dan draft tertutup, juga lewat API.
	const statuses = await page.evaluate(async () => {
		const customers = await (await fetch('/api/v1/customers')).json();
		const ch = customers.items.find((c: { code: string }) => c.code === 'CH').id;
		const listed = (await (await fetch(`/api/v1/changes?customer_id=${ch}`)).json()).items.length;
		const drafts = (await fetch(`/api/v1/documents?customer_id=${ch}`)).status;
		return { listed, drafts };
	});
	expect(statuses).toEqual({ listed: 1, drafts: 403 });

	// Bahasa Indonesia (D-128).
	await page.getByRole('button', { name: 'ID', exact: true }).click();
	await expect(timeline(page).locator('[aria-current="step"]')).toContainText(id.stageDraft);
	await expect(page.getByRole('navigation', { name: id.navMain }).getByRole('link', { name: id.requestsTitle })).toBeVisible();
	await page.getByRole('button', { name: 'EN', exact: true }).click();
});
