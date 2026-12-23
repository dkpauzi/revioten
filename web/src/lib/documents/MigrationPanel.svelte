<script lang="ts">
	// Baseline migrasi (Tahap 7): data hardcopy dokumen lama, riwayat revisi
	// dari tabel lama sebagai teks (M7.2), lalu pemeriksaan (Tahap D):
	// petugas migrasi (E-10) menandai Ready for check (D-232), dan pemegang V-4
	// memverifikasinya terhadap hardcopy atau mengembalikannya dengan catatan
	// (D-231, D-233). Semua hanya selama mode migrasi menyala; server tetap
	// memeriksa setiap operasi, termasuk cakupan Project Group.
	//
	// Isinya lima langkah berurutan (Tahap D2): data hardcopy, riwayat revisi,
	// Preview, scan (opsional, D-186), lalu Ready for check atau pemeriksaan.
	// Riwayat pemeriksaan ada di atasnya, supaya catatan Return langsung terlihat.
	import { listDocumentRevisions, markMigrationReady, returnMigration, setDocumentHistory, signedScanUrl, verifyMigration } from '#lib/api/client.ts';
	import type { BaselineCheck, Document, DocumentRevision, HistoryEntry } from '#lib/api/gen/index.ts';
	import ScanUpload from '#lib/documents/ScanUpload.svelte';
	import { failureText, problemText } from '#lib/errors.ts';
	import { formatDateTime } from '#lib/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { can, session } from '#lib/session.svelte.ts';

	let { doc, onchanged, onpreview }: { doc: Document; onchanged: (doc: Document) => void; onpreview: () => void } = $props();

	let baseline = $derived(doc.baseline);
	let open = $derived(baseline !== undefined && baseline.verified_at === undefined && doc.status === 'draft');
	let canMigrate = $derived(can('E-10') && open);
	let canVerify = $derived(can('V-4') && open);
	let lastCheck = $derived<BaselineCheck | undefined>(baseline?.checks.at(-1));
	// Penanda siap tidak memeriksa sendiri (R-SEC-11); server juga menolak
	// orang lain yang ikut mengisi dokumen.
	let markedByMe = $derived(baseline?.ready === true && lastCheck?.person_id === session.current?.person.id);
	// Pemeriksa bagi dokumen ini: pemegang V-4 yang bukan penandanya.
	let checker = $derived(canVerify && baseline?.ready === true && !markedByMe);
	// Tanda siap terakhir tidak berlaku lagi karena isi berubah sesudahnya.
	let changedAfterMark = $derived(baseline !== undefined && !baseline.ready && lastCheck?.kind === 'ready');

	let entries = $state<{ revision: string; date: string; description: string }[]>([]);
	// Input bertipe number memberi angka, atau null bila kosong.
	let effort = $state<number | string | null>(null);
	let note = $state('');
	let message = $state('');
	let failure = $state('');

	// Isian riwayat mengikuti dokumen setiap kali dokumen dimuat ulang.
	$effect(() => {
		entries = (doc.baseline?.history ?? []).map((h: HistoryEntry) => ({ revision: h.revision, date: h.date ?? '', description: h.description }));
	});

	// scan: scan hardcopy di revisi baseline, bila sudah diunggah.
	let scan = $state<DocumentRevision | undefined>(undefined);

	$effect(() => {
		void doc.status;
		loadScan(doc.id);
	});

	async function loadScan(id: string) {
		const result = await listDocumentRevisions(id);
		scan = result.ok ? result.data.items.find((r) => r.revision === doc.baseline?.revision && r.scan_file_name) : undefined;
	}

	function scanned(text: string, problem: string) {
		message = text;
		failure = problem;
		if (text) {
			loadScan(doc.id);
		}
	}

	function fail(error: Parameters<typeof failureText>[0]) {
		const details = error.body?.details ?? [];
		failure = details.length > 0 ? problemText(details[0], 'migration') : failureText(error);
	}

	function begin() {
		message = '';
		failure = '';
	}

	async function saveHistory(event: SubmitEvent) {
		event.preventDefault();
		begin();
		const result = await setDocumentHistory(
			doc.id,
			entries.map((e) => ({ revision: e.revision, date: e.date || undefined, description: e.description }))
		);
		if (!result.ok) {
			fail(result.error);
			return;
		}
		message = t('historySaved');
		onchanged(result.data);
	}

	async function markReady() {
		begin();
		const result = await markMigrationReady(doc.id);
		if (!result.ok) {
			fail(result.error);
			return;
		}
		message = t('legacyMarkDone', { number: result.data.number });
		onchanged(result.data);
	}

	async function returnDocument(event: SubmitEvent) {
		event.preventDefault();
		begin();
		const result = await returnMigration(doc.id, note);
		if (!result.ok) {
			fail(result.error);
			return;
		}
		note = '';
		message = t('legacyReturnDone', { number: result.data.number });
		onchanged(result.data);
	}

	async function verify() {
		begin();
		if (!confirm(t('migrationVerifyConfirm', { number: doc.number }))) {
			return;
		}
		const minutes = effort === null || String(effort).trim() === '' ? undefined : Number(effort);
		const result = await verifyMigration(doc.id, minutes);
		if (!result.ok) {
			fail(result.error);
			return;
		}
		message = t('migrationVerified', { number: result.data.number });
		onchanged(result.data);
	}
</script>

{#if baseline}
	<section>
		<h2>{t('migrationTitle')}</h2>
		{#if open}<p class="hint">{t('migrationBaselineHint')}</p>{/if}
		{#if message}<p role="status">{message}</p>{/if}
		{#if failure}<p class="error" role="alert">{failure}</p>{/if}
		<!-- Riwayat pemeriksaan (D-233): siapa memasukkan, menandai siap, mengembalikan, dan memverifikasi. -->
		<h3>{t('legacyChecksTitle')}</h3>
		<ol class="checks" data-testid="legacy-checks">
			<li>{t('legacyCheckEntered', { name: baseline.created_by })} · {formatDateTime(baseline.created_at)}</li>
			{#each baseline.checks as c, i (i)}
				<li>
					{#if c.kind === 'ready'}
						{t('legacyCheckReady', { name: c.by })} · {formatDateTime(c.at)}
					{:else}
						{t('legacyCheckReturned', { name: c.by })} · {formatDateTime(c.at)}
						<blockquote>{c.note}</blockquote>
					{/if}
				</li>
			{/each}
			{#if baseline.verified_by && baseline.verified_at}
				<li>{t('legacyCheckVerified', { name: baseline.verified_by })} · {formatDateTime(baseline.verified_at)}</li>
			{/if}
		</ol>
		{#if open && changedAfterMark}<p class="hint">{t('legacyChangedAfterMark')}</p>{/if}

		<!-- Lima langkah berurutan (Tahap D2). Nomornya hanya selama baseline belum diverifikasi. -->
		<ol class="legacy-steps" class:numbered={open} data-testid="legacy-steps">
			<li>
				<h3>{t('legacyDataTitle')}</h3>
				<dl class="facts">
					<dt>{t('migrateRevision')}</dt>
					<dd>{baseline.revision}</dd>
					<dt>{t('migrateEffectiveDate')}</dt>
					<dd>{baseline.effective_date}</dd>
					<dt>{t('migratePreparedBy')}</dt>
					<dd>{baseline.prepared_by}</dd>
					<dt>{t('migrateApprovedBy')}</dt>
					<dd>{baseline.approved_by}</dd>
					{#if baseline.effort_minutes !== undefined}
						<dt>{t('migrationEffort')}</dt>
						<dd>{baseline.effort_minutes}</dd>
					{/if}
				</dl>
			</li>
			<li>
				<h3>{t('historyTitle')}</h3>
				<p class="hint">{t('historyHint')}</p>
				{#if canMigrate}
					<form onsubmit={saveHistory} novalidate>
						<div class="scroll">
							<table>
								<thead>
									<tr>
										<th>{t('historyRevision')}</th>
										<th>{t('historyDate')}</th>
										<th>{t('historyDescription')}</th>
										<th></th>
									</tr>
								</thead>
								<tbody>
									{#each entries as e, i (i)}
										<tr>
											<td><input type="text" class="short" aria-label="{t('historyRevision')} {i + 1}" bind:value={e.revision} /></td>
											<td><input type="date" aria-label="{t('historyDate')} {i + 1}" bind:value={e.date} /></td>
											<td><input type="text" aria-label="{t('historyDescription')} {i + 1}" bind:value={e.description} /></td>
											<td><button type="button" onclick={() => (entries = entries.filter((_, at) => at !== i))}>{t('historyRemove')}</button></td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
						<p class="actions">
							<button type="button" onclick={() => (entries = [...entries, { revision: '', date: '', description: '' }])}>{t('historyAdd')}</button>
							<button type="submit">{t('historySave')}</button>
						</p>
					</form>
				{:else if baseline.history.length === 0}
					<p>{t('historyNone')}</p>
				{:else}
					<div class="scroll">
						<table>
							<thead>
								<tr>
									<th>{t('historyRevision')}</th>
									<th>{t('historyDate')}</th>
									<th>{t('historyDescription')}</th>
								</tr>
							</thead>
							<tbody>
								{#each baseline.history as h, i (i)}
									<tr>
										<td>{h.revision}</td>
										<td>{h.date ?? ''}</td>
										<td>{h.description}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</li>
			{#if open}
				<li>
					<h3>{t('sheetPreviewTitle')}</h3>
					<p class="hint">{t('legacyPreviewHint')}</p>
					<button type="button" onclick={onpreview}>{t('previewOpen')}</button>
				</li>
			{/if}
			<li>
				<h3>{t('legacyScanTitle')}</h3>
				{#if scan}
					<p><a href={signedScanUrl(doc.id, scan.revision)} download={scan.scan_file_name}>{scan.scan_file_name}</a></p>
				{:else}
					<p class="hint">{t('legacyScanNone')}</p>
				{/if}
				{#if canMigrate}<ScanUpload {doc} onresult={scanned} />{/if}
			</li>
			{#if canMigrate || canVerify}
				<li>
					<!-- Petugas migrasi (E-10): tandai siap sesudah isinya sama dengan hardcopy (D-232).
					     Pemeriksa yang juga memegang E-10 tidak perlu melihat teks menunggu. -->
					{#if canMigrate && !checker}
						<h3>{t('legacyMarkTitle')}</h3>
						{#if baseline.ready}
							<p>{t('legacyMarkWaiting')}</p>
						{:else}
							<p class="hint">{t('legacyMarkHint')}</p>
							<button type="button" class="primary" onclick={markReady} disabled={doc.rows.length === 0}>{t('legacyMarkButton')}</button>
						{/if}
					{/if}

					<!-- Pemeriksa (V-4): verifikasi atau Return dengan catatan (D-231, D-233). -->
					{#if checker}
						<h3>{t('migrationVerify')}</h3>
						<p class="hint">{t('legacyCheckHint')}</p>
						<div class="field effort">
							<label for="migration-effort">{t('migrationEffort')}</label>
							<input id="migration-effort" type="number" min="1" bind:value={effort} aria-describedby="migration-effort-hint" />
							<p id="migration-effort-hint" class="hint">{t('migrationEffortHint')}</p>
						</div>
						<button type="button" class="primary" onclick={verify}>{t('migrationVerify')}</button>

						<form class="return" onsubmit={returnDocument} novalidate>
							<div class="field">
								<label for="legacy-return-note">{t('legacyReturnNote')}</label>
								<textarea id="legacy-return-note" rows="3" maxlength="2000" bind:value={note} aria-describedby="legacy-return-hint"></textarea>
								<p id="legacy-return-hint" class="hint">{t('legacyReturnHint')}</p>
							</div>
							<button type="submit">{t('legacyReturnButton')}</button>
						</form>
					{:else if canVerify && !canMigrate && !baseline.ready}
						<h3>{t('migrationVerify')}</h3>
						<p class="hint">{t('legacyNotReadyYet')}</p>
					{/if}
				</li>
			{/if}
		</ol>
	</section>
{/if}

<style>
	.legacy-steps {
		list-style: none;
		margin: 1rem 0 0;
		padding: 0;
		counter-reset: legacy-step;
		display: grid;
		gap: 1.25rem;
	}

	.legacy-steps > li {
		min-width: 0;
	}

	.legacy-steps h3 {
		margin: 0 0 6px;
	}

	.numbered > li {
		counter-increment: legacy-step;
	}

	/* Nomor langkah di depan judul pertama setiap langkah. */
	.numbered > li > h3:first-of-type::before {
		content: counter(legacy-step) '. ';
	}

	.scroll {
		overflow-x: auto;
	}

	.short {
		width: 6rem;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.effort {
		max-width: 20rem;
	}

	.checks {
		margin: 0 0 0.5rem;
		padding-left: 1.25rem;
	}

	.checks blockquote {
		margin: 0.25rem 0 0.5rem;
		padding-left: 0.75rem;
		border-left: 3px solid var(--danger);
		white-space: pre-wrap;
	}

	.return {
		margin-top: 1rem;
		max-width: 40rem;
	}
</style>
