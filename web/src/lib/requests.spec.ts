import { describe, expect, it } from 'vitest';
import { onlyRequester, requestsOnly, stageSteps, type Stage } from './requests.ts';

// Pemohon perubahan (D-244).

const only = (...permissions: string[]) => (p: string) => permissions.includes(p);

describe('requestsOnly', () => {
	it('berlaku untuk E-3 tanpa L-4, apa pun nama perannya', () => {
		expect(requestsOnly(only('L-1', 'L-2', 'L-3', 'E-3'))).toBe(true);
		expect(requestsOnly(only('L-1', 'E-3', 'L-4'))).toBe(false);
		expect(requestsOnly(only('L-1'))).toBe(false);
	});
});

describe('onlyRequester', () => {
	it('tidak berlaku bila akun punya pekerjaan lain', () => {
		expect(onlyRequester(only('L-1', 'L-2', 'L-3', 'E-3', 'G-1'))).toBe(true);
		expect(onlyRequester(only('L-1', 'E-3', 'E-6'))).toBe(false);
		expect(onlyRequester(only('L-1', 'L-4', 'E-3'))).toBe(false);
		expect(onlyRequester(only('L-1'))).toBe(false);
	});
});

describe('stageSteps', () => {
	const steps = (stage: Stage, verified = true) =>
		stageSteps({
			stage,
			stage_at: '2026-12-03T08:00:00Z',
			created_at: '2026-12-01T08:00:00Z',
			verification: verified ? { verified_by: 'X', verified_at: '2026-12-02T08:00:00Z', note: 'OK' } : undefined
		}).map((s) => `${s.label}:${s.state}${s.at ? ':' + s.at.slice(8, 10) : ''}`);

	it('menunggu verifikasi: empat langkah berikutnya belum terjadi', () => {
		expect(steps('submitted', false)).toEqual(['changeStatus_submitted:done:01', 'stageSubmitted:now', 'stageDraft:todo', 'stageSigning:todo', 'stageReleased:todo']);
	});

	it('berjalan dari draft sampai terbit', () => {
		expect(steps('draft')).toEqual(['changeStatus_submitted:done:01', 'changeStatus_accepted:done:02', 'stageDraft:now:03', 'stageSigning:todo', 'stageReleased:todo']);
		expect(steps('signing')).toEqual(['changeStatus_submitted:done:01', 'changeStatus_accepted:done:02', 'stageDraft:done', 'stageSigning:now:03', 'stageReleased:todo']);
		expect(steps('released')).toEqual(['changeStatus_submitted:done:01', 'changeStatus_accepted:done:02', 'stageDraft:done', 'stageSigning:done', 'stageReleased:done:03']);
	});

	it('berhenti di Ditolak', () => {
		expect(steps('rejected')).toEqual(['changeStatus_submitted:done:01', 'stageRejected:stopped:02']);
	});
});
