// Daftar "Opened recently" di Home (D-202). Sejak D-240 (K-9) disimpan per
// akun di server, bukan di browser, jadi sama di komputer mana pun dan tidak
// tercampur bila satu browser dipakai dua orang.
import { rememberDocument } from '#lib/api/client.ts';
import type { RecentDocumentView } from '#lib/api/gen/index.ts';

// rememberRecent mencatat dokumen yang baru dibuka. Daftarnya hanya
// kemudahan, jadi halaman tidak menunggu jawabannya dan kegagalannya tidak
// ditampilkan.
export function rememberRecent(id: string, view: RecentDocumentView): void {
	void rememberDocument(id, { view });
}

// forgetBrowserRecent menghapus daftar lama di browser (sebelum D-240), supaya
// nomor dokumen tidak tertinggal di komputer yang dipakai bersama.
export function forgetBrowserRecent(): void {
	try {
		localStorage.removeItem('revioten.recent');
	} catch {
		// Penyimpanan ditolak browser: tidak ada yang perlu dihapus.
	}
}
