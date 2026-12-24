// Pemohon perubahan (D-244): akun yang hanya melihat dokumen terbit,
// mengajukan permintaan perubahan, dan melacak permintaannya sendiri.
import type { Change } from '#lib/api/gen/index.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

// requestsOnly: akun ini boleh mengajukan (E-3) tetapi tidak membaca draft
// (L-4). Mengikuti hak, bukan nama peran, karena isi peran bisa diubah admin
// (D-66). Server memakai aturan yang sama (readScope di internal/change).
export function requestsOnly(has: (permission: string) => boolean): boolean {
	return has('E-3') && !has('L-4');
}

// otherWork adalah semua hak selain hak dasar (L-1 sampai L-3), E-3, dan
// catatan genba (G-1).
const otherWork = ['L-4', 'L-5', 'E-1', 'E-2', 'E-4', 'E-5', 'E-6', 'E-7', 'E-8', 'E-9', 'E-10', 'E-11', 'V-1', 'V-2', 'V-3', 'V-4', 'S-1', 'A-1', 'A-3', 'A-4'];

// onlyRequester: akun ini tidak punya pekerjaan lain, jadi mendapat menu dan
// Home yang ringkas. Akun yang juga memegang peran lain tetap mendapat menu
// lengkapnya, supaya tidak ada pekerjaan yang hilang dari layar.
export function onlyRequester(has: (permission: string) => boolean): boolean {
	return has('E-3') && !otherWork.some(has);
}

export type Stage = Change['stage'];

// stageLabel adalah nama tahap di label status.
export const stageLabel: Record<Stage, MessageKey> = {
	submitted: 'stageSubmitted',
	rejected: 'stageRejected',
	draft: 'stageDraft',
	signing: 'stageSigning',
	released: 'stageReleased'
};

export type StageStep = {
	label: MessageKey;
	state: 'done' | 'now' | 'todo' | 'stopped';
	at?: string; // waktu langkah itu, bila diketahui
};

// stageSteps menyusun garis waktu satu permintaan. Tahap dihitung server;
// di sini hanya disusun menjadi langkah. Waktu tanda tangan hanya diketahui
// selama permintaan berada di tahap itu, karena setiap dokumen punya waktunya
// sendiri.
export function stageSteps(change: Pick<Change, 'stage' | 'stage_at' | 'created_at' | 'verification'>): StageStep[] {
	const submitted: StageStep = { label: 'changeStatus_submitted', state: 'done', at: change.created_at };
	const verified = change.verification?.verified_at;
	if (change.stage === 'rejected') {
		return [submitted, { label: 'stageRejected', state: 'stopped', at: verified }];
	}
	const work: { stage: Stage; label: MessageKey }[] = [
		{ stage: 'draft', label: 'stageDraft' },
		{ stage: 'signing', label: 'stageSigning' },
		{ stage: 'released', label: 'stageReleased' }
	];
	const waiting = change.stage === 'submitted';
	const reached = work.findIndex((w) => w.stage === change.stage);
	return [
		submitted,
		{ label: waiting ? 'stageSubmitted' : 'changeStatus_accepted', state: waiting ? 'now' : 'done', at: verified },
		...work.map((w, i): StageStep => {
			const state = i > reached ? 'todo' : i < reached || w.stage === 'released' ? 'done' : 'now';
			return { label: w.label, state, at: i === reached ? change.stage_at : undefined };
		})
	];
}
