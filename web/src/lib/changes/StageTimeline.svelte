<script lang="ts">
	// Garis waktu satu permintaan perubahan (D-244): diajukan, diterima atau
	// ditolak, draft, tanda tangan, terbit. Tahapnya dihitung server.
	import type { Change } from '#lib/api/gen/index.ts';
	import { formatDateTime } from '#lib/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { stageSteps } from '#lib/requests.ts';

	let { change }: { change: Change } = $props();
	let steps = $derived(stageSteps(change));
</script>

<ol class="timeline" aria-label={t('stageTimeline')} data-testid="stage-timeline">
	{#each steps as step (step.label)}
		<li data-state={step.state} aria-current={step.state === 'now' ? 'step' : undefined}>
			<span class="mark" aria-hidden="true">
				{#if step.state === 'done'}<svg viewBox="0 0 12 12" width="12" height="12"><path d="M2.5 6.5 5 9l4.5-6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
				{:else if step.state === 'stopped'}<svg viewBox="0 0 12 12" width="12" height="12"><path d="M3 3l6 6M9 3l-6 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" /></svg>{/if}
			</span>
			<span class="label">{t(step.label)}</span>
			{#if step.at}<span class="at">{formatDateTime(step.at)}</span>{/if}
		</li>
	{/each}
</ol>

<style>
	.timeline {
		display: flex;
		margin: 0 0 1.5rem;
		padding: 0;
		list-style: none;
	}

	li {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		padding-right: 12px;
		display: grid;
		gap: 2px;
		align-content: start;
	}

	/* Garis penghubung ke langkah berikutnya. */
	li:not(:last-child)::after {
		content: '';
		position: absolute;
		top: 11px;
		left: 24px;
		right: 0;
		height: 2px;
		background: var(--border);
	}

	li[data-state='done']:not(:last-child)::after {
		background: var(--success);
	}

	.mark {
		position: relative;
		z-index: 1;
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		margin-bottom: 4px;
		border: 2px solid var(--border);
		border-radius: 50%;
		background: var(--surface);
		color: #ffffff;
	}

	li[data-state='done'] .mark {
		border-color: var(--success);
		background: var(--success);
	}

	li[data-state='now'] .mark {
		border-color: var(--accent);
		box-shadow: inset 0 0 0 4px var(--surface);
		background: var(--accent);
	}

	li[data-state='stopped'] .mark {
		border-color: var(--danger);
		background: var(--danger);
	}

	.label {
		font-weight: 600;
		color: var(--ink);
	}

	li[data-state='todo'] .label {
		font-weight: 400;
		color: var(--text-3);
	}

	.at {
		color: var(--text-3);
		font-size: 14px;
	}

	/* Di HP garis waktu menurun, supaya nama tahap tidak terpotong. */
	@media (max-width: 639px) {
		.timeline {
			flex-direction: column;
		}

		li {
			grid-template-columns: 24px minmax(0, 1fr);
			gap: 0 12px;
			padding: 0 0 16px;
		}

		.mark {
			grid-row: 1 / span 2;
			margin: 0;
		}

		.at {
			grid-column: 2;
		}

		li:not(:last-child)::after {
			top: 24px;
			bottom: 0;
			left: 11px;
			right: auto;
			width: 2px;
			height: auto;
		}
	}
</style>
