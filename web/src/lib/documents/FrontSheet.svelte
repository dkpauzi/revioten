<script lang="ts">
	// Tab Front sheet (sesi Q3, D-251): isi halaman pertama form QCPC. Langkahnya
	// dari PFD satu set; di sini hanya lambang setiap langkah dan daftar part
	// yang diisi. Bila canEdit false (juga di Released documents) hanya dibaca.
	import { untrack } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import { setFrontSheet } from '#lib/api/client.ts';
	import type { Document, DocumentRowInput, DocumentSection, FrontSheet } from '#lib/api/gen/index.ts';
	import PastePanel from '#lib/documents/PastePanel.svelte';
	import { failureText, problemText } from '#lib/errors.ts';
	import { blankLine, flowSymbolName, frontInput, moveLine, partLines, pasteFormat, pastedLines, type PartLine } from '#lib/frontsheet.ts';
	import { t } from '#lib/i18n/index.ts';

	let {
		doc,
		front,
		section = null,
		canEdit = false,
		pfdHref,
		onsection = () => {},
		onsaving = () => {},
		onsaved = () => {},
		onconflict = () => {}
	}: {
		doc: Document;
		front: FrontSheet;
		// section: bagian per PCB yang dipilih (D-155); null untuk dokumen tanpa bagian.
		section?: DocumentSection | null;
		canEdit?: boolean;
		pfdHref?: string;
		// onsection memilih bagian lain, bila isian yang salah ada di sana.
		onsection?: (key: string) => void;
		// onsaving: penyimpanan dimulai; halaman menghapus pesan yang lama.
		onsaving?: () => void;
		onsaved?: (doc: Document, message: string) => void;
		// onconflict: orang lain sudah mengubahnya (R-DOC-07); halaman memuat isi terbaru.
		onconflict?: () => void;
	} = $props();

	// chosen: lambang yang dipilih, menurut ID baris PFD. Langkah lain mengikuti simbol PFD.
	let chosen = $state<Record<string, string>>({});
	let lines = $state<PartLine[]>([]);
	let saved = $state('');
	let busy = $state(false);
	let pasting = $state(false);
	let failure = $state('');
	// lineErrors: masalah setiap baris daftar part, menurut key barisnya.
	let lineErrors = $state<Record<number, Record<string, string>>>({});

	// choose memakai lambang baru. Kembali ke lambang bawaan berarti langkah itu
	// mengikuti simbol PFD lagi.
	function choose(step: FrontSheet['steps'][number], symbol: string) {
		if (!step.chosen && symbol === step.symbol) {
			delete chosen[step.row_id];
		} else {
			chosen[step.row_id] = symbol;
		}
	}

	const text = (input: ReturnType<typeof frontInput>['input']) => JSON.stringify(input);

	// Isian diganti hanya saat versi di server atau hak mengubahnya berubah,
	// misalnya sesudah disimpan. Dokumen yang dimuat ulang karena hal lain,
	// misalnya tombol di toolbar, tidak menghapus isian yang belum disimpan.
	let loaded = $derived(`${doc.id} ${doc.revision} ${front.version} ${canEdit}`);
	$effect.pre(() => {
		void loaded;
		untrack(() => {
			chosen = Object.fromEntries(front.steps.filter((s) => s.chosen).map((s) => [s.row_id, s.symbol]));
			lines = partLines(front.parts);
			saved = text(frontInput(front.version, chosen, lines).input);
			lineErrors = {};
			failure = '';
		});
	});
	let dirty = $derived(canEdit && text(frontInput(front.version, chosen, lines).input) !== saved);

	let sectionKey = $derived(section?.key ?? '');
	let steps = $derived(front.steps.filter((s) => !section || s.section_key === sectionKey));
	let shownLines = $derived(lines.filter((l) => !section || l.section_key === sectionKey));
	const svgOf = (key: string) => front.symbols.find((s) => s.key === key)?.svg ?? '';
	const labelOf = (key: string) => front.symbols.find((s) => s.key === key)?.label ?? '';

	// Pindah halaman atau tab dengan isian yang belum disimpan ditanyakan dulu.
	beforeNavigate((navigation) => {
		if (!dirty) return;
		if (navigation.willUnload || !confirm(t('frontLeave'))) navigation.cancel();
	});

	async function save(): Promise<boolean> {
		busy = true;
		onsaving();
		failure = '';
		lineErrors = {};
		const { input, keys } = frontInput(front.version, chosen, lines);
		const result = await setFrontSheet(doc.id, input);
		busy = false;
		if (result.ok) {
			onsaved(result.data, t('frontSaved'));
			return true;
		}
		const details = result.error.body?.details ?? [];
		if (result.error.status === 409 && details.some((d) => d.code === 'changed')) {
			onconflict();
			return false;
		}
		const found: typeof lineErrors = {};
		const other: string[] = [];
		for (const d of details) {
			// "parts[2].number" menunjuk part ketiga yang dikirim.
			const match = /^parts\[(\d+)\]\.(\w+)$/.exec(d.field);
			const message = problemText(match ? { ...d, field: `part.${match[2]}` } : d);
			if (match) {
				(found[keys[Number(match[1])]] ??= {})[match[2]] = message;
			} else {
				other.push(message);
			}
		}
		lineErrors = found;
		failure = other[0] ?? (details.length > 0 ? t('documentFixFields') : failureText(result.error));
		// Isian yang salah bisa ada di bagian lain; bagian itu dibuka.
		if (Object.keys(found).length > 0 && !shownLines.some((l) => found[l.key])) {
			const line = lines.find((l) => found[l.key]);
			if (line) onsection(line.section_key);
		}
		return false;
	}

	// Import di panel tempel langsung menyimpan, sama seperti tempel baris (M4.4).
	async function importParts(rows: DocumentRowInput[]): Promise<boolean> {
		lines = [...lines, ...pastedLines(rows, sectionKey)];
		pasting = false;
		await save();
		return true;
	}
</script>

{#snippet cell(line: PartLine, n: number, id: 'number' | 'name' | 'material' | 'supplier', label: string)}
	<td>
		{#if canEdit}
			<input aria-label="{label} {n}" bind:value={line[id]} maxlength={id === 'number' ? 100 : 200} autocomplete="off" aria-invalid={lineErrors[line.key]?.[id] ? 'true' : undefined} />
			{#if lineErrors[line.key]?.[id]}<p class="error">{lineErrors[line.key][id]}</p>{/if}
		{:else}
			{line[id]}
		{/if}
	</td>
{/snippet}

<h2>{t('frontTitle')}</h2>
<p class="hint">{t('frontHint')}{canEdit ? ` ${t('frontHintHeader')}` : ''}</p>

<!-- Selama menyimpan isian dikunci: jawaban server mengganti isinya, jadi
     yang diketik di antaranya akan hilang. -->
<fieldset disabled={busy}>
	<h3 id="front-steps-h">{t('frontSteps')}</h3>
	{#if steps.length === 0}
		<p>{t('frontNoSteps')}{#if pfdHref}{' '}<a href={pfdHref}>{t('frontOpenPfd')}</a>{/if}</p>
	{:else}
		<table aria-labelledby="front-steps-h" data-testid="front-steps">
			<thead>
				<tr>
					<th>{t('frontNo')}</th>
					<th>{t('frontProcess')}</th>
					<th>{t('frontFlowSymbol')}</th>
					<th>{t('frontSymbol')}</th>
				</tr>
			</thead>
			<tbody>
				{#each steps as s (s.row_id || `${s.section_key} ${s.operation} ${s.process_name}`)}
					{@const symbol = chosen[s.row_id] ?? s.symbol}
					<tr>
						<td class="mono">{s.operation}</td>
						<td>{s.process_name}</td>
						<td>{flowSymbolName(s.flow_symbol)}</td>
						<td>
							<div class="pick" data-symbol={symbol}>
								<span class="drawing">{@html svgOf(symbol)}</span>
								{#if canEdit}
									<select aria-label={t('frontSymbolOf', { operation: s.operation, process: s.process_name })} value={symbol} onchange={(e) => choose(s, e.currentTarget.value)}>
										{#each front.symbols as o (o.key)}<option value={o.key}>{o.label}</option>{/each}
									</select>
								{:else}
									<span>{labelOf(symbol)}</span>
								{/if}
							</div>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}

	<h3 id="front-parts-h">{t('frontParts')}</h3>
	{#if canEdit}<p class="hint">{t('frontPartsHint')}</p>{/if}
	{#if shownLines.length === 0}
		<p>{t('frontNoParts')}</p>
	{:else}
		<table aria-labelledby="front-parts-h" data-testid="front-parts">
			<thead>
				<tr>
					<th>{t('frontNo')}</th>
					<th>{t('frontPartNumber')}</th>
					<th>{t('frontPartName')}</th>
					<th>{t('frontMaterial')}</th>
					<th class="mark">{t('frontInPlant')}</th>
					<th class="mark">{t('frontOutPlant')}</th>
					<th>{t('frontSupplier')}</th>
					{#if canEdit}<th>{t('frontPartActions')}</th>{/if}
				</tr>
			</thead>
			<tbody>
				{#each shownLines as line, i (line.key)}
					<tr>
						<td class="mono">{i + 1}</td>
						{@render cell(line, i + 1, 'number', t('frontPartNumber'))}
						{@render cell(line, i + 1, 'name', t('frontPartName'))}
						{@render cell(line, i + 1, 'material', t('frontMaterial'))}
						{#each [['in_plant', t('frontInPlant')], ['out_plant', t('frontOutPlant')]] as [value, label] (value)}
							<td class="mark">
								{#if canEdit}
									<input type="radio" name="sourcing-{line.key}" {value} bind:group={line.sourcing} aria-label="{label} {i + 1}" />
								{:else if line.sourcing === value}O{/if}
							</td>
						{/each}
						{@render cell(line, i + 1, 'supplier', t('frontSupplier'))}
						{#if canEdit}
							<td>
								<div class="line-actions">
									<button type="button" disabled={i === 0} aria-label={t('frontPartUp', { n: String(i + 1) })} onclick={() => (lines = moveLine(lines, line.key, -1))}>↑</button>
									<button type="button" disabled={i === shownLines.length - 1} aria-label={t('frontPartDown', { n: String(i + 1) })} onclick={() => (lines = moveLine(lines, line.key, 1))}>↓</button>
									<button type="button" aria-label={t('frontPartRemoveOf', { n: String(i + 1) })} onclick={() => (lines = lines.filter((l) => l.key !== line.key))}>{t('frontPartRemove')}</button>
								</div>
							</td>
						{/if}
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}

	{#if canEdit}
		<p class="actions">
			<button type="button" onclick={() => (lines = [...lines, blankLine(sectionKey)])}>{t('frontPartAdd')}</button>
			<button type="button" aria-expanded={pasting} onclick={() => (pasting = !pasting)}>{t('pasteOpen')}</button>
		</p>
		{#if pasting}
			<div class="paste">
				<PastePanel format={pasteFormat} processes={[]} onimport={importParts} oncancel={() => (pasting = false)} />
			</div>
		{/if}
		{#if failure}<p class="error" role="alert">{failure}</p>{/if}
		<p class="actions">
			<button type="button" class="primary" disabled={busy || !dirty} onclick={save}>{t('frontSave')}</button>
			{#if dirty}<span class="hint" data-testid="front-unsaved">{t('frontUnsaved')}</span>{/if}
		</p>
	{/if}
</fieldset>

<style>
	fieldset {
		min-width: 0;
		margin: 0;
		padding: 0;
		border: none;
	}

	.pick {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	.drawing {
		flex: none;
		width: 42px;
		line-height: 0;
	}

	.drawing :global(svg) {
		width: 42px;
		height: 30px;
	}

	td input:not([type='radio']) {
		width: 100%;
		min-width: 9rem;
	}

	.mark {
		text-align: center;
		white-space: nowrap;
	}

	.line-actions,
	.actions {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.actions {
		flex-wrap: wrap;
		margin: 12px 0;
	}

	.actions .hint {
		margin: 0;
	}

	.paste {
		max-width: 900px;
		padding: 4px 18px 12px;
		border: 1px solid var(--border-strong);
		border-radius: var(--radius-lg);
	}
</style>
