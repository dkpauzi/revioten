<script lang="ts">
	// Halaman satu dokumen (M4.1, M4.2) sebagai workbook (D-145, C1): kepala
	// dengan satu langkah berikutnya, toolbar berkelompok yang membuka panel di
	// laci samping, lembar dokumen, dan tab sheet di bawah (Cover, PFD, PFMEA,
	// CP, Check). Kolom terisi otomatis (nomor operasi, proses) diambil dari
	// atribut baris (D-122, D-123); kolom yang dihitung tidak diketik.
	import Icon, { type IconName } from '#lib/Icon.svelte';
	import { tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { addDocumentRow, addDocumentRows, deleteDocumentRow, fillDocumentReferences, reorderDocumentRows, setDocumentRowCount, getDocument, getFormatVersion, getPagePreview, getPfdComposition, listProcesses, setDocumentHeader, updateDocumentRow, type ApiFailure } from '#lib/api/client.ts';
	import type { Document, DocumentRow, DocumentRowInput, FormatVersion, PagePreview, Process } from '#lib/api/gen/index.ts';
	import ComposePanel from '#lib/documents/ComposePanel.svelte';
	import ComparePanel from '#lib/documents/ComparePanel.svelte';
	import PfdComposePanel from '#lib/documents/PfdComposePanel.svelte';
	import { lastFilledRow } from '#lib/order.ts';
	import { warnings } from '#lib/documents/pfdcompose.ts';
	import CopyPanel from '#lib/documents/CopyPanel.svelte';
	import OrderPanel from '#lib/documents/OrderPanel.svelte';
	import PastePanel from '#lib/documents/PastePanel.svelte';
	import PfdDiagram from '#lib/documents/PfdDiagram.svelte';
	import RevisionsPanel from '#lib/documents/RevisionsPanel.svelte';
	import SignaturePanel from '#lib/documents/SignaturePanel.svelte';
	import SubmissionPanel from '#lib/documents/SubmissionPanel.svelte';
	import PrintPanel from '#lib/documents/PrintPanel.svelte';
	import TemplateLinksPanel from '#lib/documents/TemplateLinksPanel.svelte';
	import MigrationPanel from '#lib/documents/MigrationPanel.svelte';
	import ExcelComparePanel from '#lib/documents/ExcelComparePanel.svelte';
	import LinkPanel from '#lib/documents/LinkPanel.svelte';
	import RowCountBar from '#lib/documents/RowCountBar.svelte';
	import SectionBar from '#lib/documents/SectionBar.svelte';
	import Drawer from '#lib/documents/Drawer.svelte';
	import FrontSheet from '#lib/documents/FrontSheet.svelte';
	import SheetTabs from '#lib/documents/SheetTabs.svelte';
	import { drawerTitle, legacyCheckState, nextStep, openBaseline, type DrawerId } from '#lib/documents/frame.ts';
	import PreviewSheet from '#lib/documents/PreviewSheet.svelte';
	import Workbook from '#lib/documents/Workbook.svelte';
	import ReviewBanner from '#lib/ReviewBanner.svelte';
	import { rememberRecent } from '#lib/recent.ts';
	import { cleanContent, rowsOfSection, typedFields } from '#lib/documents.ts';
	import { failureText, problemText } from '#lib/errors.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { can, session } from '#lib/session.svelte.ts';

	let doc = $state<Document | null>(null);
	let format = $state<FormatVersion | null>(null);
	let processes = $state<Process[]>([]);
	let loadError = $state('');
	let message = $state('');
	let failure = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	// Dokumen tanpa draft terbuka hanya bisa dibaca (M5.4): isinya berubah lewat perubahan.
	// Draft yang sedang atau sudah ditandatangani digital terkunci (D-198).
	let canEdit = $derived(can('E-2') && doc?.status !== 'released' && !doc?.signing);

	let typedHeader = $derived(format ? typedFields(format.fields, 'header') : []);

	// drawer: panel yang sedang terbuka di laci samping (C1), misalnya
	// perakitan (M4.5), urutan (M4.6), cetak, atau revisi. Satu per satu.
	let drawer = $state<DrawerId | null>(null);
	// sheet: 'cover' untuk sheet Cover, 'front' untuk lembar depan QCPC (sesi
	// Q3); kosong untuk lembar dokumen. onTable: tabel dokumen sedang tampil.
	let sheet = $derived(page.url.searchParams.get('sheet') ?? '');
	let front = $derived(sheet === 'front' ? doc?.front_sheet : undefined);
	let onTable = $derived(sheet !== 'cover' && !front);
	// Panel yang mengubah baris tabel ditutup saat tabelnya tidak tampil.
	$effect(() => {
		if (!onTable) untrack(() => (drawer = drawer === 'paste' || drawer === 'order' ? null : drawer));
	});
	// Pratinjau lembar (C2, C3): baca saja, per halaman seperti cetakan. Rencana
	// halamannya dari server, sama dengan PDF dan Excel. Dimuat ulang setiap
	// kali tombol Preview ditekan, supaya baris terbaru ikut.
	let previewing = $state(false);
	let preview = $state<PagePreview | null>(null);
	let previewError = $state('');

	async function loadPreview() {
		if (!doc) return;
		previewError = '';
		preview = null;
		const result = await getPagePreview(doc.id);
		if (!result.ok) {
			previewError = failureText(result.error);
			return;
		}
		preview = result.data;
		// Pemeriksaan dengan PFD (C4) untuk PFMEA dan CP yang dirakit dari PFD.
		previewChecks = [];
		if (setRole === 'follows_pfd') {
			const steps = await getPfdComposition(doc.id);
			if (steps.ok) {
				const names = Object.fromEntries(steps.data.documents.map((d) => [d.document_type_key, d.document_type_name]));
				previewChecks = warnings(steps.data)
					.filter((w) => w.documentType === doc!.document_type.key)
					.map((w) => t(w.kind === 'missing' ? 'pfdMissing' : w.kind === 'repeated' ? 'pfdRepeated' : 'pfdExtra', { operation: w.operation, process: w.process, document: names[w.documentType] ?? w.documentType }));
			}
		}
	}
	let previewChecks = $state<string[]>([]);

	// flowWarningText menulis satu peringatan Process Flow dari pratinjau (D-227).
	function flowWarningText(w: PagePreview['warnings'][number]): string {
		switch (w.kind) {
			case 'jump_unknown':
				return t('flowJumpUnknown', { operation: w.operation, target: w.target });
			case 'jump_self':
				return t('flowJumpSelf', { operation: w.operation });
			case 'jump_not_decision':
				return t('flowJumpNotDecision', { operation: w.operation });
			default:
				return t('flowNarrow', { width: String(w.width_mm) });
		}
	}

	function togglePreview() {
		reset();
		previewing = !previewing;
		if (previewing) {
			loadPreview();
		}
	}

	// showPreview membuka atau memperbarui pratinjau dari panel baseline (Tahap
	// D2). Di sheet lain, lembar dokumennya dibuka dulu.
	async function showPreview() {
		reset();
		if (doc && !onTable) {
			await goto(`/documents/view?id=${encodeURIComponent(doc.id)}`, { reset: false });
		}
		previewing = true;
		await loadPreview();
	}

	// compareRound naik setiap tautan diputus, supaya panel banding memuat ulang perbandingannya.
	let compareRound = $state(0);
	// showDiagram: diagram PFD sedang ditampilkan (M4.10). Hanya untuk dokumen PFD.
	let showDiagram = $state(false);
	// saves: banyak sel yang sudah disimpan. Menyimpan sel tidak memuat ulang
	// dokumen (saveCell), jadi lewat angka ini diagram tahu isinya berubah.
	let saves = $state(0);
	// Tombol banding hanya untuk dokumen yang punya baris tertaut ke template.
	let hasLinkedRows = $derived(doc?.rows.some((r) => r.template_point_id) ?? false);

	// Bagian per PCB yang dipilih (D-155), menurut kuncinya, supaya pilihan
	// tetap saat berpindah tab PFD, PFMEA, dan CP. Tanpa pilihan: bagian pertama.
	let sectionKey = $state('');
	let section = $derived(doc?.sections.find((s) => s.key === sectionKey) ?? doc?.sections[0] ?? null);
	let sectionId = $derived(section?.id ?? '');
	// Dokumen yang ditampilkan: hanya baris bagian yang dipilih, bernomor mulai 1.
	let shown = $derived(doc ? { ...doc, rows: rowsOfSection(doc.rows, sectionId) } : null);

	// sectionChanged menerima dokumen sesudah bagian ditambah, diubah, atau dihapus.
	function sectionChanged(d: Document, text: string, key: string) {
		reset();
		use(d);
		sectionKey = key;
		message = text;
	}

	// Isian header.
	let header = $state<Record<string, string>>({});

	// Dokumen mengikuti ?id= di alamat. Tab sheet adalah tautan biasa ke
	// dokumen lain di set yang sama; SvelteKit mengganti alamat tanpa memuat
	// ulang halaman, lalu efek ini memuat dokumennya (juga saat tombol Back).
	let currentId = $derived(page.url.searchParams.get('id') ?? '');
	$effect(() => {
		const id = currentId;
		untrack(() => {
			reset();
			doc = null;
			// ?tool=print langsung membuka panel cetak, dari daftar dokumen (D-240).
			drawer = page.url.searchParams.get('tool') === 'print' ? 'print' : null;
			preview = null;
			previewing = false;
			// Pesan yang dibawa halaman sebelumnya, misalnya sesudah Enter one set (Tahap D2).
			message = page.state.notice ?? '';
			// Dicatat di Opened recently hanya bila dokumennya benar-benar terbuka.
			load(id).then(() => {
				if (doc?.id === id) rememberRecent(id, 'draft');
			});
		});
	});

	async function load(id: string) {
		const result = await getDocument(id);
		if (!result.ok) {
			loadError = failureText(result.error);
			return;
		}
		const [formatResult, processResult] = await Promise.all([getFormatVersion(result.data.format_version_id), listProcesses()]);
		if (!formatResult.ok) {
			loadError = failureText(formatResult.error);
			return;
		}
		format = formatResult.data;
		processes = processResult.ok ? processResult.data.items : [];
		use(result.data);
	}

	// use memakai dokumen terbaru dari server. Isian header hanya diganti bila
	// header di server memang berubah, supaya ketikan yang belum disimpan tidak
	// hilang saat baris ditambah atau dimuat ulang.
	function use(d: Document) {
		const sameHeader = doc !== null && doc.id === d.id && doc.header_version === d.header_version;
		doc = d;
		if (!sameHeader) {
			header = Object.fromEntries(Object.entries(d.header).map(([k, v]) => [k, String(v ?? '')]));
		}
	}

	// changedByOther: server menolak karena isinya sudah diubah orang lain
	// sejak dibaca (penguncian optimistik, M4.3, R-DOC-07).
	function changedByOther(error: ApiFailure): boolean {
		return error.status === 409 && (error.body?.details ?? []).some((d) => d.code === 'changed');
	}

	// reloadAfterConflict memuat isi terbaru dan menampilkan pesan konflik.
	async function reloadAfterConflict(text: string) {
		if (!doc) {
			return;
		}
		const latest = await getDocument(doc.id);
		if (latest.ok) {
			use(latest.data);
		}
		failure = text;
	}

	function showErrors(error: ApiFailure) {
		const details = error.body?.details ?? [];
		fieldErrors = Object.fromEntries(details.map((d) => [d.field, problemText(d)]));
		failure = details.length === 0 ? failureText(error) : t('documentFixFields');
	}

	function reset() {
		message = '';
		failure = '';
		fieldErrors = {};
	}

	async function saveHeader(event: SubmitEvent) {
		event.preventDefault();
		reset();
		if (!doc) {
			return;
		}
		const result = await setDocumentHeader(doc.id, cleanContent(typedHeader, header), doc.header_version);
		if (!result.ok) {
			if (changedByOther(result.error)) {
				await reloadAfterConflict(t('documentHeaderChanged'));
				return;
			}
			showErrors(result.error);
			return;
		}
		use(result.data);
		message = t('documentHeaderSaved');
	}

	// saveCell menyimpan satu baris dari tabel workbook (M4.2). Dokumen tidak
	// dimuat ulang, supaya posisi kursor di tabel tidak hilang. Jawabannya:
	// baris yang tersimpan (dengan versi barunya), 'reloaded' bila baris sudah
	// diubah orang lain dan isi terbaru dimuat (M4.3), atau null bila ditolak.
	async function saveCell(rowId: string, input: DocumentRowInput): Promise<DocumentRow | 'reloaded' | null> {
		reset();
		if (!doc) {
			return null;
		}
		const result = await updateDocumentRow(doc.id, rowId, input);
		if (!result.ok) {
			if (changedByOther(result.error)) {
				await reloadAfterConflict(t('documentRowChanged'));
				return 'reloaded';
			}
			showErrors(result.error);
			return null;
		}
		message = t('documentRowSaved');
		saves++;
		return result.data.rows.find((r) => r.id === rowId) ?? null;
	}

	// workbook adalah tabel yang sedang tampil.
	let workbook = $state<Workbook>();
	// rowWork: tindakan pada baris yang sedang berjalan.
	let rowWork: Promise<void> = Promise.resolve();

	// inOrder menjalankan tindakan yang mengganti isi tabel satu per satu,
	// sesudah sel yang sedang disimpan selesai (D-243). Tanpa ini, jawaban
	// server bisa belum memuat ketikan terakhir, dan tabel kembali ke isi lama.
	function inOrder(work: (id: string) => Promise<void>): Promise<void> {
		rowWork = rowWork
			.catch(() => {})
			.then(async () => {
				reset();
				await workbook?.settled();
				// Sel tadi ditolak server: pesannya dibiarkan tampil.
				if (doc && failure === '') {
					await work(doc.id);
				}
			});
		return rowWork;
	}

	// show memakai dokumen terbaru, lalu menunggu tabelnya selesai digambar.
	async function show(d: Document) {
		use(d);
		await tick();
		await workbook?.drawn();
	}

	// addRow menambah baris kosong di akhir; isinya diketik langsung di tabel.
	const addRow = () =>
		inOrder(async (id) => {
			const result = await addDocumentRow(id, { content: {}, section_id: sectionId || undefined });
			if (!result.ok) {
				showErrors(result.error);
				return;
			}
			await show(result.data);
			message = t('documentRowAdded');
		});

	// setRowCount menjadikan tabel berisi tepat wanted baris (D-243): baris
	// kosong ditambah, atau baris kosong paling bawah dihapus.
	const setRowCount = (wanted: number | null) =>
		inOrder(async (id) => {
			if (wanted === null || !Number.isInteger(wanted) || wanted < 0 || wanted > 1000) {
				failure = t('documentRowCountInvalid');
				return;
			}
			const before = shown?.rows.length ?? 0;
			const result = await setDocumentRowCount(id, wanted, sectionId);
			if (!result.ok) {
				if (!(result.error.body?.details ?? []).some((d) => d.field === 'count')) {
					showErrors(result.error);
					return;
				}
				// Ditolak: baris berisi dicari di isi terbaru, bukan di isi saat halaman dimuat.
				await refresh(id);
				const filled = lastFilledRow(shown?.rows ?? []);
				failure = filled > wanted ? t('documentRowCountFilled', { position: String(filled) }) : t('documentRowCountLimit');
				return;
			}
			await show(result.data);
			const added = wanted - before;
			if (added === 0) {
				message = t('documentRowCountSame', { count: String(wanted) });
			} else {
				message = t(added > 0 ? 'documentRowCountAdded' : 'documentRowCountRemoved', { count: String(Math.abs(added)) });
			}
		});

	// refresh memuat isi terbaru dari server.
	async function refresh(id: string) {
		const latest = await getDocument(id);
		if (latest.ok) {
			await show(latest.data);
		}
	}

	// pasteRows menambah blok baris dari Excel dalam satu permintaan (M4.4).
	async function pasteRows(rows: DocumentRowInput[]): Promise<boolean> {
		reset();
		await workbook?.settled();
		if (!doc) {
			return false;
		}
		const result = await addDocumentRows(doc.id, rows.map((r) => ({ ...r, section_id: sectionId || undefined })));
		if (!result.ok) {
			showErrors(result.error);
			return false;
		}
		use(result.data);
		drawer = null;
		message = t('pasteDone', { rows: String(rows.length) });
		return true;
	}

	// composed menerima dokumen sesudah perakitan (M4.5).
	function composed(d: Document, process: string) {
		reset();
		use(d);
		drawer = null;
		message = t('composeDone', { process });
	}

	// composedFromPfd menerima dokumen sesudah dirakit dari langkah PFD (C4).
	function composedFromPfd(d: Document, steps: number) {
		reset();
		use(d);
		drawer = null;
		message = t('pfdDone', { count: String(steps) });
	}

	// Peran dokumen di set (C4, D-211): PFD diisi langsung, PFMEA dan CP satu
	// set dengan PFD dirakit per langkah PFD.
	let pfdMember = $derived(doc?.set.find((m) => m.document_type.key === 'pfd' && m.id !== doc?.id));
	let setRole = $derived<'pfd' | 'follows_pfd' | undefined>(
		doc?.document_type.key === 'pfd' ? 'pfd' : pfdMember ? 'follows_pfd' : undefined
	);
	// Kelompok Template di toolbar hanya tampil bila ada tombolnya: PFD yang
	// sudah berisi baris tidak dirakit dan tidak disalin (D-214, R-CMP-05).
	let hasTemplateTools = $derived((canEdit && (setRole !== 'pfd' || doc?.rows.length === 0)) || hasLinkedRows);
	// Jumlah langkah PFD, dibaca hanya untuk dokumen kosong (langkah berikutnya).
	let pfdSteps = $state<number | undefined>(undefined);
	$effect(() => {
		const id = doc?.id;
		if (!id || setRole !== 'follows_pfd' || doc!.rows.length > 0 || !canEdit) {
			return;
		}
		untrack(async () => {
			const result = await getPfdComposition(id);
			pfdSteps = result.ok ? result.data.steps.length : undefined;
		});
	});

	// copied menerima dokumen sesudah baris disalin dari model lain (M4.7).
	function copied(d: Document, source: string) {
		reset();
		use(d);
		drawer = null;
		message = t('copyDone', { number: source });
	}

	// detached menerima dokumen sesudah tautan satu baris diputus (M4.8).
	// Panel banding dimuat ulang supaya keadaannya terbaru.
	function detached(d: Document, position: number) {
		reset();
		use(d);
		compareRound++;
		message = t('compareDetachDone', { position: String(position) });
	}

	// Langkah berikutnya di kepala workbook (D-145): satu aksi utama menurut status.
	let step = $derived(
		doc
			? nextStep({
					status: doc.status === 'released' ? 'released' : 'draft',
					rows: doc.rows.length,
					hasRoute: Boolean(doc.route),
					signing: doc.signing,
					migrated: doc.origin === 'migrated',
					verified: doc.baseline?.verified_at !== undefined,
					legacy: doc.baseline ? legacyCheckState(doc.baseline) : undefined,
					markedByMe: doc.baseline?.ready === true && doc.baseline.checks.at(-1)?.person_id === session.current?.person.id,
					canMigrate: can('E-10'),
					canVerifyLegacy: can('V-4'),
					canEdit,
					canPropose: can('E-3'),
					canRecord: can('E-7'),
					setRole,
					pfdSteps,
					pfdHref: pfdMember ? `/documents/view?id=${pfdMember.id}` : undefined
				})
			: null
	);

	// toggle membuka laci itu, atau menutupnya bila sedang terbuka. Panel urutan
	// disusun dari isi terbaru, karena menyimpan sel tidak memuat ulang dokumen.
	async function toggle(id: DrawerId) {
		reset();
		if (id === 'order' && drawer !== id) {
			await inOrder(refresh);
		}
		drawer = drawer === id ? null : id;
	}

	// Tombol isi dokumen terkait hanya untuk form yang punya kolom Relevant Document (D-130).
	let hasRelevant = $derived(format?.fields.some((f) => f.area === 'row' && !f.hidden && f.key === 'relevant_document') ?? false);

	const fillReferences = () =>
		inOrder(async (id) => {
			const result = await fillDocumentReferences(id);
			if (!result.ok) {
				showErrors(result.error);
				return;
			}
			await show(result.data);
			message = t('refFillDone');
		});

	// saveOrder menyimpan urutan baris dan, bila diminta, nomor operasi otomatis (M4.6).
	async function saveOrder(rowIds: string[], renumber: boolean): Promise<boolean> {
		reset();
		await workbook?.settled();
		if (!doc) {
			return false;
		}
		const result = await reorderDocumentRows(doc.id, rowIds, renumber, sectionId);
		if (!result.ok) {
			showErrors(result.error);
			return false;
		}
		use(result.data);
		drawer = null;
		message = t('orderSaved');
		return true;
	}

	const removeRow = (rowId: string) =>
		inOrder(async (id) => {
			const position = shown?.rows.find((r) => r.id === rowId)?.position ?? 0;
			if (!confirm(t('documentRowDeleteConfirm', { position: String(position) }))) {
				return;
			}
			const result = await deleteDocumentRow(id, rowId);
			if (!result.ok) {
				showErrors(result.error);
				return;
			}
			await show(result.data);
			message = t('documentRowRemoved', { position: String(position) });
		});
</script>

{#if loadError}
	<h1>{t('documentsTitle')}</h1>
	<p class="error" role="alert">{loadError}</p>
{:else if !doc || !format}
	<p>{t('formatLoading')}</p>
{:else}
	{@const linkable = canEdit && doc.rows.some((r) => r.process_id && !r.template_point_id)}
	{@const isPfd = doc.document_type.key === 'pfd'}
	<!-- Dokumen lama yang belum diverifikasi kembali ke menu migrasi, dengan customer yang sama (Tahap D2). -->
	<p class="back">
		{#if openBaseline(doc) && can('E-10')}
			<a class="back" href="/migration?customer={encodeURIComponent(doc.customer_id)}">{t('legacyBack')}</a>
		{:else}
			<a class="back" href="/documents">{t('documentBack')}</a>
		{/if}
	</p>
	<!-- Kepala workbook (D-145): nomor, model, form set, status, dan satu langkah berikutnya. -->
	<header class="wb-head">
		<div>
			<h1 class="mono">{doc.number}</h1>
			<p class="wb-sub">
				<span>{doc.models.map((m) => m.name).join(', ')} · {doc.document_type.name}</span>
				<span class="badge">{doc.form_set_name}</span>
				<span class="badge" data-status={doc.status}>
					{t(doc.status !== 'released' ? 'versionStatusDraft' : doc.released_migrated ? 'documentStatusReleasedMigrated' : 'documentStatusReleased')}
				</span>
				<span>{t(doc.status === 'draft' ? 'documentDraftRevision' : 'documentReleasedRevision')} {doc.revision}</span>
			</p>
		</div>
		{#if step}
			<section class="next" aria-labelledby="next-h">
				<h2 id="next-h">{t('nextStepTitle')}</h2>
				<p>{t(step.text)}</p>
				{#if step.open}
					{@const target = step.open}
					<button type="button" class="primary" onclick={() => toggle(target)}>{t(drawerTitle[target])}</button>
				{:else if step.href}
					<a class="button primary" href={step.href}>{t(step.label ?? 'nextChangeOpen')}</a>
				{/if}
			</section>
		{/if}
	</header>
	<ReviewBanner documentId={doc.id} />

	<!-- Tombol toolbar yang membuka laci: teks pendek seperti pita Excel; nama lengkapnya
	     (judul panel) menjadi nama untuk pembaca layar dan tooltip. Nama lengkap ditulis sebagai
	     teks tersembunyi, bukan aria-label, supaya tidak tertukar dengan label field di panel. -->
	{#snippet drawerButton(id: DrawerId, short: MessageKey, icon: IconName)}
		<button type="button" title={t(drawerTitle[id])} aria-pressed={drawer === id} onclick={() => toggle(id)}><Icon name={icon} /><span aria-hidden="true">{t(short)}</span><span class="visually-hidden">{t(drawerTitle[id])}</span></button>
	{/snippet}
	<!-- Toolbar berkelompok (D-145): setiap tombol membuka panel di laci samping atau langsung bekerja. -->
	<div class="wb-toolbar" role="toolbar" aria-label={t('wbToolbar')}>
		{#if canEdit && onTable}
			<div class="wb-group" role="group" aria-labelledby="wb-rows">
				<div class="wb-buttons">
					<button type="button" onclick={addRow}><Icon name="add" />{t('documentRowAdd')}</button>
					{@render drawerButton('paste', 'wbShortPaste', 'paste')}
					{@render drawerButton('order', 'wbShortOrder', 'order')}
					{#if hasRelevant && doc.rows.length > 0}<button type="button" title={t('refFill')} onclick={fillReferences}><Icon name="fill" /><span aria-hidden="true">{t('wbShortFill')}</span><span class="visually-hidden">{t('refFill')}</span></button>{/if}
				</div>
				<span class="wb-label" id="wb-rows">{t('wbGroupRows')}</span>
			</div>
		{/if}
		{#if hasTemplateTools}
			<div class="wb-group" role="group" aria-labelledby="wb-template">
				<div class="wb-buttons">
					<!-- PFD diisi langsung tanpa template; PFMEA dan CP satu set dengan PFD dirakit per langkah PFD (C4, D-211). -->
					{#if canEdit && setRole === 'follows_pfd'}{@render drawerButton('pfd', 'wbShortPfd', 'flow')}{/if}
					{#if canEdit && setRole !== 'pfd'}{@render drawerButton('compose', 'wbShortCompose', 'compose')}{/if}
					<!-- Menyalin hanya untuk dokumen yang masih kosong (R-CMP-05). -->
					{#if canEdit && doc.rows.length === 0}{@render drawerButton('copy', 'wbShortCopy', 'copy')}{/if}
					{#if hasLinkedRows}
						{@render drawerButton('compare', 'wbShortCompare', 'compare')}
						{@render drawerButton('templates', 'wbShortTemplates', 'template')}
					{/if}
				</div>
				<span class="wb-label" id="wb-template">{t('wbGroupTemplate')}</span>
			</div>
		{/if}
		<div class="wb-group" role="group" aria-labelledby="wb-review">
			<div class="wb-buttons">
				{#if isPfd && onTable}
					<button type="button" aria-pressed={showDiagram} title={showDiagram ? t('diagramClose') : t('diagramOpen')} onclick={() => (showDiagram = !showDiagram)}><Icon name="diagram" /><span aria-hidden="true">{t('wbShortDiagram')}</span><span class="visually-hidden">{showDiagram ? t('diagramClose') : t('diagramOpen')}</span></button>
				{/if}
				{#if onTable}
					<button type="button" aria-pressed={previewing} title={t('previewOpen')} onclick={togglePreview}><Icon name="preview" /><span aria-hidden="true">{t('wbShortPreview')}</span><span class="visually-hidden">{t('previewOpen')}</span></button>
				{/if}
				{@render drawerButton('revisions', 'wbShortRevisions', 'history')}
			</div>
			<span class="wb-label" id="wb-review">{t('wbGroupReview')}</span>
		</div>
		<div class="wb-group" role="group" aria-labelledby="wb-output">
			<div class="wb-buttons">
				{@render drawerButton('print', 'wbShortPrint', 'print')}
				<!-- Draft dokumen lama terbit lewat verifikasi, bukan tanda tangan (K-2). -->
				{#if (doc.status === 'draft' || doc.signing) && !openBaseline(doc)}
					{@render drawerButton('signature', 'wbShortSign', 'sign')}
				{/if}
				{@render drawerButton('submission', 'wbShortSubmission', 'send')}
			</div>
			<span class="wb-label" id="wb-output">{t('wbGroupOutput')}</span>
		</div>
		{#if doc.origin === 'migrated' || linkable}
			<div class="wb-group" role="group" aria-labelledby="wb-legacy">
				<div class="wb-buttons">
					{#if doc.baseline}{@render drawerButton('migration', 'wbShortBaseline', 'archive')}{/if}
					{#if doc.origin === 'migrated'}{@render drawerButton('excel', 'wbShortExcel', 'sheet')}{/if}
					<!-- Penautan (M7.4): hanya bila ada baris berproses yang belum tertaut. -->
					{#if linkable}{@render drawerButton('link', 'wbShortLink', 'link')}{/if}
				</div>
				<span class="wb-label" id="wb-legacy">{t('wbGroupLegacy')}</span>
			</div>
		{/if}
	</div>

	{#if message}<p role="status">{message}</p>{/if}
	{#if failure}<p class="error" role="alert">{failure}</p>{/if}

	<!-- Lembar dan laci berdampingan (C1). -->
	<div class="wb-body">
	<div class="wb-main">
	{#if sheet === 'cover'}
		<!-- Sheet Cover (C1): data yang sama untuk setiap sheet satu set. Bentuk sampul form menyusul di C4. -->
		<section aria-labelledby="cover-h">
			<h2 id="cover-h">{t('coverTitle')}</h2>
			<p class="hint">{t('coverIntro')}</p>
			<dl class="facts">
				<dt>{t('numberColumnType')}</dt>
				<dd>{doc.document_type.name}</dd>
				<dt>{t('documentCustomer')}</dt>
				<dd>{doc.customer_code}</dd>
				<dt>{t('documentModels')}</dt>
				<dd>{doc.models.map((m) => m.name).join(', ')}</dd>
				{#if doc.part_numbers.length > 0}
					<dt>{t('documentPartNumbers')}</dt>
					<dd>{doc.part_numbers.map((p) => p.number).join(', ')}</dd>
				{/if}
				<dt>{t('documentFormSet')}</dt>
				<dd>{doc.form_set_name}</dd>
				<dt>{t('documentRoute')}</dt>
				<dd>{doc.route?.name ?? t('documentNoRoute')}{doc.route_reason ? ` · ${doc.route_reason}` : ''}</dd>
				<dt>{t(doc.status === 'draft' ? 'documentDraftRevision' : 'documentReleasedRevision')}</dt>
				<dd>{doc.revision}</dd>
				{#if doc.status === 'draft' && doc.released_revision !== undefined}
					<dt>{t('documentReleasedRevision')}</dt>
					<dd>{doc.released_revision}</dd>
				{/if}
			</dl>
			{#if doc.status === 'released'}<p class="hint">{t('documentNoDraft')}</p>{/if}
		</section>
	{:else if front}
		<!-- Lembar depan QCPC (sesi Q3): lambang setiap langkah dan daftar part. -->
		<section>
			{#if doc.sections.length > 0}<SectionBar {doc} current={section} canEdit={false} onselect={(key) => (sectionKey = key)} onchanged={sectionChanged} />{/if}
			<FrontSheet
				{doc}
				{front}
				{section}
				{canEdit}
				pfdHref={pfdMember ? `/documents/view?id=${pfdMember.id}` : undefined}
				onsection={(key) => (sectionKey = key)}
				onsaving={reset}
				onsaved={(d, text) => {
					use(d);
					message = text;
				}}
				onconflict={() => reloadAfterConflict(t('frontChanged'))}
			/>
			{#if doc.status === 'released'}<p class="hint">{t('documentNoDraft')}</p>{/if}
		</section>
	{:else if previewing}
		<!-- Pratinjau lembar (C2, C3): baca saja, per halaman, sama dengan PDF dan Excel. -->
		<section aria-labelledby="preview-h">
			<h2 id="preview-h">{t('sheetPreviewTitle')}</h2>
			{#if previewError}
				<p class="error" role="alert">{previewError}</p>
			{:else if !preview}
				<p>{t('formatLoading')}</p>
			{:else}
				{#if previewChecks.length > 0}
					<div class="preview-checks" data-testid="preview-pfd-check">
						<h3>{t('pfdCheckTitle')}</h3>
						<ul>{#each previewChecks as text, i (i)}<li>{text}</li>{/each}</ul>
					</div>
				{/if}
				{#if preview.warnings.length > 0}
					<!-- Pemeriksaan Process Flow (D-227): lompatan dan lebar kolom. -->
					<div class="preview-checks" data-testid="preview-flow-check">
						<h3>{t('flowCheckTitle')}</h3>
						<ul>{#each preview.warnings as w, i (i)}<li>{flowWarningText(w)}</li>{/each}</ul>
					</div>
				{/if}
				<PreviewSheet plan={preview} />
			{/if}
		</section>
	{:else}
		{#if doc.status === 'released'}
			<p class="hint">{t('documentNoDraft')}</p>
		{/if}
		{#if typedHeader.length > 0}
			<section>
				<h2>{t('formatHeaderFields')}</h2>
				<form class="grid" onsubmit={saveHeader} novalidate>
					{#each typedHeader as f (f.id)}
						<div class="field">
							<label for="header-{f.id}">{f.label}</label>
							{#if f.kind === 'select'}
								<select id="header-{f.id}" bind:value={header[f.id]} disabled={!canEdit}>
									<option value=""></option>
									{#each f.options ?? [] as o (o.key)}<option value={o.key}>{o.label}</option>{/each}
								</select>
							{:else}
								<input id="header-{f.id}" type={f.kind === 'date' ? 'date' : 'text'} bind:value={header[f.id]} disabled={!canEdit} />
							{/if}
							{#if fieldErrors[f.id]}<p class="error">{fieldErrors[f.id]}</p>{/if}
						</div>
					{/each}
					{#if canEdit}<button type="submit">{t('documentHeaderSave')}</button>{/if}
				</form>
			</section>
		{/if}

		<section>
			<h2>{t('documentRowsTitle')}</h2>
			<SectionBar {doc} current={section} {canEdit} onselect={(key) => (sectionKey = key)} onchanged={sectionChanged} />
			{#if section}<h3 class="section-title">{section.name}{section.part_numbers.length > 0 ? ` · ${section.part_numbers.map((p) => p.number).join(', ')}` : ''}</h3>{/if}
			{#if canEdit}<p class="hint">{t('documentGridHint')}</p>{/if}
			{#key doc.id + sectionId}
				<Workbook bind:this={workbook} doc={shown ?? doc} {format} {processes} {canEdit} onsave={saveCell} ondelete={removeRow} />
			{/key}
			<!-- Kotak jumlah hanya di PFD: baris kosong PFMEA dan CP ikut tercetak (D-243). -->
			{#if canEdit}<RowCountBar count={shown?.rows.length ?? 0} countable={isPfd} onadd={addRow} oncount={setRowCount} />{/if}
			{#if isPfd && showDiagram}
				<h3>{t('diagramTitle')}</h3>
				<p class="hint">{t('diagramHint')}</p>
				<PfdDiagram documentId={doc.id} rows={doc.rows} {saves} />
			{/if}
		</section>
	{/if}

	</div>
	{#if drawer}
		{@const open = drawer}
		<Drawer title={t(drawerTitle[open])} onclose={() => (drawer = null)}>
			{#if open === 'compose' && canEdit}
				{#key doc.id + sectionId}
					<ComposePanel {doc} sectionKey={section?.key ?? ''} oncomposed={composed} oncancel={() => (drawer = null)} />
				{/key}
			{:else if open === 'pfd' && canEdit}
				{#key doc.id + doc.rows.length}
					<PfdComposePanel {doc} oncomposed={composedFromPfd} oncancel={() => (drawer = null)} />
				{/key}
			{:else if open === 'compare'}
				{#key compareRound}
					<ComparePanel {doc} candetach={canEdit} ondetached={detached} oncancel={() => (drawer = null)} />
				{/key}
			{:else if open === 'copy' && canEdit}
				<CopyPanel {doc} oncopied={copied} oncancel={() => (drawer = null)} />
			{:else if open === 'order' && canEdit}
				{#key sectionId}
					<OrderPanel doc={shown ?? doc} onsave={saveOrder} oncancel={() => (drawer = null)} />
				{/key}
			{:else if open === 'paste' && canEdit}
				<PastePanel {format} {processes} onimport={pasteRows} oncancel={() => (drawer = null)} />
			{:else if open === 'templates'}
				<TemplateLinksPanel {doc} />
			{:else if open === 'revisions'}
				<RevisionsPanel {doc} onreleased={(d) => (doc = d)} />
			{:else if open === 'print'}
				<PrintPanel {doc} />
			{:else if open === 'signature'}
				<SignaturePanel {doc} onchanged={() => doc && load(doc.id)} />
			{:else if open === 'submission'}
				<SubmissionPanel {doc} />
			{:else if open === 'migration'}
				<MigrationPanel {doc} onchanged={(d) => (doc = d)} onpreview={showPreview} />
			{:else if open === 'excel'}
				<ExcelComparePanel {doc} />
			{:else if open === 'link'}
				<LinkPanel {doc} onlinked={(d) => (doc = d)} />
			{/if}
		</Drawer>
	{/if}
	</div>

	<SheetTabs set={doc.set} documentId={doc.id} current={sheet === 'cover' ? 'cover' : front ? 'front' : doc.id} />
{/if}

<style>
	.preview-checks {
		color: var(--warning);
		margin: 0 0 12px;
	}

	.preview-checks h3 {
		margin: 0 0 4px;
	}

	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 4px 16px;
		margin: 0 0 1.5rem;
	}

	.facts dt {
		color: var(--text-3);
	}

	.facts dd {
		margin: 0;
	}

	.grid {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
		align-items: flex-start;
	}

	.grid .field {
		min-width: 12rem;
	}

	.grid > button {
		margin-top: var(--label-space);
	}


	.back {
		margin: 0 0 8px;
	}

	/* Workbook memakai lebar layar penuh, seperti Excel. */
	:global(main.page:has(.wb-toolbar)) {
		max-width: none;
	}

	.wb-body {
		display: flex;
		align-items: flex-start;
		gap: 20px;
	}

	.wb-main {
		flex: 1 1 0;
		min-width: 0;
	}

	@media (max-width: 1023px) {
		.wb-body {
			flex-wrap: wrap;
		}

		.wb-main {
			flex-basis: 100%;
		}
	}

	.wb-head {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: 16px;
		margin-bottom: 16px;
	}

	.wb-head h1 {
		margin: 0 0 6px;
	}

	.wb-sub {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
		margin: 0;
		color: var(--text-3);
	}

	/* Kotak langkah berikutnya: satu aksi utama (D-145). */
	.next {
		max-width: 420px;
		padding: 14px 18px;
		border: 1px solid var(--border-strong);
		border-radius: var(--radius-lg);
		background: var(--surface);
	}

	.next h2 {
		margin: 0 0 4px;
		font-size: 0.95rem;
	}

	.next p {
		margin: 0 0 10px;
	}

	/* Toolbar berkelompok seperti pita Excel: tombol di atas, nama kelompok di
	   bawah. Setiap tombol berkotak dan berikon (D-246). */
	.wb-toolbar {
		/* Teks tersembunyi di tombol ikut tergulir di dalam toolbar, tidak
		   melebarkan halaman di HP (D-128). */
		position: relative;
		display: flex;
		flex-wrap: nowrap;
		overflow-x: auto;
		gap: 0;
		margin: 0 0 20px;
		padding: 8px 4px;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
	}

	.wb-group {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 0 12px;
	}

	.wb-group + .wb-group {
		border-left: 1px solid var(--border);
	}

	.wb-buttons {
		display: flex;
		flex-wrap: nowrap;
		gap: 6px;
	}

	.wb-buttons button {
		flex-direction: column;
		gap: 3px;
		min-height: 54px;
		padding: 6px 9px;
		font-size: 14px;
		line-height: 1.2;
	}

	/* Panel tombol ini sedang terbuka. */
	.wb-buttons button[aria-pressed='true'] {
		border-color: var(--accent);
		background: var(--accent-weak);
		box-shadow: inset 0 -3px 0 var(--accent);
	}

	.wb-label {
		font-size: 0.8rem;
		color: var(--muted);
	}

	.mono {
		font-family: 'Geist Mono Variable', monospace;
	}
</style>
