<script lang="ts">
	// Baris tombol di bawah tabel (D-243): menambah satu baris, dan di PFD kotak
	// jumlah baris. Letaknya di bawah supaya penyusun tidak perlu menggulir ke
	// toolbar setiap kali butuh baris baru.
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';

	let {
		count,
		countable,
		onadd,
		oncount
	}: {
		// count adalah jumlah baris yang sedang tampil.
		count: number;
		// countable: kotak jumlah baris ditampilkan (hanya PFD).
		countable: boolean;
		// onadd menambah satu baris; selesai sesudah tabelnya digambar.
		onadd: () => Promise<void>;
		// oncount menjadikan tabel berisi tepat sebanyak itu; null bila bukan angka.
		oncount: (wanted: number | null) => Promise<void>;
	} = $props();

	let bar: HTMLDivElement;
	// wanted mengikuti jumlah baris, dan bisa diketik.
	let wanted = $derived<number | null>(count);

	// holdPlace menjaga elemen itu tetap di tempatnya di layar selama work
	// mengubah tinggi tabel, dengan menggulir halaman sebesar pergeserannya.
	async function holdPlace(element: Element, work: () => Promise<void>) {
		const before = element.getBoundingClientRect().top;
		await work();
		await tick();
		window.scrollBy({ top: element.getBoundingClientRect().top - before, behavior: 'instant' });
	}

	// Tombolnya tetap di bawah kursor, jadi bisa ditekan berkali-kali.
	const add = () => holdPlace(bar, onadd);

	async function apply(event: Event) {
		event.preventDefault();
		// Bertambah: tabel tetap di tempatnya, jadi baris kosong pertama terlihat.
		// Berkurang: baris tombol ini yang tetap terlihat.
		const table = bar.closest('section') ?? bar;
		await holdPlace((wanted ?? 0) > count ? table : bar, () => oncount(wanted));
		// Bila ditolak, kotaknya kembali ke jumlah yang sebenarnya.
		wanted = count;
	}
</script>

<div class="row-count" bind:this={bar} data-testid="row-count">
	<button type="button" onclick={add}>{t('documentRowAdd')}</button>
	{#if countable}
		<form onsubmit={apply} novalidate>
			<label for="row-count">{t('documentRowCount')}</label>
			<input id="row-count" type="number" min="0" max="1000" step="1" inputmode="numeric" bind:value={wanted} />
			<!-- type="button": tampil setara dengan Add row. Enter di kotaknya tetap mengirim formulir. -->
			<button type="button" onclick={apply}>{t('documentRowCountApply')}</button>
		</form>
	{/if}
</div>

<style>
	.row-count {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 12px 24px;
		margin-top: 12px;
	}

	form {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 0;
	}

	label {
		margin: 0;
	}

	input {
		width: 6rem;
	}
</style>
