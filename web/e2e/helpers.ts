// Langkah bersama untuk test E2E.
import { expect, test, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { menuGroupOf } from '../src/lib/menu.ts';
import type { MessageKey } from '../src/lib/i18n/index.ts';
import { admin, master } from './account.mjs';
import { deflateSync } from 'node:zlib';

// logIn membuka halaman login dan masuk sebagai admin uji. Bila password
// diberikan, password itu yang dipakai (misalnya setelah password diganti).
export async function logIn(page: Page, password: string = admin.password): Promise<void> {
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill(admin.login);
	await page.getByLabel(en.loginPassword).fill(password);
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
}

// logOut menekan Log out dan menunggu sampai halaman login tampil. Tanpa
// menunggu, langkah berikutnya bisa bertabrakan dengan pindah halaman yang
// masih berjalan (terlihat di Windows, 8 November 2026).
export async function logOut(page: Page): Promise<void> {
	await page.getByRole('button', { name: en.logout }).click();
	// Permintaan yang masih berjalan saat logout bisa mendapat 401 dan menambah
	// ?next= ke alamat login; keduanya berarti sudah keluar.
	await expect(page).toHaveURL(/\/login(\?.*)?$/);
}

// mainMenu adalah menu atas berkelompok (D-127).
export function mainMenu(page: Page) {
	return page.getByRole('navigation', { name: en.navMain });
}

// openFromMenu membuka satu halaman lewat menu atas, misalnya 'navCustomers'.
// Kelompoknya dicari dari susunan menu sendiri (menu.ts), jadi test tidak
// berubah saat halaman pindah kelompok (D-246). Kelompok yang isinya tinggal
// satu halaman untuk akun ini tampil sebagai tautan langsung.
export async function openFromMenu(page: Page, item: MessageKey): Promise<void> {
	const group = menuGroupOf(item);
	if (!group) throw new Error(`${item} tidak ada di menu`);
	// Tepat sesudah login, menu sudah tampil sebelum halaman berpindah ke Home.
	// Perpindahan itu menutup menu yang baru dibuka, jadi ditunggu dulu.
	await page.waitForURL((url) => url.pathname !== '/login');
	const menu = mainMenu(page);
	const button = menu.getByRole('button', { name: en[group], exact: true });
	const link = menu.getByRole('link', { name: en[item], exact: true });
	await expect(button.or(link).first()).toBeVisible();
	if (await button.isVisible()) {
		await button.click();
	}
	const href = (await link.getAttribute('href')) ?? '';
	await link.click();
	// Tunggu sampai halaman tujuan benar-benar terbuka. Tanpa ini, langkah
	// berikutnya bisa mengenai halaman lama yang punya label sama (misalnya
	// pilihan Customer di Process templates dan di Documents).
	await page.waitForURL((url) => url.pathname === href);
}

// openImport membuka halaman import lewat tombol di halaman asalnya, misalnya
// openImport(page, 'navProcesses', 'processesImportLink') (D-246).
export async function openImport(page: Page, from: MessageKey, link: MessageKey): Promise<void> {
	await openFromMenu(page, from);
	await page.getByRole('link', { name: en[link], exact: true }).click();
	await page.waitForURL((url) => url.pathname.endsWith('/import'));
}

// ensureProjectGroup memastikan Project Group dengan kode itu ada, lewat API
// dari browser yang sudah login sebagai admin (M1.4). Customer baru wajib
// dialokasikan ke satu Project Group (D-54).
export async function ensureProjectGroup(page: Page, code: string): Promise<void> {
	await page.evaluate(async (code) => {
		const list = await (await fetch('/api/v1/project-groups')).json();
		if (!list.items.some((g: { code: string }) => g.code === code)) {
			await fetch('/api/v1/project-groups', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ code, name: `Project Group ${code}` })
			});
		}
	}, code);
}

// createWorkAccount membuat akun kerja untuk orang baru lewat API, dari
// browser yang sudah login sebagai admin, lalu mengembalikan password
// sementaranya (M1.2). roles berisi ID peran, misalnya 'template_maintainer'.
export async function createWorkAccount(
	page: Page,
	personName: string,
	login: string,
	roles: string[]
): Promise<string> {
	return page.evaluate(
		async ({ personName, login, roles }) => {
			const response = await fetch('/api/v1/accounts', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					person_name: personName,
					kind: 'work',
					login,
					roles: roles.map((role) => ({ role, scope: 'all' }))
				})
			});
			return (await response.json()).temporary_password as string;
		},
		{ personName, login, roles }
	);
}

// logInFirstTime masuk dengan password sementara akun baru dan langsung
// menggantinya, karena akun baru wajib ganti password dulu (E-08).
export async function logInFirstTime(
	page: Page,
	login: string,
	temporary: string,
	newPassword: string
): Promise<void> {
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill(login);
	await page.getByLabel(en.loginPassword).fill(temporary);
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page).toHaveURL('/account/password');
	await page.getByLabel(en.passwordCurrent, { exact: true }).fill(temporary);
	await page.getByLabel(en.passwordNew, { exact: true }).fill(newPassword);
	await page.getByLabel(en.passwordConfirm, { exact: true }).fill(newPassword);
	await page.getByRole('button', { name: en.passwordSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.passwordChanged);
}

// logInAsMaster masuk sebagai akun PPAP Engineer bersama, pengurus master data
// sejak D-209. Akun dibuat admin pada pemakaian pertama di satu putaran test
// (database E2E selalu baru), lalu password sementaranya langsung diganti.
export async function logInAsMaster(page: Page): Promise<void> {
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill(master.login);
	await page.getByLabel(en.loginPassword).fill(master.password);
	await page.getByRole('button', { name: en.loginSubmit }).click();
	const done = page.getByRole('button', { name: en.logout });
	await expect(done.or(page.getByRole('alert'))).toBeVisible();
	if (await done.isVisible()) {
		return;
	}
	await logIn(page);
	const temporary = await createWorkAccount(page, master.name, master.login, ['ppap_engineer']);
	await logOut(page);
	await logInFirstTime(page, master.login, temporary, master.password);
	await page.goto('/');
	await expect(done).toBeVisible();
}

// asMaster menjalankan langkah master data sebagai PPAP Engineer (D-209) di
// jendela browser terpisah, lalu menutupnya. Sesi di page (misalnya admin)
// tidak berubah, jadi test bisa lanjut seperti sebelumnya.
export async function asMaster<T>(page: Page, steps: (master: Page) => Promise<T>): Promise<T> {
	const browser = page.context().browser();
	if (!browser) throw new Error('browser tidak tersedia');
	const context = await browser.newContext({ baseURL: test.info().project.use.baseURL });
	try {
		const master = await context.newPage();
		await logInAsMaster(master);
		return await steps(master);
	} finally {
		await context.close();
	}
}

// tool adalah tombol di toolbar workbook dokumen (D-145, C1).
export function tool(page: Page, name: string) {
	return page.getByRole('toolbar', { name: en.wbToolbar }).getByRole('button', { name, exact: true });
}

// openTool membuka panel di laci samping lewat toolbar workbook. Bila laci itu
// sudah terbuka, tidak ada yang berubah.
export async function openTool(page: Page, name: string): Promise<void> {
	const button = tool(page, name);
	if ((await button.getAttribute('aria-pressed')) !== 'true') {
		await button.click();
	}
	await expect(drawerOf(page, name)).toBeVisible();
}

// drawerOf adalah laci workbook yang judulnya name.
export function drawerOf(page: Page, name: string) {
	return page.locator('aside.drawer').filter({ has: page.locator('.drawer-title', { hasText: new RegExp(`^${name}$`) }) });
}

// tinyPNG membuat PNG 2 x 2 piksel abu-abu tanpa pustaka gambar.
export function tinyPNG(): Buffer {
	const crcTable = Array.from({ length: 256 }, (_, n) => {
		let c = n;
		for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
		return c >>> 0;
	});
	const crc = (buf: Buffer) => {
		let c = 0xffffffff;
		for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
		return (c ^ 0xffffffff) >>> 0;
	};
	const chunk = (type: string, data: Buffer) => {
		const len = Buffer.alloc(4);
		len.writeUInt32BE(data.length);
		const body = Buffer.concat([Buffer.from(type), data]);
		const sum = Buffer.alloc(4);
		sum.writeUInt32BE(crc(body));
		return Buffer.concat([len, body, sum]);
	};
	const ihdr = Buffer.alloc(13);
	ihdr.writeUInt32BE(2, 0);
	ihdr.writeUInt32BE(2, 4);
	ihdr[8] = 8; // kedalaman bit
	ihdr[9] = 0; // abu-abu
	const raw = Buffer.from([0, 128, 128, 0, 128, 128]); // dua baris, filter 0
	return Buffer.concat([
		Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
		chunk('IHDR', ihdr),
		chunk('IDAT', deflateSync(raw)),
		chunk('IEND', Buffer.alloc(0))
	]);
}

// fitsPhone memastikan halaman yang terbuka tidak bergeser ke samping di HP
// (375px), untuk formulir yang tidak terlihat admin di responsive.test.ts.
export async function fitsPhone(page: Page): Promise<void> {
	const before = page.viewportSize();
	await page.setViewportSize({ width: 375, height: 812 });
	const { scroll, client } = await page.evaluate(() => ({
		scroll: document.documentElement.scrollWidth,
		client: document.documentElement.clientWidth
	}));
	expect(scroll, `${page.url()} bergeser ke samping`).toBeLessThanOrEqual(client);
	if (before) {
		await page.setViewportSize(before);
	}
}

// wrongShapes mengembalikan bagian halaman yang melanggar aturan bentuk D-246:
// ungu berarti bisa ditekan, dan yang bisa ditekan berkotak atau bergaris bawah.
// Menu atas, tab, dan pilihan bersebelahan dikecualikan: bentuknya sudah
// menandai bahwa bagian itu bisa ditekan, dan nama halaman aktifnya memang
// tidak bertanda.
export async function wrongShapes(page: Page): Promise<string[]> {
	return page.evaluate(() => {
		const group = 'nav, .brand, .segmented, [role="tablist"], [role="group"][aria-label="Language"]';
		const seen = (e: Element) => {
			const box = e.getBoundingClientRect();
			return box.width > 1 && box.height > 1 && getComputedStyle(e).visibility !== 'hidden' && !e.closest('.visually-hidden');
		};
		const clear = (color: string) => color === 'transparent' || /, 0\)$/.test(color);
		const name = (e: Element) => `${e.tagName.toLowerCase()} "${(e.textContent ?? '').trim().replace(/\s+/g, ' ').slice(0, 40)}"`;
		const purple = ['rgb(67, 56, 202)', 'rgb(55, 48, 163)', 'rgb(89, 37, 220)'];
		const wrong: string[] = [];

		for (const e of document.querySelectorAll('a[href], button, summary')) {
			if (!seen(e) || e.closest(group)) continue;
			const style = getComputedStyle(e);
			const framed = parseFloat(style.borderTopWidth) > 0 && !clear(style.borderTopColor);
			const underlined = style.textDecorationLine.includes('underline');
			// Tombol ikon tanpa teks (mata di kolom kata sandi) cukup berwarna ungu.
			const icon = (e.textContent ?? '').trim() === '' && purple.includes(style.color);
			if (!framed && !underlined && !icon) wrong.push(`${name(e)} tidak berkotak dan tidak bergaris bawah`);
		}

		// Teks ungu di luar sesuatu yang bisa ditekan.
		for (const e of document.querySelectorAll('header *, main *')) {
			if (!seen(e) || e.closest('a, button, summary, label, svg')) continue;
			const ownText = [...e.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && (n.textContent ?? '').trim() !== '');
			if (ownText && purple.includes(getComputedStyle(e).color)) wrong.push(`${name(e)} ungu tetapi tidak bisa ditekan`);
		}
		return [...new Set(wrong)];
	});
}
