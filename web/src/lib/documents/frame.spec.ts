// Test langkah berikutnya di kepala workbook (D-145, C1).
import { describe, expect, it } from 'vitest';
import { legacyCheckState, nextStep, openBaseline, type StepInput } from './frame.ts';

const draft: StepInput = { status: 'draft', rows: 3, hasRoute: true, canEdit: true, canPropose: true, canRecord: true };

describe('nextStep', () => {
	it('dokumen kosong: rakit dari process template', () => {
		expect(nextStep({ ...draft, rows: 0 })).toEqual({ text: 'nextCompose', open: 'compose' });
	});

	// C4 (D-211): PFD diisi lebih dulu, lalu PFMEA dan CP dirakit per langkah PFD.
	it('PFD kosong: isi langkah PFD', () => {
		expect(nextStep({ ...draft, rows: 0, setRole: 'pfd' })).toEqual({ text: 'nextFillPfd' });
	});

	it('PFMEA atau CP kosong dengan PFD kosong: isi PFD dulu', () => {
		expect(nextStep({ ...draft, rows: 0, setRole: 'follows_pfd', pfdSteps: 0, pfdHref: '/documents/view?id=p' })).toEqual({
			text: 'nextPfdFirst',
			href: '/documents/view?id=p',
			label: 'nextPfdOpen'
		});
	});

	it('PFMEA atau CP kosong dengan langkah PFD: rakit dari PFD', () => {
		expect(nextStep({ ...draft, rows: 0, setRole: 'follows_pfd', pfdSteps: 4 })).toEqual({ text: 'nextComposePfd', open: 'pfd' });
	});

	it('draft berisi: kirim untuk tanda tangan', () => {
		expect(nextStep(draft)).toEqual({ text: 'nextSign', open: 'signature' });
	});

	it('draft berisi tanpa rute approval: cetak dulu', () => {
		expect(nextStep({ ...draft, hasRoute: false })).toEqual({ text: 'nextPrint', open: 'print' });
	});

	it('menunggu tanda tangan digital: lihat siapa yang ditunggu', () => {
		expect(nextStep({ ...draft, signing: 'waiting' })).toEqual({ text: 'nextWaiting', open: 'signature' });
	});

	it('sudah ditandatangani lengkap: catat rilis', () => {
		expect(nextStep({ ...draft, signing: 'completed' })).toEqual({ text: 'nextRecord', open: 'revisions' });
	});

	// D-232, D-233: dokumen lama berisi ditandai siap oleh petugas migrasi
	// (E-10), lalu diperiksa pemegang V-4.
	const legacy: StepInput = { ...draft, migrated: true, verified: false, canMigrate: true, canVerifyLegacy: true };

	it('dokumen lama berisi yang belum ditandai: tandai Ready for check', () => {
		expect(nextStep({ ...legacy, legacy: 'draft' })).toEqual({ text: 'nextMarkReady', open: 'migration' });
	});

	it('dokumen lama yang dikembalikan: perbaiki lalu tandai lagi', () => {
		expect(nextStep({ ...legacy, legacy: 'returned' })).toEqual({ text: 'nextFixReturned', open: 'migration' });
	});

	it('dokumen lama ditandai siap: pemeriksa mencocokkan dengan hardcopy', () => {
		expect(nextStep({ ...legacy, legacy: 'ready' })).toEqual({ text: 'nextCheckLegacy', open: 'migration' });
	});

	it('penanda siap tidak memeriksa sendiri: ia menunggu', () => {
		expect(nextStep({ ...legacy, legacy: 'ready', markedByMe: true })).toEqual({ text: 'nextWaitingCheck', open: 'migration' });
	});

	it('Project Leader tanpa E-10: langkahnya hanya memeriksa, juga tanpa E-2', () => {
		const leader = { ...legacy, canMigrate: false, canEdit: false };
		expect(nextStep({ ...leader, legacy: 'ready' })).toEqual({ text: 'nextCheckLegacy', open: 'migration' });
		expect(nextStep({ ...leader, legacy: 'draft' })).toBeNull();
		expect(nextStep({ ...leader, legacy: 'returned' })).toBeNull();
	});

	// K-1, D-229: dokumen lama kosong ditolak saat diverifikasi, jadi langkahnya
	// mengisi dulu, sama seperti dokumen biasa.
	it('PFD lama kosong: isi langkah PFD dulu, bukan verifikasi', () => {
		expect(nextStep({ ...draft, rows: 0, migrated: true, verified: false, setRole: 'pfd' })).toEqual({ text: 'nextFillPfd' });
	});

	it('CP lama kosong dengan langkah PFD: rakit dari PFD dulu', () => {
		expect(nextStep({ ...draft, rows: 0, migrated: true, verified: false, setRole: 'follows_pfd', pfdSteps: 4 })).toEqual({
			text: 'nextComposePfd',
			open: 'pfd'
		});
	});

	it('dokumen lama kosong tanpa PFD di set-nya: rakit atau ketik dulu', () => {
		expect(nextStep({ ...draft, rows: 0, migrated: true, verified: false })).toEqual({ text: 'nextCompose', open: 'compose' });
	});

	it('keadaan pemeriksaan dibaca dari baseline', () => {
		expect(legacyCheckState({ ready: false, checks: [] })).toBe('draft');
		expect(legacyCheckState({ ready: true, checks: [{ kind: 'ready' }] })).toBe('ready');
		expect(legacyCheckState({ ready: false, checks: [{ kind: 'ready' }, { kind: 'returned' }] })).toBe('returned');
		// Isi berubah sesudah ditandai: tandanya tidak berlaku lagi.
		expect(legacyCheckState({ ready: false, checks: [{ kind: 'ready' }] })).toBe('draft');
	});

	it('dokumen terbit: perubahan lewat permintaan perubahan', () => {
		expect(nextStep({ ...draft, status: 'released' })).toEqual({ text: 'nextChange', href: '/changes', label: 'nextChangeOpen' });
	});

	it('akun yang hanya membaca tidak mendapat langkah', () => {
		expect(nextStep({ ...draft, canEdit: false, canPropose: false, canRecord: false })).toBeNull();
		expect(nextStep({ ...draft, status: 'released', canPropose: false })).toBeNull();
	});

	it('akun tanpa hak ubah tetap diberi tahu bila tanda tangan lengkap dan ia boleh mencatat rilis', () => {
		expect(nextStep({ ...draft, canEdit: false, signing: 'completed' })).toEqual({ text: 'nextRecord', open: 'revisions' });
	});
});

// K-2, K-3: draft dokumen lama yang belum diverifikasi terbit lewat verifikasi
// (R-MIG-06), jadi tidak ditandatangani dan tidak dicetak untuk tanda tangan.
describe('openBaseline', () => {
	it('draft dokumen lama yang belum diverifikasi', () => {
		expect(openBaseline({ status: 'draft', baseline: {} })).toBe(true);
	});

	it('baseline yang sudah diverifikasi: revisi berikutnya ditandatangani seperti biasa', () => {
		expect(openBaseline({ status: 'draft', baseline: { verified_at: '2026-12-01T00:00:00Z' } })).toBe(false);
	});

	it('dokumen tanpa baseline', () => {
		expect(openBaseline({ status: 'draft' })).toBe(false);
	});

	it('dokumen terbit', () => {
		expect(openBaseline({ status: 'released', baseline: {} })).toBe(false);
	});
});
