// Test E2E D-243: baris tombol di bawah tabel. Kotak jumlah baris di PFD
// menambah dan menghapus baris kosong, tombol Add row tetap di tempatnya di
// layar, dan ketikan yang belum tersimpan tidak hilang. Berjalan sesudah
// m4-documents.test.ts, yang membuat akun penyusun.dokumen.e2e.
import { expect, test } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { asMaster, ensureProjectGroup, fitsPhone, openTool, tool } from './helpers.ts';

test('D-243: jumlah baris PFD, dan tombol tambah baris di bawah tabel', async ({ page }) => {
	test.slow();
	await page.goto('/login');
	await page.getByLabel(en.loginName).fill('penyusun.dokumen.e2e');
	await page.getByLabel(en.loginPassword).fill('dokumen draft disimpan per baris');
	await page.getByRole('button', { name: en.loginSubmit }).click();
	await expect(page.getByRole('button', { name: en.logout })).toBeVisible();
	await asMaster(page, async (m) => {
		await ensureProjectGroup(m, 'GR1');
		await m.evaluate(async () => {
			const post = (path: string, body: object) =>
				fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then((r) => r.json());
			const groups = await (await fetch('/api/v1/project-groups')).json();
			const group = groups.items.find((g: { code: string }) => g.code === 'GR1');
			const customer = await post('/api/v1/customers', { code: 'RW', name: 'Customer RW', project_group_id: group.id });
			await post('/api/v1/models', { customer_id: customer.id, name: 'R-100' });
		});
	});
	const ids = await page.evaluate(async () => {
		const post = (path: string, body: object, headers: Record<string, string> = {}) =>
			fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json', ...headers }, body: JSON.stringify(body) }).then((r) => r.json());
		const customers = await (await fetch('/api/v1/customers')).json();
		const customer = customers.items.find((c: { code: string }) => c.code === 'RW');
		const models = await (await fetch(`/api/v1/models?customer_id=${customer.id}`)).json();
		const set = await post('/api/v1/document-numbers/sets', { customer_id: customer.id }, { 'Idempotency-Key': crypto.randomUUID() });
		const out: Record<string, string> = {};
		for (const n of set.items as { id: string; status: string }[]) {
			if (n.status !== 'reserved') continue;
			const doc = await post('/api/v1/documents', { document_number_id: n.id, model_ids: [models.items[0].id] });
			out[doc.document_type.key] = doc.id;
		}
		return out;
	});

	await page.goto(`/documents/view?id=${ids.pfd}`);
	const rows = page.locator('.workbook .tabulator-row');
	const bar = page.getByTestId('row-count');
	const box = bar.getByLabel(en.documentRowCount, { exact: true });
	const add = bar.getByRole('button', { name: en.documentRowAdd, exact: true });
	const operation = (row: number) => rows.nth(row).locator('.tabulator-cell[tabulator-field="_operation"]');
	const setCount = async (n: string) => {
		await box.fill(n);
		await bar.getByRole('button', { name: en.documentRowCountApply, exact: true }).click();
	};
	await expect(box).toHaveValue('0');

	// Perkiraan 30 baris: barisnya langsung ada, dan baris pertama tetap terlihat.
	await box.fill('30');
	await box.press('Enter');
	await expect(page.getByRole('status')).toHaveText(en.documentRowCountAdded.replace('{count}', '30'));

	// PFD yang sudah berisi baris tidak punya tombol template, jadi judul
	// kelompoknya juga tidak tampil di toolbar (D-246).
	const toolbar = page.getByRole('toolbar', { name: en.wbToolbar });
	await expect(toolbar.getByRole('group', { name: en.wbGroupRows })).toBeVisible();
	await expect(toolbar.getByRole('group', { name: en.wbGroupTemplate })).toHaveCount(0);
	await expect(rows).toHaveCount(30);
	await expect(rows.first()).toBeInViewport();

	// Tombol bawah: satu baris per tekan, angkanya ikut naik, dan tombolnya
	// tetap di tempat yang sama di layar.
	await add.scrollIntoViewIfNeeded();
	const place = (await add.boundingBox())!;
	for (const n of [31, 32, 33]) {
		await page.mouse.click(place.x + place.width / 2, place.y + place.height / 2);
		await expect(rows).toHaveCount(n);
		await expect(box).toHaveValue(String(n));
		await expect(page.getByRole('status')).toHaveText(en.documentRowAdded);
		await expect.poll(async () => Math.abs((await add.boundingBox())!.y - place.y)).toBeLessThan(2);
	}

	// Ketikan terakhir tetap tampil walaupun penyimpanannya lebih lambat
	// daripada tambah barisnya, dan sel itu bisa diubah lagi.
	await page.route('**/api/v1/documents/*/rows/*', async (route) => {
		if (route.request().method() === 'PUT') await new Promise((done) => setTimeout(done, 400));
		await route.continue();
	});
	await operation(4).click();
	await page.keyboard.type('5');
	await add.click();
	await expect(rows).toHaveCount(34);
	await expect(operation(4)).toHaveText('5');
	await operation(4).click();
	await page.keyboard.press('ControlOrMeta+a');
	await page.keyboard.type('10');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('status')).toHaveText(en.documentRowSaved);
	await expect(page.getByRole('alert')).toHaveCount(0);
	await expect(operation(4)).toHaveText('10');
	await page.unroute('**/api/v1/documents/*/rows/*');

	// Dikecilkan melewati baris berisi: ditolak, dan kotaknya kembali.
	await setCount('3');
	await expect(page.getByRole('alert')).toHaveText(en.documentRowCountFilled.replace('{position}', '5'));
	await expect(rows).toHaveCount(34);
	await expect(box).toHaveValue('34');
	// Bukan angka bulat dari 0 sampai 1000: ditolak tanpa mengubah apa pun.
	for (const bad of ['-1', '2.5', '1001', '']) {
		await setCount(bad);
		await expect(page.getByRole('alert')).toHaveText(en.documentRowCountInvalid);
		await expect(box).toHaveValue('34');
	}
	// Hanya baris kosong di bawah baris berisi yang dihapus.
	await setCount('6');
	await expect(page.getByRole('status')).toHaveText(en.documentRowCountRemoved.replace('{count}', '28'));
	await expect(rows).toHaveCount(6);
	await expect(operation(4)).toHaveText('10');
	await setCount('6');
	await expect(page.getByRole('status')).toHaveText(en.documentRowCountSame.replace('{count}', '6'));

	// Penomoran otomatis: baris kosong menjadi satu butir tanpa nomor.
	await openTool(page, en.orderOpen);
	const steps = page.locator('.steps li');
	await expect(steps).toHaveCount(3);
	await expect(steps.first()).toContainText(en.orderStepRows.replace('{n}', '4'));
	await expect(steps.first().getByTestId('order-number')).toHaveText(en.orderNumberNone);
	await expect(steps.nth(1).getByTestId('order-number')).toHaveText(en.orderNumber.replace('{number}', '10'));
	await page.getByRole('button', { name: en.orderSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.orderSaved);
	await expect(operation(0)).toHaveText('');
	await expect(operation(5)).toHaveText('');
	await fitsPhone(page);

	// Tersimpan di server.
	await page.reload();
	await expect(rows).toHaveCount(6);
	await expect(box).toHaveValue('6');

	// Per bagian PCB (D-155): jumlahnya milik bagian yang dibuka.
	await page.evaluate(async (id) => {
		for (const name of ['PCB A', 'PCB B']) {
			await fetch(`/api/v1/documents/${id}/sections`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name }) });
		}
	}, ids.pfd);
	await page.reload();
	await expect(box).toHaveValue('6');
	await page.getByRole('button', { name: 'PCB B', exact: true }).click();
	await expect(box).toHaveValue('0');
	await setCount('2');
	await expect(rows).toHaveCount(2);
	await page.getByRole('button', { name: 'PCB A', exact: true }).click();
	await expect(rows).toHaveCount(6);

	// Control Plan: tombolnya ada, kotak jumlah barisnya tidak.
	await page.goto(`/documents/view?id=${ids.cp}`);
	await expect(add).toBeVisible();
	await expect(box).toHaveCount(0);
	await tool(page, en.documentRowAdd).waitFor();
	await page.getByRole('button', { name: 'PCB A', exact: true }).click();
	await add.click();
	await expect(rows).toHaveCount(1);
});
