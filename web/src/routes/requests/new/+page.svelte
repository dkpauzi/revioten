<script lang="ts">
	// Ajukan perubahan (D-244, R-CHG-01, R-CHG-02): formulir untuk orang yang
	// melihat dokumen terbit. Hanya dokumen terbit yang bisa dipilih. Dokumen
	// pendukung dikirim bersama permintaannya, dan wajib bagi pemohon tanpa L-4.
	// ?document=<id> mengisi customer dan mencentang dokumen itu.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { getReleasedDocument, listChangeSources, listChangeTypes, listCustomers, listReleasedDocuments, submitChangeRequest } from '#lib/api/client.ts';
	import type { ChangeSource, ChangeType, Customer, DocumentSummary } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { requestsOnly } from '#lib/requests.ts';
	import { can } from '#lib/session.svelte.ts';

	let customers = $state<Customer[]>([]);
	let triggers = $state<ChangeSource[]>([]);
	let types = $state<ChangeType[]>([]);
	let documents = $state<DocumentSummary[] | null>(null);
	let loadError = $state('');
	let failure = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let sending = $state(false);

	let customerId = $state('');
	let draft = $state({ triggerId: '', changeTypeId: '', reason: '', documentIds: [] as string[] });
	let files = $state<FileList | null>(null);

	onMount(async () => {
		const [c, s, ty] = await Promise.all([listCustomers(), listChangeSources(), listChangeTypes()]);
		if (!c.ok) {
			loadError = failureText(c.error);
			return;
		}
		customers = c.data.items.filter((x) => x.active);
		// Hanya pemicu biasa yang aktif; sumber mekanisme dipakai sistem (D-113).
		triggers = s.ok ? s.data.items.filter((x) => x.active && !x.mechanism) : [];
		types = ty.ok ? ty.data.items : [];
		const wanted = page.url.searchParams.get('document') ?? '';
		if (wanted !== '') {
			const doc = await getReleasedDocument(wanted);
			if (doc.ok && customers.some((x) => x.id === doc.data.customer_id)) {
				customerId = doc.data.customer_id;
				await loadDocuments();
				draft.documentIds = (documents ?? []).filter((d) => d.id === wanted).map((d) => d.id);
			}
		}
	});

	async function loadDocuments() {
		documents = null;
		draft.documentIds = [];
		if (customerId === '') {
			return;
		}
		const result = await listReleasedDocuments(customerId);
		loadError = result.ok ? '' : failureText(result.error);
		documents = result.ok ? result.data.items : null;
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		failure = '';
		fieldErrors = {};
		sending = true;
		const result = await submitChangeRequest(
			{ customer_id: customerId, trigger_id: draft.triggerId, change_type_id: draft.changeTypeId, reason: draft.reason, document_ids: draft.documentIds },
			[...(files ?? [])]
		);
		sending = false;
		if (result.ok) {
			await goto(`/changes/view?id=${result.data.id}`, { state: { notice: t('changeCreated', { ref: result.data.ref }) } });
			return;
		}
		const details = result.error.body?.details ?? [];
		fieldErrors = Object.fromEntries(details.map((d) => [d.field, d.field === 'file' && d.code === 'required' ? t('requestFilesRequired') : problemText(d)]));
		if (details.length === 0) {
			failure = failureText(result.error);
		}
	}
</script>

<h1>{t('requestNew')}</h1>
<p class="hint">{t('requestNewHint')}</p>
{#if loadError}<p class="error" role="alert">{loadError}</p>{/if}

{#if !can('E-3')}
	<p class="error" role="alert">{t('errorForbidden')}</p>
{:else}
	<form onsubmit={submit} novalidate>
		<div class="grid">
			<div class="field">
				<label for="request-customer">{t('documentCustomer')}</label>
				<select id="request-customer" bind:value={customerId} onchange={loadDocuments} aria-invalid={fieldErrors.customer_id !== undefined}>
					<option value="">{t('numberCustomerChoose')}</option>
					{#each customers as c (c.id)}<option value={c.id}>{c.code} · {c.name}</option>{/each}
				</select>
				{#if fieldErrors.customer_id}<p class="error">{fieldErrors.customer_id}</p>{/if}
			</div>
			<div class="field">
				<label for="request-trigger">{t('changeTrigger')}</label>
				<select id="request-trigger" bind:value={draft.triggerId} aria-invalid={fieldErrors.trigger_id !== undefined}>
					<option value="">{t('changeChoose')}</option>
					{#each triggers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
				</select>
				{#if fieldErrors.trigger_id}<p class="error">{fieldErrors.trigger_id}</p>{/if}
			</div>
			<div class="field">
				<label for="request-type">{t('changeType')}</label>
				<select id="request-type" bind:value={draft.changeTypeId} aria-invalid={fieldErrors.change_type_id !== undefined}>
					<option value="">{t('changeChoose')}</option>
					{#each types as ty (ty.id)}<option value={ty.id}>{ty.name}</option>{/each}
				</select>
				{#if fieldErrors.change_type_id}<p class="error">{fieldErrors.change_type_id}</p>{/if}
			</div>
			<div class="field">
				<label for="request-files">{t(requestsOnly(can) ? 'requestFiles' : 'requestFilesOptional')}</label>
				<input id="request-files" type="file" multiple bind:files accept=".pdf,.png,.jpg,.jpeg,.xlsx,.xls,.docx,.doc,.msg,.txt,.csv" aria-invalid={fieldErrors.file !== undefined} />
				<p class="hint">{t('requestFilesHint')}</p>
				{#if fieldErrors.file}<p class="error">{fieldErrors.file}</p>{/if}
			</div>
		</div>
		<fieldset>
			<legend>{t('changeDocuments')}</legend>
			{#if documents === null}<p class="hint">{t('requestChooseCustomer')}</p>
			{:else if documents.length === 0}<p class="hint">{t('requestNoReleased')}</p>{/if}
			{#each documents ?? [] as d (d.id)}
				<label class="check"
					><input type="checkbox" value={d.id} bind:group={draft.documentIds} />
					<span><span class="mono">{d.number}</span> · {d.document_type.name} · {t('requestRevision', { revision: String(d.revision) })} · {d.models.join(', ')}</span></label
				>
			{/each}
			{#if fieldErrors.document_ids}<p class="error">{fieldErrors.document_ids}</p>{/if}
		</fieldset>
		<div class="field">
			<label for="request-reason">{t('changeReason')}</label>
			<textarea id="request-reason" rows="4" maxlength="2000" bind:value={draft.reason} aria-invalid={fieldErrors.reason !== undefined}></textarea>
			<p class="hint">{t('requestReasonHint')}</p>
			{#if fieldErrors.reason}<p class="error">{fieldErrors.reason}</p>{/if}
		</div>
		{#if failure}<p class="error" role="alert">{failure}</p>{/if}
		<p><button type="submit" class="primary" disabled={sending}>{t('requestSend')}</button></p>
	</form>
{/if}

<style>
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: 0 1rem;
	}

	textarea {
		width: 100%;
	}

	fieldset {
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 8px 12px;
		margin-bottom: 1rem;
	}

	.check {
		display: flex;
		gap: 8px;
		align-items: flex-start;
		padding: 4px 0;
	}

	.mono {
		font-family: 'Geist Mono Variable', monospace;
	}
</style>
