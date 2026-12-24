import type { MessageKey } from './i18n/index.ts';
import { onlyRequester } from './requests.ts';

// Menu atas berkelompok (D-127, disusun ulang di D-246: kelompok mengikuti
// pekerjaan). Isinya hanya halaman yang sudah dibangun. Halaman import tidak
// ada di menu; halaman itu dibuka lewat tombol di halaman asalnya, misalnya
// Processes, lalu Import processes from Excel.
//
// Menyembunyikan menu bukan pengaman: server tetap memeriksa setiap operasi
// (M1.2). Menu hanya tidak menawarkan halaman yang pasti ditolak.

export type MenuItem = {
	href: string;
	label: MessageKey;
	// hint: satu baris keterangan di bawah nama halaman.
	hint?: MessageKey;
	// also: halaman lain yang termasuk entri ini walau alamatnya berbeda.
	also?: string;
};

// MenuSection adalah bagian berjudul di dalam satu kelompok yang panjang.
export type MenuSection = { label?: MessageKey; items: MenuItem[] };

export type MenuGroup = {
	id: 'home' | 'documents' | 'changes' | 'reports' | 'requests' | 'templates' | 'master' | 'admin';
	label: MessageKey;
	sections: MenuSection[];
	// items: isi semua bagian, berurutan.
	items: MenuItem[];
	// Kelompok yang hanya satu halaman tampil sebagai tautan langsung ke alamat ini.
	href?: string;
};

// Satu entri menu sebelum disaring menurut hak. Tanpa permission berarti
// boleh dilihat semua akun yang login (hak dasar Lihat). migrationMode berarti
// entri hanya tampil selama admin menyalakan Migration mode (K-10).
type Entry = MenuItem & { permission?: string; migrationMode?: true };

// MenuState adalah keadaan sistem yang ikut menentukan isi menu, dibaca dari
// GET /api/v1/system-settings. Selama belum terbaca, semuanya dianggap mati.
export type MenuState = { migrationMode?: boolean };

const groups: { id: MenuGroup['id']; label: MessageKey; sections: { label?: MessageKey; entries: Entry[] }[] }[] = [
	{ id: 'home', label: 'navHome', sections: [{ entries: [{ href: '/', label: 'navHome' }] }] },
	// Menyusun dan membaca dokumen.
	{
		id: 'documents',
		label: 'navGroupDocuments',
		sections: [
			{
				entries: [
					{ href: '/numbers', label: 'navNumbers', hint: 'navNumbersHint' },
					// Dokumen draft (M4.1): butuh L-4, jadi viewer dan admin tidak melihatnya.
					{ href: '/documents', label: 'navDocuments', hint: 'navDocumentsHint', permission: 'L-4' },
					// Dokumen terbit untuk semua akun (L-1, D-195).
					{ href: '/documents/released', label: 'navReleasedDocuments', hint: 'navReleasedDocumentsHint', permission: 'L-1' },
					// Menu migrasi dokumen lama (D-215): petugas migrasi (E-10), hanya
					// selama Migration mode menyala (K-10).
					{ href: '/migration', label: 'navLegacy', hint: 'navLegacyHint', permission: 'E-10', migrationMode: true }
				]
			}
		]
	},
	// Merevisi dokumen: dari permintaan sampai tanda tangan.
	{
		id: 'changes',
		label: 'navGroupChanges',
		sections: [
			{
				entries: [
					{ href: '/changes', label: 'navChanges', hint: 'navChangesHint', permission: 'L-4', also: '/requests' },
					{ href: '/yokoten', label: 'navYokoten', hint: 'navYokotenHint', permission: 'L-4' },
					// Tanda tangan digital (D-198): yang menunggu saya, yang saya kirim.
					{ href: '/signatures', label: 'navSignatures', hint: 'navSignaturesHint', permission: 'L-4' },
					// Review berkala 3 tahun (L-2, D-196).
					{ href: '/periodic-reviews', label: 'navPeriodicReviews', hint: 'navPeriodicReviewsHint' }
				]
			}
		]
	},
	// Angka dan ukuran.
	{
		id: 'reports',
		label: 'navGroupReports',
		sections: [
			{
				entries: [
					// Dasbor ukuran (M7.7): semua akun (L-2).
					{ href: '/dashboard', label: 'navDashboard', hint: 'navDashboardHint' },
					// Laporan kinerja PPAP Engineer (L-5, D-197).
					{ href: '/performance', label: 'navPerformance', hint: 'navPerformanceHint', permission: 'L-5' }
				]
			}
		]
	},
	{
		id: 'templates',
		label: 'navGroupTemplates',
		sections: [
			{
				label: 'navSectionForms',
				entries: [
					{ href: '/format-templates', label: 'navFormatTemplates', hint: 'navFormatTemplatesHint' },
					// Form set (langkah D, D-133): semua akun melihat; PPAP Engineer menyusun (E-11, D-209), penyetuju form menerbitkan (V-3).
					{ href: '/form-sets', label: 'navFormSets', hint: 'navFormSetsHint' },
					{ href: '/print-layouts', label: 'navPrintLayouts', hint: 'navPrintLayoutsHint' }
				]
			},
			{
				label: 'navSectionProcesses',
				entries: [
					{ href: '/processes', label: 'navProcesses', hint: 'navProcessesHint' },
					{ href: '/process-templates', label: 'navProcessTemplates', hint: 'navProcessTemplatesHint' },
					{ href: '/referenced-documents', label: 'navReferencedDocuments', hint: 'navReferencedDocumentsHint' }
				]
			}
		]
	},
	{
		id: 'master',
		label: 'navGroupMaster',
		sections: [
			{
				label: 'navSectionCustomers',
				entries: [
					{ href: '/customers', label: 'navCustomers', hint: 'navCustomersHint' },
					{ href: '/models', label: 'navModels', hint: 'navModelsHint' }
				]
			},
			{
				label: 'navSectionRules',
				entries: [
					{ href: '/document-types', label: 'navDocumentTypes', hint: 'navDocumentTypesHint' },
					{ href: '/change-types', label: 'navChangeTypes', hint: 'navChangeTypesHint' },
					// Pengaturan dokumen (D-209): tanggal di slot, QR, nomor form submission.
					{ href: '/document-settings', label: 'navDocumentSettings', hint: 'navDocumentSettingsHint' }
				]
			},
			{
				label: 'navSectionApproval',
				entries: [
					{ href: '/positions', label: 'navPositions', hint: 'navPositionsHint' },
					{ href: '/approval-routes', label: 'navApprovalRoutes', hint: 'navApprovalRoutesHint' }
				]
			}
		]
	},
	{
		id: 'admin',
		label: 'navGroupAdmin',
		sections: [
			{
				label: 'navSectionPeople',
				entries: [
					{ href: '/admin/accounts', label: 'navAccounts', hint: 'navAccountsHint', permission: 'A-1' },
					// Isi peran diatur admin (M8.1, D-66).
					{ href: '/admin/roles', label: 'navRoles', hint: 'navRolesHint', permission: 'A-1' },
					// Aplikasi lain yang memakai API integrasi (Tahap 9).
					{ href: '/admin/service-accounts', label: 'navServiceAccounts', hint: 'navServiceAccountsHint', permission: 'A-1' }
				]
			},
			{
				label: 'navSectionSystem',
				entries: [
					// Kesehatan web (D-205): tanda tangan tertahan, error, laporan masalah.
					{ href: '/admin/health', label: 'navAdminHealth', hint: 'navAdminHealthHint', permission: 'A-3' },
					// Email notifikasi (D-194).
					{ href: '/admin/notifications', label: 'navNotifications', hint: 'navNotificationsHint', permission: 'A-3' },
					// Audit log hanya lewat akun admin (A-4, D-75).
					{ href: '/admin/audit', label: 'navAuditLog', hint: 'navAuditLogHint', permission: 'A-4' },
					// Pengaman sistem untuk pemegang A-3 (UC-07): mode migrasi dan aturan penyetujuan form.
					{ href: '/admin/settings', label: 'navSettings', hint: 'navSettingsHint', permission: 'A-3' }
				]
			}
		]
	}
];

// Menu ringkas pemohon perubahan (D-244): tiga tautan langsung. Halaman lain
// (master data, register) masih bisa dibuka lewat alamatnya, karena hak dasar
// L-2 berlaku untuk semua akun.
const requesterMenu: MenuGroup[] = [
	direct('home', { href: '/', label: 'navHome' }),
	direct('documents', { href: '/documents/released', label: 'navReleasedDocuments' }),
	direct('requests', { href: '/requests', label: 'requestsTitle', also: '/changes' })
];

// direct membuat kelompok yang isinya satu halaman: tampil sebagai tautan
// langsung dengan nama halamannya, supaya tidak perlu dua kali klik.
function direct(id: MenuGroup['id'], item: MenuItem): MenuGroup {
	return { id, label: item.label, href: item.href, items: [item], sections: [{ items: [item] }] };
}

// buildMenu menyusun menu untuk akun yang login. has adalah pemeriksa hak,
// biasanya can() dari session.svelte.ts, dan state keadaan sistem. Kelompok
// yang isinya habis tersaring tidak ikut ditampilkan.
export function buildMenu(has: (permission: string) => boolean, state: MenuState = {}): MenuGroup[] {
	if (onlyRequester(has)) {
		return requesterMenu;
	}
	const allowed = (entry: Entry) => (!entry.permission || has(entry.permission)) && (!entry.migrationMode || state.migrationMode === true);
	const menu: MenuGroup[] = [];
	for (const group of groups) {
		const sections = group.sections
			.map((section) => ({
				label: section.label,
				items: section.entries.filter(allowed).map(({ href, label, hint, also }) => ({ href, label, hint, also }))
			}))
			.filter((section) => section.items.length > 0);
		const items = sections.flatMap((section) => section.items);
		if (items.length === 1) {
			menu.push(direct(group.id, items[0]));
		} else if (items.length > 1) {
			menu.push({ id: group.id, label: group.label, sections, items });
		}
	}
	return menu;
}

// menuGroupOf mengembalikan nama kelompok yang memuat satu halaman, atau null
// bila halaman itu tidak ada di menu. Dipakai test E2E dan tur (openFromMenu).
export function menuGroupOf(label: MessageKey): MessageKey | null {
	return groups.find((group) => group.sections.some((section) => section.entries.some((entry) => entry.label === label)))?.label ?? null;
}

// activeGroup mengembalikan id kelompok yang memuat halaman di pathname, atau
// null bila halaman itu tidak ada di menu. Alamat yang paling panjang dan cocok
// yang menang, supaya /documents/released tidak tertukar dengan /documents.
export function activeGroup(menu: MenuGroup[], pathname: string): MenuGroup['id'] | null {
	let best: { id: MenuGroup['id']; length: number } | null = null;
	for (const group of menu) {
		for (const item of group.items) {
			const within = (href: string) => pathname === href || pathname.startsWith(href + '/');
			const matches = item.href === '/' ? pathname === '/' : within(item.href) || (item.also !== undefined && within(item.also));
			if (matches && (!best || item.href.length > best.length)) {
				best = { id: group.id, length: item.href.length };
			}
		}
	}
	return best?.id ?? null;
}
