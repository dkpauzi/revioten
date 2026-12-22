// Kerangka workbook dokumen (D-145, C1): laci panel dan satu langkah
// berikutnya di kepala halaman. Logikanya di sini, terpisah dari halaman,
// supaya bisa dites dengan Vitest.
import type { MessageKey } from '#lib/i18n/index.ts';

// DrawerId adalah panel yang dibuka dari toolbar di laci samping.
export type DrawerId =
	| 'compose'
	| 'pfd'
	| 'copy'
	| 'compare'
	| 'templates'
	| 'order'
	| 'paste'
	| 'revisions'
	| 'print'
	| 'signature'
	| 'submission'
	| 'migration'
	| 'excel'
	| 'link';

// drawerTitle adalah judul laci, sama dengan judul panelnya, supaya tombol
// toolbar, laci, dan isi panel memakai nama yang sama.
export const drawerTitle: Record<DrawerId, MessageKey> = {
	compose: 'composeOpen',
	pfd: 'pfdComposeOpen',
	copy: 'copyOpen',
	compare: 'compareOpen',
	templates: 'templateLinksTitle',
	order: 'orderOpen',
	paste: 'pasteOpen',
	revisions: 'revisions',
	print: 'printTitle',
	signature: 'sigTitle',
	submission: 'subTitle',
	migration: 'migrationTitle',
	excel: 'excelCompareTitle',
	link: 'linkTitle'
};

// StepInput adalah keadaan dokumen dan hak akun yang menentukan langkah berikutnya.
export type StepInput = {
	status: 'draft' | 'released';
	rows: number;
	hasRoute: boolean;
	signing?: 'waiting' | 'completed';
	// migrated dan verified: dokumen lama (Tahap 7) dan apakah sudah dicocokkan dengan hardcopy.
	migrated?: boolean;
	verified?: boolean;
	canEdit: boolean; // E-2 pada draft yang tidak terkunci
	canPropose: boolean; // E-3
	canRecord: boolean; // E-7
	// setRole: peran dokumen di set (C4, D-211). pfd diisi langsung;
	// follows_pfd (PFMEA dan CP satu set dengan PFD) dirakit per langkah PFD.
	// Tanpa isian: dokumen tanpa PFD di set-nya, dirakit dari process template.
	setRole?: 'pfd' | 'follows_pfd';
	pfdSteps?: number; // jumlah langkah PFD; undefined selama belum dibaca
	pfdHref?: string; // alamat PFD satu set
};

// Step adalah satu langkah berikutnya: kalimatnya, dan laci yang dibuka atau
// alamat tujuannya beserta nama tautannya.
export type Step = { text: MessageKey; open?: DrawerId; href?: string; label?: MessageKey };

// nextStep memilih satu langkah berikutnya ("satu aksi utama", D-145).
// Urutannya mengikuti alur dokumen: isi, cocokkan (dokumen lama), tanda
// tangan, catat rilis. Akun yang tidak bisa melakukan langkah itu tidak
// mendapat langkah.
export function nextStep(d: StepInput): Step | null {
	if (d.status === 'released') {
		return d.canPropose ? { text: 'nextChange', href: '/changes', label: 'nextChangeOpen' } : null;
	}
	if (d.signing === 'completed') {
		return d.canRecord ? { text: 'nextRecord', open: 'revisions' } : null;
	}
	if (d.signing === 'waiting') {
		return d.canEdit || d.canRecord ? { text: 'nextWaiting', open: 'signature' } : null;
	}
	if (!d.canEdit) {
		return null;
	}
	// Dokumen kosong diisi dulu, juga dokumen lama: verifikasi dokumen lama
	// tanpa baris ditolak server (D-229, K-1).
	if (d.rows === 0) {
		if (d.setRole === 'pfd') {
			return { text: 'nextFillPfd' };
		}
		if (d.setRole === 'follows_pfd') {
			if (d.pfdSteps === 0) {
				return d.pfdHref ? { text: 'nextPfdFirst', href: d.pfdHref, label: 'nextPfdOpen' } : { text: 'nextPfdFirst' };
			}
			return { text: 'nextComposePfd', open: 'pfd' };
		}
		return { text: 'nextCompose', open: 'compose' };
	}
	// Dokumen lama berisi dicocokkan dengan hardcopy oleh orang selain
	// penyusunnya (D-177), bukan ditandatangani lagi.
	if (d.migrated && !d.verified) {
		return { text: 'nextVerify', open: 'migration' };
	}
	return d.hasRoute ? { text: 'nextSign', open: 'signature' } : { text: 'nextPrint', open: 'print' };
}

// openBaseline: draft dokumen lama yang belum dicocokkan dengan hardcopy.
// Draft ini terbit lewat verifikasi (R-MIG-06), jadi tidak dikirim untuk tanda
// tangan dan tidak dicetak untuk tanda tangan (K-2, K-3). Sesudah verifikasi,
// revisi berikutnya ditandatangani seperti dokumen biasa.
export function openBaseline(d: { status: string; baseline?: { verified_at?: string } }): boolean {
	return d.status === 'draft' && d.baseline !== undefined && d.baseline.verified_at === undefined;
}
