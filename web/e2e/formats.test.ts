// Test E2E Tahap 3, M3.1: format template lewat layar. Label kolom bisa
// diganti tanpa merusak data (ID field tetap, dibuktikan test Go
// TestRenameKeepsData); kolom disembunyikan, tidak dihapus.
import { expect, test } from '@playwright/test';
import { en } from '../src/lib/i18n/en.ts';
import { createWorkAccount, logIn, logInAsMaster, logInFirstTime, logOut, openFromMenu, fitsPhone } from './helpers.ts';

test('PPAP Engineer mengganti label kolom PFMEA, menyembunyikan kolom, dan mengisi kriteria skala', async ({ page }) => {
	// Format template diurus PPAP Engineer (E-11, D-209).
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	await page.getByLabel(en.formatChoose).selectOption({ label: 'PFMEA v1 · PFMEA' });

	// Ganti label: kolom ke-3 tetap di tempatnya dengan nama baru.
	await page.getByRole('row', { name: /^4 Potential Failure Mode / }).getByRole('button', { name: en.formatEdit }).click();
	await page.getByLabel(en.formatColumnLabel, { exact: true }).first().fill('Failure Mode');
	await page.getByRole('button', { name: en.masterSave, exact: true }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatFieldSaved.replace('{label}', 'Failure Mode'));
	await expect(page.getByRole('row', { name: /^4 Failure Mode / })).toBeVisible();

	// Sembunyikan kolom: tetap di daftar, ditandai tersembunyi.
	await page.getByRole('row', { name: /^3 Requirement / }).getByRole('button', { name: en.formatEdit }).click();
	await page.getByLabel(en.formatHidden, { exact: true }).check();
	await page.getByRole('button', { name: en.masterSave, exact: true }).click();
	await expect(page.getByRole('row', { name: /^3 Requirement / })).toContainText(en.formatYes);

	// Kriteria skala diisi dari form yang dipakai.
	await page.getByLabel(en.formatRatingCriteriaFor.replace('{scale}', en.formatScaleSeverity).replace('{value}', '10')).fill('Hazardous without warning');
	await page.getByRole('button', { name: en.formatRatingsSave }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatRatingsSaved);

	// Setelah dimuat ulang, template yang sama masih terbuka (pilihannya ada di
	// alamat, D-238) dan perubahannya tetap ada.
	await expect(page).toHaveURL(/\/format-templates\?template=/);
	await page.reload();
	await expect(page.getByLabel(en.formatChoose).locator('option:checked')).toHaveText('PFMEA v1 · PFMEA');
	await expect(page.getByRole('row', { name: /^4 Failure Mode / })).toBeVisible();
	await expect(page.getByLabel(en.formatRatingCriteriaFor.replace('{scale}', en.formatScaleSeverity).replace('{value}', '10'))).toHaveValue(
		'Hazardous without warning'
	);
});

test('akun tanpa hak E-11 hanya melihat format template', async ({ page }) => {
	// Manager tidak memegang E-11 (D-209), jadi hanya melihat.
	await logIn(page);
	const temporary = await createWorkAccount(page, 'Penyusun format', 'penyusun.format', ['manager']);
	await logOut(page);
	await logInFirstTime(page, 'penyusun.format', temporary, 'kolom punya ID yang tetap selamanya');

	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	await expect(page.getByText(en.formatReadOnly)).toBeVisible();
	await page.getByLabel(en.formatChoose).selectOption({ label: 'Control Plan v1 · CP' });
	await expect(page.getByRole('row', { name: /^11 Special Characteristics / })).toBeVisible();
	// Process Flow tampil dan tercetak, terisi dari PFD (D-122); nama proses
	// terisi dari master proses (D-123); Revision dipasang sistem (R-REV-09).
	await expect(page.getByRole('row', { name: /^1 Process Flow / })).toContainText(en.formatKindProcessFlow);
	await expect(page.getByRole('row', { name: /^3 Process Name \/ Operation Description / })).toContainText(en.formatKindProcess);
	// Nomor karakteristik terisi otomatis (D-222).
	await expect(page.getByRole('row', { name: /^5 Product No / })).toContainText(en.formatKindProductCharNo);
	await expect(page.getByRole('row', { name: /^8 Process No / })).toContainText(en.formatKindProcessCharNo);
	await expect(page.getByText(en.formatSymbolsAutomatic.replace('{names}', 'Revision'))).toBeVisible();
	await expect(page.getByRole('button', { name: en.formatEdit })).toHaveCount(0);
	await expect(page.getByRole('link', { name: en.formatCreateTitle })).toHaveCount(0);
	// Halaman tambah juga hanya berisi keterangan, tanpa formulir (D-238).
	await page.goto('/format-templates/new');
	await expect(page.getByText(en.formatReadOnly)).toBeVisible();
	await expect(page.getByRole('button', { name: en.formatCreate })).toHaveCount(0);
	// Form sets: keterangannya menyebut PPAP Engineer, bukan admin (K-14, D-209).
	await page.goto('/form-sets');
	await expect(page.getByText(en.formSetsReadOnly)).toBeVisible();
	await expect(page.getByRole('link', { name: en.formSetCreateTitle })).toHaveCount(0);
	await page.goto('/form-sets/new');
	await expect(page.getByText(en.formSetsReadOnly)).toBeVisible();
	await expect(page.getByRole('button', { name: en.formSetCreate })).toHaveCount(0);
});

test('Tahap C (D-238): keterangan dan jenis kolom mengikuti jenis dokumen, dan form tambah punya halaman sendiri', async ({ page }) => {
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	const choose = page.getByLabel(en.formatChoose);
	const pick = async (name: string) => choose.selectOption((await choose.locator('option', { hasText: name }).getAttribute('value')) ?? '');
	const kinds = page.getByLabel(en.formatKind, { exact: true }).locator('option');

	// PFD: tanpa metode risiko, simbol karakteristik, dan jenis kolom milik PFMEA atau CP.
	await pick('PFD v1');
	await expect(page.getByText(en.formatIntroPfd)).toBeVisible();
	await expect(kinds).toHaveText([en.formatKindChoose, en.formatKindText, en.formatKindDate, en.formatKindSelect, en.formatKindOperationNumber, en.formatKindProcess]);
	await expect(page.getByText(en.formatRiskMethod, { exact: true })).toHaveCount(0);
	await expect(page.getByRole('heading', { name: en.formatSymbolsTitle, exact: true })).toHaveCount(0);

	// PFMEA v1 (RPN): ada Rating dan RPN, tidak ada AP dan Process Flow.
	await pick('PFMEA v1');
	await expect(page.getByText(en.formatIntroPfmea)).toBeVisible();
	await expect(kinds.filter({ hasText: en.formatKindRpn })).toHaveCount(1);
	await expect(kinds.filter({ hasText: en.formatKindAp })).toHaveCount(0);
	await expect(kinds.filter({ hasText: en.formatKindProcessFlow })).toHaveCount(0);
	// Pindah ke field header mengosongkan jenis yang tidak ada di sana.
	await page.getByLabel(en.formatKind, { exact: true }).selectOption('rpn');
	await page.getByLabel(en.formatArea, { exact: true }).selectOption('header');
	await expect(page.getByLabel(en.formatKind, { exact: true })).toHaveValue('');
	await expect(kinds.filter({ hasText: en.formatKindDocumentNumber })).toHaveCount(1);

	// Form tambah ada di halamannya sendiri, dan pesan masalahnya tampil di sana.
	await page.getByRole('link', { name: en.formatCreateTitle, exact: true }).click();
	await expect(page).toHaveURL('/format-templates/new');
	await expect(page.getByRole('heading', { name: en.formatCreateTitle, level: 1 })).toBeVisible();
	await fitsPhone(page);
	await page.getByRole('button', { name: en.formatCreate }).click();
	await expect(page.getByText(en.formatNameRequired)).toBeVisible();
	// Kembali ke daftar; tombol Back browser juga membuka template tadi lagi.
	await page.goBack();
	await expect(choose.locator('option:checked')).toHaveText(/^PFMEA v1/);
});

test('PPAP Engineer menyalin format template CP lalu menambah kolom pilihan', async ({ page }) => {
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	await page.getByRole('link', { name: en.formatCreateTitle, exact: true }).click();
	await page.getByLabel(en.formatName, { exact: true }).fill('CP with phase');
	await page.getByLabel(en.formatDocumentType, { exact: true }).selectOption({ label: 'CP' });
	await page.getByLabel(en.formatCopyFrom).selectOption({ label: 'Control Plan v1 · CP' });
	await page.getByRole('button', { name: en.formatCreate }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatCreated.replace('{name}', 'CP with phase'));
	// Salinan langsung terbuka dengan kolom yang sama.
	await expect(page.getByRole('row', { name: /^18 Reaction Plan / })).toBeVisible();

	await page.getByLabel(en.formatKind).selectOption({ label: en.formatKindSelect });
	await page.getByLabel(en.formatColumnLabel, { exact: true }).fill('Phase');
	await page.getByLabel(en.formatOptions).fill('Prototype\nPre-Launch\nProduction');
	await page.getByRole('button', { name: en.formatAddField }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatFieldAdded.replace('{label}', 'Phase'));
	await expect(page.getByRole('row', { name: /^19 Phase / })).toContainText('Prototype, Pre-Launch, Production');
});

test('format template dengan metode AP menampilkan tabel Action Priority dan kalkulatornya', async ({ page }) => {
	// Form set langkah A (D-134): versi baru bermetode AP mendapat tabel handbook.
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	await page.getByRole('link', { name: en.formatCreateTitle, exact: true }).click();
	await page.getByLabel(en.formatName, { exact: true }).fill('PFMEA AP E2E');
	// Jenis dokumen kedua (PFMEA) dipilih menurut urutan, karena test lain boleh mengganti namanya.
	await page.getByLabel(en.formatDocumentType, { exact: true }).selectOption({ index: 2 });
	await page.getByLabel(en.formatRiskMethod, { exact: true }).selectOption({ label: en.formatRiskAp });
	await page.getByRole('button', { name: en.formatCreate }).click();
	await expect(page.getByRole('status')).toHaveText(en.formatCreated.replace('{name}', 'PFMEA AP E2E'));

	const section = page.locator('section').filter({ has: page.getByRole('heading', { name: en.apTableTitle }) });
	// Baris pertama tabel handbook: S 9–10, O 8–10 selalu H.
	await expect(section.getByRole('row', { name: /^9–10 8–10 H H H H$/ })).toBeVisible();
	await expect(section.getByRole('row', { name: /^1 8–10 L L L L$/ })).toBeVisible();

	// Kalkulator: contoh dari prompt pemilik.
	const result = section.locator('.result');
	await expect(result).toContainText('H'); // bawaan 8, 6, 4
	await section.getByLabel(en.formatScaleOccurrence).fill('2');
	await expect(result).toContainText('L'); // 8, 2, 4
	await section.getByLabel(en.formatScaleSeverity).fill('7');
	await section.getByLabel(en.formatScaleOccurrence).fill('3');
	await section.getByLabel(en.formatScaleDetection).fill('7');
	await expect(result).toContainText('M'); // 7, 3, 7

	// Server memberi jawaban yang sama untuk klien API.
	const priority = await page.evaluate(async () => {
		const templates = await (await fetch('/api/v1/format-templates')).json();
		const ft = templates.items.find((x: { name: string }) => x.name === 'PFMEA AP E2E');
		const response = await fetch(`/api/v1/format-template-versions/${ft.versions[0].id}/action-priority?severity=8&occurrence=6&detection=4`);
		return (await response.json()).priority;
	});
	expect(priority).toBe('H');
});

test('form PFMEA v2 dan Control Plan v2 tersedia sejak awal', async ({ page }) => {
	// Form set langkah B dan C (D-133, D-135): isi awal kedua form baru.
	await logInAsMaster(page);
	await openFromMenu(page, en.navGroupTemplates, en.navFormatTemplates);
	const choose = page.getByLabel(en.formatChoose);
	// Pilihan dicari menurut nama template, karena nama jenis dokumennya boleh diganti test lain.
	const pick = async (name: string) => {
		const value = await choose.locator('option', { hasText: name }).getAttribute('value');
		await choose.selectOption(value ?? '');
	};

	// D-228: kedua form ini tampil lagi sejak awal (dulu tersembunyi, D-218),
	// dan masih bisa disembunyikan.
	await pick('PFMEA v2');
	await expect(page.getByRole('button', { name: en.formatHide })).toBeVisible();
	// Kolom dengan judul grupnya, dan dua kolom AP yang dihitung.
	const failureMode = page.getByRole('row', { name: /^10 2\. Failure Mode \(FM\) FAILURE ANALYSIS \(STEP 4\) / });
	await expect(failureMode).toContainText(en.formatKindText);
	await expect(page.getByRole('row', { name: /^16 PFMEA AP RISK ANALYSIS \(STEP 5\) / })).toContainText(
		en.formatKindApDetail.replace('{set}', en.formatSetCurrent)
	);
	await expect(page.getByRole('row', { name: /^28 PFMEA AP \(after action\) / })).toContainText(
		en.formatKindApDetail.replace('{set}', en.formatSetResult)
	);
	await expect(page.getByRole('row', { name: /^4 3\. Process Work Element \(4M\) / })).toContainText('Man, Machine, Material, Method, Measurement, Milieu');
	await expect(page.getByRole('row', { name: /^10 PFMEA ID Number / })).toContainText(en.formatKindDocumentNumber);
	await expect(page.getByRole('heading', { name: en.apTableTitle })).toBeVisible();

	await pick('Control Plan v2');
	await expect(page.getByRole('row', { name: /^1 Phase / })).toContainText('Prototype, Pre-launch, Safe Launch, Production');
	await expect(page.getByRole('row', { name: /^2 Control plan No\. / })).toContainText(en.formatKindDocumentNumber);
	await expect(page.getByRole('row', { name: /^3 Owner Part\/Process Number / })).toBeVisible();
	// CP 2024 tidak punya kolom Process Flow; alurnya ada di PFD.
	await expect(page.getByRole('row').filter({ hasText: en.formatKindProcessFlow })).toHaveCount(0);
});