<script lang="ts">
	// Pratinjau lembar (C2, C3, D-122, G11): dokumen yang sedang dirancang tampil
	// per halaman kertas, persis seperti PDF dan Excel-nya. Rencana halamannya
	// dihitung server (internal/printout/plan.go): tinggi baris, pemisah
	// halaman, sel nomor langkah dan proses yang digabung, dan SVG kolom
	// Process Flow (simbol, cabang NG, konektor A, B, C). Layar hanya
	// menggambarnya, jadi pratinjau, PDF, dan Excel tidak pernah berbeda.
	import type { PagePreview } from '#lib/api/gen/index.ts';
	import { t } from '#lib/i18n/index.ts';

	let { plan }: { plan: PagePreview } = $props();

	// Kertas satu halaman. Lembar depan QCPC (D-252) memakai A4, tabelnya A3,
	// jadi setiap halaman boleh menyebut kertasnya sendiri.
	function paperOf(page: PagePreview['pages'][number]) {
		if (page.paper) return page.paper;
		const m = plan.margins_mm;
		return { w_mm: plan.paper_w_mm, h_mm: plan.paper_h_mm, top_mm: m.top, right_mm: m.right, bottom_mm: m.bottom, left_mm: m.left };
	}

	// Skala tampilan: halaman dikecilkan supaya yang terlebar muat di area
	// pratinjau. Skalanya sama untuk semua halaman, jadi ukuran hurufnya sebanding.
	const pxPerMm = 96 / 25.4;
	let areaWidth = $state(0);
	let widest = $derived(Math.max(plan.paper_w_mm, ...plan.pages.map((p) => paperOf(p).w_mm)));
	let scale = $derived(areaWidth > 0 ? Math.min(1, areaWidth / (widest * pxPerMm)) : 1);

	// Judul grup kolom: kolom berurutan dengan judul grup yang sama. Kolom
	// tanpa grup setinggi dua baris judul (D-241).
	let groups = $derived.by(() => {
		const out: { label: string; span: number; first: number }[] = [];
		plan.columns.forEach((c, i) => {
			const last = out[out.length - 1];
			if (last && c.group && last.label === c.group) last.span++;
			else out.push({ label: c.group, span: 1, first: i });
		});
		return out;
	});
	let hasGroups = $derived(plan.columns.some((c) => c.group));
	// Isian header tiga pasang per baris, seperti cetakan.
	let headerRows = $derived.by(() => {
		const out: { label: string; value: string }[][] = [];
		plan.header.forEach((p, i) => {
			if (i % 3 === 0) out.push([]);
			out[out.length - 1].push(p);
		});
		return out;
	});
</script>

{#snippet title(c: PagePreview['columns'][number], mm: number)}
	<div class="h" style="height: {mm}mm">
		{#if c.vertical}<span class="v" aria-label={c.label}>{#each [...c.label] as letter, i (i)}{#if i > 0}<br />{/if}{letter}{/each}</span>{:else}{c.label}{/if}
	</div>
{/snippet}

<div class="preview" bind:clientWidth={areaWidth}>
	<p class="hint">{t('previewHint')}</p>
	<!-- QCPC (sesi Q2): halamannya utuh dari server (qcpchtml.go, isinya di-escape html/template), dan gayanya cukup sekali. -->
	{#if plan.pages[0]?.sheet_html}{@html plan.head_html ?? ''}{/if}
	{#each plan.pages as page, p (p)}
		{@const paper = paperOf(page)}
		{@const contentH = paper.h_mm - paper.top_mm - paper.bottom_mm}
		<div class="page-slot" style="height: {paper.h_mm * pxPerMm * scale + 16}px">
			<div
				class="paper"
				role="group"
				aria-label={t('previewPage', { page: String(p + 1), total: String(plan.pages.length) })}
				style="width: {paper.w_mm}mm; height: {paper.h_mm}mm; padding: {paper.top_mm}mm {paper.right_mm}mm {paper.bottom_mm}mm {paper.left_mm}mm; font-size: {plan.font_size}pt; transform: scale({scale})"
			>
				{#if page.sheet_html}
				<div class="sheet" data-testid="qcpc-sheet" style="height: {contentH}mm">{@html page.sheet_html}</div>
				{:else}
				<div class="sheet" style="height: {contentH}mm">
					<p class="page-no">Page {p + 1} of {plan.pages.length}</p>
					<!-- Diagram PFD dibingkai sampai bawah halaman, seperti FrameMM di html.go; tabel setinggi isinya. -->
					<div class="frame" style:height={page.diagram_svg ? `${contentH - 9}mm` : undefined}>
					<div class="headbox" style="height: {plan.head_mm}mm">
						{#if plan.head_html}
							<!-- Kepala bentuk TR-020 dari server (head.go): isinya di-escape html/template. -->
							{@html plan.head_html}
						{:else}
						<div class="top"><p class="form-title">{plan.title}</p><b>{plan.number} {plan.revision}</b></div>
						<table class="head">
							<tbody>
								{#each headerRows as pairs, i (i)}
									<tr>
										{#each pairs as pair (pair.label)}<td class="l">{pair.label}</td><td>{pair.value}</td>{/each}
									</tr>
								{/each}
							</tbody>
						</table>
						{/if}
					</div>
					{#if page.diagram_svg}
						<!-- PFD sebagai diagram (E-144). SVG dari server: tulisan di dalamnya sudah di-escape (diagram.go). -->
						<div class="legendbox" style="height: {plan.legend_mm ?? 0}mm">{@html plan.legend_svg ?? ''}</div>
						<div class="diagrambox" data-testid="process-flow">{@html page.diagram_svg}</div>
					{:else}
					<div class="tw">
						<table class="form" class:boldheads={plan.bold_heads}>
							<colgroup>
								{#each plan.columns_mm as w, i (i)}<col style="width: {w}mm" />{/each}
							</colgroup>
							<thead>
								<!-- Tinggi judul kolom dikunci seperti rencana, supaya alur tepat di barisnya. -->
								{#if hasGroups}
									<tr>
										{#each groups as g, i (i)}
											{#if g.label}<th colspan={g.span}><div class="h" style="height: {plan.group_row_mm}mm">{g.label}</div></th>
											{:else}<th rowspan="2">{@render title(plan.columns[g.first], plan.group_row_mm + plan.label_row_mm)}</th>{/if}
										{/each}
									</tr>
								{/if}
								<tr>
									{#each plan.columns as c, i (i)}{#if !hasGroups || c.group}<th>{@render title(c, plan.label_row_mm)}</th>{/if}{/each}
								</tr>
							</thead>
							<tbody>
								{#each page.rows as row, r (r)}
									{#if row.section}
										<tr class="section" style="height: {row.height_mm}mm">
											<td colspan={plan.columns.length}><div class="c">{row.section.trim()}</div></td>
										</tr>
									{:else}
										<tr style="height: {row.height_mm}mm">
											{#each row.cells as cell, c (c)}
												{#if !cell.skip}
													<!-- Segitiga tanda revisi (R-REV-09, D-241): SVG dari server (marks.go). -->
													<td rowspan={cell.rowspan > 1 ? cell.rowspan : undefined} class:flowcell={cell.flow}>
														<div class="c" style="max-height: {cell.height_mm}mm">{#if cell.mark === 'beside'}{@html plan.mark_svg.beside}{/if}{cell.text}{#if cell.mark === 'below'}{@html plan.mark_svg.below}{/if}</div>
													</td>
												{/if}
											{/each}
										</tr>
									{/if}
								{/each}
							</tbody>
						</table>
						{#if page.flow_svg}
							<!-- SVG dari server: angka dan tulisan di dalamnya sudah di-escape (flowsvg.go). -->
							<div class="flowbox" data-testid="process-flow" style="left: {plan.flow_left_mm}mm; top: {plan.group_row_mm + plan.label_row_mm}mm">
								{@html page.flow_svg}
							</div>
						{/if}
					</div>
					{/if}
					</div>
				</div>
				<p class="page-foot">
					<span>{plan.number} {plan.revision}</span>
				</p>
				{/if}
			</div>
		</div>
	{/each}
</div>

<style>
	.preview {
		overflow: hidden;
	}

	.page-slot {
		position: relative;
	}

	/* Satu halaman kertas: ukurannya milimeter, lalu dikecilkan dengan transform.
	   Gaya tabel sama dengan halaman PDF (internal/printout/html.go). */
	.paper {
		position: relative;
		box-sizing: border-box;
		background: #ffffff;
		color: #000000;
		font-family: 'Arial Narrow', 'Liberation Sans Narrow', Arial, Helvetica, sans-serif;
		line-height: 1.25;
		box-shadow: 0 2px 10px rgba(16, 24, 40, 0.12);
		transform-origin: top left;
	}

	.sheet {
		position: relative;
		overflow: hidden;
	}

	/* Nomor halaman setinggi pageNoMM (plan.go), di atas bingkai. */
	.page-no {
		height: 4mm;
		margin: 0;
		text-align: right;
		font-size: 7pt;
		line-height: 3.4mm;
	}

	/* Bingkai tebal di sekeliling kepala dan isi, digambar di atas garis sel. */
	.frame {
		position: relative;
	}

	.frame::after {
		content: '';
		position: absolute;
		inset: 0;
		border: 2pt solid #000000;
		pointer-events: none;
	}

	.headbox {
		overflow: hidden;
	}

	.top {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
	}

	.form-title {
		margin: 0 0 2mm;
		font-weight: 700;
		font-size: 1.8em;
	}

	/* Ukuran huruf mengikuti kertas, bukan gaya tabel aplikasi (app.css). */
	table {
		width: 100%;
		table-layout: fixed;
		border-collapse: collapse;
		margin: 0;
		font-size: inherit;
		line-height: 1.25;
	}

	th,
	td {
		border: 0.5pt solid #000000;
		vertical-align: top;
		overflow-wrap: anywhere;
		white-space: pre-wrap;
		background: #ffffff;
		color: #000000;
		font-size: 1em;
		text-align: left;
		padding: 0;
	}

	.head td {
		padding: 1pt 2pt;
	}

	.head td.l {
		font-weight: 700;
		width: 14%;
	}

	th {
		text-align: center;
		vertical-align: middle;
		font-weight: 400;
		padding: 0;
	}

	.boldheads th {
		font-weight: 700;
	}

	.form thead tr:last-child th,
	.form thead th[rowspan] {
		border-bottom: 1.4pt solid #000000;
	}

	/* Judul sempit (SEV, OCC, DET, RPN) ditulis satu huruf per baris. */
	.v {
		line-height: 1.15;
	}

	th .h {
		box-sizing: border-box;
		overflow: hidden;
		padding: 1pt 2pt;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	td .c {
		box-sizing: border-box;
		overflow: hidden;
		padding: 1pt 2pt;
	}

	tbody tr + tr td {
		border-top: 0.5pt solid #000000;
	}

	thead th:first-child,
	thead th:last-child {
		border-radius: 0;
	}

	td.flowcell {
		border-top: none;
		border-bottom: none;
	}

	.section td {
		font-weight: 700;
		background: #f2f2f2;
	}

	.tw {
		position: relative;
	}

	.legendbox :global(svg),
	.diagrambox :global(svg) {
		display: block;
	}

	.flowbox {
		position: absolute;
		pointer-events: none;
	}

	.flowbox :global(svg) {
		display: block;
	}

	.page-foot {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 4mm;
		margin: 0;
		padding: 0 10mm;
		display: flex;
		justify-content: space-between;
		font-size: 7pt;
	}
</style>
