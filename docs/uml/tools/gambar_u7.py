"""Menggambar sequence diagram U7 sebagai SVG dan PNG, tanpa PlantUML atau Mermaid.

Isi setiap diagram ditulis sebagai daftar langkah di bagian bawah file ini,
diambil dari kode (D-80: UML mengikuti kode), dengan rujukan aturan brief.
Pesan menyebut endpoint (kontrak U10) dan tabel (ERD U8), bukan nama fungsi
Go, karena tim IT membangun versinya sendiri (R-UML-02). Jalankan dari root repo:

    python docs/uml/tools/gambar_u7.py

Hasilnya di docs/uml/gambar/U7-*.svg dan .png.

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

VERSI = "draft 0.27, 16 Desember 2026"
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


def u7_1():
    peserta = [Peserta("pen", "Penyusun", "pemegang E-1", True), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        pesan("pen", "web", "Numbers: pilih customer, jenis dokumen,\nrevisi awal; tekan Register"),
        sendiri("web", "buat Idempotency-Key baru (UUID)\nuntuk pendaftaran ini"),
        pesan("web", "api", "`POST /api/v1/document-numbers\n`Idempotency-Key: <uuid>", mulai=True),
        sendiri("api", "sesi dari cookie; periksa izin E-1 untuk\ncustomer ini (R-SEC-09); gagal: 403"),
        pesan("api", "db", "baca pengaturan nomor (pola, digit revisi);\ncek customer aktif, jenis dokumen, revisi, kunci"),
        balas("db", "api", "pengaturan; isian salah: 422", selesai=False),
        sendiri("api", "hash permintaan = SHA-256 dari\ncustomer, jenis, dan revisi awal"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci baris customer (SELECT ... FOR SHARE),\nbaca kode customer yang berlaku (R-POR-01)"),
        balas("db", "api", "kode customer; customer nonaktif ditolak", selesai=False),
        catatan("Kunci customer selalu langkah pertama,\nsupaya tidak deadlock dengan ganti kode\ncustomer (ASUMSI E-69).", "db"),
        pesan("api", "db", "INSERT number_batches (akun, kunci, hash)\nON CONFLICT (akun, kunci) DO NOTHING"),
        catatan("Permintaan kembar dengan kunci yang sama\nmenunggu di sini sampai yang pertama\nCOMMIT, lalu tidak mendapat baris.", "db"),
        mulai("alt", "baris batch tersimpan: kunci baru", "api", "db"),
        pesan("api", "db", "naikkan penghitung: INSERT number_counters\nON CONFLICT DO UPDATE SET last_value = last_value + 1"),
        balas("db", "api", "urutan berikutnya", selesai=False),
        catatan(
            "Baris penghitung terkunci sampai COMMIT, jadi pendaftaran\nlain untuk customer dan jenis yang sama menunggu: tidak ada\nnomor ganda. ROLLBACK mengembalikan penghitung: tidak ada\nlubang. Bukan sequence PostgreSQL (R-NUM-03).",
            "api",
            "db",
        ),
        sendiri("api", "bentuk nomor dari pola: awalan, kode\ncustomer, urutan (misalnya SC-KT-001);\nurutan sudah penuh: 409"),
        pesan("api", "db", "INSERT document_numbers (nomor sebagai teks,\nstatus Reserved, R-NUM-02); nomor kembar: 409"),
        pesan("api", "db", "catat audit log: kunci rantai, hash entri\nsebelumnya, INSERT audit_log (R-SEC-03)"),
        pesan("api", "db", "COMMIT"),
        lain("tidak ada baris: kunci sudah dipakai akun ini"),
        pesan("api", "db", "ROLLBACK (tidak ada yang berubah)"),
        akhir(),
        akhir(),
        mulai("alt", "kunci baru", "web", "api"),
        balas("api", "web", "201 Created: nomor baru (Reserved)", selesai=False),
        lain("kunci lama, hash sama (kirim ulang)"),
        balas("api", "web", "200 OK: nomor yang sama seperti dulu", selesai=False),
        lain("kunci lama, hash berbeda"),
        balas("api", "web", "422: kunci dipakai untuk permintaan lain"),
        akhir(),
        balas("web", "pen", "tampilkan nomor di register", selesai=False),
        catatan(
            "Daftar sebagai set (UC-11, POST /api/v1/document-numbers/sets) memakai alur\nyang sama: PFD, PFMEA, dan CP mendapat satu nomor berjalan, dan nomor yang\ndilewati dicatat Skipped (R-NUM-05). Kunci idempoten berlaku per akun (ASUMSI E-63).",
            "pen",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-1-alokasi-nomor",
        "U7-1 · Alokasi nomor dokumen",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-10, UC-11 · R-NUM-01 sampai R-NUM-05, R-POR-01, R-SEC-03, R-API-13",
        peserta,
        langkah,
        "Sumber kode: internal/numbering/register.go, sql/queries (number_counters, number_batches), web/src/lib/api/client.ts (Idempotency-Key)",
    )


def u7_2():
    peserta = [
        Peserta("ppap", "PPAP Engineer", "pemegang E-6", True),
        Peserta("verif", "Verifikator", "pemegang V-1", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("ppap", "web", "Process templates: pilih versi terbit;\nPropagate version N, lalu Preview"),
        pesan("web", "api", "`GET /api/v1/process-template-versions/{id}/propagation", mulai=True),
        sendiri("api", "periksa izin E-6"),
        pesan("api", "db", "baca versi (harus terbit) dan dokumen\nyang tertaut ke process template itu"),
        balas("db", "api", "versi dan dokumen tertaut", selesai=False),
        mulai("loop", "setiap dokumen tertaut", "api", "api"),
        sendiri("api", "rencanakan isi baru: baris ditambah, diubah,\ndihapus, dan konflik dengan perbedaan lokal"),
        akhir(),
        catatan("Dilewati: Detached, Pinned (kecuali\ncakupan all), tidak ada perubahan, atau\nsudah ada usulan yang sama (R-TPL-08).", "api"),
        balas("api", "web", "pratinjau dampak per dokumen"),
        pesan("ppap", "web", "pilih cakupan (following atau all), konflik\n(keep atau overwrite), alasan; Propagate"),
        catatan("Cakupan all wajib nomor revisi SQAM\ndan tanggal berlaku (R-TPL-09).", "ppap"),
        pesan("web", "api", "`POST /api/v1/process-template-versions/{id}/propagation", mulai=True),
        sendiri("api", "periksa izin E-6 dan isian"),
        mulai("critical", "satu transaksi", "api", "db"),
        sendiri("api", "ulangi pratinjau, kelompokkan\ndokumen per customer"),
        mulai("loop", "setiap customer", "api", "db"),
        pesan("api", "db", "INSERT changes (mekanisme template, Submitted)\ndan change_documents per dokumen terdampak"),
        pesan("api", "db", "audit change.created"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "satu perubahan per customer, menunggu verifikasi"),
        catatan("Belum ada dokumen yang berubah: hasil propagasi\nadalah perubahan, bukan edit langsung (R-TPL-06).", "ppap", "web"),
        pesan("verif", "web", "Changes: buka CHG-nnnn; tulis catatan;\nAccept atau Reject"),
        pesan("web", "api", "`POST /api/v1/changes/{id}/verification", mulai=True),
        sendiri(
            "api",
            "izin V-1 untuk customer; catatan wajib;\nbukan pemohon (R-SEC-11); memegang jabatan\nPE atau PL Project Group customer, atau\nAPQP/PPAP Controller (D-51, D-54)",
        ),
        mulai("critical", "satu transaksi", "api", "db"),
        mulai("alt", "Accept", "api", "db"),
        pesan("api", "db", "UPDATE changes: Accepted, verifikator, catatan"),
        mulai("loop", "setiap dokumen terdampak, urut ID", "api", "db"),
        pesan("api", "db", "kunci dokumen; ambil draft terbuka, atau buat\nrevisi berikutnya sebagai draft (R-CHG-03)"),
        sendiri("api", "terapkan isi template ke draft\n(keep atau overwrite)"),
        pesan("api", "db", "simpan baris draft dan hasil per dokumen; audit\nchange.template_applied, document.draft_opened"),
        akhir(),
        pesan("api", "db", "audit change.accepted"),
        lain("Reject"),
        pesan("api", "db", "UPDATE changes: Rejected; audit change.rejected"),
        akhir(),
        pesan("api", "db", "COMMIT"),
        akhir(),
        balas("api", "web", "200: status perubahan dan draft yang dibuka"),
        catatan(
            "Revisi terbit tidak pernah ditulis ulang; isi baru hanya masuk ke draft (R-TPL-07).\nDraft lalu dicetak, ditandatangani, dan dirilis seperti biasa (U7-3).",
            "verif",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-2-propagasi-template",
        "U7-2 · Propagasi versi process template",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-23, UC-41, UC-43 · R-TPL-06 sampai R-TPL-09, R-CHG-03, D-51",
        peserta,
        langkah,
        "Sumber kode: internal/change/propagation.go (pratinjau dan propagasi), internal/change/verify.go (verifikasi dan draft), internal/document (rencana dan terapkan template)",
    )


def u7_3():
    peserta = [
        Peserta("pen", "Penyusun", "pemegang E-5", True),
        Peserta("dok", "Dokumen kontrol", "pemegang E-7", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
        Peserta("file", "Penyimpanan berkas", "folder ATTACHMENT_DIR\ndan ClamAV"),
    ]
    langkah = [
        pesan("pen", "web", "dokumen draft: Print; revisi draft,\ntujuan For signature, PDF"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/print\n`{revision, purpose: signature, format: pdf}", mulai=True),
        pesan("api", "db", "baca dokumen, info revisi, dan tanda tangan\ndigital revisi itu"),
        balas("db", "api", "revisi draft", selesai=False),
        sendiri("api", "izin menurut tujuan: For signature = E-5;\ndraft hanya Draft atau For signature (R-PRT-04)"),
        pesan("api", "db", "snapshot isi draft saat ini"),
        balas("db", "api", "snapshot dan SHA-256-nya", selesai=False),
        sendiri("api", "snapshot wajib punya rute approval,\nkalau tidak ditolak (R-APR-09, D-116)"),
        mulai("opt", "QR menyala (D-62, bawaannya mati)", "api", "api"),
        sendiri("api", "gambar QR berisi <alamat web>/verify?id=<revisi>"),
        akhir(),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "isi tanggal rilis = hari ini, WIB (D-59)"),
        pesan("api", "db", "INSERT print log (tujuan, SHA-256);\naudit document.printed; COMMIT"),
        akhir(),
        sendiri("api", "bangun cetakan: cover, kepala form, kotak tanda\ntangan dari rute; PDF lewat Chrome/Edge (R-PRT-01)"),
        balas("api", "web", "200: berkas PDF"),
        balas("web", "pen", "unduh, lalu cetak di kertas", selesai=False),
        catatan(
            "Di luar sistem: approver menandatangani cetakan basah,\nberurutan sesuai rute (D-49). Kertas bertanda tangan\ndiserahkan ke dokumen kontrol dan discan.",
            "pen",
            "dok",
        ),
        pesan("dok", "web", "Revisions: Upload the signed scan\n(PDF, PNG, atau JPEG)"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/scan (multipart)", mulai=True),
        sendiri("api", "izin E-7; dokumen harus draft;\njenis berkas diperiksa"),
        pesan("api", "file", "simpan berkas (paling besar 30 MB,\nASUMSI E-109) dan pindai antivirus", mulai=True),
        balas("file", "api", "SHA-256 berkas; terinfeksi atau\npemindai tidak tersedia: ditolak"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; simpan scan di draft terbuka;\naudit document.scan_uploaded; COMMIT"),
        akhir(),
        balas("api", "web", "201: scan tersimpan"),
        pesan("dok", "web", "Record release of revision N"),
        pesan("web", "api", "`POST /api/v1/documents/{id}/release", mulai=True),
        sendiri("api", "periksa izin E-7"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; status harus draft; bukan baseline\nmigrasi yang belum diverifikasi"),
        sendiri("api", "pencatat bukan penyusun draft (R-SEC-11)"),
        pesan("api", "db", "baca draft terbuka; bentuk snapshot\ndan SHA-256-nya"),
        mulai("alt", "tanda tangan digital lengkap (D-198)", "api", "db"),
        sendiri("api", "SHA-256 isi yang ditandatangani\nharus sama dengan snapshot"),
        lain("tanda tangan basah"),
        sendiri("api", "scan wajib ada; kalau tidak:\n\"Upload the signed scan\""),
        akhir(),
        pesan("api", "db", "revisi menjadi Released (snapshot, SHA-256,\npencatat); dokumen Released; audit\ndocument.released; COMMIT"),
        akhir(),
        catatan("Revisi terbit tidak bisa diubah: trigger\nmenolak UPDATE (R-REV-02).", "db"),
        balas("api", "web", "200: revisi N terbit"),
    ]
    return gambar_sequence(
        "U7-3-cetak-rilis",
        "U7-3 · Cetak untuk tanda tangan, unggah scan, dan catat rilis",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-50, UC-52, UC-54 · R-REV-02, R-REV-06, R-APR-09, R-PRT-01, R-PRT-04, R-SEC-11, D-59",
        peserta,
        langkah,
        "Sumber kode: internal/printout/service.go (Print, UploadScan), internal/document/release.go (Release), internal/storage (PutScanned)",
    )


def u7_4():
    peserta = [Peserta("view", "Viewer", "akun mana pun\ndengan hak L-1", True), p(BROWSER), p(SERVER), p(DB)]
    langkah = [
        catatan("Hanya bila QR dinyalakan di Document settings\n(D-62). QR tercetak di cover setiap cetakan.", "view", "web"),
        pesan("view", "web", "pindai QR di cetakan; buka\n/verify?id=<revisi>"),
        pesan("web", "api", "`GET /api/v1/session", mulai=True),
        balas("api", "web", "200 sesi, atau 401 bila belum login"),
        mulai("opt", "belum login (401)", "view", "api"),
        sendiri("web", "pindah ke /login?next=/verify?id=..."),
        pesan("view", "web", "login"),
        pesan("web", "api", "`POST /api/v1/session", mulai=True),
        balas("api", "web", "200, cookie sesi"),
        sendiri("web", "kembali ke alamat next; hanya alamat\ndi dalam web ini yang diterima"),
        akhir(),
        pesan("web", "api", "`GET /api/v1/verify/{revisionId}", mulai=True),
        sendiri("api", "lepas row-level security untuk bacaan ini\n(status revisi customer mana pun, D-32);\nID harus UUID, kalau tidak 404"),
        pesan("api", "db", "baca revisi: nomor, jenis, customer, status\nnomor, revisi yang berlaku, tanggal rilis, SHA-256"),
        balas("db", "api", "data revisi, atau tidak ada: 404", selesai=False),
        sendiri("api", "periksa izin L-1 untuk customer revisi itu"),
        mulai("alt", "nomor Void atau Obsolete", "api", "api"),
        sendiri("api", "status = void atau obsolete"),
        lain("revisi belum terbit"),
        sendiri("api", "status = draft"),
        lain("revisi ini adalah revisi yang berlaku"),
        sendiri("api", "status = effective"),
        lain("sudah ada revisi yang lebih baru"),
        sendiri("api", "status = superseded"),
        akhir(),
        balas("api", "web", "200: nomor, jenis, kode customer, revisi,\nstatus, tanggal rilis, SHA-256"),
        balas("web", "view", "tampilkan status (berlaku, digantikan,\natau dibatalkan) dan sidik jari SHA-256", selesai=False),
    ]
    return gambar_sequence(
        "U7-4-verifikasi-qr",
        "U7-4 · Verifikasi cetakan lewat QR",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-56 · R-APR-03, R-APR-16, D-62, R-SEC-01",
        peserta,
        langkah,
        "Sumber kode: internal/printout/service.go (Verify), web/src/routes/verify, web/src/routes/+layout.svelte dan web/src/lib/navigation.ts (login lalu kembali)",
    )


def u7_5():
    peserta = [
        Peserta("app", "Aplikasi lain", "misalnya web ECR\n(token service account)"),
        Peserta("api", "Server", "API /integration/v1\ndan /api/v1"),
        p(DB),
        p(BROWSER),
        Peserta("verif", "Verifikator", "pemegang V-1", True),
    ]
    langkah = [
        pesan("app", "api", "`POST /integration/v1/changes\n`Authorization: Bearer <token>\n`Idempotency-Key: <kunci>", mulai=True),
        sendiri("api", "cek awalan token; hitung hash token; cari token;\nbandingkan dengan waktu konstan"),
        mulai("alt", "token salah, dicabut, kedaluwarsa, akun nonaktif, atau di luar jaringan", "app", "db"),
        pesan("api", "db", "audit service_token.refused (bila tokennya dikenal)"),
        balas("api", "app", "401", selesai=False),
        lain("token sah"),
        pesan("api", "db", "catat waktu token terakhir dipakai"),
        sendiri("api", "scope changes:propose; kunci wajib (maks 200);\ncek source_application, on_behalf_of, alasan,\nrujukan; hash isi permintaan (SHA-256)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "kunci dokumen; cari permintaan lama\n(service account, kunci)"),
        mulai("alt", "kunci sudah pernah dipakai", "app", "db"),
        balas("api", "app", "hash sama: 200 dengan status lama;\nhash berbeda: 409 (tidak ada yang berubah)", selesai=False),
        lain("kunci baru"),
        pesan("api", "db", "baca revisi yang berlaku; customer harus\ndiizinkan untuk token ini, kalau tidak 404"),
        sendiri("api", "base_revision harus sama dengan revisi yang\nberlaku, kalau tidak 409 (R-API-11); operasi\nbaris dicek terhadap snapshot"),
        pesan("api", "db", "INSERT changes (mekanisme integrasi, pemicu\nmisalnya ECR) dan change_documents (seluruh set\nbila include_set, D-193)"),
        pesan("api", "db", "INSERT usulan (operasi baris) dan permintaan\nintegrasi (kunci, hash); audit change.proposed; COMMIT"),
        balas("api", "app", "201: change_id, status Submitted"),
        akhir(),
        akhir(),
        akhir(),
        mulai("loop", "sampai ada keputusan", "app", "api"),
        pesan("app", "api", "`GET /integration/v1/changes/{changeId}", mulai=True),
        balas("api", "app", "status perubahan"),
        akhir(),
        pesan("verif", "web", "buka perubahan; tulis catatan; Accept"),
        pesan("web", "api", "`POST /api/v1/changes/{id}/verification", mulai=True),
        sendiri("api", "izin V-1; bukan pemohon; bukan orang di\non_behalf_of (cocok login atau nama, R-API-09);\nmemegang jabatan verifikator (D-51)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "Accepted; buka draft per dokumen; terapkan operasi\nbaris ke draft (tanpa operasi: hanya ditandai\nditerapkan, D-193); audit change.proposal_applied\ndan change.accepted; COMMIT"),
        akhir(),
        balas("api", "web", "200: perubahan Accepted, draft terbuka"),
        catatan(
            "Dokumen tidak berubah sampai verifikator menerima. Tidak ada verifikasi, approval,\natau rilis lewat API integrasi (R-API-07). Draft dirilis seperti biasa (U7-3).",
            "app",
            "verif",
        ),
    ]
    return gambar_sequence(
        "U7-5-usulan-api",
        "U7-5 · Usulan perubahan lewat API integrasi",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-82, UC-87, UC-41 · R-API-04, R-API-07, R-API-09, R-API-11, D-193",
        peserta,
        langkah,
        "Sumber kode: internal/integration (Authenticate, Propose), internal/change/verify.go (verifikasi dan terapkan usulan), api/integration.yaml",
    )


def u7_6():
    peserta = [
        Peserta("pen", "pembuat : Penyusun", "hak E-3, customer sumber", True),
        Peserta("tgt", "pemilik target : Penyusun", "hak E-3, customer target", True),
        p(BROWSER),
        p(SERVER),
        p(DB),
    ]
    langkah = [
        pesan("pen", "web", "perubahan Accepted: Spread to other models;\npilih customer, group model, atau model;\nsaring proses atau teks; Find targets"),
        pesan("web", "api", "`POST /api/v1/yokoten-targets/search", mulai=True),
        sendiri("api", "izin E-3 untuk customer sumber; perubahan\nsumber harus Accepted; teks maks 200"),
        pesan("api", "db", "cari model target dan dokumennya: hanya customer\nyang boleh diajukan akun ini (D-118), tanpa model\nyang sudah ada di perubahan sumber"),
        balas("db", "api", "model dan dokumen target", selesai=False),
        balas("api", "web", "200: daftar target (tidak disimpan)"),
        pesan("pen", "web", "tulis alasan; buat yokoten"),
        pesan("web", "api", "`POST /api/v1/yokotens", mulai=True),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "INSERT yokoten (YKT-nnnn), target per model,\ndan dokumen per target; audit yokoten.created; COMMIT"),
        akhir(),
        balas("api", "web", "201: papan status yokoten"),
        catatan(
            "Yokoten memang lintas customer: row-level security dilepas untuk bacaan\nini, dan izin tetap diperiksa di setiap langkah (ASUMSI E-118).",
            "web",
            "db",
        ),
        pesan("tgt", "web", "Documents → Yokoten: pilih target;\nApply, Adapt, atau Not applicable"),
        pesan("web", "api", "`POST /api/v1/yokotens/{id}/targets/{targetId}/decision", mulai=True),
        sendiri("api", "izin E-3 untuk customer target; Not applicable\nwajib alasan (maks 500)"),
        mulai("critical", "satu transaksi", "api", "db"),
        pesan("api", "db", "baca target; keputusan harus masih kosong\n(keputusan tidak bisa diubah, ASUMSI E-106)"),
        mulai("opt", "Apply atau Adapt", "api", "db"),
        pesan("api", "db", "INSERT changes (mekanisme yokoten, rujukan\n\"YKT-nnnn · CHG-nnnn\") dan change_documents;\naudit change.created"),
        akhir(),
        pesan("api", "db", "simpan keputusan, orang, dan perubahannya;\naudit yokoten.decided; COMMIT"),
        akhir(),
        balas("api", "web", "200: papan status terbaru"),
        catatan(
            "Perubahan baru menunggu verifikasi (U7-2, bagian verifikasi), lalu draft dikerjakan dan dirilis (U7-3).\nPapan status per model: belum diputuskan, tidak berlaku, menunggu verifikasi, ditolak, di draft, terbit.",
            "pen",
            "db",
        ),
    ]
    return gambar_sequence(
        "U7-6-yokoten",
        "U7-6 · Yokoten ke model lain",
        f"Sequence diagram (UML 2.5.1) · paket UML {VERSI} · UC-44, UC-45 · R-CHG-04, D-40, D-118",
        peserta,
        langkah,
        "Sumber kode: internal/change/yokoten.go (CreateYokoten, Decide), web/src/lib/api/client.ts (searchYokotenTargets, createYokoten, decideYokotenTarget)",
    )


def main():
    os.makedirs(FOLDER, exist_ok=True)
    berkas = [buat() for buat in (u7_1, u7_2, u7_3, u7_4, u7_5, u7_6)]
    for b in berkas:
        print("SVG:", os.path.relpath(b))
    if "--tanpa-png" not in sys.argv:
        ke_png(berkas)


if __name__ == "__main__":
    main()
