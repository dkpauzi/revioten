// svg_ke_png.mjs merender berkas SVG menjadi PNG dengan Chromium dari Playwright.
// Dipanggil oleh svg_dasar.ke_png(); bisa juga langsung:
//   node docs/uml/tools/svg_ke_png.mjs docs/uml/gambar/U3-A-akses-pengaturan.svg
// PNG ditulis di sebelah SVG-nya, dengan skala 2 supaya tajam saat diperbesar.
// Playwright diambil dari paket global bila ada, kalau tidak dari web/node_modules
// (@playwright/test, terpasang lewat npm --prefix web ci).

import fs from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const folder = path.dirname(fileURLToPath(import.meta.url));

function muatChromium() {
	try {
		return createRequire(import.meta.url)('playwright').chromium;
	} catch {
		const webRequire = createRequire(path.resolve(folder, '../../../web/package.json'));
		return webRequire('@playwright/test').chromium;
	}
}

const chromium = muatChromium();
const exe = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE;
const browser = await chromium.launch(exe ? { executablePath: exe } : {});
// SVG_SKALA mengubah skala PNG (bawaan 2), misalnya 1 untuk pemeriksaan cepat.
const page = await browser.newPage({ deviceScaleFactor: Number(process.env.SVG_SKALA || 2) });

for (const berkas of process.argv.slice(2)) {
	const svg = fs.readFileSync(berkas, 'utf8');
	const cocok = svg.match(/<svg[^>]* width="(\d+)" height="(\d+)"/);
	if (!cocok) {
		throw new Error(`ukuran SVG tidak terbaca: ${berkas}`);
	}
	const width = Number(cocok[1]);
	const height = Number(cocok[2]);
	await page.setViewportSize({ width, height });
	await page.goto(pathToFileURL(path.resolve(berkas)).href);
	await page.screenshot({ path: berkas.replace(/\.svg$/, '.png'), clip: { x: 0, y: 0, width, height } });
	console.log('PNG:', berkas.replace(/\.svg$/, '.png'));
}

await browser.close();
