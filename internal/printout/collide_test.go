package printout

// Sesi 3 perbaikan cetak: garis alur tidak boleh menembus simbol, konektor,
// atau tulisan (E-166, E-169). Test ini membaca SVG yang sudah jadi, bukan
// hitungan letaknya, jadi memeriksa yang benar-benar dilihat pembaca.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// box adalah satu benda di gambar: kotak, belah ketupat, lingkaran, atau
// tulisan. half: setengah lebar dan tinggi.
type box struct {
	name   string
	shape  string // rect, diamond, circle, ellipse, up, down, text
	x, y   float64
	hw, hh float64
}

// inside melaporkan apakah titik ada di dalam benda, sedikit di dalam tepinya.
func (b box) inside(x, y float64) bool {
	const edge = 0.12
	dx, dy := math.Abs(x-b.x), math.Abs(y-b.y)
	switch b.shape {
	case "circle":
		return math.Hypot(dx, dy) < b.hw-edge
	case "ellipse":
		return math.Hypot(dx/(b.hw-edge), dy/(b.hh-edge)) < 1
	case "diamond":
		return dx/b.hw+dy/b.hh < 1-2*edge/b.hh
	case "up": // segitiga berujung di atas
		return dy < b.hh-edge && dx/b.hw < (y-b.y+b.hh)/(2*b.hh)-2*edge/b.hh
	case "down": // segitiga berujung di bawah
		return dy < b.hh-edge && dx/b.hw < (b.y+b.hh-y)/(2*b.hh)-2*edge/b.hh
	}
	return dx < b.hw-edge && dy < b.hh-edge
}

type segment struct{ x1, y1, x2, y2 float64 }

// attr membaca satu atribut dari satu elemen SVG; "" bila tidak ada.
func attr(element, name string) string {
	_, rest, ok := strings.Cut(element, " "+name+`="`)
	if !ok {
		return ""
	}
	value, _, _ := strings.Cut(rest, `"`)
	return value
}

// readSVG membaca garis dan benda dari SVG alur. Tulisan di dalam simbol dan
// konektor tidak diambil, karena memang ada di dalamnya.
func readSVG(svg string) (lines []segment, boxes []box) {
	for _, e := range strings.Split(svg, "<") {
		kind, _, _ := strings.Cut(e, " ")
		n := func(name string) float64 {
			v, _ := strconv.ParseFloat(attr(e, name), 64)
			return v
		}
		switch kind {
		case "line":
			lines = append(lines, segment{n("x1"), n("y1"), n("x2"), n("y2")})
		case "circle":
			boxes = append(boxes, box{"konektor " + attr(e, "data-connector"), "circle", n("cx"), n("cy"), n("r"), n("r")})
		case "rect":
			name := attr(e, "data-symbol") + attr(e, "data-ng-box")
			boxes = append(boxes, box{"kotak " + name, "rect", n("x") + n("width")/2, n("y") + n("height")/2, n("width") / 2, n("height") / 2})
		case "path":
			if attr(e, "data-symbol") == "decision" {
				var top, right, bottom, left [2]float64
				fmt.Sscanf(attr(e, "d"), "M %f %f L %f %f L %f %f L %f %f Z", &top[0], &top[1], &right[0], &right[1], &bottom[0], &bottom[1], &left[0], &left[1])
				boxes = append(boxes, box{"inspeksi", "diamond", top[0], right[1], right[0] - top[0], right[1] - top[1]})
			}
		case "text":
			_, text, _ := strings.Cut(e, ">")
			if text != "NG" && !strings.Contains(e, "data-down") && !strings.Contains(e, "data-jump-label") && !strings.Contains(e, "data-section") {
				continue
			}
			font := n("font-size")
			b := box{"tulisan " + text, "text", n("x"), n("y"), float64(utf8.RuneCountInString(text)) * font * 0.33, font * 0.38}
			if attr(e, "text-anchor") != "middle" {
				b.x += b.hw
			}
			if attr(e, "dominant-baseline") != "central" {
				b.y -= b.hh
			}
			boxes = append(boxes, b)
		}
	}
	return lines, boxes
}

// collisions mencari garis yang menembus benda, garis yang saling memotong,
// dan benda yang saling menimpa.
func collisions(svg string) []string { return hits(readSVG(svg)) }

// hits mencari tabrakan di antara garis dan benda yang sudah terbaca.
func hits(lines []segment, boxes []box) []string {
	var out []string
	const steps = 60
	for _, l := range lines {
		for _, b := range boxes {
			if math.Max(l.x1, l.x2) < b.x-b.hw || math.Min(l.x1, l.x2) > b.x+b.hw || math.Max(l.y1, l.y2) < b.y-b.hh || math.Min(l.y1, l.y2) > b.y+b.hh {
				continue // jauh
			}
			for i := 0; i <= steps; i++ {
				t := float64(i) / steps
				if b.inside(l.x1+(l.x2-l.x1)*t, l.y1+(l.y2-l.y1)*t) && !inBox(l, b) {
					out = append(out, fmt.Sprintf("garis %.1f,%.1f ke %.1f,%.1f menembus %s di %.1f,%.1f", l.x1, l.y1, l.x2, l.y2, b.name, b.x, b.y))
					break
				}
			}
		}
	}
	for i, a := range lines {
		for _, b := range lines[i+1:] {
			if cross(a, b) || cross(b, a) {
				out = append(out, fmt.Sprintf("garis %v memotong garis %v", a, b))
			}
		}
	}
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			if overlap(a, b) {
				out = append(out, fmt.Sprintf("%s di %.1f,%.1f menimpa %s di %.1f,%.1f", a.name, a.x, a.y, b.name, b.x, b.y))
			}
		}
	}
	return out
}

// inBox: garis tegak di dalam kotak SCRAP dan NCP (predefined process).
func inBox(l segment, b box) bool {
	return b.shape == "rect" && l.x1 == l.x2 && math.Abs(math.Min(l.y1, l.y2)-(b.y-b.hh)) < 0.02 && math.Abs(math.Max(l.y1, l.y2)-(b.y+b.hh)) < 0.02
}

// cross: garis mendatar a memotong garis tegak b, bukan di ujung salah satunya.
func cross(a, b segment) bool {
	const edge = 0.3
	if a.y1 != a.y2 || b.x1 != b.x2 {
		return false
	}
	return math.Min(a.x1, a.x2)+edge < b.x1 && b.x1 < math.Max(a.x1, a.x2)-edge &&
		math.Min(b.y1, b.y2)+edge < a.y1 && a.y1 < math.Max(b.y1, b.y2)-edge
}

// overlap: satu benda menimpa benda lain, diperiksa dengan titik di dalam a.
func overlap(a, b box) bool {
	if math.Abs(a.x-b.x) > a.hw+b.hw || math.Abs(a.y-b.y) > a.hh+b.hh {
		return false
	}
	const n = 8
	for i := -n; i <= n; i++ {
		for j := -n; j <= n; j++ {
			x, y := a.x+a.hw*float64(i)/n, a.y+a.hh*float64(j)/n
			if a.inside(x, y) && b.inside(x, y) {
				return true
			}
		}
	}
	return false
}

// TestCollisionsFindsThem: pemeriksanya sendiri menemukan tabrakan yang
// dibuat sengaja, dan diam untuk gambar yang bersih.
func TestCollisionsFindsThem(t *testing.T) {
	circle := `<circle cx="10.00" cy="10.00" r="3.00" fill="#fff" data-connector="A"/>`
	line := func(x1, y1, x2, y2 float64) string {
		return fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#000"/>`, x1, y1, x2, y2)
	}
	for name, svg := range map[string]string{
		"garis lewat konektor":  circle + line(10, 0, 10, 20),
		"garis lewat tulisan":   `<text x="5.00" y="10.00" font-size="2.4" data-down="OK">OK</text>` + line(0, 9.2, 20, 9.2),
		"garis lewat inspeksi":  `<path d="M 10.00 5.00 L 20.00 10.00 L 10.00 15.00 L 0.00 10.00 Z" fill="#fff" data-symbol="decision"/>` + line(4, 0, 4, 20),
		"dua garis berpotongan": line(0, 5, 10, 5) + line(5, 0, 5, 10),
		"konektor menutupi OK":  circle + `<text x="9.00" y="11.00" font-size="2.4" data-down="OK">OK</text>`,
	} {
		if len(collisions(svg)) == 0 {
			t.Errorf("%s tidak ditemukan", name)
		}
	}
	if got := collisions(circle + line(10, 13, 10, 20) + line(5, 16, 10, 16)); len(got) != 0 {
		t.Errorf("gambar bersih dianggap bertabrakan: %v", got)
	}
}

// flowCase adalah satu alur uji: simbol setiap langkah dan lompatannya.
// jumps[i] adalah langkah tujuan langkah ke-i, atau -1.
type flowCase struct {
	jumps []int
	sizes []int // banyak baris Control Plan setiap langkah
	parts int   // banyak bagian per PCB
}

// step memberi langkah ke-i: setiap langkah ketiga inspeksi dengan NG, dan
// langkah yang melompat selalu inspeksi.
func (c flowCase) step(i int) Step {
	s := Step{Symbol: "process"}
	if i%3 == 1 {
		s = Step{Symbol: "decision", NG: []string{"scrap", "ncp", "rework"}[i%9/3]}
	}
	if to := c.jumps[i]; to >= 0 {
		s.Symbol, s.Jump, s.JumpLabel = "decision", fmt.Sprint(to+1), "ok"
		if to < i {
			s.JumpLabel = "no"
		}
	}
	return s
}

// diagrams menggambar alur itu sebagai PFD, sampai habis semua halamannya.
func (c flowCase) diagrams(height float64) []string {
	var steps []DiagramStep
	for part := range max(1, c.parts) {
		for i := range c.jumps {
			s := c.step(i)
			d := DiagramStep{Op: fmt.Sprint(i + 1), Name: "Solder Paste Printing", Symbol: s.Symbol, NG: s.NG, Jump: s.Jump, JumpLabel: s.JumpLabel}
			if i == 0 && c.parts > 1 {
				d.Section = fmt.Sprintf("MAIN BOARD LH AND RH %d", part+1)
			}
			steps = append(steps, d)
		}
	}
	var out []string
	for _, p := range DiagramLayout(steps, 190, height) {
		out = append(out, DiagramSVG(p, 190, height))
	}
	return out
}

// flows menggambar alur itu sebagai kolom Process Flow Control Plan.
func (c flowCase) flows() []string {
	sh := Sheet{FlowColumn: 0, OpColumn: 1, ProcessColumn: 2, Steps: map[string]Step{}}
	for _, f := range cpV1Fields() {
		sh.Columns = append(sh.Columns, Column{Label: f.Key, Width: defaultWidth(f)})
	}
	sh.Layout = Layout{Paper: "A3", Orientation: "landscape", FontSize: 7, MarginsMM: Margins{Top: 10, Right: 8, Bottom: 12, Left: 8}}
	add := func(section, op string, r Row) {
		sh.Rows, sh.Ops, sh.Processes, sh.Sections = append(sh.Rows, r), append(sh.Ops, op), append(sh.Processes, ""), append(sh.Sections, section)
	}
	for part := range max(1, c.parts) {
		section := ""
		if c.parts > 1 {
			section = fmt.Sprint("pcb", part)
			add(section, "", Row{Section: section})
			sh.Steps[stepKey(section, "")] = Step{}
		}
		for i := range c.jumps {
			op := fmt.Sprint(i + 1)
			sh.Steps[stepKey(section, op)] = c.step(i)
			for range c.sizes[i%len(c.sizes)] {
				add(section, op, Row{Cells: make([]string, len(sh.Columns))})
			}
		}
	}
	plan := BuildPlan(sh)
	var out []string
	for _, p := range pagesOf(sh, plan) {
		out = append(out, string(p.Flow))
	}
	return out
}

// check menggambar satu alur di PFD (kolom panjang dan pendek) dan di Control
// Plan, lalu melaporkan tabrakan pertamanya.
func (c flowCase) check(t *testing.T) bool {
	t.Helper()
	for name, pages := range map[string][]string{"PFD": c.diagrams(206), "PFD kolom pendek": c.diagrams(110), "Control Plan": c.flows()} {
		symbols := 0
		for p, svg := range pages {
			if got := collisions(svg); len(got) > 0 {
				t.Errorf("%s halaman %d, %+v:\n  %s", name, p+1, c, strings.Join(got, "\n  "))
				return false
			}
			// Pemeriksaannya hanya berarti bila gambarnya benar-benar terbaca.
			_, boxes := readSVG(svg)
			conns, labels := 0, 0
			for _, b := range boxes {
				switch {
				case b.name == "kotak process" || b.shape == "diamond":
					symbols++
				case b.shape == "circle":
					conns++
				case b.shape == "text":
					labels++
				}
			}
			if want := strings.Count(svg, "<circle"); conns != want {
				t.Errorf("%s: %d konektor terbaca dari %d", name, conns, want)
			}
			if want := strings.Count(svg, ">NG<") - strings.Count(svg, `="NG">NG<`) + strings.Count(svg, "data-down=") + strings.Count(svg, "data-jump-label=") + strings.Count(svg, "data-section="); labels != want {
				t.Errorf("%s: %d tulisan terbaca dari %d", name, labels, want)
			}
		}
		if want := len(c.jumps) * max(1, c.parts); symbols != want {
			t.Errorf("%s: %d simbol terbaca dari %d", name, symbols, want)
			return false
		}
	}
	return true
}

func noJumps(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = -1
	}
	return out
}

// TestNoCollisions mencoba setiap pasangan lompatan di alur 8 langkah, lalu
// alur acak yang lebih panjang dengan banyak lompatan, langkah pendek, dan
// beberapa bagian per PCB. Kasus pemilik (AOI meloncati VMI, 2nd side kembali
// ke Loading) termasuk di dalamnya.
func TestNoCollisions(t *testing.T) {
	const n = 8
	failed := 0
	run := func(c flowCase) {
		if failed < 5 && !c.check(t) {
			failed++
		}
	}
	for a := 0; a < n; a++ {
		for b := a; b < n; b++ {
			for toA := 0; toA < n; toA++ {
				for toB := 0; toB < n; toB++ {
					if toA == a || toB == b || a == b && toA != toB {
						continue
					}
					c := flowCase{jumps: noJumps(n), sizes: []int{1, 2}}
					c.jumps[a], c.jumps[b] = toA, toB
					run(c)
				}
			}
		}
	}
	rnd := rand.New(rand.NewSource(1))
	for range 600 {
		c := flowCase{jumps: noJumps(6 + rnd.Intn(20)), sizes: []int{1 + rnd.Intn(4), 1, 1 + rnd.Intn(6)}, parts: rnd.Intn(4)}
		for range rnd.Intn(6) {
			if from, to := rnd.Intn(len(c.jumps)), rnd.Intn(len(c.jumps)); from != to {
				c.jumps[from] = to
			}
		}
		run(c)
	}
}
