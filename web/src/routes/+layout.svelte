<script lang="ts">
	import ReportProblem from '#lib/ReportProblem.svelte';
	// Gaya global dan huruf yang dibundel dengan aplikasi (D-127).
	import '@fontsource-variable/geist';
	import '@fontsource-variable/geist-mono';
	import '../app.css';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';
	import Icon from '#lib/Icon.svelte';
	import LanguageSwitch from '#lib/LanguageSwitch.svelte';
	import Toaster from '#lib/Toaster.svelte';
	import { getSession, getSystemSettings, logout, setUnauthenticatedHandler } from '#lib/api/client.ts';
	import { failureText } from '#lib/errors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { language } from '#lib/i18n/language.svelte.ts';
	import { activeGroup, buildMenu, type MenuGroup } from '#lib/menu.ts';
	import { can, session } from '#lib/session.svelte.ts';

	// children adalah isi halaman aktif (+page.svelte) yang ditaruh di dalam layout ini.
	let { children }: LayoutProps = $props();

	// Halaman login terbuka tanpa sesi. Halaman lain baru tampil setelah sesi
	// terbukti ada; datanya tetap dijaga API di server (M1.1).
	let onLoginPage = $derived(page.url.pathname === '/login');
	let sessionError = $state('');

	// Menu atas berkelompok (D-127). Disusun ulang setiap kali sesi berubah,
	// karena isinya mengikuti hak akun yang login. Akun yang wajib ganti
	// password dulu belum mendapat menu.
	let showMenu = $derived(session.current !== null && !session.current.must_change_password);
	// Migration mode ikut menentukan menu Legacy documents (K-10). Dibaca ulang
	// setiap pindah halaman, supaya saklar yang diubah admin terlihat tanpa
	// memuat ulang browser. Bila gagal dibaca, menu itu tidak ditawarkan.
	let migrationMode = $state(false);
	$effect(() => {
		void page.url.pathname;
		if (!showMenu) {
			migrationMode = false;
			return;
		}
		getSystemSettings().then((result) => {
			migrationMode = result.ok && result.data.migration_mode;
		});
	});
	let menu = $derived(showMenu ? buildMenu(can, { migrationMode }) : []);
	let current = $derived(activeGroup(menu, page.url.pathname));

	// Menu yang sedang terbuka: satu kelompok, menu akun, atau null.
	type OpenMenu = MenuGroup['id'] | 'account';
	let open = $state<OpenMenu | null>(null);
	// Panel menu di HP dan tablet (D-128): di layar sempit menu dilipat ke
	// tombol Menu. Di laptop panel ini selalu tampil dan nilainya diabaikan.
	let panelOpen = $state(false);
	let menuToggle = $state<HTMLButtonElement>();

	// Pindah halaman selalu menutup menu dan panelnya.
	$effect(() => {
		void page.url.pathname;
		open = null;
		panelOpen = false;
	});

	// Atribut lang di <html> mengikuti bahasa layar (D-128), juga saat pertama dibuka.
	$effect(() => {
		document.documentElement.lang = language.current;
	});

	function toggle(id: OpenMenu) {
		open = open === id ? null : id;
	}

	// keepInside menggeser menu ke kiri bila tepi kanannya keluar dari layar,
	// misalnya Master data yang isinya tiga kolom.
	function keepInside(node: HTMLElement) {
		const over = node.getBoundingClientRect().right - (document.documentElement.clientWidth - 16);
		if (over > 0) {
			node.style.left = `${-over}px`;
		}
	}

	// Escape menutup kelompok yang terbuka lebih dulu, lalu panel menu, dan
	// mengembalikan fokus ke tombolnya supaya pengguna keyboard tidak kehilangan posisi.
	function onMenuKeydown(event: KeyboardEvent) {
		if (event.key !== 'Escape') {
			return;
		}
		if (open) {
			const button = document.querySelector<HTMLButtonElement>(`#menu-button-${open}`);
			open = null;
			button?.focus();
		} else if (panelOpen) {
			panelOpen = false;
			menuToggle?.focus();
		}
	}

	// Klik di luar menu menutup menu yang terbuka. Klik pada tautan di dalamnya
	// juga menutup, termasuk bila halamannya sudah terbuka.
	function onWindowClick(event: MouseEvent) {
		const target = event.target as Element;
		if (open && (!target.closest('.group') || target.closest('.popup a'))) {
			open = null;
		}
	}

	// toLogin membawa pengguna ke halaman login, dengan alamat sekarang sebagai next.
	function toLogin() {
		session.current = null;
		if (page.url.pathname !== '/login') {
			goto('/login?next=' + encodeURIComponent(page.url.pathname + page.url.search));
		}
	}

	async function checkSession() {
		const result = await getSession();
		if (result.ok) {
			session.current = result.data;
			if (result.data.must_change_password && page.url.pathname !== '/account/password') {
				goto('/account/password');
			}
		} else if (result.error.status !== 401) {
			// 401 sudah ditangani toLogin; selain itu tampilkan masalahnya.
			sessionError = failureText(result.error);
		}
	}

	async function onLogout() {
		await logout();
		session.current = null;
		goto('/login');
	}

	onMount(() => {
		// Setiap jawaban 401 dari API (sesi berakhir) membawa ke halaman login.
		setUnauthenticatedHandler(toLogin);
		if (!onLoginPage) {
			checkSession();
		}
		return () => setUnauthenticatedHandler(null);
	});
</script>

<svelte:head>
	<title>{t('appTitle')}</title>
</svelte:head>

<svelte:window onclick={onWindowClick} onkeydown={onMenuKeydown} />

<header class="top">
	<a class="brand" href="/" aria-label={t('appTitle')}>
		<span class="mark" aria-hidden="true">P</span>
		<span class="title" aria-hidden="true">{t('appTitle')}</span>
	</a>

	{#if session.current}
		<!-- Di laptop isi panel ini tampil langsung di bar atas; di HP dan tablet
		     baru tampil setelah tombol Menu ditekan. -->
		<div class="panel" id="menu-panel" class:open={panelOpen} class:always={!showMenu}>
			{#if showMenu}
				<!-- Menu atas berkelompok (D-127). Menu hanya menyembunyikan halaman yang
				     pasti ditolak; server tetap memeriksa setiap operasi (M1.2). -->
				<nav aria-label={t('navMain')}>
					<ul class="groups">
						{#each menu as group (group.id)}
							<li class="group">
								{#if group.href}
									<a class="entry" href={group.href} data-active={current === group.id} aria-current={page.url.pathname === group.href ? 'page' : undefined}>{t(group.label)}</a>
								{:else}
									<button
										type="button"
										id="menu-button-{group.id}"
										class="entry"
										aria-expanded={open === group.id}
										aria-controls="menu-{group.id}"
										data-active={current === group.id}
										onclick={() => toggle(group.id)}
									>
										{t(group.label)}
										<Icon name="chevron" size={14} />
									</button>
									{#if open === group.id}
										<!-- Kelompok yang panjang dibagi menjadi bagian berjudul (D-246). Nama
										     tautan hanya nama halamannya; keterangannya dibacakan sesudahnya. -->
										<div class="popup" id="menu-{group.id}" {@attach keepInside}>
											{#each group.sections as section, i (i)}
												<div class="section">
													{#if section.label}<p class="section-title" id="menu-{group.id}-{i}">{t(section.label)}</p>{/if}
													<ul aria-labelledby={section.label ? `menu-${group.id}-${i}` : undefined}>
														{#each section.items as item (item.href)}
															<li>
																<a href={item.href} aria-label={t(item.label)} aria-describedby={item.hint ? `hint-${item.label}` : undefined} aria-current={page.url.pathname === item.href ? 'page' : undefined}>
																	{t(item.label)}
																	{#if item.hint}<small id="hint-{item.label}">{t(item.hint)}</small>{/if}
																</a>
															</li>
														{/each}
													</ul>
												</div>
											{/each}
										</div>
									{/if}
								{/if}
							</li>
						{/each}
					</ul>
				</nav>
			{/if}
			<div class="account">
				<a class="button" href="/help"><Icon name="help" />{t('navHelp')}</a>
				<!-- Laporan masalah tetap terlihat di setiap halaman (D-205). -->
				<ReportProblem />
				<!-- Menu akun: siapa yang masuk, kata sandi, dan Tentang (D-246). -->
				<div class="group">
					<button
						type="button"
						id="menu-button-account"
						class="who"
						aria-expanded={open === 'account'}
						aria-controls="menu-account"
						title={t('loggedInAs', { name: session.current.person.name, login: session.current.account.login })}
						onclick={() => toggle('account')}
					>
						<Icon name="user" />
						<span class="name">{session.current.person.name}</span>
						<Icon name="chevron" size={14} />
					</button>
					{#if open === 'account'}
						<div class="popup" id="menu-account" {@attach keepInside}>
							<p class="signed-in">{t('loggedInAs', { name: session.current.person.name, login: session.current.account.login })}</p>
							<ul>
								<li><a href="/account/password" aria-current={page.url.pathname === '/account/password' ? 'page' : undefined}>{t('navAccount')}</a></li>
								<li><a href="/about" aria-current={page.url.pathname === '/about' ? 'page' : undefined}>{t('navAbout')}</a></li>
							</ul>
						</div>
					{/if}
				</div>
				{#if session.current.account.kind === 'admin'}
					<span class="badge">{t('accountKindAdmin')}</span>
				{/if}
			</div>
		</div>
	{/if}

	<div class="tools">
		<LanguageSwitch />
		{#if showMenu}
			<button
				type="button"
				class="menu-toggle"
				bind:this={menuToggle}
				aria-expanded={panelOpen}
				aria-controls="menu-panel"
				onclick={() => (panelOpen = !panelOpen)}
			>
				<svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true">
					<path d="M3 5h12M3 9h12M3 13h12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
				</svg>
				{t('navMenu')}
			</button>
		{/if}
		{#if session.current}
			<!-- Logout selalu terlihat di setiap halaman yang butuh login, juga di HP (ASVS 7.4.4). -->
			<button type="button" onclick={onLogout}>{t('logout')}</button>
		{/if}
	</div>
</header>

<main class="page" class:login={onLoginPage}>
	{#if onLoginPage || session.current}
		{@render children()}
	{:else if sessionError}
		<p class="error" role="alert">{sessionError}</p>
	{:else}
		<p>{t('sessionChecking')}</p>
	{/if}
</main>

<!-- Pop-up untuk setiap pesan berhasil atau gagal di halaman. -->
<Toaster />

<style>
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 16px;
		padding: 10px 28px;
		background: var(--surface);
		border-bottom: 1px solid var(--border);
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 10px;
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}

	.mark {
		display: grid;
		place-items: center;
		flex: none;
		width: 34px;
		height: 34px;
		border-radius: 9px;
		background: var(--ink);
		color: #ffffff;
		font-weight: 700;
	}

	/* Isi panel (menu dan akun) di laptop: satu baris di antara logo dan alat. */
	.panel {
		display: flex;
		flex: 1 1 auto;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 16px;
		min-width: 0;
	}

	.groups {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.group {
		position: relative;
	}

	/* Tombol kelompok dan tautan Home tampil sama: teks berlabel, tanpa bingkai. */
	.entry {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 40px;
		padding: 0 14px;
		border: 0;
		border-radius: var(--radius);
		background: transparent;
		color: var(--text-2);
		font-weight: 500;
		text-decoration: none;
	}

	.entry:hover {
		background: #f2f4f7;
	}

	.entry[data-active='true'],
	.entry[aria-expanded='true'] {
		background: var(--accent-weak);
		color: var(--accent-ink);
	}

	.popup {
		position: absolute;
		top: calc(100% + 6px);
		left: 0;
		z-index: 40;
		display: flex;
		width: max-content;
		min-width: 220px;
		padding: 8px;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: 12px;
		box-shadow: 0 12px 32px rgba(16, 24, 40, 0.12);
	}

	.popup:has(> .signed-in) {
		flex-direction: column;
	}

	.popup ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	/* Bagian berjudul berjajar sebagai kolom. */
	.section {
		width: 236px;
	}

	.section + .section {
		margin-left: 6px;
		padding-left: 6px;
		border-left: 1px solid var(--border-soft);
	}

	.section-title,
	.signed-in {
		margin: 0;
		padding: 6px 12px 4px;
		color: var(--muted);
		font-size: 13px;
		font-weight: 600;
	}

	.signed-in {
		font-weight: 400;
	}

	.popup a {
		display: block;
		padding: 8px 12px;
		border-radius: var(--radius);
		color: var(--ink);
		font-weight: 500;
		text-decoration: none;
	}

	.popup a small {
		display: block;
		color: var(--muted);
		font-size: 13px;
		font-weight: 400;
		line-height: 1.4;
	}

	.popup a:hover {
		background: var(--accent-weak);
		color: var(--accent-ink);
	}

	.popup a[aria-current='page'] {
		color: var(--accent-ink);
		font-weight: 600;
	}

	.account {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		margin-left: auto;
		font-size: 14px;
	}

	.account .button,
	.account :global(> button),
	.who {
		min-height: 36px;
		padding: 0 12px;
	}

	.name {
		max-width: 180px;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.tools {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.menu-toggle {
		display: none;
	}

	/* Halaman login: satu kartu di tengah. */
	.login {
		max-width: 440px;
		margin-top: 56px;
		padding: 32px;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
	}

	/* Laptop (1024px ke atas): dua baris yang tetap. Baris atas berisi logo,
	   akun, dan alat; baris bawah berisi menu. Tanpa aturan ini isi bilah atas
	   terlipat tidak teratur begitu teks akun lebih panjang, misalnya dalam
	   bahasa Indonesia. display: contents membuat menu dan akun ikut diatur
	   langsung oleh .top. */
	@media (min-width: 1024px) {
		.panel {
			display: contents;
		}

		.account {
			order: 2;
			flex-wrap: nowrap;
			min-width: 0;
			white-space: nowrap;
		}

		.tools {
			order: 3;
		}

		nav {
			order: 4;
			flex-basis: 100%;
		}
	}

	/* HP dan tablet (di bawah 1024px): menu dilipat ke tombol Menu, dan panelnya
	   turun sebagai baris penuh di bawah bar atas. */
	@media (max-width: 1023px) {
		.top {
			padding: 10px 20px;
		}

		.tools {
			margin-left: auto;
		}

		.menu-toggle {
			display: inline-flex;
		}

		.panel:not(.always) {
			display: none;
		}

		.panel.open {
			display: flex;
			flex-direction: column;
			align-items: stretch;
			order: 3;
			flex-basis: 100%;
			padding: 8px 0 4px;
			border-top: 1px solid var(--border);
		}

		.panel.always {
			order: 3;
			flex-basis: 100%;
		}

		.panel.open .groups {
			flex-direction: column;
		}

		.panel.open .entry {
			width: 100%;
			min-height: 48px;
			justify-content: space-between;
		}

		/* Isi kelompok tampil di dalam panel, bukan melayang. */
		.panel.open .popup {
			position: static;
			flex-direction: column;
			width: auto;
			min-width: 0;
			margin: 2px 0 6px 12px;
			border: 0;
			border-left: 2px solid var(--border);
			border-radius: 0;
			box-shadow: none;
		}

		.panel.open .popup a {
			padding: 12px;
		}

		.section {
			width: auto;
		}

		.section + .section {
			margin: 6px 0 0;
			padding: 6px 0 0;
			border-left: 0;
			border-top: 1px solid var(--border-soft);
		}

		.account {
			margin-left: 0;
			padding-top: 8px;
			border-top: 1px solid var(--border-soft);
		}
	}

	/* HP (di bawah 640px): nama aplikasi disembunyikan dari tampilan supaya bar
	   atas muat satu baris; namanya tetap dibacakan lewat aria-label tautan. */
	@media (max-width: 639px) {
		.top {
			padding: 8px 16px;
		}

		.title {
			display: none;
		}

		.login {
			margin: 24px 0 0;
			padding: 24px 20px;
		}
	}
</style>
