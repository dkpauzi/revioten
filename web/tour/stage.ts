// Panggung tur: pita keterangan, kecepatan, dan langkah yang dipakai bersama
// oleh semua bagian tur (setup, dokumen baru, revisi, dokumen lama, admin).
import { expect, type Locator, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { pathsId } from '../src/lib/help/paths-id.ts';
import { logOut, mainMenu, openFromMenu, openTool } from '../e2e/helpers.ts';
import { captionId, hide, setCamera, show } from './act.ts';
import { customerLabel, type Person, type Step } from './data.ts';

// Kecepatan tur (TOUR_SPEED). Keterangan ditahan menurut panjang teksnya,
// supaya keterangan panjang sempat dibaca dan yang pendek tidak menunggu lama.
const speeds = {
	slow: { perLetter: 65, least: 4000, before: 1200, after: 700, typing: 60 },
	normal: { perLetter: 40, least: 2500, before: 700, after: 300, typing: 25 },
	fast: { perLetter: 0, least: 0, before: 0, after: 0, typing: 0 }
};
export const speedName = (process.env.TOUR_SPEED || 'normal') as keyof typeof speeds;
if (!(speedName in speeds)) {
	throw new Error(`TOUR_SPEED=${speedName} tidak dikenal. Pilihannya: ${Object.keys(speeds).join(', ')}.`);
}
const speed = speeds[speedName];

// watched berarti bagian ini ditonton. Bagian yang hanya menyiapkan data untuk
// jalur lain berjalan tanpa jeda, tanpa sorotan, dan tanpa penjelasan.
let watched = true;

// Langkah jalur Bantuan yang sudah dijelaskan, per jalur.
const told = new Map<string, Set<number>>();

// startPart memulai satu bagian tur di halaman baru.
export function startPart(page: Page, isWatched: boolean): void {
	watched = isWatched;
	told.clear();
	setCamera(page, watched ? speed.before : 0, watched ? speed.after : 0);
}

// say menampilkan keterangan di pita, lalu menunggu sampai sempat dibaca.
// Pita ini hanya ditambahkan tur; aplikasinya sendiri tidak punya pita ini.
// at adalah bagian layar yang dijelaskan: digulir ke tengah dan disorot selama
// keterangannya dibaca.
export async function say(page: Page, label: string, text: string, at?: Locator): Promise<void> {
	if (at) {
		await expect(at.first()).toBeVisible();
	}
	const shown = watched ? { label, text } : { label: 'Menyiapkan data', text: 'Bagian ini dikerjakan cepat, supaya jalur yang Anda pilih bisa dimulai.' };
	await page.evaluate(
		({ id, label, text }) => {
			let bar = document.getElementById(id);
			if (!bar) {
				bar = document.createElement('div');
				bar.id = id;
				bar.style.cssText =
					'position:fixed;left:50%;transform:translateX(-50%);z-index:2147483647;' +
					'width:min(1100px,calc(100vw - 32px));padding:16px 24px;border-radius:12px;' +
					'background:rgba(17,24,39,.96);color:#ffffff;font:500 19px/1.45 system-ui,sans-serif;' +
					'white-space:normal;overflow-wrap:anywhere;pointer-events:none;box-shadow:0 8px 28px rgba(0,0,0,.35)';
				document.body.appendChild(bar);
			}
			// Di bawah layar, supaya menu atas terlihat. Halaman dokumen punya tab
			// sheet di bawah, jadi di sana pitanya di atas.
			const onTop = document.querySelector('.workbook') !== null;
			bar.style.top = onTop ? '12px' : 'auto';
			bar.style.bottom = onTop ? 'auto' : '12px';
			bar.textContent = '';
			const title = document.createElement('strong');
			title.textContent = label;
			title.style.cssText = 'display:block;color:#a5b4fc;font-size:15px';
			bar.append(title, text);
		},
		{ id: captionId, ...shown }
	);
	if (watched && at) {
		await show(at.first());
	}
	if (watched) {
		await page.waitForTimeout(Math.max(speed.least, text.length * speed.perLetter));
	}
	if (watched && at) {
		await hide(page);
	}
}

// tell menjelaskan satu langkah jalur Bantuan. Nama jalur, jumlah langkah, dan
// judul langkahnya dibaca dari halaman Bantuan (paths-id.ts), jadi tur dan
// Bantuan selalu menyebut urutan yang sama (D-261).
export async function tell(page: Page, pathId: string, step: number, text: string, at?: Locator): Promise<void> {
	const path = pathsId.find((p) => p.id === pathId);
	const title = path?.steps[step - 1]?.title;
	if (!path || !title) {
		throw new Error(`Jalur ${pathId} tidak punya langkah ${step} di paths-id.ts`);
	}
	told.set(pathId, (told.get(pathId) ?? new Set()).add(step));
	await say(page, `${path.name} · langkah ${step} dari ${path.steps.length} · ${title}`, text, at);
}

// expectAllTold gagal bila ada langkah di Bantuan yang tidak diputar tur,
// misalnya sesudah Bantuan mendapat langkah baru.
export function expectAllTold(pathId: string): void {
	const path = pathsId.find((p) => p.id === pathId);
	const missing = (path?.steps ?? []).map((s, i) => ({ step: i + 1, title: s.title })).filter((s) => !told.get(pathId)?.has(s.step));
	expect(missing, `langkah ${pathId} di Bantuan yang belum ada di tur`).toEqual([]);
}

// ---------- Akun ----------

// Password sementara akun yang belum pernah login, per nama login.
const temporaries = new Map<string, string>();

// createAccount mengisi formulir akun kerja di halaman Accounts. Password
// sementaranya disimpan untuk login pertama.
export async function createAccount(page: Page, who: Person, role: string): Promise<void> {
	const form = page.locator('main form').first();
	await form.getByLabel(en.accountPersonNew).check();
	await form.getByLabel(en.accountPersonName).fill(who.name);
	await form.getByLabel(en.accountKindWork).check();
	await form.getByLabel(en.accountLogin).fill(who.login);
	await form.getByLabel(role, { exact: true }).check();
	await form.getByRole('button', { name: en.accountCreate }).click();
	const notice = page.getByRole('status');
	await expect(notice).toContainText(en.accountTemporaryPassword.replace('{login}', who.login));
	temporaries.set(who.login, (await notice.locator('code').textContent()) ?? '');
}

// enter keluar dari akun sebelumnya, lalu masuk sebagai who. Akun yang belum
// pernah login langsung mengganti password sementaranya.
export async function enter(page: Page, who: { login: string; password: string }): Promise<void> {
	if (await page.getByRole('button', { name: en.logout }).isVisible()) {
		await logOut(page);
	} else {
		await page.goto('/login');
	}
	const temporary = temporaries.get(who.login);
	await page.getByLabel(en.loginName).fill(who.login);
	await page.getByLabel(en.loginPassword).fill(temporary ?? who.password);
	await page.getByRole('button', { name: en.loginSubmit }).click();
	if (temporary === undefined) {
		await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
		await page.waitForURL((url) => url.pathname !== '/login');
		return;
	}
	await expect(page).toHaveURL('/account/password');
	await page.getByLabel(en.passwordCurrent, { exact: true }).fill(temporary);
	await page.getByLabel(en.passwordNew, { exact: true }).fill(who.password);
	await page.getByLabel(en.passwordConfirm, { exact: true }).fill(who.password);
	await page.getByRole('button', { name: en.passwordSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.passwordChanged);
	temporaries.delete(who.login);
}

// ---------- Halaman ----------

export async function openHome(page: Page): Promise<void> {
	await mainMenu(page).getByRole('link', { name: en.navHome, exact: true }).click();
	await page.waitForURL((url) => url.pathname === '/');
}

// task adalah satu baris di Waiting for you.
export function task(page: Page, text: string): Locator {
	return page.locator('.tasks li', { hasText: text });
}

// openTask membuka satu tugas di Waiting for you lewat tombol Open.
export async function openTask(page: Page, text: string): Promise<void> {
	await task(page, text).getByRole('link', { name: en.homeOpen }).click();
}

// chooseCustomer memilih customer tur di halaman yang sedang terbuka.
export async function chooseCustomer(page: Page): Promise<void> {
	await page.getByLabel(en.documentCustomer, { exact: true }).selectOption({ label: customerLabel });
}

export async function openDocument(page: Page, number: string): Promise<void> {
	await openFromMenu(page, 'navDocuments');
	await chooseCustomer(page);
	await page.getByRole('link', { name: number, exact: true }).click();
	await onDocument(page, number);
}

export async function onDocument(page: Page, number: string): Promise<void> {
	await expect(page.getByRole('heading', { name: number, level: 1 })).toBeVisible();
}

// sheet adalah tab di bagian bawah workbook: PFD, PFMEA, CP, atau Check.
export function sheet(page: Page, name: string): Locator {
	return page.getByRole('navigation', { name: en.documentSheets }).getByRole('link', { name, exact: true });
}

// panel adalah bagian halaman yang judulnya name, misalnya Print di laci.
export function panel(page: Page, name: string): Locator {
	return page.locator('section', { has: page.getByRole('heading', { name, exact: true }) });
}

// accept menjawab OK pada pertanyaan konfirmasi berikutnya.
export function accept(page: Page): void {
	page.once('dialog', (dialog) => dialog.accept());
}

// pdf adalah berkas PDF contoh yang sangat kecil.
export function pdf(name: string) {
	return { name, mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 contoh') };
}

// ---------- Tabel dokumen ----------

export function tableRows(page: Page): Locator {
	return page.locator('.workbook .tabulator-row');
}

// columnOf mencari ID kolom dokumen yang terbuka dari kunci kolomnya, misalnya
// 'sample_frequency'. Nomor langkah dan proses adalah atribut baris.
async function columnOf(page: Page, key: string): Promise<string> {
	if (key === '_operation' || key === '_process') {
		return key;
	}
	return page.evaluate(async (key) => {
		const id = new URL(location.href).searchParams.get('id');
		const doc = await (await fetch(`/api/v1/documents/${id}`)).json();
		const format = await (await fetch(`/api/v1/format-template-versions/${doc.format_version_id}`)).json();
		return format.fields.find((f: { key?: string }) => f.key === key).id as string;
	}, key);
}

// saved menunggu server menyimpan baris yang diubah oleh edit.
async function saved(page: Page, edit: () => Promise<void>): Promise<void> {
	const response = page.waitForResponse((r) => r.request().method() === 'PUT' && /\/documents\/[^/]+\/rows\/[^/]+$/.test(new URL(r.url()).pathname));
	await edit();
	expect((await response).ok()).toBe(true);
}

// typeCell mengetik isi baru di satu sel, lalu keluar dari sel itu.
export async function typeCell(page: Page, row: Locator, key: string, text: string): Promise<void> {
	const cell = row.locator(`.tabulator-cell[tabulator-field="${await columnOf(page, key)}"]`);
	await saved(page, async () => {
		await cell.click();
		await page.keyboard.press('ControlOrMeta+a');
		await page.keyboard.type(text, { delay: watched ? speed.typing : 0 });
		await page.getByRole('heading', { name: en.documentRowsTitle, exact: true }).click();
	});
	await expect(cell).toHaveText(text);
}

// pickCell memilih isi sel yang berupa daftar, misalnya proses.
export async function pickCell(page: Page, row: Locator, key: string, text: string): Promise<void> {
	const cell = row.locator(`.tabulator-cell[tabulator-field="${await columnOf(page, key)}"]`);
	await saved(page, async () => {
		await cell.click();
		await page.locator('.tabulator-edit-list-item', { hasText: new RegExp(`^${text}$`) }).click();
	});
	await expect(cell).toHaveText(text);
}

// fillSteps mengisi langkah PFD ke baris dokumen yang terbuka lewat API: baris
// kosong yang sudah ada diisi, kekurangannya ditambahkan. Di tur, beberapa
// baris pertama diketik di layar; sisanya lewat sini supaya tidak berulang.
export async function fillSteps(page: Page, steps: Step[]): Promise<void> {
	const statuses = await page.evaluate(async (steps) => {
		const send = (method: string, path: string, body: object) =>
			fetch(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then((r) => r.status);
		const id = new URL(location.href).searchParams.get('id');
		const doc = await (await fetch(`/api/v1/documents/${id}`)).json();
		const format = await (await fetch(`/api/v1/format-template-versions/${doc.format_version_id}`)).json();
		const processes = (await (await fetch('/api/v1/processes')).json()).items as { id: string; name: string }[];
		const field = (key: string) => format.fields.find((f: { key?: string }) => f.key === key).id as string;
		const symbol = field('flow_symbol');
		const ng = field('ng_disposition');
		const out: number[] = [];
		for (const [i, step] of steps.entries()) {
			const body = {
				operation_number: step.operation,
				process_id: processes.find((p) => p.name === step.process)!.id,
				content: step.ng ? { [symbol]: step.symbol, [ng]: step.ng } : { [symbol]: step.symbol }
			};
			const row = doc.rows[i];
			out.push(
				row
					? await send('PUT', `/api/v1/documents/${id}/rows/${row.id}`, { ...body, version: row.version })
					: await send('POST', `/api/v1/documents/${id}/rows`, body)
			);
		}
		return out;
	}, steps);
	expect(statuses.every((s) => s === 200 || s === 201), `status ${statuses.join(', ')}`).toBe(true);
	await page.reload();
	await expect(tableRows(page)).toHaveCount(steps.length);
}

// ---------- Tanda tangan dan rilis ----------

// uploadScan mengunggah scan kertas bertanda tangan di panel Revisions.
export async function uploadScan(page: Page, file: string): Promise<void> {
	await openTool(page, en.revisions);
	const revisions = panel(page, en.revisions);
	await revisions.getByLabel(en.scanUpload).setInputFiles(pdf(file));
	await revisions.getByRole('button', { name: en.scanUploadButton }).click();
	await expect(revisions.getByRole('status')).toHaveText(en.scanUploaded.replace('{file}', file));
}

// recordRelease mencatat rilis revisi yang sedang terbuka.
export async function recordRelease(page: Page, revision: string): Promise<void> {
	await openTool(page, en.revisions);
	accept(page);
	await page.getByRole('button', { name: en.revisionRelease.replace('{revision}', revision) }).click();
	await expect(page.getByText(en.documentNoDraft)).toBeVisible();
}

// choosePurpose memilih tujuan cetak di panel Print. Daftar revisinya harus
// selesai dimuat dulu, karena saat itu tujuannya diisi ulang oleh panelnya.
export async function choosePurpose(print: Locator, purpose: 'signature' | 'controlled'): Promise<void> {
	await expect(print.getByRole('button', { name: en.printExcel, exact: true })).toBeEnabled();
	await print.getByLabel(en.printPurpose, { exact: true }).selectOption(purpose);
}

// download menunggu berkas yang diunduh oleh press, lalu mengembalikan namanya.
export async function download(page: Page, press: () => Promise<void>): Promise<string> {
	const file = page.waitForEvent('download', { timeout: 60_000 });
	await press();
	return (await file).suggestedFilename();
}
