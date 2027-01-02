// Test E2E D-246: bentuk tombol, tautan, dan label status. Aturannya satu:
// ungu berarti bisa ditekan. Tombol selalu berkotak, tautan selalu bergaris
// bawah, dan teks atau label yang tidak bisa ditekan tidak pernah ungu.
// Berjalan sesudah m5 sampai m7, yang sudah membuat dokumen dan perubahan.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { asMaster, logIn, wrongShapes } from './helpers.ts';

// Halaman yang diperiksa. Halaman baru ditambahkan ke sini.
const adminPages = ['/', '/admin/health', '/admin/accounts', '/admin/accounts/import', '/admin/roles', '/admin/service-accounts', '/admin/audit', '/admin/settings', '/admin/notifications', '/about', '/account/password'];
const workPages = ['/', '/documents', '/changes', '/yokoten', '/signatures', '/dashboard', '/documents/released', '/periodic-reviews', '/performance', '/numbers', '/numbers/import', '/migration/import', '/migration/correct', '/format-templates', '/format-templates/new', '/process-templates', '/process-templates/import', '/form-sets', '/form-sets/new', '/processes', '/processes/import', '/referenced-documents', '/print-layouts', '/customers', '/customers/import', '/models', '/document-types', '/change-types', '/positions', '/approval-routes', '/document-settings', '/requests', '/requests/new', '/help'];

async function checkPages(page: Page, paths: string[]): Promise<void> {
	const wrong: string[] = [];
	for (const path of paths) {
		await page.goto(path);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		await page.waitForLoadState('networkidle');
		wrong.push(...(await wrongShapes(page)).map((text) => `${path}: ${text}`));
	}
	expect(wrong).toEqual([]);
}

test('D-246: di halaman admin, semua yang bisa ditekan terlihat bisa ditekan', async ({ page }) => {
	test.setTimeout(90_000);
	await logIn(page);
	await checkPages(page, adminPages);
});

test('D-246: di halaman kerja, semua yang bisa ditekan terlihat bisa ditekan', async ({ page }) => {
	test.setTimeout(180_000);
	await asMaster(page, async (work) => {
		await checkPages(work, workPages);

		// Halaman satu dokumen, satu perubahan, dan satu dokumen terbit.
		const inside = await work.evaluate(async () => {
			const get = async (path: string) => (await fetch(`/api/v1${path}`)).json();
			for (const customer of (await get('/customers')).items) {
				const documents = (await get(`/documents?customer_id=${customer.id}`)).items ?? [];
				const changes = (await get(`/changes?customer_id=${customer.id}`)).items ?? [];
				if (documents.length > 0 && changes.length > 0) {
					return [`/documents/view?id=${documents[0].id}`, `/changes/view?id=${changes[0].id}`];
				}
			}
			return [];
		});
		expect(inside).toHaveLength(2);
		await checkPages(work, inside);

		// Setiap tombol toolbar dokumen berkotak dan berikon.
		await work.goto(inside[0]);
		const buttons = work.getByRole('toolbar', { name: en.wbToolbar }).getByRole('button');
		await expect(buttons.first()).toBeVisible();
		for (const button of await buttons.all()) {
			await expect(button.locator('svg')).toHaveCount(1);
		}

		// Panel di laci samping mengikuti aturan yang sama.
		for (const button of await buttons.all()) {
			if ((await button.getAttribute('aria-pressed')) === null) continue;
			await button.click();
			const drawer = work.locator('aside.drawer');
			if (await drawer.isVisible()) {
				expect(await wrongShapes(work), (await drawer.locator('.drawer-title').textContent()) ?? '').toEqual([]);
			}
			await button.click();
		}
	});
});
