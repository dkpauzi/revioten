// Tipe global aplikasi SvelteKit. Lihat dokumentasi SvelteKit 3, bagian Types (app.d.ts).
declare global {
	namespace App {
		// interface Error {}
		// interface Locals {}
		// interface PageData {}
		interface PageState {
			// Pesan hasil aksi yang dibawa ke halaman berikutnya, misalnya sesudah
			// Enter one set membuka PFD-nya (Tahap D2). Hilang bila halaman dimuat ulang.
			notice?: string;
		}
		// interface Platform {}
	}
}

export {};
