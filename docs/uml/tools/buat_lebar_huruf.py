"""Membuat tabel lebar huruf untuk penggambar diagram (gambar_u3.py, gambar_u7.py).

Penggambar diagram tidak memakai paket tambahan, jadi lebar teks dihitung dari
tabel ini, bukan dari font secara langsung. Skrip ini hanya perlu dijalankan
lagi bila hurufnya diganti. Butuh Pillow dan font Inter (dicek di container
cloud: Pillow 13.0.0, Inter dari paket fonts-inter).

    python docs/uml/tools/buat_lebar_huruf.py /usr/share/fonts/opentype/inter

Hasilnya menimpa docs/uml/tools/lebar_huruf.py.
"""

import os
import sys

from PIL import ImageFont

# Huruf yang dipakai di diagram: ASCII, Latin-1, dan beberapa tanda baca.
CHARS = [chr(c) for c in range(32, 127)] + [chr(c) for c in range(160, 256)]
CHARS += list("–—·«»→←↔✓…‘’“”•≤≥×≠▸")

GAYA = {
    "regular": "Inter-Regular.otf",
    "semibold": "Inter-SemiBold.otf",
    "italic": "Inter-Italic.otf",
}


def main():
    folder = sys.argv[1] if len(sys.argv) > 1 else "/usr/share/fonts/opentype/inter"
    out = os.path.join(os.path.dirname(os.path.abspath(__file__)), "lebar_huruf.py")
    lines = [
        '"""Lebar huruf Inter per 1000 satuan em. Dibuat oleh buat_lebar_huruf.py, jangan diedit tangan."""',
        "",
    ]
    for nama, berkas in GAYA.items():
        font = ImageFont.truetype(os.path.join(folder, berkas), 1000)
        lines.append(f"{nama.upper()} = {{")
        for ch in CHARS:
            lines.append(f"    {ord(ch)}: {round(font.getlength(ch))},")
        lines.append("}")
        lines.append("")
    with open(out, "w", encoding="utf-8", newline="\n") as f:
        f.write("\n".join(lines))
    print("ditulis:", out)


if __name__ == "__main__":
    main()
