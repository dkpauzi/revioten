<script lang="ts">
	// Pilihan format satu set dokumen (D-248), dipakai Make a document dan
	// Enter one set. Isi awalnya form set customer. onchange memberi ID form set
	// yang boleh dipakai, atau null selama kombinasinya belum terbit. Bila
	// dokumen lain di set yang sama sudah ada (follow), formatnya mengikuti
	// dokumen itu dan tidak ditanya lagi.
	import { onDestroy, onMount } from 'svelte';
	import { createFormSet, listFormSets, listFormatTemplates } from '#lib/api/client.ts';
	import type { FormSetList, FormatTemplate } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { choiceState, defaultChoice, formatOptions, sheetsOfVersion, type FormatChoice } from '#lib/formatChoice.ts';
	import { sheetKeys, type SheetKey } from '#lib/formSets.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { can } from '#lib/session.svelte.ts';

	let {
		customerId,
		follow = null,
		error = '',
		onchange
	}: {
		customerId: string;
		follow?: { number: string; form_set_version_id: string; form_set_name: string } | null;
		error?: string;
		onchange: (formSetId: string | null) => void;
	} = $props();

	const sheetLabels: Record<SheetKey, MessageKey> = { pfd: 'formSetSheetPfd', pfmea: 'formSetSheetPfmea', cp: 'formSetSheetCp' };

	let list = $state<FormSetList | null>(null);
	let templates = $state<FormatTemplate[]>([]);
	let choice = $state<FormatChoice>({ pfd: '', pfmea: '', cp: '' });
	let failure = $state('');
	let message = $state('');
	let busy = $state(false);

	let result = $derived(list ? choiceState(list, templates, choice, customerId) : null);
	// Format dengan rutenya sendiri (D-249), misalnya QCPC Koito.
	let routed = $derived(sheetKeys.flatMap((key) => templates.find((f) => f.id === choice[key] && f.approval_route) ?? []));

	// Customer yang diganti selagi data dimuat tidak boleh melapor lagi.
	let alive = true;
	onDestroy(() => (alive = false));

	onMount(async () => {
		if ((await load()) && alive) {
			choice = defaultChoice(list!, templates, customerId);
			report();
		}
	});

	async function load(): Promise<boolean> {
		const [sets, formats] = await Promise.all([listFormSets(), listFormatTemplates()]);
		if (!sets.ok || !formats.ok) {
			failure = failureText(!sets.ok ? sets.error : (formats as Extract<typeof formats, { ok: false }>).error);
			return false;
		}
		list = sets.data;
		templates = formats.data.items;
		return true;
	}

	function report() {
		onchange(result?.kind === 'ready' ? result.set.id : null);
	}

	function choose(key: SheetKey, id: string) {
		choice[key] = id;
		message = '';
		failure = '';
		report();
	}

	// propose mengajukan kombinasi sebagai form set baru (E-11). Penyetuju form
	// lain yang menerbitkannya di halaman Form sets (V-3, D-139).
	async function propose() {
		if (result?.kind !== 'propose') return;
		busy = true;
		failure = '';
		const created = await createFormSet(result.input);
		if (created.ok) {
			await load();
			message = t('formatChoiceProposed', { name: created.data.name });
			report();
		} else {
			const detail = created.error.body?.details?.[0];
			failure = detail ? problemText(detail, 'formSet') : failureText(created.error);
		}
		busy = false;
	}
</script>

<fieldset data-testid="format-choice">
	<legend>{t('formatChoiceTitle')}</legend>
	{#if list && follow}
		<p>
			{t('formatChoiceFollow', {
				number: follow.number, name: follow.form_set_name, formats: sheetsOfVersion(list, follow.form_set_version_id).join(', ')
			})}
		</p>
	{:else if list}
		<p class="hint">{t('formatChoiceHint')}</p>
		<div class="sheets">
			{#each sheetKeys as key (key)}
				<div class="field">
					<label for="format-{key}">{t(sheetLabels[key])}</label>
					<select id="format-{key}" value={choice[key]} onchange={(e) => choose(key, e.currentTarget.value)}>
						{#if choice[key] === ''}<option value="">{t('formSetSheetRequired')}</option>{/if}
						{#each formatOptions(templates, key, choice[key]) as f (f.id)}
							<option value={f.id}>{f.name}</option>
						{/each}
					</select>
				</div>
			{/each}
		</div>
		<div data-testid="format-choice-state" data-state={result?.kind}>
			{#if result?.kind === 'ready'}
				<p>{t('formatChoiceReady', { name: result.set.name })}</p>
			{:else if result?.kind === 'waiting'}
				<p>
					{t('formatChoiceWaiting', { name: result.set.name })}
					{#if result.waiting.length > 0}{t('legacyGapWaiting', { names: result.waiting.join(', ') })}{/if}
					<a href="/form-sets#set-{result.set.id}">{t('formatChoiceOpenSet')}</a>
				</p>
			{:else if result?.kind === 'unpublished'}
				<p>{t('formatChoiceUnpublished')}</p>
				<ul>
					{#each result.formats as f (f.versionId)}
						<li><a href="/format-templates?version={f.versionId}">{f.name}</a></li>
					{/each}
				</ul>
			{:else if result?.kind === 'propose'}
				<p>{t('formatChoiceNew')} {t(can('E-11') ? 'formatChoiceProposeHint' : 'formatChoiceAsk', { right: t('permV3') })}</p>
				{#if can('E-11')}<p><button type="button" onclick={propose} disabled={busy}>{t('formatChoicePropose')}</button></p>{/if}
			{/if}
		</div>
		{#each routed as f (f.id)}
			<p class="hint">{t('formatChoiceRoute', { format: f.name, route: f.approval_route?.name ?? '' })}</p>
		{/each}
	{/if}
	{#if message}<p role="status">{message}</p>{/if}
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	{#if error}<p class="error">{error}</p>{/if}
</fieldset>

<style>
	fieldset {
		margin: 1rem 0;
	}

	legend {
		padding: 0 4px;
	}

	.sheets {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
	}

	.sheets .field {
		flex: 1 1 11rem;
		max-width: 20rem;
	}

	[data-state] > p {
		margin-top: 0.75rem;
	}

	[data-state='ready'] > p {
		color: var(--success);
	}

	[data-state='waiting'] > p,
	[data-state='unpublished'] > p {
		color: var(--warning);
	}
</style>
