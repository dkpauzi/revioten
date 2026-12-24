<script lang="ts">
	// Permintaan saya (D-244): semua permintaan perubahan yang diajukan orang
	// yang login, dengan tahap setiap dokumennya. Tahap dihitung server.
	import { onMount } from 'svelte';
	import { listOwnChangeRequests } from '#lib/api/client.ts';
	import type { ChangeRequestSummary } from '#lib/api/gen/index.ts';
	import { failureText } from '#lib/errors.ts';
	import { formatDateTime } from '#lib/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { stageLabel } from '#lib/requests.ts';
	import { can } from '#lib/session.svelte.ts';

	let requests = $state<ChangeRequestSummary[] | null>(null);
	let loadError = $state('');

	onMount(async () => {
		const result = await listOwnChangeRequests();
		if (!result.ok) {
			loadError = failureText(result.error);
			return;
		}
		requests = result.data.items;
	});
</script>

<h1>{t('requestsTitle')}</h1>
<p class="hint">{t('requestsHint')}</p>
{#if can('E-3')}<p><a class="button primary" href="/requests/new">{t('requestNew')}</a></p>{/if}
{#if loadError}<p class="error" role="alert">{loadError}</p>{/if}

{#if requests && requests.length === 0}
	<p>{t('requestsNone')}</p>
{:else if requests}
	<div class="scroll">
		<table>
			<thead>
				<tr>
					<th>{t('requestRef')}</th>
					<th>{t('changeReason')}</th>
					<th>{t('requestProgress')}</th>
					<th>{t('changeDocuments')}</th>
				</tr>
			</thead>
			<tbody>
				{#each requests as r (r.id)}
					<tr>
						<td><a class="mono" href="/changes/view?id={r.id}">{r.ref}</a><small>{r.customer_code}</small></td>
						<td class="reason">{r.reason}<small>{t('requestSubmittedOn', { date: formatDateTime(r.created_at) })}</small></td>
						<td><span class="badge" data-stage={r.stage}>{t(stageLabel[r.stage])}</span><small>{t('homeSince', { date: formatDateTime(r.stage_at) })}</small></td>
						<td>
							<ul>
								{#each r.documents as d (d.id)}
									<li><span class="mono">{d.number}</span>{#if d.stage !== r.stage}<small>{t(stageLabel[d.stage])}</small>{/if}</li>
								{/each}
							</ul>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{/if}

<style>
	.scroll {
		overflow-x: auto;
	}

	/* Di HP setiap permintaan menjadi satu kartu, supaya tahapnya tidak
	   tersembunyi di kanan layar. */
	@media (max-width: 639px) {
		thead {
			display: none;
		}

		table,
		tbody,
		tr,
		td {
			display: block;
		}

		table {
			width: 100%;
		}

		tr {
			padding: 10px 0;
		}

		td {
			height: auto;
			padding: 4px 14px;
			border: 0;
		}

		tr:not(:last-child) {
			border-bottom: 1px solid var(--border);
		}
	}

	td {
		vertical-align: top;
	}

	td small {
		display: block;
		color: var(--text-3);
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.mono {
		font-family: 'Geist Mono Variable', monospace;
		white-space: nowrap;
	}
</style>
