import { describe, expect, it } from 'vitest';
import { activeGroup, buildMenu, menuGroupOf } from './menu.ts';

// has membuat pemeriksa hak dari daftar kode hak, seperti can() di session.svelte.ts.
function has(...permissions: string[]): (permission: string) => boolean {
	return (permission) => permissions.includes(permission);
}

// hrefs meringkas menu menjadi id kelompok beserta alamat isinya, supaya mudah dibandingkan.
function hrefs(permissions: string[]): Record<string, string[]> {
	return Object.fromEntries(
		buildMenu(has(...permissions)).map((group) => [group.id, group.items.map((item) => item.href)])
	);
}

describe('buildMenu', () => {
	// D-246, susunan A: kelompok mengikuti pekerjaan. Tanpa L-4, kelompok
	// Changes dan Reports masing-masing tinggal satu halaman.
	it('menyusun kelompok menu D-246 untuk akun tanpa hak draft', () => {
		expect(hrefs(['L-1', 'E-1'])).toEqual({
			home: ['/'],
			documents: ['/numbers', '/documents/released'],
			changes: ['/periodic-reviews'],
			reports: ['/dashboard'],
			templates: ['/format-templates', '/form-sets', '/print-layouts', '/processes', '/process-templates', '/referenced-documents'],
			master: [
				'/customers',
				'/models',
				'/document-types',
				'/change-types',
				'/document-settings',
				'/positions',
				'/approval-routes'
			]
		});
	});

	it('menampilkan dokumen draft dan perubahan hanya untuk pemegang L-4 (M4.1)', () => {
		const menu = hrefs(['L-1', 'L-4']);
		expect(menu.documents).toEqual(['/numbers', '/documents', '/documents/released']);
		expect(menu.changes).toEqual(['/changes', '/yokoten', '/signatures', '/periodic-reviews']);
	});

	// Halaman import dibuka lewat tombol di halaman asalnya, bukan lewat menu.
	it('tidak memuat halaman import, juga untuk akun yang boleh mengimpor', () => {
		const all = Object.values(hrefs(['L-1', 'L-4', 'E-6', 'E-8', 'E-11', 'A-1', 'A-3', 'A-4'])).flat();
		expect(all.filter((href) => href.includes('import'))).toEqual([]);
	});

	it('menampilkan laporan kinerja hanya untuk pemegang L-5 (D-197)', () => {
		expect(hrefs(['L-1', 'L-5']).reports).toEqual(['/dashboard', '/performance']);
		expect(hrefs(['L-1', 'L-4']).reports).toEqual(['/dashboard']);
	});

	// Kelompok yang isinya satu halaman menjadi tautan langsung bernama halamannya.
	it('menjadikan kelompok berisi satu halaman tautan langsung', () => {
		const viewer = buildMenu(has('L-1'));
		expect(viewer.map((group) => [group.id, group.label, group.href])).toEqual([
			['home', 'navHome', '/'],
			['documents', 'navGroupDocuments', undefined],
			['changes', 'navPeriodicReviews', '/periodic-reviews'],
			['reports', 'navDashboard', '/dashboard'],
			['templates', 'navGroupTemplates', undefined],
			['master', 'navGroupMaster', undefined]
		]);
	});

	it('membagi kelompok yang panjang menjadi bagian berjudul', () => {
		const menu = buildMenu(has('L-1', 'A-1', 'A-3', 'A-4'));
		const sections = (id: string) => menu.find((group) => group.id === id)?.sections.map((section) => [section.label, section.items.length]);
		expect(sections('templates')).toEqual([['navSectionForms', 3], ['navSectionProcesses', 3]]);
		expect(sections('master')).toEqual([['navSectionCustomers', 2], ['navSectionRules', 3], ['navSectionApproval', 2]]);
		expect(sections('admin')).toEqual([['navSectionPeople', 3], ['navSectionSystem', 4]]);
		expect(sections('documents')).toEqual([[undefined, 2]]);
	});

	it('memberi setiap halaman keterangan pendek', () => {
		for (const group of buildMenu(has('L-1', 'L-4', 'L-5', 'E-10', 'A-1', 'A-3', 'A-4'), { migrationMode: true })) {
			for (const item of group.items.filter((item) => item.href !== '/')) {
				expect(item.hint, item.href).toBeTruthy();
			}
		}
	});

	it('menampilkan kelompok Admin sesuai hak admin yang dipegang', () => {
		expect(hrefs(['A-1', 'A-3', 'A-4']).admin).toEqual([
			'/admin/accounts',
			'/admin/roles',
			'/admin/service-accounts',
			'/admin/health',
			'/admin/notifications',
			'/admin/audit',
			'/admin/settings'
		]);
		expect(hrefs(['A-4']).admin).toEqual(['/admin/audit']);
	});

	// K-10: Legacy documents hanya ditawarkan selama admin menyalakan Migration
	// mode, karena tanpa mode itu dokumen lama tidak bisa dimasukkan (R-MIG-06).
	it('menampilkan Legacy documents hanya untuk E-10 saat Migration mode menyala', () => {
		expect(hrefs(['L-1', 'E-10']).documents).not.toContain('/migration');
		const on = buildMenu(has('L-1', 'E-10'), { migrationMode: true });
		expect(on.find((group) => group.id === 'documents')?.items.map((item) => item.href)).toContain('/migration');
		const without = buildMenu(has('L-1'), { migrationMode: true });
		expect(without.find((group) => group.id === 'documents')?.items.map((item) => item.href)).not.toContain('/migration');
	});

	// D-244: pemohon perubahan mendapat tiga tautan langsung.
	it('memberi menu ringkas untuk pemohon perubahan', () => {
		const menu = buildMenu(has('L-1', 'L-2', 'L-3', 'E-3'), { migrationMode: true });
		expect(menu.map((group) => group.href)).toEqual(['/', '/documents/released', '/requests']);
		expect(activeGroup(menu, '/changes/view')).toBe('requests');
		expect(activeGroup(menu, '/requests/new')).toBe('requests');
		expect(activeGroup(menu, '/documents/released/view')).toBe('documents');
		// Akun dengan pekerjaan lain tetap mendapat menu lengkap.
		expect(hrefs(['L-1', 'L-4', 'E-3']).changes).toContain('/changes');
	});

	// Kelompok tanpa isi tidak ditampilkan, supaya layar tidak menawarkan menu kosong.
	it('tidak menampilkan kelompok Admin tanpa hak admin', () => {
		expect(buildMenu(has('L-1')).some((group) => group.id === 'admin')).toBe(false);
	});
});

describe('activeGroup', () => {
	const menu = buildMenu(has('L-1', 'L-4', 'L-5', 'A-1', 'A-3', 'A-4'));

	it('menandai kelompok yang memuat halaman aktif', () => {
		expect(activeGroup(menu, '/')).toBe('home');
		expect(activeGroup(menu, '/customers')).toBe('master');
		expect(activeGroup(menu, '/documents/view')).toBe('documents');
		expect(activeGroup(menu, '/signatures/sign')).toBe('changes');
		expect(activeGroup(menu, '/performance')).toBe('reports');
		expect(activeGroup(menu, '/admin/audit')).toBe('admin');
	});

	// Halaman import tidak ada di menu, tetapi kelompok halaman asalnya tetap ditandai.
	it('menandai kelompok halaman asal untuk halaman import', () => {
		expect(activeGroup(menu, '/numbers/import')).toBe('documents');
		expect(activeGroup(menu, '/customers/import')).toBe('master');
		expect(activeGroup(menu, '/process-templates/import')).toBe('templates');
		expect(activeGroup(menu, '/admin/accounts/import')).toBe('admin');
	});

	it('memilih alamat menu yang paling cocok', () => {
		expect(activeGroup(menu, '/numbers')).toBe('documents');
		expect(activeGroup(menu, '/processes')).toBe('templates');
		expect(activeGroup(menu, '/process-templates')).toBe('templates');
	});

	it('tidak menandai apa pun untuk halaman di luar menu', () => {
		expect(activeGroup(menu, '/about')).toBeNull();
		expect(activeGroup(menu, '/account/password')).toBeNull();
	});
});

// menuGroupOf dipakai test E2E dan tur untuk membuka halaman lewat menu tanpa
// menulis nama kelompoknya, supaya susunan menu hanya ditulis di menu.ts.
describe('menuGroupOf', () => {
	it('menemukan kelompok satu halaman', () => {
		expect(menuGroupOf('navNumbers')).toBe('navGroupDocuments');
		expect(menuGroupOf('navSignatures')).toBe('navGroupChanges');
		expect(menuGroupOf('navDashboard')).toBe('navGroupReports');
		expect(menuGroupOf('accountImportTitle')).toBeNull();
	});
});
