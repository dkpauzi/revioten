import type { MessageKey } from './i18n/index.ts';
import { onlyRequester } from './requests.ts';

// Menu atas berkelompok (D-127, bagian dari UX-05). Isinya hanya halaman yang
// sudah dibangun; menu fitur yang belum ada (misalnya Yokoten) tidak dipasang.
//
// Menyembunyikan menu bukan pengaman: server tetap memeriksa setiap operasi
// (M1.2). Menu hanya tidak menawarkan halaman yang pasti ditolak.

export type MenuItem = {
	href: string;
	label: MessageKey;
	// also: halaman lain yang termasuk entri ini walau alamatnya berbeda.
	also?: string;
};

export type MenuGroup = {
	id: 'home' | 'documents' | 'requests' | 'templates' | 'master' | 'admin';
	label: MessageKey;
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

const groups: { id: MenuGroup['id']; label: MessageKey; entries: Entry[] }[] = [
	{ id: 'home', label: 'navHome', entries: [{ href: '/', label: 'navHome' }] },
	{
		id: 'documents',
		label: 'navGroupDocuments',
		entries: [
			// Dokumen draft (M4.1): butuh L-4, jadi viewer dan admin tidak melihatnya.
			{ href: '/documents', label: 'navDocuments', permission: 'L-4' },
			{ href: '/changes', label: 'navChanges', permission: 'L-4' },
			{ href: '/yokoten', label: 'navYokoten', permission: 'L-4' },
			// Tanda tangan digital (D-198): yang menunggu saya, yang saya kirim.
			{ href: '/signatures', label: 'navSignatures', permission: 'L-4' },
			// Dasbor ukuran (M7.7): semua akun (L-2).
			{ href: '/dashboard', label: 'navDashboard' },
			// Dokumen terbit untuk semua akun (L-1, D-195).
			{ href: '/documents/released', label: 'navReleasedDocuments', permission: 'L-1' },
			// Review berkala 3 tahun (L-2, D-196).
			{ href: '/periodic-reviews', label: 'navPeriodicReviews' },
			// Laporan kinerja PPAP Engineer (L-5, D-197).
			{ href: '/performance', label: 'navPerformance', permission: 'L-5' },
			{ href: '/numbers', label: 'navNumbers' },
			// Menu migrasi dokumen lama (D-215): petugas migrasi (E-10), hanya
			// selama Migration mode menyala (K-10).
			{ href: '/migration', label: 'navLegacy', permission: 'E-10', migrationMode: true },
			// Impor nomor lama hanya untuk document control (E-8, M2.5).
			{ href: '/numbers/import', label: 'numberImportLink', permission: 'E-8' }
		]
	},
	{
		id: 'templates',
		label: 'navGroupTemplates',
		entries: [
			{ href: '/format-templates', label: 'navFormatTemplates' },
			{ href: '/process-templates', label: 'navProcessTemplates' },
			// Import isi process template dari Excel (I3): hanya pemegang E-6.
			{ href: '/process-templates/import', label: 'navContentImport', permission: 'E-6' },
			// Form set (langkah D, D-133): semua akun melihat; PPAP Engineer menyusun (E-11, D-209), penyetuju form menerbitkan (V-3).
			{ href: '/form-sets', label: 'navFormSets' },
			{ href: '/processes', label: 'navProcesses' },
			// Import proses dari Excel (I2): hanya pemegang E-6.
			{ href: '/processes/import', label: 'navProcessImport', permission: 'E-6' },
			{ href: '/referenced-documents', label: 'navReferencedDocuments' },
			{ href: '/print-layouts', label: 'navPrintLayouts' }
		]
	},
	{
		id: 'master',
		label: 'navGroupMaster',
		entries: [
			{ href: '/customers', label: 'navCustomers' },
			{ href: '/models', label: 'navModels' },
			// Import customer dan model dari Excel (I5): pengurus master data.
			{ href: '/customers/import', label: 'navMasterImport', permission: 'E-11' },
			{ href: '/document-types', label: 'navDocumentTypes' },
			{ href: '/change-types', label: 'navChangeTypes' },
			{ href: '/positions', label: 'navPositions' },
			{ href: '/approval-routes', label: 'navApprovalRoutes' },
			// Pengaturan dokumen (D-209): tanggal di slot, QR, nomor form submission.
			{ href: '/document-settings', label: 'navDocumentSettings' }
		]
	},
	{
		id: 'admin',
		label: 'navGroupAdmin',
		entries: [
			// Kesehatan web (D-205): tanda tangan tertahan, error, laporan masalah.
			{ href: '/admin/health', label: 'navAdminHealth', permission: 'A-3' },
			{ href: '/admin/accounts', label: 'navAccounts', permission: 'A-1' },
			// Import akun dari Excel (I1, D-224).
			{ href: '/admin/accounts/import', label: 'navAccountImport', permission: 'A-1' },
			// Isi peran diatur admin (M8.1, D-66).
			{ href: '/admin/roles', label: 'navRoles', permission: 'A-1' },
			// Aplikasi lain yang memakai API integrasi (Tahap 9).
			{ href: '/admin/service-accounts', label: 'navServiceAccounts', permission: 'A-1' },
			// Audit log hanya lewat akun admin (A-4, D-75).
			{ href: '/admin/audit', label: 'navAuditLog', permission: 'A-4' },
			// Pengaman sistem untuk pemegang A-3 (UC-07): mode migrasi dan aturan penyetujuan form.
			{ href: '/admin/settings', label: 'navSettings', permission: 'A-3' },
			// Email notifikasi (D-194).
			{ href: '/admin/notifications', label: 'navNotifications', permission: 'A-3' }
		]
	}
];

// Menu ringkas pemohon perubahan (D-244): tiga tautan langsung. Halaman lain
// (master data, register) masih bisa dibuka lewat alamatnya, karena hak dasar
// L-2 berlaku untuk semua akun.
const requesterMenu: MenuGroup[] = [
	{ id: 'home', label: 'navHome', href: '/', items: [{ href: '/', label: 'navHome' }] },
	{ id: 'documents', label: 'navReleasedDocuments', href: '/documents/released', items: [{ href: '/documents/released', label: 'navReleasedDocuments' }] },
	{ id: 'requests', label: 'requestsTitle', href: '/requests', items: [{ href: '/requests', label: 'requestsTitle', also: '/changes' }] }
];

// buildMenu menyusun menu untuk akun yang login. has adalah pemeriksa hak,
// biasanya can() dari session.svelte.ts, dan state keadaan sistem. Kelompok
// yang isinya habis tersaring tidak ikut ditampilkan.
export function buildMenu(has: (permission: string) => boolean, state: MenuState = {}): MenuGroup[] {
	if (onlyRequester(has)) {
		return requesterMenu;
	}
	return groups
		.map((group) => ({
			id: group.id,
			label: group.label,
			href: group.id === 'home' ? '/' : undefined,
			items: group.entries
				.filter((entry) => !entry.permission || has(entry.permission))
				.filter((entry) => !entry.migrationMode || state.migrationMode === true)
				.map(({ href, label }) => ({ href, label }))
		}))
		.filter((group) => group.items.length > 0);
}

// activeGroup mengembalikan id kelompok yang memuat halaman di pathname, atau
// null bila halaman itu tidak ada di menu. Alamat yang paling panjang dan cocok
// yang menang, supaya /numbers/import tidak tertukar dengan halaman lain.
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
