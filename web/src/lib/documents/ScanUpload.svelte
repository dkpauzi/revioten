<script lang="ts">
	// Unggah scan bertanda tangan satu draft (M6.7). Dipakai dua panel:
	// Revisions untuk rilis biasa (E-7), dan Migration baseline untuk hardcopy
	// dokumen lama (E-10, opsional, D-186). Panel pemakainya menampilkan
	// hasilnya lewat onresult, supaya satu panel hanya punya satu tempat pesan.
	import { uploadSignedScan } from '#lib/api/client.ts';
	import type { Document } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { t } from '#lib/i18n/index.ts';

	let { doc, onresult }: { doc: Document; onresult: (message: string, failure: string) => void } = $props();

	let input = $state<HTMLInputElement | null>(null);

	async function upload(event: SubmitEvent) {
		event.preventDefault();
		onresult('', '');
		const file = input?.files?.[0];
		if (!file) {
			onresult('', t('scanChoose'));
			return;
		}
		const result = await uploadSignedScan(doc.id, file);
		if (!result.ok) {
			const details = result.error.body?.details ?? [];
			onresult('', details.length > 0 ? problemText(details[0]) : failureText(result.error));
			return;
		}
		if (input) input.value = '';
		onresult(t('scanUploaded', { file: result.data.file_name }), '');
	}
</script>

<form class="row" onsubmit={upload} novalidate>
	<div class="field">
		<label for="scan-file">{t('scanUpload')}</label>
		<input id="scan-file" type="file" accept=".pdf,.png,.jpg,.jpeg" bind:this={input} />
	</div>
	<button type="submit">{t('scanUploadButton')}</button>
</form>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1rem;
		align-items: flex-start;
	}

	.row > button {
		margin-top: var(--label-space);
	}
</style>
