<script lang="ts">
	// Menu migrasi dokumen lama (D-215, D-216). Satu halaman untuk seluruh
	// alur: lima langkah prasyarat bernomor (Tahap D2), satu set dokumen lama
	// dari nomor aslinya, dan papan status sampai Released (migrated). Sesudah
	// satu set masuk, PFD-nya langsung terbuka. Isi dokumen diketik di halaman
	// dokumen, dan dicocokkan dengan hardcopy oleh orang lain (M7.5). Salah
	// ketik dibetulkan per set lewat Correct this set di papan status (D-258).
	import Icon from '#lib/Icon.svelte';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { getMigrationOverview, listCustomers, listDocumentTypes, listFormSets, listMigratableNumbers, listModels, listPartNumbers, migrateSet } from '#lib/api/client.ts';
	import FormatChoice from '#lib/documents/FormatChoice.svelte';
	import type { Customer, MigrationOverview, Model, PartNumber } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { formatDateTime } from '#lib/format.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { emptyRows, fillNames, followingNumber, formSetGap, readySteps, revisionText, setDocuments, splitLegacyNumber, type FormSetGap, type ReadyStep, type SetRow, type TypeKey } from '#lib/migration.ts';
	import { can } from '#lib/session.svelte.ts';

	let customers = $state<Customer[]>([]);
	let customerId = $state('');
	let prefixes = $state<Record<string, string>>({});
	let typeNames = $state<Record<string, string>>({});
	let overview = $state<MigrationOverview | null>(null);
	let models = $state<Model[]>([]);
	let parts = $state<PartNumber[]>([]);
	// Revisi nomor yang sudah terdaftar tanpa dokumen, misalnya dari nomor lama
	// yang diimpor sebagai SC-TR-020-03 (I4). Dipakai mengisi kolom revisi.
	let knownRevisions = $state<Record<string, number>>({});
	// Rincian form set yang belum terbit (E-158 opsi a, D-237).
	let gap = $state<FormSetGap | null>(null);
	let loadError = $state('');
	let message = $state('');
	let canMigrate = $derived(can('E-10'));

	let oneSet = $state(true);
	let rows = $state<SetRow[]>(emptyRows());
	let modelIds = $state<string[]>([]);
	// Form set yang boleh dipakai (D-248); null selama kombinasinya belum terbit.
	let formSetId = $state<string | null>(null);
	let partIds = $state<string[]>([]);
	let errors = $state<Record<string, string>>({});
	let failure = $state('');
	let busy = $state(false);

	let partChoices = $derived(parts.filter((p) => modelIds.includes(p.model.id)));
	// Nomor sumber satu set: baris bernomor pertama.
	let source = $derived(rows.find((r) => r.number.trim() !== ''));
	let steps = $derived(overview ? readySteps(overview, Object.keys(knownRevisions).length) : []);
	let ready = $derived(steps.length > 0 && steps.every((s) => s.state !== 'open'));

	const stepTitle: Record<ReadyStep['key'], MessageKey> = {
		mode: 'settingsMigration',
		form_set: 'documentFormSet',
		models: 'documentModels',
		processes: 'navProcesses',
		numbers: 'legacyNumbersStep'
	};
	const stepState: Record<ReadyStep['state'], MessageKey> = { done: 'legacyStepDone', open: 'legacyStepOpen', optional: 'legacyStepOptional' };

	// setSize memberi jumlah baris set yang dimulai di baris ini, atau 0 bila
	// baris ini bukan baris pertama setnya. Server mengurutkan per set.
	function setSize(at: number): number {
		const documents = overview?.documents ?? [];
		const set = documents[at].set_id;
		return at > 0 && documents[at - 1].set_id === set ? 0 : documents.filter((d) => d.set_id === set).length;
	}

	// correctable: set itu masih punya dokumen yang belum diverifikasi (D-258).
	function correctable(set: string): boolean {
		return (overview?.documents ?? []).some((d) => d.set_id === set && d.state !== 'released');
	}

	function setNumbers(set: string): string {
		return (overview?.documents ?? []).filter((d) => d.set_id === set).map((d) => d.number).join(', ');
	}

	onMount(async () => {
		// Pesan yang dibawa dari Correct this set (D-258).
		message = page.state.notice ?? '';
		const [customerResult, typeResult] = await Promise.all([listCustomers(), listDocumentTypes()]);
		if (!customerResult.ok) {
			loadError = failureText(customerResult.error);
			return;
		}
		customers = customerResult.data.items.filter((c) => c.active);
		if (typeResult.ok) {
			for (const d of typeResult.data.items) {
				if (d.key) {
					prefixes[d.key] = d.prefix;
					typeNames[d.key] = d.name;
				}
			}
		}
		// Customer di alamat (?customer=) dipilih lagi, misalnya saat kembali dari dokumen.
		const wanted = page.url.searchParams.get('customer') ?? '';
		if (customers.some((c) => c.id === wanted)) {
			customerId = wanted;
			await refresh();
		}
	});

	async function chooseCustomer() {
		overview = null;
		message = '';
		gap = null;
		formSetId = null;
		failure = '';
		resetForm();
		// Pilihan ikut di alamat, supaya tombol Back browser kembali ke customer yang sama.
		goto(customerId === '' ? '/migration' : `/migration?customer=${encodeURIComponent(customerId)}`, { replace: true, reset: false });
		if (customerId === '') {
			return;
		}
		await refresh();
	}

	async function refresh() {
		const [viewResult, modelResult, partResult, numberResult] = await Promise.all([
			getMigrationOverview(customerId),
			listModels(customerId),
			listPartNumbers(customerId),
			listMigratableNumbers(customerId)
		]);
		if (!viewResult.ok) {
			loadError = failureText(viewResult.error);
			return;
		}
		loadError = '';
		overview = viewResult.data;
		models = modelResult.ok ? modelResult.data.items.filter((m) => !m.eol_at) : [];
		parts = partResult.ok ? partResult.data.items : [];
		knownRevisions = numberResult.ok ? Object.fromEntries(numberResult.data.items.map((n) => [n.number, n.revision])) : {};
		gap = null;
		if (!viewResult.data.form_set_published) {
			const formSets = await listFormSets();
			gap = formSets.ok ? formSetGap(formSets.data, customerId) : null;
		}
	}

	function resetForm() {
		rows = emptyRows();
		modelIds = [];
		partIds = [];
		errors = {};
		oneSet = true;
	}

	// splitNumber memisahkan akhiran revisi yang ikut diketik, misalnya
	// SH-TR-020-02 menjadi nomor SH-TR-020 dan revisi 2.
	function splitNumber(row: SetRow) {
		const parts = splitLegacyNumber(row.number);
		row.number = parts.number;
		if (parts.revision !== null && revisionText(row.revision) === '') {
			row.revision = String(parts.revision);
		}
		fillKnownRevisions();
	}

	// fillKnownRevisions mengisi kolom revisi yang masih kosong dengan revisi
	// nomor itu di register (I4, opsi b), juga untuk nomor yang mengikuti
	// (satu set). D-225: revisi 0 tidak diisi, karena sama dengan nomor
	// tanpa revisi.
	// Isinya tetap bisa diubah.
	function fillKnownRevisions() {
		for (const row of rows) {
			const number = row.number.trim() || placeholder(row.key);
			const known = knownRevisions[number];
			if (known !== undefined && known > 0 && revisionText(row.revision) === '') {
				row.revision = String(known);
			}
		}
	}

	// placeholder memberi contoh nomor yang mengikuti (satu set).
	function placeholder(key: TypeKey): string {
		if (!oneSet || !source || source.key === key) {
			return '';
		}
		return followingNumber(splitLegacyNumber(source.number).number, prefixes[source.key] ?? '', prefixes[key] ?? '');
	}

	// Keadaan papan status (D-215, D-232, D-233).
	const stateKeys: Record<string, MessageKey> = {
		empty: 'legacyStateEmpty',
		draft: 'legacyStateDraft',
		returned: 'legacyStateReturned',
		to_verify: 'legacyStateToVerify',
		released: 'documentStatusReleasedMigrated'
	};

	function stateText(state: string): string {
		return t(stateKeys[state] ?? 'legacyStateDraft');
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		errors = {};
		failure = '';
		rows.forEach(splitNumber);
		rows = fillNames(rows);
		// Isian disusun sebelum tombol dikunci, supaya kesalahan di sini tidak menahan tombol.
		const input = {
			customer_id: customerId,
			one_set: oneSet,
			form_set_id: formSetId ?? undefined,
			documents: setDocuments(rows, oneSet),
			model_ids: modelIds,
			part_number_ids: partIds.filter((id) => partChoices.some((p) => p.id === id))
		};
		busy = true;
		const result = await migrateSet(input);
		busy = false;
		if (!result.ok) {
			const details = result.error.body?.details ?? [];
			errors = Object.fromEntries(details.map((d) => [d.field, problemText(d)]));
			const shown = details.some((d) => d.field.startsWith('documents.') || d.field === 'model_ids' || d.field === 'form_set' || d.field === 'part_number_ids');
			if (!shown) {
				failure = details.length > 0 ? problemText(details[0]) : failureText(result.error);
			}
			return;
		}
		// Dokumen pertama langsung dibuka: PFD bila ada di set itu (server memberi
		// urutan PFD, PFMEA, CP). Pesan hasilnya tampil di halaman dokumen.
		const numbers = result.data.items.map((d) => d.number).join(', ');
		await goto(`/documents/view?id=${encodeURIComponent(result.data.items[0].id)}`, { state: { notice: t('legacySetDone', { numbers }) } });
	}
</script>

<h1>{t('legacyTitle')}</h1>
<p>{t('legacyIntro')}</p>

{#if !canMigrate}
	<p>{t('legacyNoPermission')}</p>
{:else}
	<p><a class="button" href="/migration/import"><Icon name="upload" />{t('legacyImportLink')}</a></p>
	{#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
	{#if message}<p role="status">{message}</p>{/if}

	<div class="field chooser">
		<label for="migration-customer">{t('documentCustomer')}</label>
		<select id="migration-customer" bind:value={customerId} onchange={chooseCustomer}>
			<option value="">{t('numberCustomerChoose')}</option>
			{#each customers as c (c.id)}
				<option value={c.id}>{c.code} · {c.name}</option>
			{/each}
		</select>
	</div>

	{#if failure}<p class="error" role="alert">{failure}</p>{/if}

	{#if overview}
		<section aria-labelledby="migration-ready-h">
			<h2 id="migration-ready-h">{t('legacyReadyTitle')}</h2>
			<ol class="steps" data-testid="migration-ready">
				{#each steps as step (step.key)}
					<li data-state={step.state}>
						<strong>{t(stepTitle[step.key])}</strong>
						<span class="mark">{t(stepState[step.state])}</span>
						{#if step.key === 'mode'}
							<p>{t(step.state === 'done' ? 'legacyReadyModeOn' : 'legacyReadyModeOff')}</p>
						{:else if step.key === 'form_set'}
							{#if step.state === 'done'}
								<p>{t('legacyReadyFormSet')}</p>
							{:else if gap}
								<!-- E-158 opsi a (D-237): rantai yang harus terbit, dan siapa yang ditunggu. -->
								<p>{t('legacyGapIntro', { name: gap.name, version: String(gap.version) })}</p>
								<ul data-testid="form-set-gap">
									{#each gap.sheets as sheet (sheet.key)}
										<li>
											{#if sheet.published}{t('legacyGapPublished', { name: sheet.name, version: String(sheet.version) })}{:else}<a href="/format-templates?version={sheet.versionId}">{t('legacyGapDraft', { name: sheet.name, version: String(sheet.version) })}</a>{/if}
										</li>
									{/each}
									<li>
										<a href="/form-sets#set-{gap.id}">{t('legacyGapSet', { right: t('permV3') })}</a>
										{#if gap.waiting.length > 0}{t('legacyGapWaiting', { names: gap.waiting.join(', ') })}{/if}
									</li>
								</ul>
							{:else}
								<p><a href="/form-sets">{t('legacyReadyNoFormSet')}</a></p>
							{/if}
						{:else if step.key === 'models'}
							<p>{#if step.state === 'done'}{t('legacyReadyModels', { count: String(overview.models) })}{:else}<a href="/models">{t('legacyReadyNoModels')}</a>{/if}</p>
						{:else if step.key === 'processes'}
							<p>{#if step.state === 'done'}{t('legacyReadyProcesses', { count: String(overview.processes) })}{:else}<a href="/processes">{t('legacyReadyNoProcesses')}</a>{/if}</p>
						{:else}
							<p>
								{step.state === 'done' ? t('legacyNumbersFree', { count: String(Object.keys(knownRevisions).length) }) : t('legacyNumbersNone')}
								{#if can('E-8')}<a href="/numbers/import">{t('numberImportTitle')}</a>{/if}
							</p>
						{/if}
					</li>
				{/each}
			</ol>
		</section>

		<section aria-labelledby="migration-set-h">
			<h2 id="migration-set-h">{t('legacySetTitle')}</h2>
			<p class="hint">{t('legacySetHint')}</p>
			{#if !ready}<p class="hint">{t('legacySetNotReady')}</p>{/if}
			<form onsubmit={submit} novalidate>
				<label class="check"><input type="checkbox" bind:checked={oneSet} /> {t('legacyOneSet')}</label>
				<p class="hint">{t(oneSet ? 'legacyOneSetHint' : 'legacyNotSetHint')}</p>
				<div class="table-wrap">
					<table class="set-table" data-testid="migration-set">
						<thead>
							<tr>
								<th scope="col">{t('numberColumnType')}</th>
								<th scope="col">{t('migrateNumber')}</th>
								<th scope="col">{t('migrateRevision')}</th>
								<th scope="col">{t('migrateEffectiveDate')}</th>
								<th scope="col">{t('migratePreparedBy')}</th>
								<th scope="col">{t('migrateApprovedBy')}</th>
							</tr>
						</thead>
						<tbody>
							{#each rows as row (row.key)}
								{@const name = typeNames[row.key] ?? row.key}
								{@const field = `documents.${row.key}`}
								<tr>
									<th scope="row">{name}</th>
									<td>
										<input
											type="text"
											class="mono"
											aria-label={t('legacyNumberOf', { type: name })}
											placeholder={placeholder(row.key)}
											bind:value={row.number}
											onblur={() => splitNumber(row)}
										/>
										{#if errors[`${field}.number`]}<p class="error">{errors[`${field}.number`]}</p>{/if}
										{#if errors[`${field}.document_type_key`]}<p class="error">{errors[`${field}.document_type_key`]}</p>{/if}
									</td>
									<td>
										<input type="number" min="0" class="narrow" aria-label={t('legacyRevisionOf', { type: name })} bind:value={row.revision} />
										{#if errors[`${field}.revision`]}<p class="error">{errors[`${field}.revision`]}</p>{/if}
									</td>
									<td>
										<input type="date" aria-label={t('legacyDateOf', { type: name })} bind:value={row.effectiveDate} />
										{#if errors[`${field}.effective_date`]}<p class="error">{errors[`${field}.effective_date`]}</p>{/if}
									</td>
									<td>
										<input type="text" aria-label={t('legacyPreparedOf', { type: name })} bind:value={row.preparedBy} />
										{#if errors[`${field}.prepared_by`]}<p class="error">{errors[`${field}.prepared_by`]}</p>{/if}
									</td>
									<td>
										<input type="text" aria-label={t('legacyApprovedOf', { type: name })} bind:value={row.approvedBy} />
										{#if errors[`${field}.approved_by`]}<p class="error">{errors[`${field}.approved_by`]}</p>{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				<p class="hint">{t('legacyNamesHint')}</p>
				{#if errors.documents}<p class="error">{errors.documents}</p>{/if}
				<FormatChoice {customerId} error={errors.form_set} onchange={(id) => (formSetId = id)} />
				<fieldset>
					<legend>{t('documentModels')}</legend>
					{#each models as m (m.id)}
						<label><input type="checkbox" bind:group={modelIds} value={m.id} /> {m.name}</label>
					{/each}
					{#if models.length === 0}<p class="hint">{t('documentNoModels')}</p>{/if}
					{#if errors.model_ids}<p class="error">{errors.model_ids}</p>{/if}
				</fieldset>
				{#if partChoices.length > 0}
					<fieldset>
						<legend>{t('documentPartNumbers')}</legend>
						{#each partChoices as p (p.id)}
							<label><input type="checkbox" bind:group={partIds} value={p.id} /> {p.number}{p.name ? ` · ${p.name}` : ''}</label>
						{/each}
						{#if errors.part_number_ids}<p class="error">{errors.part_number_ids}</p>{/if}
					</fieldset>
				{/if}
				<p><button type="submit" class="primary" disabled={busy || formSetId === null}>{t('legacySetSubmit')}</button></p>
			</form>
		</section>

		<section aria-labelledby="migration-board-h">
			<h2 id="migration-board-h">{t('legacyBoardTitle')}</h2>
			<p class="hint">{t('legacyBoardHint')}</p>
			{#if overview.documents.length === 0}
				<p>{t('legacyBoardEmpty')}</p>
			{:else}
				<div class="table-wrap">
					<table data-testid="migration-board">
						<thead>
							<tr>
								<th scope="col">{t('numberColumnNumber')}</th>
								<th scope="col">{t('numberColumnType')}</th>
								<th scope="col">{t('migrateRevision')}</th>
								<th scope="col">{t('documentRows')}</th>
								<th scope="col">{t('legacyEnteredBy')}</th>
								<th scope="col">{t('numberColumnStatus')}</th>
								<th scope="col">{t('legacyCorrectColumn')}</th>
							</tr>
						</thead>
						<tbody>
							{#each overview.documents as d, at (d.id)}
								{@const size = setSize(at)}
								<tr>
									<td><a href="/documents/view?id={d.id}" class="mono">{d.number}</a></td>
									<td>{d.document_type}</td>
									<td>{d.revision}</td>
									<td>{d.rows}</td>
									<td>{d.entered_by} · {formatDateTime(d.entered_at)}</td>
									<td>
										<span class="badge" data-legacy={d.state}>{stateText(d.state)}</span>
										{#if d.verified_by}
											<span class="hint">{t('legacyVerifiedBy', { name: d.verified_by })}</span>
										{:else if d.state === 'to_verify' && d.last_check}
											<span class="hint">{t('legacyMarkedBy', { name: d.last_check.by })}</span>
										{:else if d.state === 'returned' && d.last_check}
											<span class="hint">{t('legacyReturnedBy', { name: d.last_check.by, note: d.last_check.note ?? '' })}</span>
										{/if}
									</td>
									{#if size > 0}
										<td rowspan={size}>
											{#if correctable(d.set_id)}
												<a class="button" href="/migration/correct?document={d.id}" aria-label="{t('legacyCorrect')}: {setNumbers(d.set_id)}">{t('legacyCorrect')}</a>
											{/if}
										</td>
									{/if}
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</section>
	{/if}
{/if}

<style>
	.chooser {
		max-width: 28rem;
		margin-bottom: 1.5rem;
	}

	.steps {
		margin: 0;
		padding-left: 1.5rem;
		display: grid;
		gap: 10px;
	}

	.steps > li::marker {
		font-weight: 600;
	}

	.steps p {
		margin: 2px 0 0;
		color: var(--text-2);
	}

	.steps ul {
		margin: 4px 0 0;
		padding-left: 1.25rem;
	}

	.mark {
		margin-left: 6px;
		font-size: 14px;
		color: var(--text-3);
	}

	[data-state='open'] > .mark {
		color: var(--warning);
		font-weight: 600;
	}

	[data-state='done'] > .mark {
		color: var(--success);
	}

	.table-wrap {
		overflow-x: auto;
	}

	.set-table input {
		width: 100%;
		min-width: 8rem;
	}

	.set-table input.narrow {
		min-width: 4rem;
	}

	fieldset {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
		margin: 1rem 0;
	}

	fieldset legend {
		padding: 0 4px;
	}

	.mono {
		font-family: 'Geist Mono Variable', monospace;
	}

	.badge + .hint {
		display: block;
	}
</style>
