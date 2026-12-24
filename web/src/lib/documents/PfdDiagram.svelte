<script lang="ts">
	// Diagram PFD di layar (M4.10, D-242): gambarnya sama dengan cetakan, karena
	// diambil dari rencana halaman di server (internal/printout/diagram.go).
	// Diagram hanya dibaca: isinya diubah di tabel workbook, dan gambarnya
	// diminta ulang setiap baris berubah.
	import { getPagePreview } from '#lib/api/client.ts';
	import type { DocumentRow } from '#lib/api/gen/index.ts';
	import { t } from '#lib/i18n/index.ts';

	let { documentId, rows, saves }: { documentId: string; rows: DocumentRow[]; saves: number } = $props();

	let legend = $state('');
	let pages = $state<string[] | null>(null);
	let failed = $state(false);

	$effect(() => {
		// Gambar diminta ulang bila barisnya dimuat ulang (ditambah, dihapus,
		// dipindah) atau satu sel disimpan.
		void rows;
		void saves;
		let current = true;
		getPagePreview(documentId).then((result) => {
			if (!current) {
				return; // baris sudah berubah lagi; gambar ini usang
			}
			failed = !result.ok;
			if (result.ok) {
				legend = result.data.legend_svg ?? '';
				pages = result.data.pages.map((p) => p.diagram_svg ?? '').filter((svg) => svg.includes('data-step='));
			}
		});
		return () => {
			current = false;
		};
	});
</script>

{#if failed}<p class="error" role="alert">{t('diagramFailed')}</p>{/if}
{#if pages === null}
	{#if !failed}<p>{t('formatLoading')}</p>{/if}
{:else if pages.length === 0}
	<p>{t('diagramEmpty')}</p>
{:else}
	<!-- SVG dari server: tulisan di dalamnya sudah di-escape (diagram.go). -->
	<div class="diagram" role="group" aria-label={t('diagramTitle')} data-testid="pfd-diagram">
		{@html legend}
		{#each pages as svg, i (i)}<div class="page">{@html svg}</div>{/each}
	</div>
{/if}

<style>
	/* Kertas putih seperti cetakan. Di layar sempit gambarnya digulir ke
	   samping, supaya tulisannya tetap terbaca. */
	.diagram {
		overflow-x: auto;
		padding: 12px;
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: #ffffff;
		color: #000000;
		font-family: 'Arial Narrow', 'Liberation Sans Narrow', Arial, Helvetica, sans-serif;
	}

	.diagram :global(svg) {
		display: block;
	}

	.page + .page {
		margin-top: 12px;
		padding-top: 12px;
		border-top: 1px dashed var(--border);
	}
</style>
