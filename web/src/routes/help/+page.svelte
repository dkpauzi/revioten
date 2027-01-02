<script lang="ts">
	// Halaman Help: buku panduan pengguna di dalam aplikasi (D-141), dalam dua
	// bahasa. Isinya ada di #lib/help/en.ts dan id.ts. Nama tombol diambil
	// dari katalog teks layar, jadi selalu sama dengan layarnya. Gambar
	// dipotret otomatis: npm --prefix web run help:shots.
	//
	// Di atas daftar isi ada tiga jalur kerja (D-260). Jalur yang dibuka
	// mengikuti alamatnya, misalnya /help#path-revision, jadi bisa ditautkan
	// dan tombol Kembali di browser bekerja.
	import { tick, untrack } from 'svelte';
	import { page } from '$app/state';
	import { parts, statusLook, type HelpContent } from '#lib/help/content.ts';
	import { helpEn } from '#lib/help/en.ts';
	import { helpId } from '#lib/help/id.ts';
	import { t } from '#lib/i18n/index.ts';
	import { language } from '#lib/i18n/language.svelte.ts';

	const contents: Record<string, HelpContent> = { en: helpEn, id: helpId };
	let help = $derived(contents[language.current] ?? helpEn);

	// pathIn mengembalikan id jalur di alamat, atau undefined bila alamatnya
	// menuju bab atau tidak menuju apa pun.
	const pathIn = (hash: string) => helpEn.paths.find((p) => `#${p.id}` === hash)?.id;
	let selected = $state(untrack(() => pathIn(page.url.hash)) ?? helpEn.paths[0].id);
	$effect(() => {
		const id = pathIn(page.url.hash);
		if (id) void show(id);
	});

	// show membuka satu jalur. Di HP jalurnya berada jauh di bawah ketiga
	// kartu, jadi layar digulir ke sana; di laptop layar tidak bergerak.
	async function show(id: string): Promise<void> {
		selected = id;
		await tick();
		const element = document.getElementById(id);
		if (element && element.getBoundingClientRect().top > window.innerHeight / 2) {
			element.scrollIntoView();
		}
	}

	const chapterTitle = (id: string) => help.chapters.find((c) => c.id === id)?.title ?? id;
</script>

{#snippet rich(text: string)}
	{#each parts(text, (key) => t(key)) as part, i (i)}{#if part.strong}<strong>{part.text}</strong>{:else}{part.text}{/if}{/each}
{/snippet}

{#snippet details(ids: string[])}
	<p class="details">
		{help.detailsLabel}:
		{#each ids as id, i (id)}{#if i > 0},{' '}{/if}<a href="#{id}">{chapterTitle(id)}</a>{/each}
	</p>
{/snippet}

<h1>{help.title}</h1>
<p>{@render rich(help.intro)}</p>
<p class="no-print"><button type="button" onclick={() => window.print()}>{help.print}</button></p>

<nav class="paths no-print" aria-label={help.pathsTitle}>
	{#each help.paths as path (path.id)}
		<a class="card-link" href="#{path.id}" aria-current={selected === path.id ? 'true' : undefined}>
			<strong>{path.name}</strong>
			<span>{path.when}</span>
		</a>
	{/each}
</nav>

<!-- Ketiga jalur ada di halaman supaya ikut tercetak; di layar hanya jalur
     yang dipilih yang tampil. -->
{#each help.paths as path (path.id)}
	<section id={path.id} class="path" class:shown={selected === path.id}>
		<h2>{path.name}</h2>
		<p>{@render rich(path.intro)}</p>
		<div class="box">
			<h3>{help.beforeTitle}</h3>
			<ul>
				{#each path.before as item, i (i)}<li>{@render rich(item)}</li>{/each}
			</ul>
			{@render details(path.beforeChapters)}
		</div>
		<p class="legend">
			<span><span class="number small" aria-hidden="true">1</span>{help.samePerson}</span>
			<span><span class="number small other" aria-hidden="true">1</span>{help.otherPerson}</span>
		</p>
		<ol class="steps">
			{#each path.steps as step, n (n)}
				<li>
					<span class="number" class:other={step.other} aria-hidden="true">{n + 1}</span>
					<div>
						<h3>{step.title}</h3>
						<p class="by" class:strong={step.other}>{step.who}</p>
						{#if step.actions.length > 1}
							<ul>
								{#each step.actions as action, i (i)}<li>{@render rich(action)}</li>{/each}
							</ul>
						{:else}
							<p>{@render rich(step.actions[0])}</p>
						{/if}
						{#if step.ways}
							<div class="ways">
								{#each step.ways as way (way.name)}
									<div class="box">
										<h4>{way.name}</h4>
										<ol>
											{#each way.actions as action, i (i)}<li>{@render rich(action)}</li>{/each}
										</ol>
									</div>
								{/each}
							</div>
						{/if}
						{#if step.result}
							<p class="result">
								<span>{help.resultLabel}: {@render rich(step.result)}</span>
								{#if step.status}<span class="badge" {...statusLook[step.status]}>{t(step.status)}</span>{/if}
							</p>
						{/if}
						{#if step.back}<p class="back-note">{@render rich(step.back)}</p>{/if}
						{@render details(step.chapters)}
					</div>
				</li>
			{/each}
		</ol>
		<div class="box">
			<h3>{help.doneTitle}</h3>
			<p>{@render rich(path.done)}</p>
		</div>
	</section>
{/each}

<section class="contents">
	<h2>{help.contentsTitle}</h2>
	<ol>
		{#each help.chapters as chapter (chapter.id)}
			<li><a href="#{chapter.id}">{chapter.title}</a> <span class="who">{chapter.who}</span></li>
		{/each}
	</ol>
</section>

{#each help.chapters as chapter, n (chapter.id)}
	<section id={chapter.id} class="chapter">
		<h2>{n + 1}. {chapter.title}</h2>
		<p class="who"><span class="badge">{help.whoLabel}: {chapter.who}</span></p>
		<p>{@render rich(chapter.intro)}</p>
		<ol>
			{#each chapter.steps as step, i (i)}
				<li>{@render rich(step)}</li>
			{/each}
		</ol>
		{#if chapter.image}
			<figure>
				<!-- Ukuran gambar dipesan lebih dulu (sama dengan viewport di
				     playwright.help.config.ts), supaya gambar yang baru dimuat tidak
				     mendorong bab tujuan daftar isi keluar dari layar. -->
				<img src="/help/{language.current}/{chapter.image}.png" alt={chapter.imageAlt} width="1280" height="800" loading="lazy" />
			</figure>
		{/if}
		{#if chapter.tips}
			<h3>{help.tipsTitle}</h3>
			<ul>
				{#each chapter.tips as tip, i (i)}
					<li>{@render rich(tip)}</li>
				{/each}
			</ul>
		{/if}
	</section>
{/each}

<style>
	.paths {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 12px;
		margin: 18px 0;
	}

	.paths a {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding-block: 14px;
		padding-left: 18px;
		border: 1px solid var(--accent-line);
		border-radius: var(--radius-lg);
		background: var(--surface);
	}

	.paths strong {
		font-size: 16px;
	}

	.paths span {
		color: var(--text-3);
		font-size: 14px;
	}

	.paths a[aria-current] {
		border-color: var(--accent);
		background: var(--accent-weak);
		box-shadow: inset 0 0 0 1px var(--accent);
	}

	.path {
		scroll-margin-top: 80px;
	}

	.path h3,
	.path h4 {
		margin: 0;
		font-size: 16px;
		line-height: 1.4;
	}

	.path ul,
	.path .ways ol {
		margin: 6px 0;
		padding-left: 1.25rem;
	}

	.path ul {
		list-style: disc;
	}

	.path li {
		margin: 3px 0;
	}

	.path p,
	.path li {
		max-width: 76ch;
	}

	.box {
		margin: 14px 0;
		padding: 14px 16px;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--surface-2);
	}

	.box p {
		margin: 6px 0 0;
	}

	/* Langkah bernomor dengan garis yang menyambung ke langkah berikutnya. */
	.steps {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.steps > li {
		display: grid;
		grid-template-columns: 36px minmax(0, 1fr);
		gap: 0 16px;
		position: relative;
		margin: 0;
		padding-bottom: 24px;
		max-width: none;
	}

	.steps > li:not(:last-child)::before {
		content: '';
		position: absolute;
		top: 36px;
		bottom: 0;
		left: 17px;
		width: 2px;
		background: var(--border);
	}

	.steps p {
		margin: 6px 0;
	}

	/* Nomor hitam: langkah ini harus dikerjakan orang lain. */
	.number {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border: 1px solid var(--border-strong);
		border-radius: 50%;
		background: var(--surface);
		color: var(--text-2);
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.number.other {
		border-color: var(--ink);
		background: var(--ink);
		color: var(--surface);
	}

	.number.small {
		display: inline-grid;
		width: 22px;
		height: 22px;
		margin-right: 6px;
		font-size: 12px;
		vertical-align: middle;
	}

	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 18px;
		color: var(--text-3);
		font-size: 14px;
	}

	.by,
	.details {
		color: var(--text-3);
		font-size: 14px;
	}

	.by.strong {
		color: var(--ink);
		font-weight: 500;
	}

	.ways {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
	}

	.ways .box {
		margin: 6px 0;
	}

	.result {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 10px;
	}

	/* Jalur balik: apa yang terjadi bila langkah ini gagal. */
	.back-note {
		padding: 8px 12px;
		border-left: 3px solid var(--warning);
		border-radius: 0 8px 8px 0;
		background: var(--warning-weak);
		font-size: 14px;
	}

	@media (max-width: 760px) {
		.paths,
		.ways {
			grid-template-columns: minmax(0, 1fr);
		}
	}

	@media screen {
		.path:not(.shown) {
			display: none;
		}
	}

	.contents ol {
		margin: 0;
		padding-left: 1.5rem;
		line-height: 1.9;
	}

	.who {
		color: var(--muted);
		font-size: 13px;
	}

	.chapter ol,
	.chapter ul {
		padding-left: 1.5rem;
		line-height: 1.7;
		max-width: 60rem;
	}

	/* Jangkar tidak tertutup bilah atas saat dituju dari daftar isi. */
	.chapter {
		scroll-margin-top: 80px;
	}

	figure {
		margin: 1rem 0;
	}

	img {
		display: block;
		max-width: 100%;
		height: auto;
		border: 1px solid var(--border);
		border-radius: var(--radius);
	}

	/* Cetak: setiap bab tidak terbelah bila masih muat di satu halaman. */
	@media print {
		.chapter,
		.steps > li {
			break-inside: avoid-page;
		}

		.chapter,
		.path {
			border: none;
		}
	}
</style>
