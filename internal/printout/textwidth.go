package printout

// Lebar tulisan menurut huruf Arial Narrow (sesi Q2). Lembar lain memakai
// perkiraan rata-rata (linesOf di plan.go), yang membuat baris lebih longgar.
// QCPC memakai lebar setiap huruf, supaya tinggi barisnya sama dengan form
// aslinya.

import (
	"math"
	"strings"
)

// arialWidths: lebar huruf Arial dari spasi sampai "~", dalam seperseribu
// ukuran huruf. Arial Narrow 0,82 kalinya.
var arialWidths = [...]float64{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, // spasi sampai /
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, // 0 sampai ?
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, // @ sampai O
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, // P sampai _
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, // ` sampai o
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, // p sampai ~
}

// narrowSpare: ruang lebih, karena browser dan Excel membulatkan lebar huruf.
const narrowSpare = 1.06

// boldWider: huruf tebal kira-kira sekian kali lebar huruf biasa.
const boldWider = 1.08

// narrowMM memberi lebar satu baris tulisan Arial Narrow seukuran font point.
func narrowMM(s string, font float64) float64 {
	sum := 0.0
	for _, r := range s {
		switch {
		case r >= ' ' && r <= '~':
			sum += arialWidths[r-' ']
		case r == '→' || r == '…':
			sum += 1000
		case r >= 0x2E80: // huruf Jepang dan Cina selebar ukuran hurufnya
			sum += 1000 / 0.82
		default:
			sum += 667
		}
	}
	return sum / 1000 * 0.82 * narrowSpare * font * ptMM
}

// narrowLines membungkus tulisan per kata menjadi baris selebar widthMM. Kata
// yang lebih panjang dari satu baris dipotong.
func narrowLines(text string, widthMM, font float64) []string {
	var out []string
	for _, part := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(part) {
			switch {
			case line != "" && narrowMM(line+" "+word, font) <= widthMM:
				line += " " + word
				continue
			case line != "":
				out = append(out, line)
			}
			line = word
			for narrowMM(line, font) > widthMM {
				n := cutAt(line, widthMM, font)
				if n >= len(line) {
					break
				}
				out, line = append(out, line[:n]), line[n:]
			}
		}
		out = append(out, line)
	}
	return out
}

// cutAt memberi panjang awal kata (byte) yang muat di widthMM, paling sedikit
// satu huruf.
func cutAt(word string, widthMM, font float64) int {
	fits := 0
	for i := range word {
		switch {
		case i == 0:
			continue
		case narrowMM(word[:i], font) <= widthMM:
			fits = i
			continue
		case fits == 0:
			return i
		}
		return fits
	}
	if fits == 0 {
		return len(word) // satu huruf saja
	}
	return fits
}

// narrowLineMM: jarak antar baris tulisan.
func narrowLineMM(font float64) float64 { return font * ptMM * 1.22 }

// narrowHeight memberi tinggi tulisan selebar widthMM, tanpa jarak ke tepi sel;
// most membatasi jumlah barisnya (0 berarti tanpa batas).
func narrowHeight(text string, widthMM, font float64, most int) float64 {
	n := len(narrowLines(text, widthMM, font))
	if most > 0 {
		n = min(n, most)
	}
	return math.Max(1, float64(n)) * narrowLineMM(font)
}
