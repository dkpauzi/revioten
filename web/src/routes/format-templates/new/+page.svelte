<script lang="ts">
	// Halaman Add a format template (M3.1, R-TPL-01), dipisah dari halaman edit
	// sejak Tahap C (D-238), supaya form ini dan pesannya tidak tercampur dengan
	// template yang sedang diubah. Hanya pemegang E-11; server tetap memeriksa.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { createFormatTemplate, listCustomers, listDocumentTypes, listFormatTemplates, type ApiFailure } from '#lib/api/client.ts';
	import type { Customer, DocumentType, FormatTemplate, NewFormatTemplate } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { allowedMethodologies, allowedRiskMethods, methodologyText, riskText, templateLabel } from '#lib/formats.ts';
	import { t } from '#lib/i18n/index.ts';
	import { can } from '#lib/session.svelte.ts';
	import { latestVersion } from '#lib/versions.ts';

	let templates = $state<FormatTemplate[]>([]);
	let documentTypes = $state<DocumentType[]>([]);
	let customers = $state<Customer[]>([]);
	let canEdit = $derived(can('E-11'));

	let failure = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let draft = $state<{ name: string; documentTypeId: string; methodology: string; customerId: string; riskMethod: string; copyFrom: string }>(
		{ name: '', documentTypeId: '', methodology: '', customerId: '', riskMethod: '', copyFrom: '' }
	);

	// Versi yang bisa disalin: versi terakhir setiap template dengan jenis dokumen yang dipilih.
	let copySources = $derived(templates.filter((ft) => ft.document_type.id === draft.documentTypeId && !ft.hidden));
	// Jenis dokumen yang dipilih, untuk menyaring metodologi dan metode risiko (K-8).
	let draftTypeKey = $derived(documentTypes.find((d) => d.id === draft.documentTypeId)?.key);

	// typeChanged mengosongkan pilihan yang tidak cocok lagi dengan jenis baru.
	// Jenisnya dibaca dari select itu sendiri, tidak bergantung pada urutan
	// bind:value dan onchange.
	function typeChanged(event: Event & { currentTarget: HTMLSelectElement }) {
		const key = documentTypes.find((d) => d.id === event.currentTarget.value)?.key;
		draft.copyFrom = '';
		if (draft.methodology && !(allowedMethodologies(key) as string[]).includes(draft.methodology)) {
			draft.methodology = '';
		}
		if (draft.riskMethod && !(allowedRiskMethods(key) as string[]).includes(draft.riskMethod)) {
			draft.riskMethod = '';
		}
	}

	onMount(async () => {
		const [templateResult, typeResult, customerResult] = await Promise.all([listFormatTemplates(), listDocumentTypes(), listCustomers()]);
		for (const result of [templateResult, typeResult, customerResult]) {
			if (!result.ok) {
				failure = failureText(result.error);
			}
		}
		templates = templateResult.ok ? templateResult.data.items : [];
		// Hanya PFD, PFMEA, dan CP yang punya format template (R-TPL-01).
		documentTypes = typeResult.ok ? typeResult.data.items.filter((d) => d.key !== undefined) : [];
		customers = customerResult.ok ? customerResult.data.items.filter((c) => c.active) : [];
	});

	// showErrors menampilkan masalah per field, atau pesan umum bila tidak ada.
	function showErrors(error: ApiFailure) {
		const details = error.body?.details ?? [];
		fieldErrors = Object.fromEntries(details.map((d) => [d.field, problemText(d, 'formatTemplate')]));
		failure = details.length === 0 ? failureText(error) : '';
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		failure = '';
		fieldErrors = {};
		const input: NewFormatTemplate = { name: draft.name, document_type_id: draft.documentTypeId };
		if (draft.methodology) {
			input.methodology = draft.methodology as NewFormatTemplate['methodology'];
		}
		if (draft.customerId) {
			input.customer_id = draft.customerId;
		}
		if (draft.copyFrom) {
			input.copy_from_version_id = draft.copyFrom;
		} else if (draft.riskMethod) {
			input.risk_method = draft.riskMethod as NewFormatTemplate['risk_method'];
		}
		const result = await createFormatTemplate(input);
		if (!result.ok) {
			showErrors(result.error);
			return;
		}
		// Template baru langsung dibuka, supaya field-nya bisa ditambah.
		await goto(`/format-templates?template=${encodeURIComponent(result.data.id)}`, { state: { notice: t('formatCreated', { name: result.data.name }) } });
	}
</script>

<p><a class="back" href="/format-templates">{t('formatBack')}</a></p>
<h1>{t('formatCreateTitle')}</h1>

{#if !canEdit}
	<p>{t('formatReadOnly')}</p>
{:else}
	<p>{t('formatCreateIntro')}</p>
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	<section>
		<form class="row" onsubmit={create} novalidate>
			<div class="field">
				<label for="create-name">{t('formatName')}</label>
				<input id="create-name" bind:value={draft.name} autocomplete="off" maxlength="200" />
				{#if fieldErrors.name}<p class="error">{fieldErrors.name}</p>{/if}
			</div>
			<div class="field">
				<label for="create-type">{t('formatDocumentType')}</label>
				<select id="create-type" bind:value={draft.documentTypeId} onchange={typeChanged}>
					<option value=""></option>
					{#each documentTypes as d (d.id)}
						<option value={d.id}>{d.name}</option>
					{/each}
				</select>
				{#if fieldErrors.document_type_id}<p class="error">{fieldErrors.document_type_id}</p>{/if}
			</div>
			<div class="field">
				<label for="create-methodology">{t('formatMethodology')}</label>
				<select id="create-methodology" bind:value={draft.methodology}>
					<option value="">{t('formatMethodologyNone')}</option>
					{#each allowedMethodologies(draftTypeKey) as m (m)}
						<option value={m}>{methodologyText(m)}</option>
					{/each}
				</select>
			</div>
			<div class="field">
				<label for="create-customer">{t('formatCustomer')}</label>
				<select id="create-customer" bind:value={draft.customerId}>
					<option value="">{t('formatCustomerAll')}</option>
					{#each customers as c (c.id)}
						<option value={c.id}>{c.code} · {c.name}</option>
					{/each}
				</select>
				{#if fieldErrors.customer_id}<p class="error">{fieldErrors.customer_id}</p>{/if}
			</div>
			<div class="field">
				<label for="create-copy">{t('formatCopyFrom')}</label>
				<select id="create-copy" bind:value={draft.copyFrom}>
					<option value="">{t('formatCopyNone')}</option>
					{#each copySources as ft (ft.id)}
						<option value={latestVersion(ft.versions)?.id}>{templateLabel(ft)}</option>
					{/each}
				</select>
				{#if fieldErrors.copy_from_version_id}<p class="error">{fieldErrors.copy_from_version_id}</p>{/if}
			</div>
			{#if !draft.copyFrom}
				<div class="field">
					<label for="create-risk">{t('formatRiskMethod')}</label>
					<select id="create-risk" bind:value={draft.riskMethod}>
						<option value="">{t('formatRiskChoose')}</option>
						{#each allowedRiskMethods(draftTypeKey) as r (r)}
							<option value={r}>{riskText(r)}</option>
						{/each}
					</select>
					{#if fieldErrors.risk_method}<p class="error">{fieldErrors.risk_method}</p>{/if}
				</div>
			{/if}
			<button type="submit">{t('formatCreate')}</button>
		</form>
	</section>
{/if}

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
		align-items: flex-start;
	}

	/* Tombol diturunkan setinggi label, sejajar dengan kotak isian. */
	.row > button {
		margin-top: var(--label-space);
	}

	.field {
		margin-bottom: 1rem;
	}
</style>
