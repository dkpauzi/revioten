<script lang="ts">
	// Betulkan set ini (D-258): nomor, data hardcopy, model, dan part number
	// satu set dokumen lama yang belum diverifikasi, dalam satu formulir.
	// Dibuka dari papan Legacy documents (?document=<id dokumen mana pun di
	// set itu>). Dokumen yang sudah diverifikasi tampil terkunci. Aturannya di
	// server (internal/document/migrate_correct.go); logika layarnya di
	// web/src/lib/correction.ts.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { correctMigrationSet, getDocument, getSystemSettings, listDocumentTypes, listModels, listPartNumbers } from '#lib/api/client.ts';
	import type { Document, Model, PartNumber } from '#lib/api/gen/index.ts';
	import { changesOf, correctionInput, correctionRows, follow, isChanged, scopeOf, scopeToSend, sharesRunningNumber, splitRevision, type ChangedField, type CorrectionRow, type Scope } from '#lib/correction.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import type { TypeKey } from '#lib/migration.ts';
	import { can } from '#lib/session.svelte.ts';

	let canMigrate = $derived(can('E-10'));
	let migrationMode = $state(true);
	let loaded = $state(false);
	let loadError = $state('');
	let customerId = $state('');
	let rows = $state<CorrectionRow[]>([]);
	let prefixes = $state<Record<string, string>>({});
	let models = $state<Model[]>([]);
	let parts = $state<PartNumber[]>([]);
	let scope = $state<Scope>({ models: [], parts: [], same: true });
	let modelIds = $state<string[]>([]);
	let partIds = $state<string[]>([]);
	let oneSet = $state(true);
	let errors = $state<Record<string, string>>({});
	let failure = $state('');
	let busy = $state(false);

	let open = $derived(rows.filter((r) => !r.locked));
	let locked = $derived(rows.filter((r) => r.locked));
	let partChoices = $derived(parts.filter((p) => modelIds.includes(p.model.id)));
	// Part number model yang tidak dicentang lagi ikut dilepas.
	let chosenParts = $derived(partIds.filter((id) => partChoices.some((p) => p.id === id)));
	let newScope = $derived(scopeToSend(scope, modelIds, chosenParts));
	let changes = $derived(
		changesOf(rows, newScope, {
			models: Object.fromEntries(models.map((m) => [m.id, m.name])),
			parts: Object.fromEntries(parts.map((p) => [p.id, p.number]))
		})
	);
	let back = $derived(customerId === '' ? '/migration' : `/migration?customer=${encodeURIComponent(customerId)}`);

	const fieldNames: Record<ChangedField, MessageKey> = {
		number: 'migrateNumber',
		revision: 'migrateRevision',
		effectiveDate: 'migrateEffectiveDate',
		preparedBy: 'migratePreparedBy',
		approvedBy: 'migrateApprovedBy',
		models: 'documentModels',
		parts: 'documentPartNumbers'
	};

	onMount(async () => {
		if (canMigrate) {
			await load(page.url.searchParams.get('document') ?? '');
		}
		loaded = true;
	});

	async function load(id: string) {
		if (id === '') {
			loadError = t('legacyCorrectNoDocument');
			return;
		}
		const first = await getDocument(id);
		if (!first.ok) {
			loadError = failureText(first.error);
			return;
		}
		customerId = first.data.customer_id;
		const [members, modelResult, partResult, typeResult, settings] = await Promise.all([
			Promise.all(first.data.set.map((m) => (m.id === id ? first : getDocument(m.id)))),
			listModels(customerId),
			listPartNumbers(customerId),
			listDocumentTypes(),
			getSystemSettings()
		]);
		const docs: Document[] = [];
		for (const m of members) {
			if (!m.ok) {
				loadError = failureText(m.error);
				return;
			}
			docs.push(m.data);
		}
		if (!modelResult.ok || !partResult.ok || !typeResult.ok) {
			const failed = [modelResult, partResult, typeResult].find((r) => !r.ok);
			loadError = failed && !failed.ok ? failureText(failed.error) : '';
			return;
		}
		migrationMode = settings.ok && settings.data.migration_mode;
		prefixes = Object.fromEntries(typeResult.data.items.flatMap((d) => (d.key ? [[d.key, d.prefix]] : [])));
		const used = docs.flatMap((d) => d.models.map((m) => m.id));
		models = modelResult.data.items.filter((m) => !m.eol_at || used.includes(m.id));
		parts = partResult.data.items;
		rows = correctionRows(docs);
		scope = scopeOf(docs);
		modelIds = [...scope.models];
		partIds = [...scope.parts];
		oneSet = sharesRunningNumber(rows, prefixes);
	}

	function typed(key: TypeKey) {
		if (oneSet) {
			rows = follow(rows, key, prefixes);
		}
	}

	// Revisi yang ikut diketik, misalnya SH-AB-026-02, pindah ke kolomnya.
	function left(key: TypeKey) {
		rows = rows.map((r) => (r.key === key ? splitRevision(r) : r));
		typed(key);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		errors = {};
		failure = '';
		rows = rows.map((r) => (r.locked ? r : splitRevision(r)));
		busy = true;
		const result = await correctMigrationSet(open[0].id, correctionInput(rows, newScope));
		busy = false;
		if (!result.ok) {
			const details = result.error.body?.details ?? [];
			errors = Object.fromEntries(details.map((d) => [d.field, problemText(d)]));
			const elsewhere = details.filter((d) => !shownInForm(d.field));
			failure = details.length === 0 ? failureText(result.error) : elsewhere.map((d) => errors[d.field]).join(' ');
			return;
		}
		const numbers = result.data.items.map((d) => d.number).join(', ');
		await goto(back, { state: { notice: t('legacyCorrectDone', { numbers }) } });
	}

	// shownInForm: masalah yang tampil di samping isiannya sendiri.
	function shownInForm(field: string): boolean {
		return field === 'model_ids' || field === 'part_number_ids' || /^documents\.\w+\.(number|revision|effective_date|prepared_by|approved_by)$/.test(field);
	}
</script>

{#snippet previous(row: CorrectionRow, field: 'number' | 'revision' | 'effectiveDate' | 'preparedBy' | 'approvedBy', problem: string)}
	{#if isChanged(row, field)}<span class="hint">{t('legacyCorrectPrevious', { value: String(row.before[field]) || '—' })}</span>{/if}
	{#if errors[`documents.${row.key}.${problem}`]}<p class="error">{errors[`documents.${row.key}.${problem}`]}</p>{/if}
{/snippet}

<h1>{t('legacyCorrectTitle')}</h1>
<p><a class="back" href={back}>{t('legacyBack')}</a></p>

{#if !canMigrate}
	<p>{t('legacyNoPermission')}</p>
{:else if loadError}
	<p class="error" role="alert">{loadError}</p>
{:else if loaded && open.length === 0}
	<p>{t('legacyCorrectAllLocked')}</p>
{:else if loaded}
	<p>{t('legacyCorrectIntro')}</p>
	{#if !migrationMode}<p class="hint" data-migration="off">{t('migrationModeOff')}</p>{/if}
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	<form onsubmit={save} novalidate data-testid="correct-set">
		{#if open.length > 1}
			<label class="check"><input type="checkbox" bind:checked={oneSet} /> {t('legacyOneSet')}</label>
			<p class="hint">{t(oneSet ? 'legacyCorrectOneSetHint' : 'legacyCorrectNotSetHint')}</p>
		{/if}
		<div class="table-wrap">
			<table class="set-table">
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
					{#each rows as row (row.id)}
						<tr>
							<th scope="row">{row.type}</th>
							<td>
								<input
									type="text"
									class="mono"
									class:changed={isChanged(row, 'number')}
									disabled={row.locked}
									aria-label={t('legacyNumberOf', { type: row.type })}
									bind:value={row.number}
									oninput={() => typed(row.key)}
									onblur={() => left(row.key)}
								/>
								{@render previous(row, 'number', 'number')}
							</td>
							<td>
								<input type="number" min="0" class="narrow" class:changed={isChanged(row, 'revision')} disabled={row.locked} aria-label={t('legacyRevisionOf', { type: row.type })} bind:value={row.revision} />
								{@render previous(row, 'revision', 'revision')}
							</td>
							<td>
								<input type="date" class:changed={isChanged(row, 'effectiveDate')} disabled={row.locked} aria-label={t('legacyDateOf', { type: row.type })} bind:value={row.effectiveDate} />
								{@render previous(row, 'effectiveDate', 'effective_date')}
							</td>
							<td>
								<input type="text" maxlength="200" class:changed={isChanged(row, 'preparedBy')} disabled={row.locked} aria-label={t('legacyPreparedOf', { type: row.type })} bind:value={row.preparedBy} />
								{@render previous(row, 'preparedBy', 'prepared_by')}
							</td>
							<td>
								<input type="text" maxlength="500" class:changed={isChanged(row, 'approvedBy')} disabled={row.locked} aria-label={t('legacyApprovedOf', { type: row.type })} bind:value={row.approvedBy} />
								{@render previous(row, 'approvedBy', 'approved_by')}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		{#each locked as row (row.id)}
			<p class="hint" data-testid="correct-locked">{t(row.legacy ? 'legacyCorrectLocked' : 'legacyCorrectLockedNew', { type: row.type, models: row.modelNames.join(', ') })}</p>
		{/each}
		{#if !scope.same}
			<p class="hint">{t('legacyCorrectMixed', { list: open.map((r) => `${r.type}: ${r.modelNames.join(', ')}${r.partNames.length > 0 ? ` (${r.partNames.join(', ')})` : ''}`).join('; ') })}</p>
		{/if}
		<fieldset>
			<legend>{t('documentModels')}</legend>
			{#each models as m (m.id)}
				<label><input type="checkbox" bind:group={modelIds} value={m.id} /> {m.name}</label>
			{/each}
			{#if errors.model_ids}<p class="error">{errors.model_ids}</p>{/if}
		</fieldset>
		{#if partChoices.length > 0 || errors.part_number_ids}
			<fieldset>
				<legend>{t('documentPartNumbers')}</legend>
				{#each partChoices as p (p.id)}
					<label><input type="checkbox" bind:group={partIds} value={p.id} /> {p.number}{p.name ? ` · ${p.name}` : ''}</label>
				{/each}
				{#if errors.part_number_ids}<p class="error">{errors.part_number_ids}</p>{/if}
			</fieldset>
		{/if}

		<section class="summary" aria-labelledby="correct-changes-h" data-testid="correct-changes">
			<h2 id="correct-changes-h">{t('legacyCorrectChanges')}</h2>
			{#if changes.length === 0}
				<p>{t('legacyCorrectNothing')}</p>
			{:else}
				<ul>
					{#each changes as c (c.type)}
						<li>
							<strong>{c.type}</strong>
							<ul>
								{#each c.items as item (item.field)}
									<li>{t('legacyCorrectChange', { field: t(fieldNames[item.field]), from: item.from || '—', to: item.to || '—' })}</li>
								{/each}
								{#if c.ready}<li>{t('legacyCorrectUnmark')}</li>{/if}
							</ul>
						</li>
					{/each}
				</ul>
				<p class="hint">{t('legacyCorrectVerifier')}</p>
			{/if}
		</section>
		<p class="hint">{t('legacyCorrectNumberHint')}</p>
		<p class="hint">{t('legacyCorrectLimits')}</p>
		<p class="actions">
			<button type="submit" class="primary" disabled={busy || !migrationMode || changes.length === 0}>{t('legacyCorrectSave')}</button>
			<a class="button" href={back}>{t('legacyDataCancel')}</a>
		</p>
	</form>
{/if}

<style>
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

	.set-table td {
		vertical-align: top;
	}

	.set-table .hint {
		display: block;
		margin-top: 4px;
	}

	input.changed {
		background: var(--warning-weak);
		border-color: var(--warning);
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

	.summary {
		margin: 1rem 0;
		padding: 12px 16px;
		background: var(--surface-2);
		border: 1px solid var(--border);
		border-radius: var(--radius);
	}

	.summary h2 {
		margin: 0 0 6px;
		font-size: 16px;
	}

	.summary ul {
		margin: 0;
		padding-left: 1.25rem;
	}

	.summary p {
		margin: 6px 0 0;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}

	.mono {
		font-family: var(--font-mono);
	}
</style>
