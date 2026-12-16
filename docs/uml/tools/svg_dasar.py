"""Alat bersama untuk menggambar diagram UML sebagai SVG, tanpa PlantUML atau Mermaid.

Dipakai oleh gambar_u3.py (use case) dan gambar_u7.py (sequence). Isinya:
- lebar teks dari tabel lebar huruf Inter (lebar_huruf.py), jadi tidak butuh paket tambahan;
- kelas Svg untuk menulis garis, kotak, elips, teks, dan kepala panah;
- fungsi titik potong garis dengan elips atau kotak, supaya garis berhenti di tepi bentuk;
- ke_png(), yang merender SVG menjadi PNG lewat Chromium (svg_ke_png.mjs).

Semua ukuran dalam piksel SVG. Koordinat y bertambah ke bawah.
"""

import math
import os
import shutil
import subprocess

from lebar_huruf import ITALIC, REGULAR, SEMIBOLD

# Huruf: Inter bila terpasang, lalu Segoe UI (Windows) dan Arial. Lebar dihitung
# dengan Inter, yang sedikit lebih lebar dari Segoe UI dan Arial, jadi teks tetap muat.
FONT = "Inter, 'Segoe UI', Arial, sans-serif"
MONO = "'JetBrains Mono', Consolas, 'Courier New', monospace"

# Warna dasar (mengikuti U3-gaya.iuml supaya sama dengan gambar lama).
TINTA = "#1F2328"      # teks utama
TINTA_LEMBUT = "#57606A"  # teks keterangan
GARIS = "#444444"      # garis hubungan
BIRU = "#1F4E79"       # tepi aktor, use case MVP, batas sistem
BIRU_MUDA = "#DCE8F5"  # isi aktor
CATATAN_ISI = "#FAFAF3"
CATATAN_TEPI = "#8A8A80"

_TABEL = {"regular": REGULAR, "semibold": SEMIBOLD, "italic": ITALIC}


def lebar(teks, ukuran, gaya="regular"):
    """Lebar teks dalam piksel. Gaya: regular, semibold, italic, atau mono."""
    if gaya == "mono":
        return len(teks) * 0.6 * ukuran
    tabel = _TABEL[gaya]
    satuan = sum(tabel.get(ord(c), 620) for c in teks)
    return satuan / 1000 * ukuran * 1.03


def esc(teks):
    """Meloloskan karakter khusus XML."""
    return teks.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace('"', "&quot;")


def f(n):
    """Angka ringkas untuk atribut SVG."""
    return f"{n:.1f}".rstrip("0").rstrip(".")


class Baris:
    """Satu baris teks beserta gayanya. Dipakai untuk blok teks beberapa baris."""

    def __init__(self, teks, ukuran=12, gaya="regular", warna=TINTA):
        self.teks = teks
        self.ukuran = ukuran
        self.gaya = gaya
        self.warna = warna

    @property
    def lebar(self):
        return lebar(self.teks, self.ukuran, self.gaya)

    @property
    def tinggi(self):
        return round(self.ukuran * 1.32, 1)


def ukuran_blok(baris):
    """Lebar dan tinggi blok teks (daftar Baris)."""
    if not baris:
        return 0, 0
    return max(b.lebar for b in baris), sum(b.tinggi for b in baris)


class Svg:
    """Penampung elemen SVG. Elemen ditulis berurutan, jadi yang belakangan tampil di atas."""

    def __init__(self):
        self.isi = []

    def tambah(self, teks):
        self.isi.append(teks)

    @staticmethod
    def _gaya_garis(warna, tebal, putus):
        s = f'stroke="{warna}" stroke-width="{f(tebal)}"'
        if putus:
            s += f' stroke-dasharray="{putus}"'
        return s

    def garis(self, x1, y1, x2, y2, warna=GARIS, tebal=1.2, putus=None):
        self.tambah(f'<line x1="{f(x1)}" y1="{f(y1)}" x2="{f(x2)}" y2="{f(y2)}" {self._gaya_garis(warna, tebal, putus)}/>')

    def jalur(self, d, warna=GARIS, tebal=1.2, putus=None, isi="none"):
        self.tambah(f'<path d="{d}" fill="{isi}" {self._gaya_garis(warna, tebal, putus)}/>')

    def kotak(self, x, y, w, h, isi="#FFFFFF", warna=GARIS, tebal=1.2, rx=0, putus=None):
        self.tambah(
            f'<rect x="{f(x)}" y="{f(y)}" width="{f(w)}" height="{f(h)}" rx="{f(rx)}" '
            f'fill="{isi}" {self._gaya_garis(warna, tebal, putus)}/>'
        )

    def elips(self, cx, cy, rx, ry, isi="#FFFFFF", warna=BIRU, tebal=1.4, putus=None):
        self.tambah(
            f'<ellipse cx="{f(cx)}" cy="{f(cy)}" rx="{f(rx)}" ry="{f(ry)}" '
            f'fill="{isi}" {self._gaya_garis(warna, tebal, putus)}/>'
        )

    def lingkaran(self, cx, cy, r, isi="#FFFFFF", warna=BIRU, tebal=1.4, putus=None):
        self.tambah(f'<circle cx="{f(cx)}" cy="{f(cy)}" r="{f(r)}" fill="{isi}" {self._gaya_garis(warna, tebal, putus)}/>')

    def poligon(self, titik, isi="#FFFFFF", warna=GARIS, tebal=1.2):
        p = " ".join(f"{f(x)},{f(y)}" for x, y in titik)
        self.tambah(f'<polygon points="{p}" fill="{isi}" {self._gaya_garis(warna, tebal, None)}/>')

    def teks(self, x, y, isi, ukuran=12, gaya="regular", warna=TINTA, rata="start"):
        """Menulis satu baris teks. y adalah garis dasar (baseline)."""
        if gaya == "mono":
            atribut = f'font-family="{MONO}"'
        else:
            atribut = f'font-family="{FONT}"'
            if gaya == "semibold":
                atribut += ' font-weight="600"'
            elif gaya == "italic":
                atribut += ' font-style="italic"'
        self.tambah(
            f'<text x="{f(x)}" y="{f(y)}" font-size="{f(ukuran)}" {atribut} fill="{warna}" '
            f'text-anchor="{rata}">{esc(isi)}</text>'
        )

    def blok(self, x, y, baris, rata="middle"):
        """Menulis blok teks mulai dari tepi atas y. x adalah tengah (middle) atau kiri (start)."""
        for b in baris:
            y += b.tinggi
            self.teks(x, y - b.tinggi * 0.27, b.teks, b.ukuran, b.gaya, b.warna, rata)
        return y

    def tulis(self, berkas, lebar_kanvas, tinggi_kanvas, judul):
        kepala = (
            f'<svg xmlns="http://www.w3.org/2000/svg" width="{math.ceil(lebar_kanvas)}" '
            f'height="{math.ceil(tinggi_kanvas)}" viewBox="0 0 {math.ceil(lebar_kanvas)} {math.ceil(tinggi_kanvas)}">\n'
            f"<title>{esc(judul)}</title>\n"
            f'<rect x="0" y="0" width="100%" height="100%" fill="#FFFFFF"/>\n'
        )
        with open(berkas, "w", encoding="utf-8", newline="\n") as out:
            out.write(kepala + "\n".join(self.isi) + "\n</svg>\n")


# ---------------------------------------------------------------- kepala panah


def _arah(x1, y1, x2, y2):
    d = math.hypot(x2 - x1, y2 - y1) or 1
    return (x2 - x1) / d, (y2 - y1) / d


def panah_terbuka(svg, x1, y1, x2, y2, warna=GARIS, panjang=10, lebar_panah=5, tebal=1.2):
    """Kepala panah terbuka (bentuk V) di ujung (x2, y2)."""
    ux, uy = _arah(x1, y1, x2, y2)
    bx, by = x2 - ux * panjang, y2 - uy * panjang
    px, py = -uy * lebar_panah, ux * lebar_panah
    svg.jalur(f"M{f(bx + px)},{f(by + py)} L{f(x2)},{f(y2)} L{f(bx - px)},{f(by - py)}", warna, tebal)


def panah_isi(svg, x1, y1, x2, y2, warna=GARIS, panjang=10, lebar_panah=4.5):
    """Kepala panah segitiga terisi di ujung (x2, y2), untuk pesan sinkron."""
    ux, uy = _arah(x1, y1, x2, y2)
    bx, by = x2 - ux * panjang, y2 - uy * panjang
    px, py = -uy * lebar_panah, ux * lebar_panah
    svg.poligon([(x2, y2), (bx + px, by + py), (bx - px, by - py)], isi=warna, warna=warna, tebal=1)


def segitiga_kosong(svg, x1, y1, x2, y2, warna=GARIS, panjang=14, lebar_panah=8):
    """Segitiga kosong di ujung (x2, y2), untuk generalisasi. Mengembalikan titik alasnya."""
    ux, uy = _arah(x1, y1, x2, y2)
    bx, by = x2 - ux * panjang, y2 - uy * panjang
    px, py = -uy * lebar_panah, ux * lebar_panah
    svg.poligon([(x2, y2), (bx + px, by + py), (bx - px, by - py)], isi="#FFFFFF", warna=warna, tebal=1.2)
    return bx, by


# ---------------------------------------------------------------- titik potong


def potong_elips(cx, cy, a, b, tx, ty):
    """Titik di tepi elips (pusat cx, cy; sumbu a, b) pada garis menuju (tx, ty)."""
    dx, dy = tx - cx, ty - cy
    if dx == 0 and dy == 0:
        return cx, cy
    t = 1 / math.sqrt((dx / a) ** 2 + (dy / b) ** 2)
    return cx + dx * t, cy + dy * t


def potong_elips_dari(cx, cy, a, b, px, py, qx, qy):
    """Titik pertama di tepi elips pada garis dari (px, py) menuju (qx, qy).

    Dipakai supaya garis aktor mengenai sisi elips yang menghadap aktor, bukan
    menuju pusatnya (garis ke pusat bisa menembus elips lain di kolom yang sama).
    """
    dx, dy = qx - px, qy - py
    ox, oy = px - cx, py - cy
    A = (dx / a) ** 2 + (dy / b) ** 2
    B = 2 * (ox * dx / a**2 + oy * dy / b**2)
    C = (ox / a) ** 2 + (oy / b) ** 2 - 1
    D = B * B - 4 * A * C
    if A == 0 or D < 0:
        return potong_elips(cx, cy, a, b, px, py)
    t = (-B - math.sqrt(D)) / (2 * A)
    return px + dx * t, py + dy * t


def potong_kotak(cx, cy, hw, hh, tx, ty):
    """Titik di tepi kotak (pusat cx, cy; setengah lebar hw, setengah tinggi hh) menuju (tx, ty)."""
    dx, dy = tx - cx, ty - cy
    if dx == 0 and dy == 0:
        return cx, cy
    tx_ = hw / abs(dx) if dx else math.inf
    ty_ = hh / abs(dy) if dy else math.inf
    t = min(tx_, ty_)
    return cx + dx * t, cy + dy * t


# ---------------------------------------------------------------- PNG


def ke_png(berkas_svg):
    """Merender setiap SVG menjadi PNG (skala 2) lewat Chromium dari Playwright.

    Butuh Node dan Playwright. Di komputer pemilik: npm --prefix web ci, lalu
    npm --prefix web exec -- playwright install chromium (sekali). Di container
    cloud, isi PLAYWRIGHT_CHROMIUM_EXECUTABLE=/opt/pw-browsers/chromium bila perlu.
    """
    node = shutil.which("node")
    if node is None:
        print("Node tidak ditemukan; PNG tidak dibuat (SVG sudah ditulis).")
        return
    skrip = os.path.join(os.path.dirname(os.path.abspath(__file__)), "svg_ke_png.mjs")
    subprocess.run([node, skrip, *berkas_svg], check=True)
    perkecil_png([b[:-4] + ".png" for b in berkas_svg])


def perkecil_png(berkas_png):
    """Memperkecil PNG menjadi 128 warna (sekitar seperempat ukurannya), bila Pillow terpasang.

    Diagram hanya memakai sedikit warna, jadi hasilnya tetap tajam. Tanpa Pillow,
    PNG dibiarkan apa adanya.
    """
    try:
        from PIL import Image
    except ImportError:
        print("Pillow tidak terpasang; PNG tidak diperkecil.")
        return
    for b in berkas_png:
        with Image.open(b) as im:
            kecil = im.convert("RGB").quantize(colors=128, method=Image.Quantize.MEDIANCUT)
        kecil.save(b, optimize=True)
