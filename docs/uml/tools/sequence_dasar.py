"""Mesin sequence diagram U7: peserta, langkah, tata letak, dan gambar SVG.

Dipakai oleh gambar_u7.py (enam diagram alur utama) dan u7_a.py sampai u7_f.py
(satu diagram per use case yang dikerjakan peran PPAP Engineer). Tanpa PlantUML
atau Mermaid; hanya pustaka standar Python dan svg_dasar.py.

Notasi (UML 2.5.1):
- panah penuh dengan kepala terisi: pesan sinkron (memanggil lalu menunggu);
- panah putus-putus dengan kepala terbuka: balasan;
- kotak tipis di garis hidup: sedang bekerja (activation);
- fragmen alt (pilihan), opt (bila), loop (berulang), critical (satu transaksi
  database: semua berhasil atau semua batal).
"""

import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from svg_dasar import (  # noqa: E402
    BIRU,
    BIRU_MUDA,
    CATATAN_ISI,
    CATATAN_TEPI,
    GARIS,
    TINTA,
    TINTA_LEMBUT,
    Baris,
    Svg,
    ke_png,
    panah_isi,
    panah_terbuka,
    ukuran_blok,
)

VERSI = "draft 0.28, 17 Desember 2026"
FOLDER = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "gambar"))
M = 28
UKURAN = 11.5  # ukuran huruf pesan
FRAGMEN_TEPI = "#6E7781"
FRAGMEN_ISI = {"critical": "#F3F8FD", "alt": "#FFFFFF", "opt": "#FFFFFF", "loop": "#FFFFFF"}

# ---------------------------------------------------------------- data langkah


class Peserta:
    """Satu garis hidup (lifeline). manusia=True digambar sebagai aktor."""

    def __init__(self, kunci, nama, sub=None, manusia=False):
        self.kunci = kunci
        self.nama = nama
        self.sub = sub
        self.manusia = manusia
        self.x = 0

    def teks(self):
        isi = [Baris(t, 12.5, "semibold", TINTA) for t in self.nama.split("\n")]
        if self.sub:
            isi += [Baris(t, 10.5, "regular", TINTA_LEMBUT) for t in self.sub.split("\n")]
        return isi

    def lebar(self):
        w, _ = ukuran_blok(self.teks())
        return w + (6 if self.manusia else 22)

    def tinggi(self):
        _, h = ukuran_blok(self.teks())
        return h + (54 if self.manusia else 16)


def pesan(dari, ke, teks, mulai=False):
    """Pesan sinkron. mulai=True: penerima mulai bekerja (activation)."""
    return ("pesan", dari, ke, teks, "sinkron", mulai, False)


def balas(dari, ke, teks, selesai=True):
    """Balasan. selesai=True: pengirim balasan berhenti bekerja."""
    return ("pesan", dari, ke, teks, "balasan", False, selesai)


def sendiri(siapa, teks):
    """Pesan ke diri sendiri (langkah di dalam satu peserta)."""
    return ("sendiri", siapa, teks)


def mulai(op, penjaga, dari, sampai):
    """Membuka fragmen: op = alt, opt, loop, atau critical."""
    return ("mulai", op, penjaga, dari, sampai)


def lain(penjaga):
    """Operand berikutnya di fragmen alt."""
    return ("lain", penjaga)


def akhir():
    return ("akhir",)


def catatan(teks, dari, sampai=None):
    """Catatan di atas satu peserta atau melintang dari peserta dari sampai peserta sampai."""
    return ("catatan", teks, dari, sampai or dari)


def baris_pesan(nomor, teks):
    """Teks pesan menjadi daftar Baris. Baris yang diawali ` ditulis dengan huruf mono."""
    hasil = []
    for i, t in enumerate(teks.split("\n")):
        if t.startswith("`"):
            hasil.append(Baris(t[1:], UKURAN - 0.5, "mono", "#0B3D66"))
        else:
            hasil.append(Baris(t, UKURAN, "regular", TINTA))
    return hasil


def lebar_pesan(nomor, teks):
    baris = baris_pesan(nomor, teks)
    w_nomor = Baris(f"{nomor}", UKURAN, "semibold").lebar + 6
    return max(b.lebar for b in baris) + w_nomor, sum(b.tinggi for b in baris)


def lebar_catatan(teks):
    baris = [Baris(t, 11, "regular", TINTA) for t in teks.split("\n")]
    w, h = ukuran_blok(baris)
    return w + 22, h + 14, baris


# ---------------------------------------------------------------- tata letak


def atur_jarak(peserta, langkah):
    """Menghitung jarak antar garis hidup supaya semua teks muat."""
    n = len(peserta)
    idx = {p.kunci: i for i, p in enumerate(peserta)}
    jarak = [max(peserta[i].lebar() / 2 + peserta[i + 1].lebar() / 2 + 30, 150) for i in range(n - 1)]
    kanan = peserta[-1].lebar() / 2 + 20  # ruang di kanan peserta terakhir
    kiri = peserta[0].lebar() / 2 + 20
    syarat = []  # (i, j, lebar): jumlah jarak[i:j] minimal lebar
    nomor = 0
    for l in langkah:
        if l[0] == "pesan":
            nomor += 1
            w, _ = lebar_pesan(nomor, l[3])
            i, j = sorted((idx[l[1]], idx[l[2]]))
            syarat.append((i, j, w + 34))
        elif l[0] == "sendiri":
            nomor += 1
            w, _ = lebar_pesan(nomor, l[2])
            i = idx[l[1]]
            syarat.append((i, i + 1, w + 62))
        elif l[0] == "catatan":
            w, _, _ = lebar_catatan(l[1])
            i, j = sorted((idx[l[2]], idx[l[3]]))
            if i == j:
                syarat.append((i - 1, i, w / 2 + 14))
                syarat.append((i, i + 1, w / 2 + 14))
            else:
                syarat.append((i, j, w - 30))
        elif l[0] in ("mulai", "lain"):
            teks = l[2] if l[0] == "mulai" else l[1]
            w = Baris(f"[{teks}]", 11, "italic").lebar + 70
            if l[0] == "mulai":
                i, j = sorted((idx[l[3]], idx[l[4]]))
                if i == j:
                    syarat.append((i, i + 1, w - 30))
                else:
                    syarat.append((i, j, w - 40))
    # Penuhi syarat dari rentang terpendek; kekurangan dibagi rata ke jarak dalam rentang.
    for _ in range(3):
        for i, j, w in sorted(syarat, key=lambda s: s[1] - s[0]):
            if i < 0:
                kiri = max(kiri, w)
                continue
            if j > n - 1:
                kanan = max(kanan, w)
                continue
            ada = sum(jarak[i:j])
            if ada < w and j > i:
                tambah = (w - ada) / (j - i)
                for k in range(i, j):
                    jarak[k] += tambah
    return jarak, kiri, kanan


class Fragmen:
    def __init__(self, op, penjaga, xmin, xmax, y):
        self.op = op
        self.penjaga = [(penjaga, y)]
        self.xmin, self.xmax = xmin, xmax
        self.atas = y
        self.bawah = y
        self.pemisah = []  # y garis putus-putus antar operand

    def lebarkan(self, x1, x2):
        self.xmin = min(self.xmin, x1)
        self.xmax = max(self.xmax, x2)


def gambar_sequence(nama, judul_teks, sub, peserta, langkah, sumber):
    idx = {p.kunci: i for i, p in enumerate(peserta)}
    jarak, kiri, kanan = atur_jarak(peserta, langkah)
    x = M + kiri + 14
    for i, p in enumerate(peserta):
        p.x = x
        if i < len(jarak):
            x += jarak[i]

    latar, isi, depan = Svg(), Svg(), Svg()  # lapisan: fragmen, garis, teks di atas
    y = M
    depan.teks(M, y + 20, judul_teks, 19, "semibold", TINTA)
    depan.teks(M, y + 40, sub, 12, "regular", TINTA_LEMBUT)
    y += 68

    # Kepala peserta.
    tinggi_kepala = max(p.tinggi() for p in peserta)
    for p in peserta:
        if p.manusia:
            hx, hy = p.x, y + 4
            depan.lingkaran(hx, hy + 8, 7.5, isi=BIRU_MUDA, warna=BIRU, tebal=1.5)
            depan.garis(hx, hy + 15.5, hx, hy + 33, BIRU, 1.5)
            depan.garis(hx - 13, hy + 22, hx + 13, hy + 22, BIRU, 1.5)
            depan.garis(hx, hy + 33, hx - 10, hy + 47, BIRU, 1.5)
            depan.garis(hx, hy + 33, hx + 10, hy + 47, BIRU, 1.5)
            depan.blok(hx, hy + 50, p.teks())
        else:
            w, h = p.lebar(), p.tinggi()
            top = y + tinggi_kepala - h
            depan.kotak(p.x - w / 2, top, w, h, isi=BIRU_MUDA, warna=BIRU, tebal=1.4, rx=3)
            depan.blok(p.x, top + 8, p.teks())
    y_garis_hidup = y + tinggi_kepala + 4
    y = y_garis_hidup + 22

    aktif = {p.kunci: [] for p in peserta}  # tumpukan y awal activation
    kotak_aktif = []
    terbuka = []  # fragmen yang sedang terbuka
    selesai_fragmen = []
    xmin_semua, xmax_semua = peserta[0].x - peserta[0].lebar() / 2, peserta[-1].x + peserta[-1].lebar() / 2

    def catat_lebar(x1, x2):
        nonlocal xmin_semua, xmax_semua
        xmin_semua, xmax_semua = min(xmin_semua, x1), max(xmax_semua, x2)
        for fr in terbuka:
            fr.lebarkan(x1 - 12, x2 + 12)

    def tepi(kunci, arah):
        """x ujung panah di garis hidup kunci; arah +1 bila panah datang dari kanan."""
        d = len(aktif[kunci])
        if d == 0:
            return peserta[idx[kunci]].x
        return peserta[idx[kunci]].x + arah * (5 + 5 * (d - 1))

    nomor = 0
    for l in langkah:
        jenis = l[0]
        if jenis == "pesan":
            _, a, b, teks, gaya, mulai_b, selesai_a = l
            nomor += 1
            baris = baris_pesan(nomor, teks)
            _, th = ukuran_blok(baris)
            xa, xb = peserta[idx[a]].x, peserta[idx[b]].x
            arah = 1 if xb > xa else -1
            x1 = tepi(a, arah)
            if mulai_b:
                aktif[b].append(y + th + 2)
            x2 = tepi(b, -arah)
            kiri_teks = min(x1, x2) + 12
            w_nomor = Baris(f"{nomor}", UKURAN, "semibold").lebar + 6
            depan.teks(kiri_teks, y + baris[0].tinggi * 0.73, f"{nomor}", UKURAN, "semibold", BIRU)
            depan.blok(kiri_teks + w_nomor, y, baris, rata="start")
            ya = y + th + 4
            if gaya == "balasan":
                isi.garis(x1, ya, x2, ya, GARIS, 1.1, "6 4")
                panah_terbuka(isi, x1, ya, x2, ya)
            else:
                isi.garis(x1, ya, x2, ya, GARIS, 1.2)
                panah_isi(isi, x1, ya, x2, ya)
            catat_lebar(min(x1, x2), max(x2, x1, kiri_teks + w_nomor + max(b_.lebar for b_ in baris)))
            if selesai_a and aktif[a]:
                awal = aktif[a].pop()
                kotak_aktif.append((a, len(aktif[a]), awal, ya))
            y = ya + 14
        elif jenis == "sendiri":
            _, a, teks = l
            nomor += 1
            baris = baris_pesan(nomor, teks)
            _, th = ukuran_blok(baris)
            x0 = tepi(a, 1)
            yt = y + 6
            yb = yt + max(16, th - 2)
            isi.jalur(f"M{x0:.1f},{yt:.1f} H{x0 + 26:.1f} V{yb:.1f} H{x0 + 1:.1f}", GARIS, 1.2)
            panah_isi(isi, x0 + 26, yb, x0 + 1, yb)
            w_nomor = Baris(f"{nomor}", UKURAN, "semibold").lebar + 6
            depan.teks(x0 + 34, y + baris[0].tinggi * 0.73, f"{nomor}", UKURAN, "semibold", BIRU)
            depan.blok(x0 + 34 + w_nomor, y, baris, rata="start")
            catat_lebar(x0, x0 + 34 + w_nomor + max(b_.lebar for b_ in baris))
            y = max(yb, y + th) + 14
        elif jenis == "mulai":
            _, op, penjaga, a, b = l
            i, j = sorted((idx[a], idx[b]))
            y += 4
            fr = Fragmen(op, penjaga, peserta[i].x - 24, peserta[j].x + 24, y)
            w_judul = Baris(op, 11, "semibold").lebar + Baris(f"[{penjaga}]", 11, "italic").lebar + 46
            fr.lebarkan(fr.xmin, fr.xmin + w_judul)
            for luar in terbuka:
                luar.lebarkan(fr.xmin - 12, fr.xmax + 12)
            terbuka.append(fr)
            y += 30
        elif jenis == "lain":
            fr = terbuka[-1]
            y += 2
            fr.pemisah.append(y)
            fr.penjaga.append((l[1], y))
            y += 26
        elif jenis == "akhir":
            fr = terbuka.pop()
            y += 2
            fr.bawah = y
            for luar in terbuka:
                luar.lebarkan(fr.xmin - 12, fr.xmax + 12)
            selesai_fragmen.append(fr)
            y += 12
        elif jenis == "catatan":
            _, teks, a, b = l
            w, h, baris = lebar_catatan(teks)
            xa, xb = sorted((peserta[idx[a]].x, peserta[idx[b]].x))
            w = max(w, xb - xa + 40)
            cx = (xa + xb) / 2
            x0, y0 = cx - w / 2, y + 2
            lipat = 9
            depan.jalur(
                f"M{x0:.1f},{y0:.1f} H{x0 + w - lipat:.1f} L{x0 + w:.1f},{y0 + lipat:.1f} V{y0 + h:.1f} H{x0:.1f} Z",
                CATATAN_TEPI,
                1.1,
                isi=CATATAN_ISI,
            )
            depan.jalur(f"M{x0 + w - lipat:.1f},{y0:.1f} V{y0 + lipat:.1f} H{x0 + w:.1f}", CATATAN_TEPI, 1.1)
            depan.blok(x0 + 11, y0 + 7, baris, rata="start")
            catat_lebar(x0, x0 + w)
            y = y0 + h + 14
    y_akhir = y + 6

    # Fragmen digambar di lapisan belakang, yang terluar lebih dulu.
    for fr in sorted(selesai_fragmen, key=lambda f: (f.atas, -(f.xmax - f.xmin))):
        latar.kotak(fr.xmin, fr.atas, fr.xmax - fr.xmin, fr.bawah - fr.atas, isi=FRAGMEN_ISI.get(fr.op, "#FFFFFF"), warna=FRAGMEN_TEPI, tebal=1.1)
    for fr in selesai_fragmen:
        w_op = Baris(fr.op, 11, "semibold").lebar + 14
        x0, y0 = fr.xmin, fr.atas
        depan.jalur(
            f"M{x0:.1f},{y0:.1f} H{x0 + w_op + 6:.1f} V{y0 + 12:.1f} L{x0 + w_op:.1f},{y0 + 18:.1f} H{x0:.1f} Z",
            FRAGMEN_TEPI,
            1.1,
            isi="#EAEEF2",
        )
        depan.teks(x0 + 6, y0 + 13, fr.op, 11, "semibold", TINTA)
        latar_penjaga = FRAGMEN_ISI.get(fr.op, "#FFFFFF")
        for k, (teks, yp) in enumerate(fr.penjaga):
            # Latar sewarna fragmen, supaya garis hidup tidak menembus teks penjaga.
            w_teks = Baris(f"[{teks}]", 11, "italic").lebar
            tx, ty = (x0 + w_op + 14, y0 + 13) if k == 0 else (x0 + 10, yp + 15)
            depan.kotak(tx - 3, ty - 11, w_teks + 6, 15, isi=latar_penjaga, warna=latar_penjaga, tebal=0)
            depan.teks(tx, ty, f"[{teks}]", 11, "italic", TINTA)
        for yp in fr.pemisah:
            isi.garis(fr.xmin, yp, fr.xmax, yp, FRAGMEN_TEPI, 1, "5 3")
        xmin_semua, xmax_semua = min(xmin_semua, fr.xmin), max(xmax_semua, fr.xmax)

    # Garis hidup dan activation (activation di atas garis hidup, di bawah panah).
    garis_hidup = Svg()
    for p in peserta:
        garis_hidup.garis(p.x, y_garis_hidup, p.x, y_akhir, "#9AA3AD", 1.1, "5 4")
    for kunci, sisa in aktif.items():
        while sisa:
            kotak_aktif.append((kunci, len(sisa) - 1, sisa.pop(), y_akhir - 10))
    for kunci, d, y1, y2 in kotak_aktif:
        xc = peserta[idx[kunci]].x + 5 * d
        garis_hidup.kotak(xc - 5, y1, 10, y2 - y1, isi="#FFFFFF", warna=BIRU, tebal=1.1)

    # Keterangan dan sumber.
    y = y_akhir + 18
    ket = Svg()
    y = legenda(ket, M, y)
    ket.teks(M, y + 22, sumber, 10.5, "regular", TINTA_LEMBUT)
    ket.teks(M, y + 38, "Digambar oleh docs/uml/tools/gambar_u7.py, tanpa PlantUML.", 10.5, "regular", TINTA_LEMBUT)
    tinggi = y + 52

    # Geser bila ada yang keluar di kiri.
    geser = max(0, M - xmin_semua)
    lebar_kanvas = max(xmax_semua + geser + M, 900, Baris(sub, 12).lebar + 2 * M, Baris(sumber, 10.5).lebar + 2 * M)
    svg = Svg()
    svg.tambah(f'<g transform="translate({geser:.1f},0)">')
    svg.isi += latar.isi + garis_hidup.isi + isi.isi + depan.isi
    svg.tambah("</g>")
    svg.isi += ket.isi
    berkas = os.path.join(FOLDER, nama + ".svg")
    svg.tulis(berkas, lebar_kanvas, tinggi, judul_teks)
    return berkas


def legenda(svg, x, y):
    item = [
        ("sinkron", "pesan sinkron"),
        ("balasan", "balasan"),
        ("aktif", "sedang bekerja"),
        ("teks", "critical: satu transaksi database (semua berhasil atau semua batal)"),
        ("teks", "alt: pilihan · opt: bila · loop: berulang"),
    ]
    lebar = [52 + Baris(t, 11).lebar + 26 if j != "teks" else Baris(t, 11).lebar + 30 for j, t in item]
    total = sum(lebar) + 24
    svg.kotak(x, y, total, 58, isi="#FBFBFC", warna="#D0D7DE", tebal=1, rx=4)
    svg.teks(x + 12, y + 18, "Keterangan", 11, "semibold", TINTA_LEMBUT)
    cx, cy = x + 12, y + 40
    for (jenis, teks), w in zip(item, lebar):
        if jenis == "sinkron":
            svg.garis(cx, cy, cx + 40, cy, GARIS, 1.2)
            panah_isi(svg, cx, cy, cx + 40, cy)
        elif jenis == "balasan":
            svg.garis(cx, cy, cx + 40, cy, GARIS, 1.1, "6 4")
            panah_terbuka(svg, cx, cy, cx + 40, cy)
        elif jenis == "aktif":
            svg.kotak(cx + 15, cy - 9, 10, 18, isi="#FFFFFF", warna=BIRU, tebal=1.1)
        if jenis == "teks":
            svg.teks(cx, cy + 4, teks, 11, "regular", TINTA)
        else:
            svg.teks(cx + 52, cy + 4, teks, 11, "regular", TINTA)
        cx += w
    return y + 58


# ---------------------------------------------------------------- isi diagram

BROWSER = ("web", "Browser", "layar web (SPA)")
SERVER = ("api", "Server", "API /api/v1 dan aturan bisnis")
DB = ("db", "PostgreSQL", "«database» · RLS, trigger,\naudit log berantai")


def p(spec, manusia=False):
    return Peserta(*spec, manusia=manusia)


def gambar_uc(nama, judul, rujukan, peserta, langkah, sumber):
    """Satu diagram per use case: subjudul memuat versi paket dan rujukan aturan."""
    sub = f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · {rujukan}"
    return gambar_sequence(nama, judul, sub, peserta, langkah, sumber)


def ppap(hak, sebagai=None):
    """Garis hidup PPAP Engineer (D-199), dengan aktor U3 dan hak yang dipakai."""
    sub = f"sebagai {sebagai} · {hak}" if sebagai else hak
    return Peserta("ppap", "PPAP Engineer", sub, True)


def pendaftar():
    """Daftar diagram satu modul dan dekorator untuk mengisinya.

    Pemakaian di modul data:
        DIAGRAM, diagram = pendaftar()

        @diagram("U7-UC03-customer-model")
        def uc03(nama):
            return gambar_uc(nama, ...)
    """
    daftar = []

    def diagram(nama):
        def pasang(fungsi):
            daftar.append((nama, lambda: fungsi(nama)))
            return fungsi

        return pasang

    return daftar, diagram

