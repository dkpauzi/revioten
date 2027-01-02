// Persiapan: yang harus ada sebelum dokumen pertama dibuat, yaitu akun, master
// data, format, process template, dan form set. Di halaman Bantuan, bagian ini
// adalah kotak "Sebelum mulai" jalur Membuat dokumen baru.
import { expect, type Page } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { admin } from '../e2e/account.mjs';
import { openFromMenu } from '../e2e/helpers.ts';
import { aliases, customer, customerLabel, flow, model, otherModel, otherTemplates, part, people, printing, projectGroup } from './data.ts';
import { accept, createAccount, enter, panel, say } from './stage.ts';

export async function setup(page: Page): Promise<void> {
	await accounts(page);
	await masterData(page);
	await templates(page);
	await formSet(page);
}

async function accounts(page: Page): Promise<void> {
	const label = 'Persiapan 1 · Akun';
	await page.goto('/login');
	await say(page, label, 'Admin login. Akun admin pertama dibuat sekali lewat perintah create-admin.');
	await enter(page, admin);
	await expect(page.getByRole('heading', { name: en.adminHomeTitle, level: 1 })).toBeVisible();
	await say(page, label, 'Home admin adalah Web health. Admin mengurus akun, peran, kesehatan web, dan pengaman. Dokumen dan master data bukan tugasnya.');

	await openFromMenu(page, 'navAccounts');
	await say(page, label, 'Admin > Accounts. Peran menentukan hak: PPAP Engineer menyusun dokumen, mengurus master data dan template, mencatat rilis, dan memasukkan dokumen lama.');
	await createAccount(page, people.engineer, en.rolePpapEngineer);
	await say(page, label, 'Password sementara tampil SATU KALI. Berikan ke orangnya; ia wajib menggantinya saat login pertama.');
	await say(page, label, 'PPAP Engineer kedua dibutuhkan, karena penyusun tidak bisa merilis draftnya sendiri. Supervisor memverifikasi perubahan dan menerbitkan form set.');
	await createAccount(page, people.control, en.rolePpapEngineer);
	await createAccount(page, people.supervisor, en.rolePpapEngineerSupervisor);
	await say(page, label, 'Penanda tangan digital: Project Leader dan dua Manager. Yang terakhir Change requester, akun yang hanya mengajukan permintaan perubahan dan melacaknya.');
	await createAccount(page, people.leader, en.roleProjectLeader);
	await createAccount(page, people.npi, en.roleManager);
	await createAccount(page, people.qa, en.roleManager);
	await createAccount(page, people.requester, 'Change requester');
}

async function masterData(page: Page): Promise<void> {
	const label = 'Persiapan 2 · Master data';
	await enter(page, people.engineer);
	await say(page, label, 'PPAP Engineer login pertama kali. Sistem langsung meminta password baru, minimal 8 karakter.');

	await openFromMenu(page, 'navCustomers');
	await say(page, label, 'Master data > Customers. Project group dulu, baru customer. Kode customer dua huruf ikut di nomor dokumen, misalnya SH-CH-001.');
	await page.getByLabel(en.projectGroupCode, { exact: true }).fill(projectGroup.code);
	await page.getByLabel(en.projectGroupName, { exact: true }).fill(projectGroup.name);
	await page.getByRole('button', { name: en.projectGroupAdd }).click();
	await expect(page.getByText(en.projectGroupSaved.replace('{code}', projectGroup.code))).toBeVisible();
	await page.getByLabel(en.customerCode, { exact: true }).fill(customer.code);
	await page.getByLabel(en.customerName, { exact: true }).fill(customer.name);
	await page.getByLabel(en.customerProjectGroup, { exact: true }).selectOption({ label: `${projectGroup.code} · ${projectGroup.name}` });
	await page.getByRole('button', { name: en.customerSave }).click();
	await expect(page.getByRole('row', { name: new RegExp(customer.name) })).toBeVisible();

	await openFromMenu(page, 'navModels');
	await say(page, label, 'Master data > Models. Model dan part number ikut tercetak di kepala dokumen. Group model boleh kosong.');
	await page.getByLabel(en.modelsCustomer, { exact: true }).selectOption({ label: customerLabel });
	for (const name of [model, otherModel]) {
		await page.getByLabel(en.modelName, { exact: true }).fill(name);
		await page.getByLabel(en.modelGroup, { exact: true }).selectOption({ index: 0 });
		await page.getByRole('button', { name: en.modelAdd, exact: true }).click();
		await expect(page.getByRole('row', { name: `${name} ${en.modelGroupNone}` })).toBeVisible();
	}
	await page.getByLabel(en.partNumberModel, { exact: true }).selectOption({ label: model });
	await page.getByLabel(en.partNumber, { exact: true }).fill(part.number);
	await page.getByLabel(en.partName, { exact: true }).fill(part.name);
	await page.getByRole('button', { name: en.partNumberAdd }).click();
	await expect(page.getByText(en.partNumberSaved.replace('{number}', part.number))).toBeVisible();

	await openFromMenu(page, 'navPositions');
	await say(page, label, 'Master data > Positions. Slot tanda tangan dan hak verifikasi mengikuti jabatan, jadi setiap jabatan perlu pemegang. Project Leader dicatat per Project Group.');
	for (const [position, person, group] of [
		['PPAP Engineer', people.engineer.name, ''],
		['APQP/PPAP Controller', people.supervisor.name, ''],
		['Project Leader', people.leader.name, `${projectGroup.code} · ${projectGroup.name}`],
		['NPI Manager', people.npi.name, ''],
		['QA QC Manager', people.qa.name, '']
	]) {
		await page.getByLabel(en.positionName, { exact: true }).selectOption({ label: position });
		await page.getByLabel(en.holderPerson, { exact: true }).selectOption({ label: person });
		if (group) await page.getByLabel(en.holderGroup, { exact: true }).selectOption({ label: group });
		await page.getByRole('button', { name: en.holderAdd }).click();
		await expect(page.getByText(en.holderAdded.replace('{name}', person).replace('{position}', position))).toBeVisible();
	}

	await openFromMenu(page, 'navApprovalRoutes');
	await say(page, label, 'Master data > Approval routes. Rute default customer menentukan siapa saja yang menandatangani dokumennya.');
	const route = 'Up to QA QC Manager';
	await page.getByLabel(en.defaultRouteChoose.replace('{code}', customer.code), { exact: true }).selectOption({ label: route });
	await expect(page.getByRole('status')).toHaveText(en.defaultRouteSaved.replace('{code}', customer.code).replace('{route}', route));

	await openFromMenu(page, 'navDocumentSettings');
	await say(page, label, 'Master data > Document settings: tanggal di slot tanda tangan, QR di cetakan, dan nomor form Form Control Submission.');
	await page.getByLabel(en.settingsSubmissionFormNumber, { exact: true }).fill('CONTOH-FORM-001');
	await page.getByRole('button', { name: en.settingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.settingsSaved);
}

async function templates(page: Page): Promise<void> {
	const label = 'Persiapan 3 · Template library';
	await openFromMenu(page, 'navFormatTemplates');
	await say(page, label, 'Template library > Format templates. Kolom form sudah terisi sejak awal. PPAP Engineer memeriksa labelnya, lalu menerbitkan versi 1. Versi terbit tidak bisa diubah lagi.');
	for (const name of ['PFD v1 · PFD', 'PFMEA v1 · PFMEA', 'Control Plan v1 · CP']) {
		await page.getByLabel(en.formatChoose, { exact: true }).selectOption({ label: name });
		accept(page);
		await page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
		await expect(page.getByRole('status')).toHaveText(en.versionPublished.replace('{version}', '1'));
	}

	await openFromMenu(page, 'navProcesses');
	await say(page, label, 'Template library > Processes. Satu nama resmi per proses; nama lain yang biasa dipakai orang dicatat sebagai alias. Banyak proses sekaligus bisa diimpor dari Excel.');
	for (const { process } of flow) {
		await page.getByLabel(en.processName, { exact: true }).fill(process);
		await page.getByLabel(en.processAliases, { exact: true }).fill(aliases[process] ?? '');
		await page.getByRole('button', { name: en.processAdd }).click();
		await expect(page.getByText(en.processSaved.replace('{name}', process))).toBeVisible();
	}

	await openFromMenu(page, 'navProcessTemplates');
	// Halaman Processes juga punya label "Process name", jadi tunggu halamannya berganti.
	await expect(page.getByRole('heading', { name: en.processTemplateTitle, exact: true })).toBeVisible();
	await say(page, label, 'Template library > Process templates. Isi yang berulang ditulis sekali per proses, lalu dipakai setiap kali PFMEA dan CP dirakit. PFD tidak punya template.');
	await page.getByLabel(en.processTemplateChoose, { exact: true }).selectOption({ label: printing.process });
	await page.getByRole('button', { name: en.processTemplateCreate }).click();
	await page.getByLabel(en.subprocessName, { exact: true }).fill(printing.subprocess);
	await page.getByRole('button', { name: en.subprocessAdd }).click();
	await page.getByRole('button', { name: en.subprocessShowPointsOf.replace('{name}', printing.subprocess) }).click();
	for (const point of printing.points) {
		await page.getByLabel(en.pointDocumentType).selectOption({ label: point.type.toUpperCase() });
		await page.getByLabel(en.pointText, { exact: true }).fill(point.text);
		await page.getByRole('button', { name: en.pointAdd }).click();
		await expect(page.getByRole('status')).toHaveText(en.pointAdded);
	}

	const point = printing.points[1];
	await say(page, label, 'Columns: isi yang ditulis poin ke setiap kolom form saat dokumen dirakit.');
	await page.getByRole('button', { name: en.pointContentFor.replace('{text}', point.text) }).click();
	await page.getByLabel(/^Product (Characteristics|control)$/).fill(String(point.content.product_characteristic));
	await page.getByLabel(/^(Method|Control Method)$/).fill(String(point.content.control_method));
	await page.getByRole('button', { name: en.pointContentSave.replace('{text}', point.text) }).click();
	await expect(page.getByRole('status')).toHaveText(en.pointContentSaved);

	await say(page, label, `Varian: poinnya berlaku umum, tetapi model ${model} punya teks sendiri. Saat dirakit, varian yang paling spesifik menang.`);
	await page.getByRole('row', { name: new RegExp(point.text) }).getByRole('button', { name: en.variantAdd }).click();
	const variant = page.locator('form').filter({ has: page.getByLabel(en.variantText) });
	await variant.getByLabel(en.pointScope).selectOption('model');
	await variant.getByLabel(en.scopeLevelCustomer, { exact: true }).selectOption({ label: customerLabel });
	await variant.getByLabel(en.scopeLevelModel, { exact: true }).selectOption({ label: model });
	await variant.getByLabel(en.variantText).fill(printing.variant.text);
	await variant.getByRole('button', { name: en.variantAdd }).click();
	await expect(page.getByRole('status')).toHaveText(en.variantAdded);

	await fillTemplates(page);
	await page.reload();
	await page.getByLabel(en.processTemplateChoose, { exact: true }).selectOption({ label: printing.process });
	const preview = panel(page, en.previewTitle);
	await preview.getByLabel(en.scopeLevelCustomer, { exact: true }).selectOption({ label: customerLabel });
	await preview.getByLabel(en.scopeLevelModel, { exact: true }).selectOption({ label: model });
	await expect(preview.getByRole('row', { name: new RegExp(printing.variant.text) })).toBeVisible();
	await say(page, label, `Points for one model: ${model} memakai variannya. Kolom yang tersisa dan template Part Receiving dan IQC sudah diisi dengan cara yang sama.`, preview);

	accept(page);
	await page.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.versionPublished.replace('{version}', '1'));
	await say(page, label, 'Versi 1 terbit dan bisa dipakai dokumen. Perubahan berikutnya dimulai dengan New version, yaitu draft versi 2.');
}

// fillTemplates melengkapi isi poin Solder Paste Printing, lalu membuat dan
// menerbitkan template lain. Lewat API, supaya tur tidak mengulang langkah
// yang baru saja ditunjukkan.
async function fillTemplates(page: Page): Promise<void> {
	const failed = await page.evaluate(
		async ({ printing, otherTemplates }) => {
			const bad: string[] = [];
			const send = async (method: string, path: string, body: object) => {
				const r = await fetch(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
				if (!r.ok) bad.push(`${method} ${path}: ${r.status}`);
				return r.json();
			};
			const get = async (path: string) => (await fetch(path)).json();
			const types = (await get('/api/v1/document-types')).items as { id: string; key?: string }[];
			const processes = (await get('/api/v1/processes')).items as { id: string; name: string }[];
			const processId = (name: string) => processes.find((p) => p.name === name)!.id;

			// Versi draft yang sedang dibuka di layar.
			const list = (await get('/api/v1/process-templates')).items as { process: { id: string }; versions: { id: string }[] }[];
			const versionId = list.find((t) => t.process.id === processId(printing.process))!.versions[0].id;
			const version = await get(`/api/v1/process-template-versions/${versionId}`);
			type Point = { id: string; text: string; variants: { id: string; text: string }[] };
			for (const p of version.subprocesses.flatMap((s: { points: Point[] }) => s.points) as Point[]) {
				const content = printing.points.find((x) => x.text === p.text)!.content;
				await send('PUT', `/api/v1/process-template-versions/${versionId}/points/${p.id}`, { text: p.text, content });
				for (const v of p.variants) {
					await send('PUT', `/api/v1/process-template-versions/${versionId}/variants/${v.id}`, { text: v.text, content: printing.variant.content });
				}
			}

			for (const t of otherTemplates) {
				const template = await send('POST', '/api/v1/process-templates', { process_id: processId(t.process) });
				const draft = template.versions[0].id as string;
				const withSub = await send('POST', `/api/v1/process-template-versions/${draft}/subprocesses`, { name: t.subprocess });
				const subprocess = withSub.subprocesses.at(-1).id as string;
				for (const p of t.points) {
					const type = types.find((d) => d.key === p.type)!.id;
					await send('POST', `/api/v1/process-template-versions/${draft}/points`, { subprocess_id: subprocess, document_type_id: type, text: p.text, content: p.content });
				}
				await send('POST', `/api/v1/process-template-versions/${draft}/publish`, {});
			}
			return bad;
		},
		{ printing, otherTemplates }
	);
	expect(failed).toEqual([]);
}

async function formSet(page: Page): Promise<void> {
	const label = 'Persiapan 4 · Form set';
	await enter(page, people.supervisor);
	await openFromMenu(page, 'navFormSets');
	await say(page, label, 'Template library > Form sets. Form set menyatukan format PFD, PFMEA, dan CP. PPAP Engineer Supervisor yang menerbitkannya, dan semua customer memakai set bawaan ini kecuali dipilihkan yang lain.');
	const set = page.locator('section').filter({ has: page.getByRole('heading', { name: /^AIAG 4th set/ }) });
	accept(page);
	await set.getByRole('button', { name: en.versionPublish.replace('{version}', '1') }).click();
	await expect(page.getByRole('status')).toHaveText(en.formSetPublished.replace('{version}', '1').replace('{name}', 'AIAG 4th set'));
	await say(page, label, 'Persiapan selesai. Dokumen pertama customer ini sudah bisa dibuat.');
}
