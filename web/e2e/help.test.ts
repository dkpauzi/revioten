// Test E2E halaman Help (D-141): buku panduan pengguna di dalam aplikasi,
// dua bahasa, dengan nama tombol dari katalog layar dan gambar yang dimuat.
import { expect, test } from '@playwright/test';
import { helpEn } from '../src/lib/help/en.ts';
import { helpId } from '../src/lib/help/id.ts';
import { en } from '../src/lib/i18n/en.ts';
import { id } from '../src/lib/i18n/id.ts';
import { fitsPhone, logIn } from './helpers.ts';

test('halaman Help menampilkan panduan, gambar, dan ikut berganti bahasa', async ({ page }) => {
	await logIn(page);
	await page.getByRole('link', { name: en.navHelp, exact: true }).click();
	await expect(page).toHaveURL('/help');
	await expect(page.getByRole('heading', { name: helpEn.title, level: 1 })).toBeVisible();

	// Setiap bab ada, dan daftar isi menuju babnya.
	for (const [n, chapter] of helpEn.chapters.entries()) {
		await expect(page.getByRole('heading', { name: `${n + 1}. ${chapter.title}`, exact: true })).toBeVisible();
	}
	await page.getByRole('link', { name: helpEn.chapters.find((c) => c.id === 'accounts')!.title, exact: true }).click();
	await expect(page).toHaveURL('/help#accounts');
	await expect(page.locator('#accounts')).toBeInViewport();

	// Nama tombol di langkah diambil dari katalog layar.
	await expect(page.locator('#accounts')).toContainText(en.accountCreate);
	await expect(page.locator('#accounts strong', { hasText: en.accountCopyPassword })).toBeVisible();

	// Semua gambar benar-benar dimuat (file ada di static/help/en).
	const images = page.locator('figure img');
	await expect(images).toHaveCount(helpEn.chapters.filter((c) => c.image).length);
	for (const image of await images.all()) {
		await image.scrollIntoViewIfNeeded();
		await expect.poll(() => image.evaluate((el: HTMLImageElement) => el.complete && el.naturalWidth > 0)).toBe(true);
	}

	// Bahasa Indonesia: judul, nama tombol, dan alamat gambar ikut berganti.
	await page.getByRole('group', { name: en.languageLabel }).getByRole('button', { name: 'ID' }).click();
	await expect(page.getByRole('heading', { name: helpId.title, level: 1 })).toBeVisible();
	await expect(page.locator('#accounts')).toContainText(id.accountCreate);
	await expect(images.first()).toHaveAttribute('src', '/help/id/login.png');
	await page.getByRole('group', { name: id.languageLabel }).getByRole('button', { name: 'EN' }).click();
});

test('D-260: tiga jalur kerja menampilkan langkah berurutan dan menuju babnya', async ({ page }) => {
	await logIn(page);
	await page.goto('/help');
	const paths = page.getByRole('navigation', { name: helpEn.pathsTitle });
	await expect(paths.getByRole('link')).toHaveCount(3);

	// Tanpa pilihan, jalur pertama yang tampil. Jalur lain tersembunyi.
	const [fresh, revision, legacy] = helpEn.paths;
	await expect(page.getByRole('heading', { name: fresh.name, level: 2 })).toBeVisible();
	await expect(page.getByRole('heading', { name: revision.name, level: 2 })).toBeHidden();

	// Memilih jalur mengganti langkahnya, alamatnya, dan tanda pilihannya.
	for (const path of [revision, legacy]) {
		await paths.getByRole('link', { name: path.name }).click();
		await expect(page).toHaveURL(`/help#${path.id}`);
		await expect(paths.getByRole('link', { name: path.name })).toHaveAttribute('aria-current', 'true');
		const section = page.locator(`#${path.id}`);
		for (const step of path.steps) {
			await expect(section.getByRole('heading', { name: step.title, exact: true })).toBeVisible();
		}
		await expect(page.getByRole('heading', { name: fresh.name, level: 2 })).toBeHidden();
	}
	await expect(page.locator('#path-legacy .badge', { hasText: en.legacyStateToVerify })).toHaveAttribute('data-legacy', 'to_verify');

	// Rincian satu langkah menuju babnya, dan tombol Kembali membuka jalurnya lagi.
	const check = helpEn.chapters.find((c) => c.id === 'legacy-check')!;
	await page.locator('#path-legacy').getByRole('link', { name: check.title }).click();
	await expect(page).toHaveURL('/help#legacy-check');
	await expect(page.locator('#legacy-check')).toBeInViewport();
	await page.goBack();
	await expect(page).toHaveURL('/help#path-legacy');

	// Alamat satu jalur bisa dibuka langsung.
	await page.goto('/about');
	await page.goto('/help#path-revision');
	await expect(page.getByRole('heading', { name: revision.name, level: 2 })).toBeVisible();

	// Di HP: tidak bergeser ke samping, dan jalur yang dipilih terlihat.
	await fitsPhone(page);
	await page.setViewportSize({ width: 375, height: 812 });
	await page.evaluate(() => window.scrollTo(0, 0));
	await paths.getByRole('link', { name: legacy.name }).click();
	await expect(page.getByRole('heading', { name: legacy.name, level: 2 })).toBeInViewport();
});
