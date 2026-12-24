<script lang="ts">
	// Halaman Add a form set (D-133), dipisah dari halaman Form sets sejak Tahap
	// C (D-238), dengan pola yang sama seperti Add a format template. Hanya
	// pemegang E-11; server tetap memeriksa setiap operasi.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { createFormSet, listFormatTemplates } from '#lib/api/client.ts';
	import type { FormatTemplate } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { sheetKeys, sheetOptions, type SheetKey } from '#lib/formSets.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { can } from '#lib/session.svelte.ts';

	const sheetLabels: Record<SheetKey, MessageKey> = { pfd: 'formSetSheetPfd', pfmea: 'formSetSheetPfmea', cp: 'formSetSheetCp' };

	let templates = $state<FormatTemplate[]>([]);
	let canEdit = $derived(can('E-11'));
	let failure = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let draft = $state<{ name: string } & Record<SheetKey, string>>({ name: '', pfd: '', pfmea: '', cp: '' });

	onMount(async () => {
		const result = await listFormatTemplates();
		if (!result.ok) {
			failure = failureText(result.error);
			return;
		}
		templates = result.data.items;
	});

	async function create(event: SubmitEvent) {
		event.preventDefault();
		failure = '';
		fieldErrors = {};
		const result = await createFormSet({
			name: draft.name,
			pfd_format_version_id: draft.pfd,
			pfmea_format_version_id: draft.pfmea,
			cp_format_version_id: draft.cp
		});
		if (!result.ok) {
			const details = result.error.body?.details ?? [];
			fieldErrors = Object.fromEntries(details.map((d) => [d.field, problemText(d, 'formSet')]));
			failure = details.length === 0 ? failureText(result.error) : '';
			return;
		}
		await goto(`/form-sets#set-${result.data.id}`, { state: { notice: t('formSetCreated', { name: result.data.name }) } });
	}
</script>

<p><a class="back" href="/form-sets">{t('formSetsBack')}</a></p>
<h1>{t('formSetCreateTitle')}</h1>

{#if !canEdit}
	<p>{t('formSetsReadOnly')}</p>
{:else}
	<p>{t('formSetsIntro')}</p>
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	<section>
		<form class="sheets" onsubmit={create} novalidate>
			<div class="field">
				<label for="new-set-name">{t('formSetName')}</label>
				<input id="new-set-name" bind:value={draft.name} autocomplete="off" maxlength="200" />
				{#if fieldErrors.name}<p class="error">{fieldErrors.name}</p>{/if}
			</div>
			{#each sheetKeys as key (key)}
				<div class="field">
					<label for="new-set-{key}">{t(sheetLabels[key])}</label>
					<select id="new-set-{key}" bind:value={draft[key]}>
						<option value="">{t('formSetSheetRequired')}</option>
						{#each sheetOptions(templates, key) as o (o.id)}
							<option value={o.id}>{o.label}</option>
						{/each}
					</select>
					{#if fieldErrors[`${key}_format_version_id`]}<p class="error">{fieldErrors[`${key}_format_version_id`]}</p>{/if}
				</div>
			{/each}
			<button type="submit">{t('formSetCreate')}</button>
		</form>
	</section>
{/if}

<style>
	.sheets {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
		align-items: flex-start;
	}

	.sheets > button {
		margin-top: var(--label-space);
	}

	.sheets select {
		max-width: 22rem;
	}
</style>
