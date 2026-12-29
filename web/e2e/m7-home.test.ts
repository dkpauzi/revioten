// Test E2E Tahap E (D-240): Home. Kartu mengikuti hak akun dan Migration mode,
// Make a document dan Print langsung ke bagiannya, dan Waiting for others
// menampilkan pekerjaan yang menunggu orang lain.
// Berjalan sesudah m5-changes.test.ts: customer CH, model C-1, dan set
// dokumennya sudah ada, dan sebelum m7-migration.test.ts menyalakan mode migrasi.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin as adminAccount } from './account.mjs';
import { createWorkAccount, drawerOf, fitsPhone, logIn, logInFirstTime, logOut } from './helpers.ts';

const cards = (page: Page) => page.getByTestId('home-cards').getByRole('link');
const titles = (page: Page) => page.getByTestId('home-cards').locator('.action-title');

// setMigrationMode mengubah mode migrasi sebagai admin di jendela terpisah.
async function setMigrationMode(page: Page, on: boolean) {
	const context = await page.context().browser()!.newContext({ baseURL: test.info().project.use.baseURL });
	const admin = await context.newPage();
	await logIn(admin);
	// Menyalakan mode migrasi butuh password admin (D-255).
	const status = await admin.evaluate(
		async ({ on, password }) => {
			const response = await fetch('/api/v1/system-settings', {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ migration_mode: on, password: on ? password : undefined })
			});
			return response.status;
		},
		{ on, password: adminAccount.password }
	);
	expect(status).toBe(200);
	await context.close();
}

test('Home: kartu mengikuti hak akun dan Migration mode', async ({ page }) => {
	await logIn(page);
	const viewer = await createWorkAccount(page, 'Pembaca Home', 'baca.home.e2e', []);
	const engineer = await createWorkAccount(page, 'Penyusun Home', 'susun.home.e2e', ['ppap_engineer']);
	await logOut(page);

	// Akun tanpa peran kerja hanya mencari dokumen terbit.
	await logInFirstTime(page, 'baca.home.e2e', viewer, 'hanya membaca yang terbit');
	await page.goto('/');
	await expect(titles(page)).toHaveText([en.homeFind]);
	await logOut(page);

	await logInFirstTime(page, 'susun.home.e2e', engineer, 'home menurut hak akun');
	await page.goto('/');
	await expect(titles(page)).toHaveText([en.homeRegister, en.documentCreateTitle, en.homeRevise, en.homeFind, en.homePrint]);
	await setMigrationMode(page, true);
	await page.reload();
	await expect(titles(page)).toHaveText([en.homeRegister, en.documentCreateTitle, en.navLegacy, en.homeRevise, en.homeFind, en.homePrint]);
	await fitsPhone(page);
	await cards(page).filter({ hasText: en.navLegacy }).click();
	await expect(page.getByRole('heading', { name: en.legacyTitle, level: 1 })).toBeVisible();
	await setMigrationMode(page, false);

	// Revisi dokumen terbit selalu dimulai dari Changes.
	await page.goto('/');
	await cards(page).filter({ hasText: en.homeRevise }).click();
	await expect(page).toHaveURL('/changes');
	await page.goto('/');

	// Make a document: sesudah customer dipilih langsung ke formulirnya.
	await cards(page).filter({ hasText: en.documentCreateTitle }).click();
	await expect(page).toHaveURL('/documents#make');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	await expect(page.getByLabel(en.documentNumber, { exact: true })).toBeFocused();
	await expect(page.getByRole('heading', { name: en.documentCreateTitle })).toBeInViewport();

	// Print for signature: tombol di baris dokumen membuka panel cetaknya.
	await page.goto('/');
	await cards(page).filter({ hasText: en.homePrint }).click();
	await expect(page).toHaveURL('/documents');
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	const row = page.locator('tbody tr').first();
	await expect(row).toBeVisible();
	await fitsPhone(page);
	const number = (await row.getByRole('link').first().textContent()) ?? '';
	await row.getByRole('link', { name: en.printTitle }).click();
	await expect(page.getByRole('heading', { name: number, level: 1 })).toBeVisible();
	await expect(drawerOf(page, en.printTitle)).toBeVisible();
});

test('Home: Opened recently mengikuti akun, bukan browser (K-9)', async ({ page }) => {
	await logIn(page);
	const engineer = await createWorkAccount(page, 'Pembuka Home', 'buka.home.e2e', ['ppap_engineer']);
	await logOut(page);
	const password = 'dokumen yang baru dibuka';
	await logInFirstTime(page, 'buka.home.e2e', engineer, password);
	// Daftar lama di browser (sebelum D-240) dihapus saat Home dibuka.
	await page.evaluate(() => localStorage.setItem('revioten.recent', '[{"id":"x","number":"SH-XX-999"}]'));
	await page.goto('/');
	const recent = (p: Page) => p.locator('section', { has: p.getByRole('heading', { name: en.homeRecent, exact: true }) });
	await expect(recent(page)).toContainText(en.homeRecentNone);
	expect(await page.evaluate(() => localStorage.getItem('revioten.recent'))).toBeNull();

	await cards(page).filter({ hasText: en.homePrint }).click();
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: 'CH · Customer CH' });
	const link = page.locator('tbody tr').first().getByRole('link').first();
	const number = (await link.textContent()) ?? '';
	const saved = page.waitForResponse((r) => r.url().includes('/api/v1/recent-documents/') && r.request().method() === 'PUT');
	await link.click();
	await expect(page.getByRole('heading', { name: number, level: 1 })).toBeVisible();
	expect((await saved).status()).toBe(204);
	await page.goto('/');
	await expect(recent(page).locator('li')).toHaveCount(1);
	await expect(recent(page).getByRole('link', { name: number })).toBeVisible();
	await expect(recent(page).locator('li')).toContainText('C-1');
	await fitsPhone(page);

	// Browser lain, akun yang sama: daftarnya ikut.
	const context = await page.context().browser()!.newContext({ baseURL: test.info().project.use.baseURL });
	const second = await context.newPage();
	await second.goto('/login');
	await second.getByLabel(en.loginName).fill('buka.home.e2e');
	await second.getByLabel(en.loginPassword).fill(password);
	await second.getByRole('button', { name: en.loginSubmit }).click();
	await expect(recent(second).getByRole('link', { name: number })).toBeVisible();
	await context.close();

	// Browser yang sama, akun lain: daftarnya tidak terbawa.
	await logOut(page);
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill('baca.home.e2e');
	await page.getByLabel(en.loginPassword).fill('hanya membaca yang terbit');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(recent(page)).toContainText(en.homeRecentNone);
});

test('Home: pekerjaan yang menunggu orang lain tampil sampai dikerjakan', async ({ page }) => {
	await logIn(page);
	const engineer = await createWorkAccount(page, 'Pengirim Home', 'kirim.home.e2e', ['ppap_engineer']);
	await logOut(page);
	await logInFirstTime(page, 'kirim.home.e2e', engineer, 'menunggu orang lain juga');
	await page.goto('/');
	const others = page.locator('section', { has: page.getByRole('heading', { name: /^Waiting for others/ }) });
	await expect(others.getByRole('heading')).toHaveText(en.homeOthers.replace('{count}', '0'));
	await expect(others).toContainText(en.homeOthersNone);

	const ref = await page.evaluate(async () => {
		const get = (path: string) => fetch(path).then((r) => r.json());
		const customer = (await get('/api/v1/customers')).items.find((c: { code: string }) => c.code === 'CH');
		const documents = (await get(`/api/v1/documents?customer_id=${customer.id}`)).items;
		const source = (await get('/api/v1/change-sources')).items.find((s: { name: string }) => s.name === 'Customer claim');
		const type = (await get('/api/v1/change-types')).items.find((c: { key?: string }) => c.key === 'content');
		const response = await fetch('/api/v1/changes', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ customer_id: customer.id, trigger_id: source.id, change_type_id: type.id, reason: 'Home E2E', document_ids: [documents[0].id] })
		});
		return (await response.json()).ref as string;
	});

	await page.reload();
	await expect(others.getByRole('heading')).toHaveText(en.homeOthers.replace('{count}', '1'));
	const task = others.locator('li');
	await expect(task).toContainText(`${ref} · Home E2E`);
	await expect(task).toContainText(en.homeOtherVerify.replace('{detail}', 'CH'));
	await fitsPhone(page);
	await task.getByRole('link', { name: en.homeOpen }).click();
	await expect(page.getByRole('heading', { name: ref, level: 1 })).toBeVisible();
	await logOut(page);

	// Verifikator (m5-changes.test.ts) menolak; pekerjaannya hilang dari Home pengirim.
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill('verifikator.e2e');
	await page.getByLabel(en.loginPassword).fill('verifikasi selalu dengan catatan');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	const waiting = page.locator('section', { has: page.getByRole('heading', { name: /^Waiting for you/ }) });
	await waiting.locator('li', { hasText: `${ref} · Home E2E` }).getByRole('link', { name: en.homeOpen }).click();
	await page.getByLabel(en.changeVerifyNote).fill('Not needed');
	await page.getByRole('button', { name: en.changeReject, exact: true }).click();
	await expect(page.locator('[data-change-status="rejected"]')).toBeVisible();
	await logOut(page);
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill('kirim.home.e2e');
	await page.getByLabel(en.loginPassword).fill('menunggu orang lain juga');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(others.getByRole('heading')).toHaveText(en.homeOthers.replace('{count}', '0'));
});
