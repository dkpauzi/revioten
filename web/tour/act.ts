// Kamera tur (rencana T, docs/rencana/import-tur-dan-logo.md): sebelum setiap
// klik, isian, centang, atau pilihan, layar digulir sampai elemen itu di
// tengah, lalu elemen diberi sorotan sebentar. Dengan begitu penonton tur
// tahu bagian mana yang sedang dikerjakan.
//
// Caranya: method Locator Playwright (click, fill, dan seterusnya) dibungkus
// sekali untuk seluruh tur, jadi langkah-langkah tur tidak perlu diubah. Bila
// elemen belum siap disorot (misalnya masih dimuat), sorotan dilewati dan
// aksinya tetap berjalan seperti biasa. Aplikasinya sendiri tidak berubah;
// sorotan hanya ditambahkan tur, seperti pita keterangan. Bila elemennya
// tertutup pita keterangan, pitanya pindah ke sisi layar yang lain.
import type { Locator, Page } from '@playwright/test';

// Method yang mendapat sorotan.
const actions = ['click', 'dblclick', 'fill', 'check', 'uncheck', 'selectOption', 'setInputFiles', 'press', 'pressSequentially'] as const;

const overlayId = 'tour-spotlight';
// Pita keterangan tur (stage.ts).
export const captionId = 'tour-caption';

// Lama sorotan sebelum aksi dan jeda sesudahnya, dalam milidetik. Diubah
// setiap bagian tur lewat setCamera, karena bagian yang hanya menyiapkan data
// berjalan tanpa sorotan.
const camera = { before: 0, after: 0 };

// show menggulir elemen ke tengah layar dan memasang sorotan di sekelilingnya.
// Cincin sorotan mengikuti posisi elemen setiap frame, jadi tetap tepat
// selama gulir halus berjalan. Dipakai sebelum setiap aksi, dan oleh say untuk
// bagian layar yang sedang dijelaskan. Sorotannya dilepas dengan hide.
export async function show(locator: Locator): Promise<void> {
	const page = locator.page();
	try {
		await locator.evaluate(
			(el, { id, captionId }) => {
				// Elemen yang lebih tinggi dari layar dilihat dari atasnya.
				const tall = el.getBoundingClientRect().height > window.innerHeight * 0.7;
				el.scrollIntoView({ block: tall ? 'start' : 'center', inline: 'nearest', behavior: 'smooth' });
				document.getElementById(id)?.remove();
				const ring = document.createElement('div');
				ring.id = id;
				ring.style.cssText =
					'position:fixed;z-index:2147483646;pointer-events:none;border:3px solid #f59e0b;border-radius:8px;' +
					'box-shadow:0 0 0 4px rgba(245,158,11,.35),0 0 18px rgba(245,158,11,.6)';
				document.body.appendChild(ring);
				const pad = 4;
				const follow = () => {
					if (!ring.isConnected) {
						return;
					}
					const r = el.getBoundingClientRect();
					ring.style.left = `${r.left - pad}px`;
					ring.style.top = `${r.top - pad}px`;
					ring.style.width = `${r.width + pad * 2}px`;
					ring.style.height = `${r.height + pad * 2}px`;
					const caption = document.getElementById(captionId);
					const covered = caption?.getBoundingClientRect();
					if (caption && covered && r.left < covered.right && r.right > covered.left) {
						// Pindah hanya bila sisi yang lain kosong, supaya pitanya tidak
						// bolak-balik di atas elemen yang tinggi.
						const hides = (top: number) => r.top < top + covered.height && r.bottom > top;
						const above = 12;
						const below = window.innerHeight - 12 - covered.height;
						const up = covered.top > window.innerHeight / 2;
						if (hides(covered.top) && !hides(up ? above : below)) {
							caption.style.top = up ? '12px' : 'auto';
							caption.style.bottom = up ? 'auto' : '12px';
						}
					}
					requestAnimationFrame(follow);
				};
				follow();
				// Tunggu sampai gulirnya berhenti. Klik saat halaman masih bergerak
				// bisa meleset: tombolnya tertekan, tetapi tidak dilepas di tempat
				// yang sama. Paling lama 4 detik, misalnya untuk elemen yang
				// memang terus bergerak.
				return new Promise<void>((done) => {
					const giveUp = performance.now() + 4000;
					let top = NaN;
					let since = performance.now();
					const settle = (now: number) => {
						const current = el.getBoundingClientRect().top;
						if (current !== top) {
							top = current;
							since = now;
						}
						if (now - since > 250 || now > giveUp) {
							done();
							return;
						}
						requestAnimationFrame(settle);
					};
					requestAnimationFrame(settle);
				});
			},
			{ id: overlayId, captionId },
			{ timeout: 3000 }
		);
	} catch {
		// Elemen belum bisa disorot: lewati, aksinya tetap dikerjakan.
	}
}

// hide melepas sorotan sesudah aksi atau penjelasan.
export async function hide(page: Page): Promise<void> {
	try {
		await page.evaluate((id) => document.getElementById(id)?.remove(), overlayId);
	} catch {
		// Halaman sedang berpindah; sorotan ikut hilang bersama halaman lama.
	}
}

// setCamera mengatur kamera untuk bagian tur berikutnya. Keduanya 0 berarti
// mati: TOUR_SPEED=fast, atau bagian yang hanya menyiapkan data.
export function setCamera(page: Page, before: number, after: number): void {
	camera.before = before;
	camera.after = after;
	installSpotlight(page);
}

// installSpotlight membungkus method Locator satu kali untuk seluruh tur.
function installSpotlight(page: Page): void {
	const proto = Object.getPrototypeOf(page.locator('body')) as Record<string, unknown> & { __tourSpotlight?: boolean };
	if (proto.__tourSpotlight) {
		return;
	}
	proto.__tourSpotlight = true;
	for (const name of actions) {
		const original = proto[name] as (...args: unknown[]) => Promise<unknown>;
		proto[name] = async function (this: Locator, ...args: unknown[]) {
			if (camera.before <= 0) {
				return original.apply(this, args);
			}
			await show(this);
			await this.page().waitForTimeout(camera.before);
			try {
				return await original.apply(this, args);
			} finally {
				await hide(this.page());
				await this.page().waitForTimeout(camera.after);
			}
		};
	}
}
