<script lang="ts">
	// Revisi dokumen (M5.4, M5.5): daftar revisi dengan status, pencatat rilis,
	// dan SHA-256 snapshot. Pemegang E-7 (Dokumen kontrol) mencatat rilis draft
	// yang terbuka; isinya dibekukan dan tidak bisa diubah lagi (R-REV-02).
	// Sejak M6.7 rilis butuh scan bertanda tangan yang diunggah lebih dulu.
	import { listDocumentRevisions, markDocumentReady, releaseDocument, signedScanUrl } from '#lib/api/client.ts';
	import DiffPanel from '#lib/documents/DiffPanel.svelte';
	import ScanUpload from '#lib/documents/ScanUpload.svelte';
	import type { Document, DocumentRevision } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { formatDateTime } from '#lib/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { can } from '#lib/session.svelte.ts';

	let { doc, onreleased }: { doc: Document; onreleased: (doc: Document) => void } = $props();

	let items = $state<DocumentRevision[]>([]);
	let message = $state('');
	let failure = $state('');
	// Baseline migrasi yang belum diverifikasi (M7.5): revisinya terbit lewat
	// verifikasi hardcopy, bukan rilis biasa, dan scan-nya diunggah di panel
	// Migration baseline (Tahap D2).
	let openBaseline = $derived(doc.baseline !== undefined && doc.baseline.verified_at === undefined);
	// Draft bertanda tangan digital tidak butuh scan (D-198).
	let canUpload = $derived(doc.status === 'draft' && !doc.signing && !openBaseline && can('E-7'));
	let canRelease = $derived(can('E-7') && doc.status === 'draft' && !openBaseline);
	let draft = $derived(items.find((r) => r.status === 'draft'));
	// Tanda siap cetak (D-202): hanya dicatat untuk laporan kinerja.
	let canReady = $derived(can('E-2') && doc.status === 'draft' && !doc.signing);

	async function ready() {
		message = '';
		failure = '';
		const result = await markDocumentReady(doc.id);
		if (!result.ok) {
			failure = failureText(result.error);
			return;
		}
		items = result.data.items;
		message = t('revisionReadyDone', { revision: String(doc.revision) });
	}

	// Daftar dimuat ulang setiap kali revisi atau status dokumen berubah.
	$effect(() => {
		void doc.revision;
		void doc.status;
		load(doc.id);
	});

	async function load(id: string) {
		const result = await listDocumentRevisions(id);
		items = result.ok ? result.data.items : [];
	}

	// scanned menampilkan hasil unggahan dan memuat ulang daftar revisi.
	function scanned(text: string, problem: string) {
		message = text;
		failure = problem;
		if (text) {
			load(doc.id);
		}
	}

	async function release() {
		message = '';
		failure = '';
		if (!confirm(t('revisionReleaseConfirm', { number: doc.number, revision: String(doc.revision) }))) {
			return;
		}
		const result = await releaseDocument(doc.id);
		if (!result.ok) {
			const details = result.error.body?.details ?? [];
			failure = details.length > 0 ? problemText(details[0]) : failureText(result.error);
			return;
		}
		message = t('revisionReleased', { number: result.data.number, revision: String(result.data.revision) });
		onreleased(result.data);
	}
</script>

<section>
	<h2>{t('revisions')}</h2>
	{#if message}<p role="status">{message}</p>{/if}
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	<table>
		<thead>
			<tr>
				<th>{t('changeRevision')}</th>
				<th>{t('numberColumnStatus')}</th>
				<th>{t('revisionCreatedBy')}</th>
				<th>{t('revisionReleasedBy')}</th>
				<th>SHA-256</th>
				<th>{t('revisionChanges')}</th>
				<th>{t('scanTitle')}</th>
			</tr>
		</thead>
		<tbody>
			{#each items as r (r.id)}
				<tr>
					<td>{r.revision}</td>
					<td>
						<span class="badge" data-status={r.status}>
							{t(r.status !== 'released' ? 'versionStatusDraft' : r.migrated ? 'documentStatusReleasedMigrated' : 'documentStatusReleased')}
						</span>
					</td>
					<td>{r.created_by} · {formatDateTime(r.created_at)}</td>
					<td>{r.released_by && r.released_at ? `${r.released_by} · ${formatDateTime(r.released_at)}` : ''}</td>
					<td class="mono hash" title={r.sha256 ?? ''}>{r.sha256 ? `${r.sha256.slice(0, 12)}…` : ''}</td>
					<td class="mono">{r.changes.join(', ')}</td>
					<td>{#if r.scan_file_name}<a href={signedScanUrl(doc.id, r.revision)} download={r.scan_file_name}>{r.scan_file_name}</a>{/if}</td>
				</tr>
			{/each}
		</tbody>
	</table>
	{#if canReady}
		<p class="hint">
			{draft?.ready_at ? t('revisionReadyAt', { at: formatDateTime(draft.ready_at) }) : t('revisionReadyHint')}
		</p>
		<button type="button" onclick={ready}>{t('revisionReady')}</button>
	{/if}
	{#if canUpload}<ScanUpload {doc} onresult={scanned} />{/if}
	{#if canRelease}
		<p class="hint">{t(doc.signing === 'completed' ? 'revisionSignedDigitally' : 'revisionReleaseHint')}</p>
		<button type="button" class="primary" disabled={doc.signing === 'waiting' || (doc.signing !== 'completed' && !draft?.scan_file_name)} onclick={release}>{t('revisionRelease', { revision: String(doc.revision) })}</button>
	{/if}

	<h3>{t('diffTitle')}</h3>
	{#if items.some((r) => r.status === 'released')}
		<!-- Dibuat ulang setelah rilis atau draft baru, supaya pilihan bawaan ikut. -->
		{#key `${doc.status}-${doc.revision}-${items.length}`}
			<DiffPanel {doc} revisions={items} />
		{/key}
	{:else}
		<p class="hint">{t('diffNoRelease')}</p>
	{/if}
</section>

<style>
	.mono {
		font-family: 'Geist Mono Variable', monospace;
	}

	.hash {
		color: var(--text-3);
	}
</style>
