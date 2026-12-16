"""Menggambar diagram use case U3 sebagai SVG dan PNG, tanpa PlantUML atau Mermaid.

Sumber isi: docs/uml/U3-daftar-use-case.md (daftar use case dan status) dan
docs/uml/U3-peta-pengguna.md (matriks peran D-199). Bila daftar itu berubah,
ubah data di bagian bawah file ini, lalu jalankan dari root repo:

    python docs/uml/tools/gambar_u3.py

Hasilnya di docs/uml/gambar/U3-*.svg dan .png. PNG butuh Node dan Playwright
(lihat svg_dasar.ke_png). Tanpa Node, hanya SVG yang ditulis.

Cara kerja tata letak (sengaja sederhana supaya bisa diubah tangan):
- setiap use case dan catatan diberi kolom dan baris di dalam batas sistem;
- aktor utama di kiri, aktor pendukung di kanan, masing-masing diberi baris;
- garis lurus dari tepi bentuk ke tepi bentuk, jadi letak baris dipilih
  supaya garis tidak menabrak bentuk lain.
"""

import math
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
    panah_terbuka,
    potong_elips,
    potong_elips_dari,
    potong_kotak,
    segitiga_kosong,
    ukuran_blok,
)

VERSI = "draft 0.27, 16 Desember 2026"
FOLDER = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "gambar"))

# Warna per status use case: isi, tepi, teks, pola putus-putus, stereotype.
STATUS = {
    "mvp": ("#FFFFFF", BIRU, TINTA, None, None),
    "usulan": ("#FFF6BF", "#B08900", TINTA, None, "usulan"),
    "opsional": ("#E8F4E8", "#3C763D", TINTA, None, "opsional"),
    "saklar": ("#F2E6F7", "#6F42C1", TINTA, None, "saklar"),
    "masa depan": ("#EEEEEE", "#8C8C8C", "#555555", "6 4", "masa depan"),
}

M = 28  # tepi kanvas
JARAK_KOLOM = 46  # jarak antar kolom di dalam batas sistem
JARAK_AKTOR = 64  # jarak kolom aktor ke batas sistem
PAD_BATAS = 26  # jarak batas sistem ke isi


# ---------------------------------------------------------------- elemen


class Aktor:
    """Aktor. sistem=True digambar sebagai kotak «actor» (bukan manusia)."""

    def __init__(self, kunci, nama, baris, sistem=False, masa_depan=False, ket=None):
        self.kunci = kunci
        self.nama = nama
        self.baris = baris
        self.sistem = sistem
        self.masa_depan = masa_depan
        self.ket = ket  # keterangan kecil di bawah nama (hanya di U3-0)
        self.x = self.y = 0

    def teks(self):
        warna = "#555555" if self.masa_depan else TINTA
        isi = [Baris(t, 12.5, "semibold", warna) for t in self.nama.split("\n")]
        if self.masa_depan and not self.sistem:
            isi.append(Baris("«masa depan»", 11, "italic", "#555555"))
        if self.ket:
            isi += [Baris(t, 10.5, "regular", TINTA_LEMBUT) for t in self.ket.split("\n")]
        return isi

    def ukuran(self):
        """Lebar dan tinggi seluruh simbol beserta label."""
        w, h = ukuran_blok(self.teks())
        if self.sistem:
            return max(w + 24, 110), h + 24
        return max(w, 60), 52 + h

    def kotak_sistem(self):
        w, h = ukuran_blok(self.teks())
        return max(w + 24, 110), h + 22 + 14  # tambah baris «actor»

    def tepi(self, tx, ty):
        """Titik di tepi simbol menuju (tx, ty), untuk ujung garis."""
        if self.sistem:
            w, h = self.kotak_sistem()
            return potong_kotak(self.x, self.y, w / 2, h / 2, tx, ty)
        return potong_kotak(self.x, self.y - 1, 15, 25, tx, ty)

    def gambar(self, svg):
        abu = self.masa_depan
        tepi = "#8C8C8C" if abu else BIRU
        isi = "#EEEEEE" if abu else BIRU_MUDA
        putus = "5 3" if abu else None
        if self.sistem:
            w, h = self.kotak_sistem()
            svg.kotak(self.x - w / 2, self.y - h / 2, w, h, isi=isi, warna=tepi, tebal=1.4, rx=3, putus=putus)
            baris = [Baris("«actor»", 10.5, "italic", TINTA_LEMBUT)] + self.teks()
            _, th = ukuran_blok(baris)
            svg.blok(self.x, self.y - th / 2, baris)
            return
        x, y = self.x, self.y
        svg.lingkaran(x, y - 17, 7.5, isi=isi, warna=tepi, tebal=1.5, putus=putus)
        svg.garis(x, y - 9.5, x, y + 8, tepi, 1.5, putus)
        svg.garis(x - 13, y - 3, x + 13, y - 3, tepi, 1.5, putus)
        svg.garis(x, y + 8, x - 10, y + 23, tepi, 1.5, putus)
        svg.garis(x, y + 8, x + 10, y + 23, tepi, 1.5, putus)
        # Latar putih di bawah label, supaya garis yang lewat tampak di belakang label.
        w, h = ukuran_blok(self.teks())
        svg.kotak(x - w / 2 - 3, y + 27, w + 6, h + 2, isi="#FFFFFF", warna="#FFFFFF", tebal=0)
        svg.blok(x, y + 27, self.teks())

    def bawah(self):
        _, h = self.ukuran()
        if self.sistem:
            return self.y + self.kotak_sistem()[1] / 2
        return self.y - 25 + h


class UseCase:
    def __init__(self, id_, nama, kolom, baris, status="mvp", belum=False):
        self.id = id_
        self.nama = nama
        self.kolom = kolom
        self.baris = baris
        self.status = status
        self.belum = belum  # belum dibangun (U3-daftar-use-case.md, Status pembangunan)
        self.x = self.y = self.a = self.b = 0

    def teks(self):
        _, tepi, warna, _, stereo = STATUS[self.status]
        isi = []
        if stereo:
            isi.append(Baris(f"«{stereo}»", 10.5, "italic", warna))
        isi.append(Baris(self.id, 11.5, "semibold", tepi if self.status != "masa depan" else warna))
        isi += [Baris(t, 12.5, "regular", warna) for t in self.nama.split("\n")]
        if self.belum:
            isi.append(Baris("(belum dibangun)", 10.5, "italic", "#9A3412"))
        return isi

    def sumbu(self):
        """Sumbu elips terkecil yang memuat blok teks dengan longgar."""
        w, h = ukuran_blok(self.teks())
        b = h / 2 + 11
        a = (w / 2) / math.sqrt(1 - ((h / 2) / b) ** 2) + 6
        return a, b

    def tepi(self, tx, ty):
        return potong_elips(self.x, self.y, self.a, self.b, tx, ty)

    def tepi_aktor(self, px, py):
        """Ujung garis dari aktor di (px, py): mengenai sisi elips yang menghadap aktor."""
        sisi = 1 if px < self.x else -1
        return potong_elips_dari(self.x, self.y, self.a, self.b, px, py, self.x - sisi * 0.72 * self.a, self.y)

    def gambar(self, svg):
        isi, tepi, _, putus, _ = STATUS[self.status]
        svg.elips(self.x, self.y, self.a, self.b, isi=isi, warna=tepi, tebal=1.5, putus=putus)
        baris = self.teks()
        _, h = ukuran_blok(baris)
        svg.blok(self.x, self.y - h / 2, baris)


class Catatan:
    """Catatan UML (kotak berlipat sudut), dihubungkan ke elemen lewat garis putus-putus."""

    def __init__(self, teks, kolom, baris, ke=(), geser=0):
        self.isi = teks
        self.kolom = kolom
        self.baris = baris
        self.ke = (ke,) if isinstance(ke, str) else tuple(ke)
        self.geser = geser  # geser mendatar dari tengah kolom
        self.x = self.y = self.w = self.h = 0

    def teks(self):
        return [Baris(t, 11, "regular", TINTA) for t in self.isi.split("\n")]

    def ukuran(self):
        w, h = ukuran_blok(self.teks())
        return w + 22, h + 14

    def tepi(self, tx, ty):
        return potong_kotak(self.x, self.y, self.w / 2, self.h / 2, tx, ty)

    def gambar(self, svg):
        x, y, w, h = self.x - self.w / 2, self.y - self.h / 2, self.w, self.h
        lipat = 10
        svg.jalur(
            f"M{x:.1f},{y:.1f} H{x + w - lipat:.1f} L{x + w:.1f},{y + lipat:.1f} V{y + h:.1f} H{x:.1f} Z",
            warna=CATATAN_TEPI,
            tebal=1.1,
            isi=CATATAN_ISI,
        )
        svg.jalur(f"M{x + w - lipat:.1f},{y:.1f} V{y + lipat:.1f} H{x + w:.1f}", warna=CATATAN_TEPI, tebal=1.1)
        svg.blok(x + 11, y + 7, self.teks(), rata="start")


class Diagram:
    def __init__(self, nama, judul, kiri, kanan, elemen, asosiasi, tergantung=(), catatan_bebas=None, keterangan=None):
        self.nama = nama
        self.judul = judul
        self.kiri = kiri
        self.kanan = kanan
        self.elemen = elemen
        self.asosiasi = asosiasi  # (kunci aktor, ID use case)
        self.tergantung = tergantung  # (ID asal, ID tujuan, "include" atau "extend")
        self.catatan_bebas = catatan_bebas
        self.keterangan = keterangan or "Aktor di kiri adalah aktor utama; aktor di kanan adalah aktor pendukung."


# ---------------------------------------------------------------- tata letak


def judul(svg, teks, sub, y=M):
    svg.teks(M, y + 20, teks, 19, "semibold", TINTA)
    svg.teks(M, y + 40, sub, 12, "regular", TINTA_LEMBUT)
    return y + 58


def legenda(svg, x, y, lebar_maks, catatan=True):
    """Kotak keterangan simbol. Mengembalikan tepi bawahnya."""
    item = [
        ("elips", "mvp", "MVP"),
        ("elips", "usulan", "«usulan»: dari aturan yang masih [PROPOSED]"),
        ("elips", "opsional", "«opsional»: milestone opsional"),
        ("elips", "saklar", "«saklar»: dibangun, saat ini dimatikan"),
        ("elips", "masa depan", "«masa depan»: ditunda (R-UML-06)"),
        ("garis", None, "asosiasi aktor dengan use case"),
        ("tergantung", None, "«include» / «extend»"),
    ]
    if catatan:
        item.append(("catatan", None, "catatan"))
    item.append(("teks", None, "status pembangunan 30 November 2026"))
    w_belum = Baris("(belum dibangun)", 10.5, "italic").lebar
    lebar_item = []
    for jenis, _, label in item:
        simbol = w_belum + 4 if jenis == "teks" else 36
        lebar_item.append(simbol + 10 + Baris(label, 11).lebar + 24)
    # Susun berbaris, pindah baris bila melewati lebar_maks.
    baris, sekarang, w_sekarang = [], [], 0
    for i, w in enumerate(lebar_item):
        if sekarang and w_sekarang + w > lebar_maks - 24:
            baris.append(sekarang)
            sekarang, w_sekarang = [], 0
        sekarang.append(i)
        w_sekarang += w
    baris.append(sekarang)
    tinggi = 30 + len(baris) * 30
    lebar_kotak = max(sum(lebar_item[i] for i in b) for b in baris) + 24
    svg.kotak(x, y, lebar_kotak, tinggi, isi="#FBFBFC", warna="#D0D7DE", tebal=1, rx=4)
    svg.teks(x + 12, y + 18, "Keterangan", 11, "semibold", TINTA_LEMBUT)
    cy = y + 38
    for b in baris:
        cx = x + 12
        for i in b:
            jenis, status, label = item[i]
            if jenis == "elips":
                isi, tepi, _, putus, _ = STATUS[status]
                svg.elips(cx + 18, cy, 17, 9, isi=isi, warna=tepi, tebal=1.3, putus=putus)
            elif jenis == "garis":
                svg.garis(cx, cy, cx + 36, cy, GARIS, 1.2)
            elif jenis == "tergantung":
                svg.garis(cx, cy, cx + 36, cy, GARIS, 1.2, "6 4")
                panah_terbuka(svg, cx, cy, cx + 36, cy)
            elif jenis == "catatan":
                svg.kotak(cx + 6, cy - 8, 24, 16, isi=CATATAN_ISI, warna=CATATAN_TEPI, tebal=1)
            elif jenis == "teks":
                svg.teks(cx, cy + 4, "(belum dibangun)", 10.5, "italic", "#9A3412")
                svg.teks(cx + w_belum + 14, cy + 4, label, 11, "regular", TINTA)
                cx += lebar_item[i]
                continue
            svg.teks(cx + 46, cy + 4, label, 11, "regular", TINTA)
            cx += lebar_item[i]
        cy += 30
    return y + tinggi


def gambar_diagram(d):
    """Menata letak dan menulis satu diagram use case."""
    svg_ukur = [e for e in d.elemen if isinstance(e, UseCase)]
    catatan = [e for e in d.elemen if isinstance(e, Catatan)]
    jumlah_kolom = max(e.kolom for e in d.elemen) + 1

    # 1. Ukuran: elips sekolom sama lebar, semua elips sama tinggi supaya rapi.
    b_maks = max(uc.sumbu()[1] for uc in svg_ukur)
    a_kolom = [0] * jumlah_kolom
    for uc in svg_ukur:
        a_kolom[uc.kolom] = max(a_kolom[uc.kolom], uc.sumbu()[0])
    for uc in svg_ukur:
        uc.a, uc.b = a_kolom[uc.kolom], b_maks
    lebar_kolom = [2 * a for a in a_kolom]
    for c in catatan:
        c.w, c.h = c.ukuran()
        lebar_kolom[c.kolom] = max(lebar_kolom[c.kolom], c.w + 2 * abs(c.geser))
    tinggi_baris = max(2 * b_maks + 22, 90)

    # 2. Posisi mendatar.
    lebar_kiri = max((a.ukuran()[0] for a in d.kiri), default=0)
    lebar_kanan = max((a.ukuran()[0] for a in d.kanan), default=0)
    x_batas = M + (lebar_kiri + JARAK_AKTOR if d.kiri else 0)
    x = x_batas + PAD_BATAS
    tengah_kolom = []
    for w in lebar_kolom:
        tengah_kolom.append(x + w / 2)
        x += w + JARAK_KOLOM
    kanan_batas = x - JARAK_KOLOM + PAD_BATAS
    x_kanan = kanan_batas + JARAK_AKTOR + lebar_kanan / 2

    svg = Svg()
    y_isi = judul(svg, d.judul, f"Diagram use case (UML 2.5.1) · paket UML {VERSI} · {d.keterangan}")
    atas_batas = y_isi + 12

    def y_baris(r):
        return atas_batas + 38 + r * tinggi_baris + tinggi_baris / 2

    for uc in svg_ukur:
        uc.x, uc.y = tengah_kolom[uc.kolom], y_baris(uc.baris)
    for c in catatan:
        c.x, c.y = tengah_kolom[c.kolom] + c.geser, y_baris(c.baris)
    for a in d.kiri:
        a.x, a.y = M + lebar_kiri / 2, y_baris(a.baris)
    for a in d.kanan:
        a.x, a.y = x_kanan, y_baris(a.baris)

    baris_akhir = max(e.baris for e in svg_ukur)
    bawah_batas = max(
        [y_baris(baris_akhir) + tinggi_baris / 2 + 6] + [c.y + c.h / 2 + 16 for c in catatan]
    )

    # 3. Gambar: batas sistem, garis, lalu bentuk di atasnya.
    svg.kotak(x_batas, atas_batas, kanan_batas - x_batas, bawah_batas - atas_batas, isi="#FFFFFF", warna=BIRU, tebal=1.6, rx=2)
    svg.teks(x_batas + 14, atas_batas + 22, "Sistem PFD, PFMEA, dan CP", 13.5, "semibold", BIRU)

    per_id = {uc.id: uc for uc in svg_ukur}
    aktor = {a.kunci: a for a in d.kiri + d.kanan}
    for kunci, uc_id in d.asosiasi:
        a, uc = aktor[kunci], per_id[uc_id]
        x2, y2 = uc.tepi_aktor(a.x, a.y)
        x1, y1 = a.tepi(x2, y2)
        x2, y2 = uc.tepi_aktor(x1, y1)
        svg.garis(x1, y1, x2, y2, GARIS, 1.2)
    label_tergantung = []
    for asal, tujuan, jenis in d.tergantung:
        u1, u2 = per_id[asal], per_id[tujuan]
        x1, y1 = u1.tepi(u2.x, u2.y)
        x2, y2 = u2.tepi(u1.x, u1.y)
        svg.garis(x1, y1, x2, y2, GARIS, 1.2, "6 4")
        panah_terbuka(svg, x1, y1, x2, y2)
        label_tergantung.append(((x1 + x2) / 2, (y1 + y2) / 2, f"«{jenis}»", abs(x2 - x1) < 4))
    for c in catatan:
        for target in c.ke:
            t = per_id.get(target) or aktor.get(target)
            x1, y1 = c.tepi(t.x, t.y)
            x2, y2 = t.tepi(c.x, c.y)
            svg.garis(x1, y1, x2, y2, CATATAN_TEPI, 1.1, "4 3")
    for uc in svg_ukur:
        uc.gambar(svg)
    for a in d.kiri + d.kanan:
        a.gambar(svg)
    for c in catatan:
        c.gambar(svg)
    for x, y, teks, tegak in label_tergantung:
        w = Baris(teks, 11, "italic").lebar
        if tegak:
            svg.kotak(x + 6, y - 9, w + 8, 17, isi="#FFFFFF", warna="#FFFFFF", tebal=0)
            svg.teks(x + 10, y + 4, teks, 11, "italic", TINTA)
        else:
            svg.kotak(x - w / 2 - 4, y - 18, w + 8, 17, isi="#FFFFFF", warna="#FFFFFF", tebal=0)
            svg.teks(x, y - 5, teks, 11, "italic", TINTA, "middle")

    # 4. Catatan bebas (tidak ditempel) dan keterangan di bawah batas sistem.
    bawah = max([bawah_batas] + [a.bawah() for a in d.kiri + d.kanan])
    kanan_kanvas = max(kanan_batas, x_kanan + lebar_kanan / 2 if d.kanan else 0) + M
    if d.catatan_bebas:
        c = Catatan(d.catatan_bebas, 0, 0)
        c.w, c.h = c.ukuran()
        c.x, c.y = x_batas + c.w / 2, bawah + 18 + c.h / 2
        c.gambar(svg)
        bawah = c.y + c.h / 2
    bawah = legenda(svg, M, bawah + 22, max(kanan_kanvas - 2 * M, 760))
    svg.teks(
        M,
        bawah + 22,
        "Sumber: docs/uml/U3-daftar-use-case.md dan U3-peta-pengguna.md · digambar oleh docs/uml/tools/gambar_u3.py, tanpa PlantUML",
        10.5,
        "regular",
        TINTA_LEMBUT,
    )
    lebar_kanvas = max(kanan_kanvas, 860)
    berkas = os.path.join(FOLDER, d.nama + ".svg")
    svg.tulis(berkas, lebar_kanvas, bawah + 36, d.judul)
    return berkas


# ---------------------------------------------------------------- U3-0 aktor


def gambar_aktor():
    """U3-0: aktor dan generalisasinya. Tata letaknya khusus (pohon), bukan baris dan kolom."""
    svg = Svg()
    y = judul(
        svg,
        "U3-0 · Aktor dan generalisasi",
        f"Diagram use case (UML 2.5.1), bagian aktor · paket UML {VERSI} · aktor mengikuti hak di matriks peran D-199",
    )

    induk = Aktor("user", "Pengguna internal", 0, ket="semua akun yang login (R-SEC-01)")
    anak = [
        Aktor("pen", "Penyusun", 0, ket="hak E-1 sampai E-5 · peran PPAP\nEngineer, PPAP Engineer Supervisor,\natau Project Leader (hanya Project\nGroup sendiri, D-71)"),
        Aktor("verif", "Verifikator", 0, ket="hak V-1 · PPAP Engineer Supervisor\n(APQP/PPAP Controller), atau Project\nLeader yang memegang jabatan PL atau\nPE di Project Group customer (D-51)"),
        Aktor("cek", "Pengecek", 0, ket="Project Leader atau Project\nEngineer; menandatangani\ncetakan di kertas (D-48)"),
        Aktor("dokkon", "Dokumen kontrol", 0, ket="hak E-7 sampai E-9 · peran\nPPAP Engineer atau Supervisor\n(D-68, D-199)"),
        Aktor("mig", "Petugas migrasi", 0, ket="hak E-10 · peran PPAP\nEngineer atau Supervisor\n(R-MIG-06, D-69)"),
        Aktor("viewer", "Viewer", 0, ket="hak L-1 sampai L-3 · akun tanpa\nperan kerja: QA, QC, internal\naudit, DCC, tim WI (D-70)"),
        Aktor("admin", "Admin", 0, ket="hak A- · akun admin terpisah\ntanpa peran kerja, ditautkan\nke pemegangnya (D-72, D-74)"),
    ]
    ppap = Aktor("ppap", "PPAP Engineer", 0, ket="Penyusun yang juga memegang E-6\n(master proses, process template),\nE-11 (master data, format template),\ndan V-2 (tanda dicek) · peran PPAP\nEngineer atau Supervisor (D-209)")

    lebar_anak = [a.ukuran()[0] for a in anak]
    jarak = 26
    total = sum(lebar_anak) + jarak * (len(anak) - 1)
    x0 = M + 20
    induk.x, induk.y = x0 + total / 2, y + 40
    y_anak = induk.bawah() + 92
    x = x0
    for a, w in zip(anak, lebar_anak):
        a.x, a.y = x + w / 2, y_anak
        x += w + jarak
    ppap.x = anak[0].x
    ppap.y = anak[0].bawah() + 96

    # Generalisasi gaya pohon: satu segitiga di induk, garis bersama dari setiap anak.
    y_rel = induk.bawah() + 40
    alas_x, alas_y = segitiga_kosong(svg, induk.x, y_rel, induk.x, induk.bawah() + 8)
    svg.garis(induk.x, alas_y, induk.x, y_rel)
    svg.garis(anak[0].x, y_rel, anak[-1].x, y_rel)
    for a in anak:
        svg.garis(a.x, y_rel, a.x, a.y - 26)
    # PPAP Engineer adalah spesialisasi Penyusun.
    atas_ppap = ppap.y - 26
    bx, by = segitiga_kosong(svg, ppap.x, atas_ppap, ppap.x, anak[0].bawah() + 8)
    svg.garis(ppap.x, by, ppap.x, atas_ppap)
    induk.gambar(svg)
    for a in anak + [ppap]:
        a.gambar(svg)

    # Catatan di kanan PPAP Engineer.
    cat1 = Catatan(
        "Aktor di sini adalah kumpulan hak (U3-peta-pengguna.md), bukan nama peran.\n"
        "Peran kerja bawaan sejak D-199: PPAP Engineer, PPAP Engineer Supervisor,\n"
        "Project Leader, dan Manager. Satu peran memerankan beberapa aktor; misalnya\n"
        "peran PPAP Engineer adalah Penyusun, PPAP Engineer, Dokumen kontrol, dan\n"
        "Petugas migrasi sekaligus.",
        0,
        0,
    )
    cat2 = Catatan(
        "Satu orang bisa memegang beberapa jabatan (D-58), misalnya Project Leader\n"
        "yang juga APQP/PPAP Controller. Aturan yang tidak bisa dimatikan tetap\n"
        "berlaku (R-SEC-11): pemohon tidak memverifikasi permintaannya sendiri, dan\n"
        "pencatat rilis berbeda dari penyusun.",
        0,
        0,
    )
    cat3 = Catatan(
        "Manager (NPI Manager, QA QC Manager, Advisor, Factory Manager) menandatangani\n"
        "cetakan di kertas, atau di web bila customer mengizinkan (D-198). Tanda tangan\n"
        "digital belum punya use case sendiri di U3 (temuan E-149).",
        0,
        0,
    )
    # Catatan jabatan rangkap langsung di bawah Verifikator, disambung garis tegak.
    xc = anak[1].x - 90
    yc = anak[1].bawah() + 34
    for c in (cat2, cat1, cat3):
        c.w, c.h = c.ukuran()
        c.x, c.y = xc + c.w / 2, yc + c.h / 2
        c.gambar(svg)
        yc += c.h + 14
    svg.garis(anak[1].x, cat2.y - cat2.h / 2, anak[1].x, anak[1].bawah() + 4, CATATAN_TEPI, 1.1, "4 3")

    # Aktor bukan manusia dan masa depan.
    y_sis = max(ppap.bawah(), yc) + 62
    svg.teks(M, y_sis - 24, "Aktor bukan manusia dan aktor masa depan", 13, "semibold", BIRU)
    sistem = [
        Aktor("timer", "Penjadwal", 0, sistem=True, ket="proses waktu di dalam\nsistem (R-NUM-04)"),
        Aktor("excel", "Microsoft Excel", 0, sistem=True, ket="di komputer pengguna\n(R-MIG-02, R-PRT-01)"),
        Aktor("apps", "Aplikasi internal lain", 0, sistem=True, ket="memakai API integrasi dengan\ntoken service account,\nmisalnya MES (D-61, R-API-04)"),
        Aktor("ecr", "Web ECR", 0, sistem=True, ket="mengirim usulan lewat API\nintegrasi; penggunanya tidak\nbutuh akun (D-193)"),
        Aktor("m365", "Microsoft 365", 0, sistem=True, ket="server email perusahaan,\ndiatur IT (D-194)"),
        Aktor("cust", "Customer user", 0, masa_depan=True, ket="akun customer, ditunda\n(R-POR-04, D-192)"),
    ]
    lebar_sis = [a.ukuran()[0] for a in sistem]
    x = x0
    tinggi_maks = max(a.kotak_sistem()[1] for a in sistem if a.sistem)
    for a, w in zip(sistem, lebar_sis):
        a.x = x + w / 2
        a.y = y_sis + tinggi_maks / 2 if a.sistem else y_sis + 26
        x += w + 40
    # Web ECR adalah aplikasi internal lain: mewarisi UC-81 (baca data rilis).
    apps, ecr = sistem[2], sistem[3]
    yg = y_sis + tinggi_maks + 34
    svg.jalur(
        f"M{ecr.x:.1f},{ecr.y + ecr.kotak_sistem()[1] / 2:.1f} V{yg:.1f} H{apps.x:.1f} V{apps.y + apps.kotak_sistem()[1] / 2 + 14:.1f}",
    )
    segitiga_kosong(svg, apps.x, yg, apps.x, apps.y + apps.kotak_sistem()[1] / 2)
    for a in sistem:
        a.gambar(svg)
    bawah = max(yg, max(a.bawah() for a in sistem)) + 10
    lebar_kanvas = max(x0 + total + 20, x) + M
    bawah = legenda(svg, M, bawah + 24, lebar_kanvas - 2 * M)
    svg.teks(
        M,
        bawah + 22,
        "Sumber: docs/uml/U3-daftar-use-case.md (Aktor) dan U3-peta-pengguna.md (D-199) · digambar oleh docs/uml/tools/gambar_u3.py, tanpa PlantUML",
        10.5,
        "regular",
        TINTA_LEMBUT,
    )
    berkas = os.path.join(FOLDER, "U3-0-aktor.svg")
    svg.tulis(berkas, lebar_kanvas, bawah + 36, "U3-0 · Aktor dan generalisasi")
    return berkas


# ---------------------------------------------------------------- isi diagram
# Kolom 0 adalah kolom use case utama. Kolom 1 dan seterusnya untuk use case yang
# di-include atau di-extend, dan untuk catatan. Baris boleh pecahan (misalnya 2.5).


def diagram_a():
    return Diagram(
        "U3-A-akses-pengaturan",
        "U3-A · Akses dan pengaturan",
        kiri=[Aktor("user", "Pengguna internal", 0), Aktor("admin", "Admin", 2), Aktor("ppap", "PPAP Engineer", 6)],
        kanan=[],
        elemen=[
            UseCase("UC-01", "Masuk dan keluar sistem", 0, 0),
            UseCase("UC-02", "Kelola pengguna, peran,\ndan jabatan", 0, 1),
            UseCase("UC-07", "Kelola pengaturan sistem", 0, 2),
            UseCase("UC-08", "Lihat audit log", 0, 3),
            UseCase("UC-03", "Kelola customer, Project Group,\ngroup model, model, part number", 0, 4),
            UseCase("UC-04", "Kelola master proses", 0, 5),
            UseCase("UC-05", "Kelola jenis dokumen, jenis\ndan sumber perubahan", 0, 6),
            UseCase("UC-06", "Kelola rute approval", 0, 7),
            UseCase("UC-09", "Kelola master dokumen terkait", 0, 8, status="usulan"),
            Catatan("Akun dan isi peran oleh Admin (A-1, D-66).\nJabatan dan pemegangnya dicatat PPAP\nEngineer di Positions (E-11, D-209).", 1, 1, "UC-02"),
            Catatan(
                "Admin: mode migrasi (R-MIG-06) dan aturan\npenyetujuan form (D-148). PPAP Engineer:\nsaklar QR (D-62), tanggal tanda tangan per\nslot (D-52), nomor form submission (D-209)\ndi Document settings.",
                1,
                2.55,
                "UC-07",
            ),
            Catatan("Master data milik PPAP Engineer\n(hak E-11 menggantikan A-2, D-209).\nAdmin hanya melihat.", 1, 4.6, ("UC-03", "UC-05")),
            Catatan("Sudah dibangun (D-156). Status tetap\nUsulan karena R-DOC-11 masih [PROPOSED].\nAktornya PPAP Engineer (E-11, D-209).", 1, 8, "UC-09"),
        ],
        asosiasi=[
            ("user", "UC-01"),
            ("admin", "UC-02"),
            ("admin", "UC-07"),
            ("admin", "UC-08"),
            ("ppap", "UC-03"),
            ("ppap", "UC-04"),
            ("ppap", "UC-05"),
            ("ppap", "UC-06"),
            ("ppap", "UC-09"),
        ],
    )


def diagram_b():
    return Diagram(
        "U3-B-penomoran-template",
        "U3-B · Penomoran dan template",
        kiri=[
            Aktor("pen", "Penyusun", 1),
            Aktor("user", "Pengguna internal", 3),
            Aktor("dokkon", "Dokumen kontrol", 4.5),
            Aktor("timer", "Penjadwal", 6, sistem=True),
            Aktor("ppap", "PPAP Engineer", 9),
        ],
        kanan=[Aktor("ppap_k", "PPAP Engineer", 2), Aktor("admin_k", "Admin", 5), Aktor("pen_k", "Penyusun", 6.15)],
        elemen=[
            UseCase("UC-10", "Daftarkan nomor dokumen", 0, 0),
            UseCase("UC-11", "Daftarkan nomor sebagai set", 0, 1, status="usulan"),
            UseCase("UC-25", "Usulkan poin ke\ncakupan lebih luas", 0, 2, status="usulan", belum=True),
            UseCase("UC-12", "Cari dan ekspor register nomor", 0, 3, status="usulan"),
            UseCase("UC-13", "Ubah status nomor\n(Void, Obsolete)", 0, 4, status="usulan"),
            UseCase("UC-14", "Impor nomor lama", 0, 5, status="usulan"),
            UseCase("UC-15", "Ingatkan nomor Reserved\nyang terlalu lama", 0, 6, status="usulan", belum=True),
            UseCase("UC-20", "Kelola format template", 0, 7),
            UseCase("UC-21", "Kelola process template\n(umum, customer, group model, model)", 0, 8),
            UseCase("UC-22", "Terbitkan versi template", 0, 9, status="usulan"),
            UseCase("UC-23", "Propagasikan versi template", 0, 10),
            UseCase("UC-24", "Kelola master simbol\nkarakteristik khusus", 0, 11, status="usulan", belum=True),
            Catatan("Nomor dialokasikan server dengan baris\npenghitung dalam transaksi; 50 pendaftaran\nparalel, 50 nomor tanpa lubang (R-NUM-03).\nAlurnya: U7-1.", 1, 0.45, "UC-10"),
            Catatan("Versi terbit tidak bisa diubah, dijaga\ntrigger database (M3.4). Form set dan versi\nformat bermetode AP diterbitkan PPAP\nEngineer Supervisor (V-3, D-139).", 1, 8.5, "UC-22"),
            Catatan("Hasilnya perubahan berisi draft revisi,\nbukan edit langsung (R-TPL-06). Alurnya:\nU7-2; dilanjutkan di U3-D.", 1, 10.5, "UC-23"),
        ],
        asosiasi=[
            ("pen", "UC-10"),
            ("pen", "UC-11"),
            ("pen", "UC-25"),
            ("ppap_k", "UC-25"),
            ("user", "UC-12"),
            ("dokkon", "UC-13"),
            ("dokkon", "UC-14"),
            ("admin_k", "UC-14"),
            ("timer", "UC-15"),
            ("pen_k", "UC-15"),
            ("ppap", "UC-20"),
            ("ppap", "UC-21"),
            ("ppap", "UC-22"),
            ("ppap", "UC-23"),
            ("ppap", "UC-24"),
        ],
    )


def diagram_c():
    return Diagram(
        "U3-C-dokumen-perakitan",
        "U3-C · Dokumen dan perakitan",
        kiri=[Aktor("pen", "Penyusun", 3), Aktor("ppap", "PPAP Engineer", 7), Aktor("user", "Pengguna internal", 8)],
        kanan=[Aktor("excel", "Microsoft Excel", 4, sistem=True)],
        elemen=[
            UseCase("UC-30", "Rakit dokumen baru dari template", 0, 0),
            UseCase("UC-32", "Edit baris di editor tabel", 0, 1),
            UseCase("UC-33", "Tempel blok sel dari Excel", 0, 2),
            UseCase("UC-34", "Atur urutan proses\ndan nomor operasi", 0, 3),
            UseCase("UC-35", "Tandai perbedaan lokal\natau putus tautan", 0, 4, status="usulan"),
            UseCase("UC-38", "Tautkan dokumen yang\nsaling bergantung", 0, 5, status="usulan"),
            UseCase("UC-39", "Sisipkan gambar atau\ntabel spesifikasi di sel", 0, 6, status="usulan", belum=True),
            UseCase("UC-36", "Cek PFD, PFMEA, dan CP\nberdampingan", 0, 7),
            UseCase("UC-37", "Lihat diagram PFD", 0, 8, status="opsional"),
            UseCase("UC-31", "Mulai dari komposisi\nmodel lain", 1, 0, status="usulan"),
            Catatan("Sejak D-214: PFD diisi langsung per dokumen.\nPFMEA dan CP dirakit dari langkah PFD dan\nprocess template terbit (Compose from PFD,\nD-211 sampai D-213).", 1, 1.05, "UC-30"),
            Catatan("Tanda dicek diberikan pemegang V-2\n(D-65). Bagian PFD masih usulan (UX-04).", 1, 7, "UC-36"),
            Catatan("Diagram dibentuk dari langkah PFD,\nsimbol, dan disposisi NG; juga dicetak\nsebagai diagram A4 (D-219).", 1, 8.05, "UC-37"),
        ],
        asosiasi=[
            ("pen", "UC-30"),
            ("pen", "UC-32"),
            ("pen", "UC-33"),
            ("pen", "UC-34"),
            ("pen", "UC-35"),
            ("pen", "UC-38"),
            ("pen", "UC-39"),
            ("excel", "UC-33"),
            ("excel", "UC-39"),
            ("ppap", "UC-36"),
            ("user", "UC-37"),
        ],
        tergantung=[("UC-31", "UC-30", "extend")],
    )


def diagram_d():
    return Diagram(
        "U3-D-perubahan-revisi",
        "U3-D · Perubahan dan revisi",
        kiri=[Aktor("pen", "Penyusun", 2), Aktor("verif", "Verifikator", 5), Aktor("user", "Pengguna internal", 6)],
        kanan=[],
        elemen=[
            UseCase("UC-40", "Ajukan permintaan perubahan", 0, 0),
            UseCase("UC-44", "Jalankan yokoten", 0, 1),
            UseCase("UC-43", "Kerjakan draft revisi", 0, 2),
            UseCase("UC-45", "Putuskan yokoten\nper dokumen target", 0, 3),
            UseCase("UC-46", "Terapkan perubahan surut SQAM", 0, 4),
            UseCase("UC-41", "Verifikasi permintaan perubahan", 0, 5),
            UseCase("UC-47", "Lihat riwayat dan diff revisi", 0, 6),
            UseCase("UC-42", "Isi daftar periksa dampak", 1, 0, status="usulan"),
            Catatan("Draft revisi juga dibuat oleh UC-46 dan\noleh propagasi template UC-23 (R-CHG-03).\nRevisi yang berlaku tidak berubah.", 1, 1.75, "UC-43"),
            Catatan("Terapkan atau Sesuaikan membuat perubahan\nbaru untuk model target, lalu diverifikasi\nseperti biasa. Keputusan tidak bisa diubah\n(ASUMSI E-106). Alurnya: U7-6.", 1, 3.2, "UC-45"),
            Catatan("Verifikator: pemegang jabatan PE atau PL\nProject Group customer itu, atau APQP/PPAP\nController. Bukan pemohon (D-51, R-SEC-11).\nCatatan wajib.", 1, 5.2, "UC-41"),
        ],
        asosiasi=[
            ("pen", "UC-40"),
            ("pen", "UC-44"),
            ("pen", "UC-43"),
            ("pen", "UC-45"),
            ("pen", "UC-46"),
            ("verif", "UC-41"),
            ("user", "UC-47"),
        ],
        tergantung=[("UC-40", "UC-42", "include"), ("UC-44", "UC-43", "include")],
    )


def diagram_e():
    return Diagram(
        "U3-E-cetak-rilis",
        "U3-E · Cetak, tanda tangan, dan rilis",
        kiri=[
            Aktor("pen", "Penyusun", 1),
            Aktor("dokkon", "Dokumen kontrol", 4),
            Aktor("user", "Pengguna internal", 6),
            Aktor("viewer", "Viewer", 7.5),
        ],
        kanan=[Aktor("verif_k", "Verifikator", 2), Aktor("excel", "Microsoft Excel", 6, sistem=True)],
        elemen=[
            UseCase("UC-50", "Cetak untuk tanda tangan", 0, 0),
            UseCase("UC-51", "Catat dokumen dikembalikan", 0, 1, belum=True),
            UseCase("UC-58", "Review berkala set dokumen", 0, 2),
            UseCase("UC-52", "Catat rilis", 0, 3),
            UseCase("UC-53", "Cetak salinan terkendali", 0, 4, status="usulan"),
            UseCase("UC-55", "Lihat salinan yang\nharus ditarik", 0, 5, status="usulan", belum=True),
            UseCase("UC-54", "Ekspor Excel dan PDF", 0, 6),
            UseCase("UC-56", "Buka halaman verifikasi", 0, 7, status="saklar"),
            UseCase("UC-57", "Baca dokumen rilis", 0, 8),
            Catatan(
                "Tanggal rilis diisi otomatis saat cetak (D-59).\nTanda tangan basah di luar sistem, berurutan\nsesuai rute (D-49). Customer yang mengizinkan\nbisa memakai tanda tangan digital (D-198);\nuse case-nya belum ada di daftar (E-149).",
                1,
                0.65,
                "UC-50",
            ),
            Catatan(
                "Pencatat bukan penyusun (R-SEC-11). Tanpa\nscan bertanda tangan ditolak, kecuali tanda\ntangan digital sudah lengkap. Isi dibekukan\ndengan SHA-256 (R-REV-02). Alurnya: U7-3.",
                1,
                3.55,
                "UC-52",
            ),
            Catatan("QR opsional dan saat ini mati (D-62).\nAlurnya: U7-4.", 1, 7, "UC-56"),
            Catatan("Hanya revisi yang berlaku, dari snapshot;\ndraft tidak pernah tampil (D-195).", 1, 8, "UC-57"),
        ],
        asosiasi=[
            ("pen", "UC-50"),
            ("pen", "UC-51"),
            ("pen", "UC-58"),
            ("verif_k", "UC-58"),
            ("dokkon", "UC-52"),
            ("dokkon", "UC-53"),
            ("dokkon", "UC-55"),
            ("user", "UC-54"),
            ("excel", "UC-54"),
            ("viewer", "UC-56"),
            ("viewer", "UC-57"),
        ],
    )


def diagram_f():
    return Diagram(
        "U3-F-migrasi-ukuran",
        "U3-F · Migrasi, ukuran, dan import dari Excel",
        kiri=[
            Aktor("user", "Pengguna internal", 0),
            Aktor("pen", "Penyusun", 1),
            Aktor("mig", "Petugas migrasi", 3.5),
            Aktor("admin", "Admin", 6),
            Aktor("ppap", "PPAP Engineer", 8),
        ],
        kanan=[Aktor("excel", "Microsoft Excel", 7, sistem=True)],
        elemen=[
            UseCase("UC-64", "Lihat dasbor ukuran", 0, 0),
            UseCase("UC-65", "Lihat laporan kinerja\nPPAP Engineer", 0, 1),
            UseCase("UC-60", "Masukkan dokumen lama\nsebagai baseline", 0, 2),
            UseCase("UC-62", "Tautkan baris hasil tempel\nke template", 0, 3),
            UseCase("UC-63", "Verifikasi terhadap hardcopy\nbertanda tangan", 0, 4),
            UseCase("UC-61", "Bandingkan dengan Excel lama", 0, 5, status="usulan"),
            UseCase("UC-66", "Import akun dari Excel", 0, 6),
            UseCase("UC-67", "Import customer dan model\ndari Excel", 0, 7),
            UseCase("UC-68", "Import nama proses dan alias\ndari Excel", 0, 8),
            UseCase("UC-69", "Import isi process template\ndari Excel", 0, 9),
            Catatan("Juga dilihat PPAP Engineer Supervisor dan\nManager (hak L-5). Minggu Jumat sampai\nKamis, bulan, dan tahun (D-197).", 1, 1, "UC-65"),
            Catatan("Orang kedua, bukan yang memasukkan; scan\nhardcopy opsional (D-186). Hanya saat\nMigration mode menyala (R-MIG-06, D-177).\nHasilnya Released (migrated).", 1, 3.6, "UC-63"),
        ],
        asosiasi=[
            ("user", "UC-64"),
            ("pen", "UC-65"),
            ("mig", "UC-60"),
            ("mig", "UC-62"),
            ("mig", "UC-63"),
            ("mig", "UC-61"),
            ("excel", "UC-61"),
            ("admin", "UC-66"),
            ("excel", "UC-66"),
            ("ppap", "UC-67"),
            ("ppap", "UC-68"),
            ("ppap", "UC-69"),
            ("excel", "UC-67"),
            ("excel", "UC-68"),
            ("excel", "UC-69"),
        ],
    )


def diagram_g():
    return Diagram(
        "U3-G-integrasi",
        "U3-G · API integrasi untuk aplikasi lain (Tahap 9) dan web ECR (D-193)",
        kiri=[
            Aktor("admin", "Admin", 0),
            Aktor("apps", "Aplikasi internal lain", 2, sistem=True),
            Aktor("ecr", "Web ECR", 4, sistem=True),
        ],
        kanan=[Aktor("verif_k", "Verifikator", 3.5)],
        elemen=[
            UseCase("UC-80", "Kelola service account\ndan token", 0, 0),
            UseCase("UC-81", "Baca data rilis lewat API", 0, 1),
            UseCase("UC-83", "Ekspor data secara asinkron", 0, 2),
            UseCase("UC-82", "Kirim usulan perubahan\nlewat API", 0, 3),
            UseCase("UC-87", "Kirim permintaan ECR\nuntuk satu set dokumen", 0, 4),
            Catatan("Scope, customer yang diizinkan, jaringan,\ndan masa berlaku; token tampil sekali\n(R-API-04).", 1, 0, "UC-80"),
            Catatan("Menjadi permintaan perubahan yang menunggu\nverifikasi manusia. Tidak ada verifikasi,\napproval, atau rilis lewat API ini (R-API-07).\nAlurnya: U7-5.", 1, 1.65, "UC-82"),
            Catatan("Web ECR adalah aplikasi internal lain\n(generalisasi di U3-0), jadi juga boleh\nmemakai UC-81 bila scope tokennya cukup.", 1, 5.2, "UC-87"),
        ],
        asosiasi=[
            ("admin", "UC-80"),
            ("apps", "UC-81"),
            ("apps", "UC-83"),
            ("apps", "UC-82"),
            ("ecr", "UC-87"),
            ("verif_k", "UC-82"),
            ("verif_k", "UC-87"),
        ],
        tergantung=[("UC-87", "UC-82", "include")],
    )


def diagram_h():
    return Diagram(
        "U3-H-notifikasi",
        "U3-H · Email notifikasi (D-194)",
        kiri=[Aktor("user", "Pengguna internal", 0.5), Aktor("admin", "Admin", 2)],
        kanan=[Aktor("admin_k", "Admin", 0), Aktor("m365", "Microsoft 365", 1.5, sistem=True)],
        elemen=[
            UseCase("UC-70", "Isi alamat email sendiri", 0, 0),
            UseCase("UC-72", "Terima email saat ada\nyang menunggu saya", 0, 1),
            UseCase("UC-71", "Atur email notifikasi\ndan lihat kotak keluar", 0, 2),
        ],
        asosiasi=[
            ("user", "UC-70"),
            ("admin_k", "UC-70"),
            ("user", "UC-72"),
            ("m365", "UC-72"),
            ("admin", "UC-71"),
            ("m365", "UC-71"),
        ],
        catatan_bebas=(
            "UC-72, peristiwa yang dikirim: perubahan diajukan, diterima, atau ditolak; scan siap rilis; revisi terbit;\n"
            "form menunggu persetujuan; yokoten; dokumen lama menunggu verifikasi; token segera kedaluwarsa.\n"
            "Saklar per peristiwa diatur Admin (UC-71); server email diatur IT di pengaturan server."
        ),
    )


def diagram_i():
    return Diagram(
        "U3-I-masa-depan",
        "U3-I · Masa depan: portal customer (Tahap 10, ditunda D-192)",
        kiri=[
            Aktor("cust", "Customer user", 0, masa_depan=True),
            Aktor("pen", "Penyusun", 1),
            Aktor("admin", "Admin", 2),
        ],
        kanan=[Aktor("cek_k", "Pengecek", 1), Aktor("dokkon_k", "Dokumen kontrol", 2)],
        elemen=[
            UseCase("UC-84", "Lihat dan unduh dokumen\ndi portal", 0, 0, status="masa depan"),
            UseCase("UC-85", "Beri izin tampil", 0, 1, status="masa depan"),
            UseCase("UC-86", "Kelola kebijakan publikasi\ncustomer", 0, 2, status="masa depan"),
            Catatan("Hanya dokumen rilis milik customer itu\n(R-POR-08). Semua use case di sini ditunda\n(D-192) dan digambar abu-abu (R-UML-06).", 1, 0, "UC-84"),
        ],
        asosiasi=[
            ("cust", "UC-84"),
            ("pen", "UC-85"),
            ("cek_k", "UC-85"),
            ("admin", "UC-86"),
            ("dokkon_k", "UC-86"),
        ],
    )


def main():
    os.makedirs(FOLDER, exist_ok=True)
    berkas = [gambar_aktor()]
    for buat in (diagram_a, diagram_b, diagram_c, diagram_d, diagram_e, diagram_f, diagram_g, diagram_h, diagram_i):
        berkas.append(gambar_diagram(buat()))
    for b in berkas:
        print("SVG:", os.path.relpath(b))
    if "--tanpa-png" not in sys.argv:
        ke_png(berkas)


if __name__ == "__main__":
    main()
