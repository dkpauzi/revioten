// Kartu dan daftar di Home (D-202, D-240). Aturannya di sini, terpisah dari
// halamannya, supaya bisa diuji tanpa browser.
import type { InboxTask } from '#lib/api/gen/index.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { onlyRequester } from '#lib/requests.ts';

export type HomeCard = {
	href: string;
	title: MessageKey;
	text: MessageKey;
	icon: 'plus' | 'sheet' | 'archive' | 'pen' | 'search' | 'print';
	tone: 'accent' | 'success' | 'warning' | 'muted';
	permission: string;
	migrationMode?: true; // hanya tampil selama Migration mode menyala
};

// Urutannya mengikuti pekerjaan: nomor, dokumen baru, dokumen lama, revisi,
// lalu mencari dan mencetak. Kartu mengikuti hak, bukan nama peran, karena
// isi peran bisa diubah admin (D-66).
const cards: HomeCard[] = [
	{ href: '/numbers', title: 'homeRegister', text: 'homeRegisterHint', icon: 'plus', tone: 'accent', permission: 'E-1' },
	{ href: '/documents#make', title: 'documentCreateTitle', text: 'homeMakeHint', icon: 'sheet', tone: 'accent', permission: 'E-2' },
	{ href: '/migration', title: 'navLegacy', text: 'homeLegacyHint', icon: 'archive', tone: 'warning', permission: 'E-10', migrationMode: true },
	// Dokumen terbit hanya direvisi lewat perubahan yang diterima (R-CHG-03).
	{ href: '/changes', title: 'homeRevise', text: 'homeReviseHint', icon: 'pen', tone: 'success', permission: 'E-3' },
	{ href: '/documents/released', title: 'homeFind', text: 'homeFindHint', icon: 'search', tone: 'warning', permission: 'L-1' },
	{ href: '/documents', title: 'homePrint', text: 'homePrintHint', icon: 'print', tone: 'muted', permission: 'E-5' }
];

// Kartu pemohon perubahan (D-244): mencari dokumen terbit dan mengajukan.
const requesterCards: HomeCard[] = [
	{ href: '/documents/released', title: 'homeFind', text: 'homeFindHint', icon: 'search', tone: 'warning', permission: 'L-1' },
	{ href: '/requests/new', title: 'requestNew', text: 'homeRequestHint', icon: 'pen', tone: 'success', permission: 'E-3' }
];

// homeCards memberi kartu yang boleh dipakai akun ini.
export function homeCards(has: (permission: string) => boolean, state: { migrationMode: boolean }): HomeCard[] {
	if (onlyRequester(has)) {
		return requesterCards.filter((c) => has(c.permission));
	}
	return cards.filter((c) => has(c.permission) && (!c.migrationMode || state.migrationMode));
}

// othersText menjelaskan apa yang ditunggu dari orang lain (Waiting for others).
export function othersText(task: InboxTask): string {
	const detail = task.detail ?? '';
	switch (task.kind) {
		case 'sign':
			return t('homeOtherSign', { detail });
		case 'verify':
			return t('homeOtherVerify', { detail });
		case 'confirm_review':
			return t('homeOtherConfirm', { detail });
		case 'release':
			return t('homeOtherRelease', { detail });
		case 'legacy_verify':
			return t('homeOtherLegacy', { detail });
		default:
			return detail;
	}
}
