<script lang="ts">
	// Import set dokumen lama dari berkas Excel (I6, D-256). Satu baris berkas
	// adalah satu set, dengan aturan yang sama dengan Enter one set: Preview
	// melaporkan setiap baris tanpa menyimpan, Import memasukkan baris yang
	// benar. Set yang sudah masuk dilewati, jadi berkas yang sama bisa dipakai
	// lagi sesudah database direset. Preview bisa kapan saja; Import hanya saat
	// Migration mode menyala, dan server tetap memeriksanya.
	import Icon from '#lib/Icon.svelte';
	import { onMount } from 'svelte';
	import { getSystemSettings, importLegacySets } from '#lib/api/client.ts';
	import type { LegacySetImport, LegacySetImportRow } from '#lib/api/gen/index.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { can } from '#lib/session.svelte.ts';

	let canImport = $derived(can('E-10'));
	let migrationMode = $state<boolean | null>(null);
	let file = $state<File | null>(null);
	let report = $state<LegacySetImport | null>(null);
	let busy = $state(false);
	let failure = $state('');

	onMount(async () => {
		const settings = await getSystemSettings();
		migrationMode = settings.ok ? settings.data.migration_mode : false;
	});

	async function send(commit: boolean) {
		failure = '';
		if (!file) {
			failure = t('legacyImportChooseFile');
			return;
		}
		busy = true;
		const result = await importLegacySets(file, commit);
		busy = false;
		if (!result.ok) {
			report = null;
			const details = result.error.body?.details ?? [];
			failure = details.length > 0 ? details.map((d) => problemText(d)).join(' ') : failureText(result.error);
			return;
		}
		report = result.data;
	}

	function preview(event: SubmitEvent) {
		event.preventDefault();
		send(false);
	}

	function summary(r: LegacySetImport): string {
		const counts = { new: String(r.new), existing: String(r.existing), invalid: String(r.invalid) };
		if (!r.committed) {
			return t('legacyImportPreviewSummary', counts);
		}
		return r.new > 0 ? t('legacyImportDoneSummary', counts) : t('legacyImportNothingSummary', counts);
	}

	// Masalah satu baris ditulis bersama judul kolom berkasnya, supaya mudah
	// dicari di Excel, misalnya "CP effective date: Enter the date as YYYY-MM-DD."
	function statusText(row: LegacySetImportRow, committed: boolean): string {
		if (row.status === 'new') {
			return committed ? t('legacyImportStatusEntered') : t('legacyImportStatusNew');
		}
		if (row.status === 'existing') {
			return t('legacyImportStatusExisting');
		}
		return row.problems.map((p) => `${p.field}: ${problemText(p)}`).join(' ');
	}
</script>

<h1>{t('legacyImportTitle')}</h1>
<p>{t('legacyImportIntro')}</p>
<p><a class="back" href="/migration">{t('legacyImportBack')}</a></p>

{#if !canImport}
	<p>{t('legacyImportNoPermission')}</p>
{:else if migrationMode === null}
	<p>{t('numbersLoading')}</p>
{:else}
	{#if !migrationMode}
		<p class="hint" data-migration="off">{t('legacyImportMigrationOff')}</p>
	{/if}
	<ol class="steps">
		<li><a class="button" href="/api/v1/migration/set-import-template" download><Icon name="download" />{t('legacyImportTemplate')}</a> {t('legacyImportTemplateHint')}</li>
		<li>{t('legacyImportFillHint')}</li>
		<li>{t('legacyImportUploadHint')}</li>
	</ol>
	<p class="hint">{t('legacyImportAfterHint')}</p>
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}
	<form onsubmit={preview} novalidate>
		<div class="field">
			<label for="legacy-import-file">{t('legacyImportFile')}</label>
			<input
				id="legacy-import-file"
				type="file"
				accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
				onchange={(e) => {
					file = e.currentTarget.files?.[0] ?? null;
					report = null;
				}}
			/>
		</div>
		<div class="row">
			<button type="submit" disabled={busy}>{t('legacyImportPreview')}</button>
			{#if report && !report.committed && report.new > 0}
				<button type="button" class="primary" disabled={busy || !migrationMode} onclick={() => send(true)}>{t('legacyImportRun')}</button>
			{/if}
		</div>
	</form>

	{#if report}
		<section>
			<p role="status">{summary(report)}</p>
			<div class="scroll">
				<table>
					<thead>
						<tr>
							<th>{t('legacyImportColumnRow')}</th>
							<th>{t('legacyImportColumnCustomer')}</th>
							<th>{t('legacyImportColumnNumbers')}</th>
							<th>{t('legacyImportColumnResult')}</th>
						</tr>
					</thead>
					<tbody>
						{#each report.rows as row (row.row)}
							<tr data-import={row.status}>
								<td>{row.row}</td>
								<td class="mono">{row.customer_code}</td>
								<td class="mono">{row.numbers.join(', ')}</td>
								<td class:error={row.status === 'invalid'}>{statusText(row, report.committed)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	{/if}
{/if}

<style>
	.steps {
		padding-left: 1.25rem;
	}

	.scroll {
		overflow-x: auto;
	}
</style>
