// Test E2E D-127 dan D-246: menu atas berkelompok menurut pekerjaan. Kelompok
// Admin hanya tampil bagi pemegang hak admin (dibuktikan juga di
// accounts.test.ts), dan kelompok yang isinya tinggal satu halaman untuk akun
// ini tampil sebagai tautan langsung.
import { expect, test } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from './account.mjs';
import { logIn, mainMenu } from './helpers.ts';

test('menu atas berkelompok dibuka dengan klik dan keyboard', async ({ page }) => {
	await logIn(page);
	const menu = mainMenu(page);

	for (const group of [en.navGroupDocuments, en.navGroupTemplates, en.navGroupMaster, en.navGroupAdmin]) {
		await expect(menu.getByRole('button', { name: group, exact: true })).toBeVisible();
	}
	await expect(menu.getByRole('link', { name: en.navHome, exact: true })).toBeVisible();
	// Akun admin tidak memegang L-4 dan L-5, jadi Changes dan Reports masing-masing satu halaman.
	await expect(menu.getByRole('link', { name: en.navPeriodicReviews, exact: true })).toBeVisible();
	await expect(menu.getByRole('link', { name: en.navDashboard, exact: true })).toBeVisible();

	// Isi kelompok baru tampil setelah kelompoknya dibuka.
	const templates = menu.getByRole('button', { name: en.navGroupTemplates });
	await expect(menu.getByRole('link', { name: en.navFormatTemplates })).toHaveCount(0);
	await templates.click();
	await expect(templates).toHaveAttribute('aria-expanded', 'true');
	// Bagian berjudul dan keterangan pendek di bawah nama halaman.
	await expect(menu.getByText(en.navSectionForms, { exact: true })).toBeVisible();
	await expect(menu.getByRole('link', { name: en.navFormatTemplates })).toHaveAccessibleDescription(en.navFormatTemplatesHint);
	await menu.getByRole('link', { name: en.navFormatTemplates }).click();
	await expect(page).toHaveURL('/format-templates');

	// Setelah pindah halaman, menu tertutup dan kelompok halaman aktif ditandai.
	await expect(menu.getByRole('link', { name: en.navFormatTemplates })).toHaveCount(0);
	await expect(templates).toHaveAttribute('data-active', 'true');

	// Escape menutup kelompok yang terbuka dan mengembalikan fokus ke tombolnya.
	const master = menu.getByRole('button', { name: en.navGroupMaster });
	await master.focus();
	await page.keyboard.press('Enter');
	await expect(menu.getByRole('link', { name: en.navCustomers })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(menu.getByRole('link', { name: en.navCustomers })).toHaveCount(0);
	await expect(master).toBeFocused();

	// Klik di luar menu juga menutupnya.
	await master.click();
	await page.getByRole('heading', { level: 1 }).click({ position: { x: 4, y: 4 } });
	await expect(menu.getByRole('link', { name: en.navCustomers })).toHaveCount(0);
});

test('D-246: menu akun berisi kata sandi dan Tentang, dan menu lebar tidak keluar dari layar', async ({ page }) => {
	await page.setViewportSize({ width: 1024, height: 768 });
	await logIn(page);

	// Bantuan dan Laporkan masalah tetap terlihat tanpa membuka menu apa pun (D-205).
	await expect(page.getByRole('link', { name: en.navHelp, exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: en.reportProblem, exact: true })).toBeVisible();

	const account = page.getByRole('button', { name: admin.name, exact: true });
	await expect(page.getByRole('link', { name: en.navAccount, exact: true })).toHaveCount(0);
	await account.click();
	await expect(page.getByRole('link', { name: en.navAccount, exact: true })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('link', { name: en.navAccount, exact: true })).toHaveCount(0);
	await expect(account).toBeFocused();
	await account.click();
	await page.getByRole('link', { name: en.navAbout, exact: true }).click();
	await expect(page).toHaveURL('/about');

	// Kelompok paling lebar (tiga bagian) tetap utuh di layar 1024px.
	for (const group of [en.navGroupMaster, en.navGroupAdmin]) {
		await mainMenu(page).getByRole('button', { name: group, exact: true }).click();
		const box = await page.locator('.popup').boundingBox();
		expect(box!.x, group).toBeGreaterThanOrEqual(0);
		expect(box!.x + box!.width, group).toBeLessThanOrEqual(1024);
	}
});
