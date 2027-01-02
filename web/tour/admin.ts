// Sesudah dokumen berjalan: laporan, review berkala, nomor yang batal, dan
// pekerjaan admin. Bagian ini bukan jalur di Bantuan; rinciannya ada di
// bab-bab halaman itu. Memakai dokumen yang terbit di jalur dokumen baru.
import { expect, type Page, type PlaywrightWorkerArgs } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from '../e2e/account.mjs';
import { openFromMenu } from '../e2e/helpers.ts';
import { customer, customerLabel, people } from './data.ts';
import { numbers } from './new-document.ts';
import { chooseCustomer, enter, openHome, say } from './stage.ts';

const problem = 'Contoh laporan: kolom tanggal terlalu sempit di layar HP';

export async function reportsAndAdmin(page: Page, playwright: PlaywrightWorkerArgs['playwright']): Promise<void> {
	await reports(page);
	await voidNumber(page);
	await reportProblem(page);
	await health(page);
	await otherSystems(page, playwright);
	await notifications(page);
	await auditLog(page);
}

async function reports(page: Page): Promise<void> {
	const label = 'Sesudah berjalan 1 · Laporan';
	await enter(page, people.engineer);
	await openFromMenu(page, 'navReleasedDocuments');
	await chooseCustomer(page);
	await expect(page.getByRole('link', { name: numbers.cp, exact: true })).toBeVisible();
	await say(page, label, 'Documents > Released documents. Setiap akun membaca revisi yang berlaku di sini, juga akun tanpa peran kerja. Draft tidak pernah tampil.');
	await openFromMenu(page, 'navPeriodicReviews');
	await page.getByRole('button', { name: en.reviewTabAll, exact: true }).click();
	// Satu baris per set dokumen, dengan nomor yang diringkas.
	await expect(page.getByRole('link', { name: 'SH/SF/SC-CH-001', exact: true })).toBeVisible();
	await say(page, label, 'Changes > 3-year review. Dokumen yang hampir atau sudah tiga tahun tidak ditinjau diberi peringatan di Home, dasbor, dan email. Model yang sudah EOL tidak ikut.');
	await openFromMenu(page, 'navDashboard');
	await expect(page.getByRole('heading', { name: en.dashboardTitle, level: 1 })).toBeVisible();
	await say(page, label, 'Reports > Dashboard. Angkanya dihitung dari data: baris yang mengikuti template, status dokumen, waktu revisi, dan usaha migrasi.');
	await openFromMenu(page, 'navPerformance');
	await expect(page.getByRole('heading', { name: en.performanceReceived, exact: true })).toBeVisible();
	await say(page, label, 'Reports > PPAP performance. Angka per minggu, bulan, atau tahun, dan bisa diunduh sebagai Excel.');
}

async function voidNumber(page: Page): Promise<void> {
	const label = 'Sesudah berjalan 2 · Nomor yang batal';
	await openFromMenu(page, 'navNumbers');
	await expect(page.getByRole('button', { name: en.numberRegister, exact: true })).toBeVisible();
	await page.getByLabel(en.numberCustomer, { exact: true }).first().selectOption({ label: customerLabel });
	await page.getByRole('button', { name: en.numberRegister, exact: true }).click();
	const status = page.getByRole('status');
	await expect(status).toContainText(`SH-${customer.code}-`);
	const number = (await status.textContent())?.match(/SH-CH-\d{3}/)?.[0] ?? '';
	const row = page.getByRole('row', { name: new RegExp(`^${number} `) });
	await say(page, label, `${number} baru didaftarkan, tetapi modelnya batal. Nomor yang tidak jadi dipakai dibatalkan dengan Void, dan alasannya wajib.`, row);
	await row.getByRole('button', { name: en.numberVoid }).click();
	await page.getByLabel(en.numberReason.replace('{number}', number)).fill('Contoh: model batal');
	await page.getByRole('button', { name: en.numberVoid, exact: true }).last().click();
	await expect(page.getByText(en.numberStatusChanged.replace('{number}', number).replace('{status}', en.numberStatusVoid))).toBeVisible();
	await say(page, label, `${number} tetap ada di register beserta alasannya, dan tidak bisa dipakai lagi.`, row);
}

async function reportProblem(page: Page): Promise<void> {
	await page.getByRole('button', { name: en.reportProblem }).click();
	const report = page.getByRole('dialog', { name: en.reportProblemTitle });
	await report.getByLabel(en.reportProblemText).fill(problem);
	await say(page, 'Sesudah berjalan 3 · Laporan masalah', 'Report a problem di bilah atas: setiap pengguna bisa melapor ke admin. Alamat halamannya ikut terkirim.');
	await report.getByRole('button', { name: en.reportProblemSend }).click();
	await expect(report).toBeHidden();
}

async function health(page: Page): Promise<void> {
	const label = 'Sesudah berjalan 4 · Admin';
	await enter(page, admin);
	await openHome(page);
	await expect(page.getByText(problem)).toBeVisible();
	await say(page, label, 'Home admin: tanda tangan yang tertahan, error server, laporan masalah, email, akun, backup, dan audit log. Isi dokumen tidak tampil.');
	await openFromMenu(page, 'navRoles');
	await expect(page.getByRole('heading', { name: en.rolesTitle, level: 1 })).toBeVisible();
	await say(page, label, 'Admin > Roles. Hak setiap peran kerja dicentang di sini. Hak admin dan hak dasar terkunci.');
}

async function otherSystems(page: Page, playwright: PlaywrightWorkerArgs['playwright']): Promise<void> {
	const label = 'Sesudah berjalan 5 · Aplikasi lain';
	const name = 'Contoh MES';
	await openFromMenu(page, 'navServiceAccounts');
	await say(page, label, 'Admin > Service accounts. Aplikasi lain, misalnya MES, mendapat token dengan scope dan customer terbatas.');
	await page.getByLabel(en.serviceAccountName, { exact: true }).fill(name);
	await page.getByLabel(en.serviceAccountTeam, { exact: true }).fill('Contoh Tim MES');
	await page.getByLabel(en.serviceAccountContact, { exact: true }).fill('mes@contoh.test');
	await page.getByLabel(en.serviceAccountPurpose, { exact: true }).fill('Contoh: membaca CP terbit untuk lini');
	await page.getByRole('checkbox', { name: en.scope_documents_read }).check();
	await page.getByRole('checkbox', { name: en.scope_revisions_read }).check();
	await page.getByRole('checkbox', { name: customerLabel }).check();
	await page.getByRole('button', { name: en.serviceAccountCreate }).click();
	await expect(page.getByRole('status').last()).toHaveText(en.serviceAccountCreated.replace('{name}', name));
	const account = page.locator('section', { has: page.getByRole('heading', { name, level: 2 }) });
	await account.getByRole('button', { name: en.serviceTokenIssue }).click();
	const token = (await page.locator('.issued code').textContent()) ?? '';
	const app = await playwright.request.newContext({ baseURL: new URL(page.url()).origin, extraHTTPHeaders: { Authorization: `Bearer ${token}` } });
	const documents = await (await app.get('/integration/v1/documents')).json();
	await app.dispose();
	expect(documents.items.length).toBeGreaterThan(0);
	await say(page, label, `Token tampil SATU KALI. Dengan token itu, aplikasi lain membaca ${documents.items.length} dokumen terbit customer ini. Draft tidak pernah ikut.`);
}

async function notifications(page: Page): Promise<void> {
	const label = 'Sesudah berjalan 6 · Email';
	await page.goto('/account/password');
	await page.getByLabel(en.accountEmail, { exact: true }).fill('admin@contoh.test');
	await page.getByRole('button', { name: en.accountEmailSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.accountEmailSaved);
	await say(page, label, 'Setiap orang mengisi alamat emailnya sendiri di halaman akun, atau diisi admin di Accounts.', page.getByLabel(en.accountEmail, { exact: true }));
	await openFromMenu(page, 'navNotifications');
	await say(page, label, 'Admin > Notifications. Email dikirim saat ada yang menunggu seseorang, dan setiap peristiwa punya saklarnya sendiri. Di tur ini email hanya dicatat, tidak dikirim.');
}

async function auditLog(page: Page): Promise<void> {
	await openFromMenu(page, 'navAuditLog');
	await page.getByRole('button', { name: en.auditVerify }).click();
	await expect(page.getByRole('status')).toContainText(en.auditChainValid.split('{entries}')[0]);
	await say(page, 'Sesudah berjalan 7 · Audit log', 'Semua langkah tadi tercatat: siapa, kapan, dan apa. Check the chain membuktikan catatannya utuh dan tidak ada yang diubah.');
}
