<script lang="ts" module>
	// Ikon kecil untuk tombol (D-246). Setiap ikon digambar di kotak 20 x 20
	// dengan garis berwarna teks tombolnya, tanpa pustaka ikon. Ikon hanya
	// hiasan: nama tombol tetap berasal dari teksnya.
	const paths = {
		add: 'M10 4v12M4 10h12',
		paste: 'M7 4H5v13h10V4h-2M7 3h6v3H7zM8 10h4M8 13h4',
		order: 'M8 5h9M8 10h9M8 15h9M3 5h1M3 10h1M3 15h1',
		fill: 'M4 3h8l4 4v10H4zM12 3v4h4M7 11h6M7 14h4',
		flow: 'M6 2h8v5H6zM10 7v3M10 10l4 3.5-4 3.5-4-3.5z',
		compose: 'M3 3h6v6H3zM11 3h6v6h-6zM3 11h6v6H3zM14 11v6M11 14h6',
		copy: 'M7 7h10v10H7zM13 7V3H3v10h4',
		compare: 'M3 4h6v12H3zM11 4h6v12h-6M5 8h2M5 11h2M13 8h2M13 11h2',
		template: 'M3 3h14v4H3zM3 10h6v7H3zM12 10h5v7h-5z',
		diagram: 'M7 2h6v4H7zM10 6v3M4 14v-2.500h12V14M10 9v2.500M2 14h5v4H2zM13 14h5v4h-5z',
		preview: 'M2 10s3-5 8-5 8 5 8 5-3 5-8 5-8-5-8-5zM10 7.800a2.200 2.200 0 1 0 0 4.400a2.200 2.200 0 1 0 0-4.400z',
		history: 'M10 3a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM10 6v4l3 2',
		print: 'M6 7V3h8v4M6 14H3V7h14v7h-3M6 12h8v5H6z',
		sign: 'M4 16l1-4 8-8 3 3-8 8zM11 17h6',
		send: 'M17 3L3 9l5 2 2 6zM8 11l9-8',
		archive: 'M3 4h14v4H3zM4.500 8v9h11V8M8 11h4',
		sheet: 'M3 3h14v14H3zM3 7.500h14M3 12h14M8 3v14',
		link: 'M8.500 11.500l3-3M7 9l-2.500 2.500a3 3 0 0 0 4 4L11 13M9 7l2.500-2.500a3 3 0 0 1 4 4L13 11',
		download: 'M10 3v9M6 8.500l4 4 4-4M4 17h12',
		upload: 'M10 13V4M6 7.500l4-4 4 4M4 17h12',
		help: 'M10 2.500a7.500 7.500 0 1 0 0 15a7.500 7.500 0 1 0 0-15zM8 8a2 2 0 1 1 2.600 1.900c-.5.2-.6.6-.6 1.100M10 13.600v.1',
		flag: 'M5 18V3M5 4h10l-2 3.500L15 11H5',
		user: 'M10 4a3 3 0 1 0 0 6a3 3 0 1 0 0-6zM4 17c0-3 2.700-5 6-5s6 2 6 5',
		chevron: 'M5 8l5 5 5-5'
	};

	export type IconName = keyof typeof paths;
</script>

<script lang="ts">
	let { name, size = 18 }: { name: IconName; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
	<path d={paths[name]} />
</svg>

<style>
	svg {
		flex: none;
	}
</style>
