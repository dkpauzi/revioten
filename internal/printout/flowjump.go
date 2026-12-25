package printout

// Lompatan di Process Flow (D-227, E-147). Langkah PFD bisa menuju langkah
// lain selain langkah berikutnya: maju (OK dari AOI langsung ke ICT, melewati
// VMI) atau mundur (No di Finish 2nd side kembali ke Loading PCB). Field PFD-nya
// Jump to (nomor langkah) dan Jump label (ok, ng, yes, no).
//
// Kiri garis alur untuk kotak NG, kanan untuk lompatan. Garis lompatan
// bergabung ke garis alur sedikit di atas simbol tujuan, supaya sudut kanan
// simbol tujuan tetap bebas untuk lompatannya sendiri. Bentuk gambarnya
// dihitung sekali sebagai daftar bagian (jumpPart), lalu digambar ke SVG
// (pratinjau, PDF) dan ke shape Excel dengan ukuran yang sama.
//
// Lompatan menjadi garis hanya bila jalurnya bebas; selain itu sepasang
// konektor huruf (jumpLanes, dipakai kolom Process Flow dan diagram PFD).
// Beberapa lompatan ke langkah yang sama memakai satu huruf.

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
)

// Jarak lompatan dari pusat garis alur Control Plan, dalam milimeter.
const (
	jumpLaneMM = 9.5  // garis tegak lompatan, di kanan ujung belah ketupat (7 mm)
	jumpConnMM = 11.6 // pusat konektor lompatan
	jumpFarMM  = 99   // di luar konektor tidak ada ruang untuk garis
	jumpJoinMM = 1.5  // garis lompatan bergabung sejauh ini di atas simbol tujuan
	jumpFontMM = 2.2
)

// jump adalah satu lompatan dari langkah ke-From ke langkah ke-To.
type jump struct{ From, To int }

// jumpRoom adalah ruang garis lompatan di kanan alur, dalam milimeter dari
// pusat alur.
type jumpRoom struct {
	Back    bool    // lompatan mundur boleh menjadi garis
	Written bool    // lompatan yang bukan garis ditulis di langkah asalnya, tanpa konektor di langkah tujuannya (lembar depan QCPC)
	Near    float64 // jalur pertama
	Far     float64 // jalur pertama di luar konektor lompatan
	Step    float64 // jarak antar jalur
	Limit   float64 // jalur terjauh
}

// jumpLanes memilih lompatan yang digambar sebagai garis dan memberi jarak
// jalurnya dari pusat alur, menurut langkah asalnya. Lompatan yang tidak ada
// di hasilnya menjadi konektor huruf: yang menyeberang kolom atau halaman
// (group), yang jalurnya habis, yang memotong garis lain, dan yang tujuannya
// sudah punya konektor masuk.
func jumpLanes(jumps []jump, group []int, room jumpRoom) map[int]float64 {
	// Garis masuk bergabung sedikit di atas simbol tujuan, jadi letaknya di
	// antara langkah tujuan dan langkah sebelumnya.
	enter := func(k int) float64 { return float64(k) - 0.4 }
	conn := map[int]bool{}
	for _, j := range jumps {
		if group[j.From] != group[j.To] || j.To < j.From && !room.Back {
			conn[j.From] = true
		}
	}
	// Lompatan pendek lebih dulu, supaya mendapat jalur yang dekat.
	order := slices.Clone(jumps)
	length := func(j jump) int { return max(j.From, j.To) - min(j.From, j.To) }
	slices.SortStableFunc(order, func(a, b jump) int { return length(a) - length(b) })

	// lane memberi jalur lompatan j di antara garis yang sudah ada; false bila
	// j harus menjadi konektor.
	type line struct {
		group  int
		lo, hi float64
		x      float64
	}
	lane := func(j jump, lines []line) (line, bool) {
		l := line{group: group[j.From], x: room.Near}
		l.lo, l.hi = min(float64(j.From), enter(j.To)), max(float64(j.From), enter(j.To))
		passes := func(k int, at float64) bool { return group[k] == l.group && l.lo <= at && at <= l.hi }
		for _, c := range jumps {
			if !conn[c.From] {
				continue
			}
			if c.To == j.To && !room.Written {
				return l, false
			}
			if passes(c.From, float64(c.From)) || !room.Written && passes(c.To, enter(c.To)) {
				l.x = max(l.x, room.Far)
			}
		}
		for _, o := range lines {
			if o.group != l.group || o.hi <= l.lo || l.hi <= o.lo {
				continue
			}
			if l.lo < o.lo && l.hi < o.hi || o.lo < l.lo && o.hi < l.hi {
				return l, false // berpotongan
			}
			l.x = max(l.x, o.x+room.Step)
		}
		return l, l.x <= room.Limit
	}
	// Setiap lompatan yang berubah menjadi konektor bisa menghalangi garis
	// lain, jadi jalurnya dihitung ulang dari awal sampai tidak ada yang
	// berubah lagi.
again:
	for {
		out := map[int]float64{}
		var lines []line
		for _, j := range order {
			if conn[j.From] {
				continue
			}
			l, ok := lane(j, lines)
			if !ok {
				conn[j.From] = true
				continue again
			}
			lines = append(lines, l)
			out[j.From] = l.x
		}
		return out
	}
}

// connectorLetters membagi huruf konektor menurut urutan muncul, untuk pindah
// kolom atau halaman (breaks: letaknya di antara langkah) dan untuk lompatan
// yang bukan garis. pos memberi letak satu langkah. Hasilnya huruf setiap
// breaks, dan huruf lompatan menurut langkah tujuannya.
func connectorLetters(breaks []float64, jumps []jump, lanes map[int]float64, pos func(int) float64) ([]string, map[int]string) {
	type event struct {
		at     float64
		brk    int // indeks di breaks; -1 untuk lompatan
		target int
	}
	var events []event
	for i, at := range breaks {
		events = append(events, event{at: at, brk: i})
	}
	for _, j := range jumps {
		if _, line := lanes[j.From]; !line {
			events = append(events, event{at: min(pos(j.From), pos(j.To)), brk: -1, target: j.To})
		}
	}
	slices.SortStableFunc(events, func(a, b event) int { return cmp.Compare(a.at, b.at) })
	atBreak, atTarget := make([]string, len(breaks)), map[int]string{}
	n := 0
	for _, e := range events {
		switch {
		case e.brk >= 0:
			atBreak[e.brk] = ConnectorLetter(n)
		case atTarget[e.target] == "":
			atTarget[e.target] = ConnectorLetter(n)
		default:
			continue // lompatan lain ke langkah yang sama
		}
		n++
	}
	return atBreak, atTarget
}

// jumpText memberi tulisan label lompatan dari kunci pilihannya.
func jumpText(key string) string {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "ok":
		return "OK"
	case "ng":
		return "NG"
	case "yes":
		return "Yes"
	case "no":
		return "No"
	}
	return ""
}

// oppositeJump memberi kunci label garis lurus ke bawah: lawan label lompatan.
func oppositeJump(key string) string {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "ok":
		return "ng"
	case "ng":
		return "ok"
	case "yes":
		return "no"
	case "no":
		return "yes"
	}
	return ""
}

// Jenis peringatan rencana halaman.
const (
	WarnJumpUnknown     = "jump_unknown"      // nomor tujuan tidak ada di PFD (di bagian yang sama)
	WarnJumpSelf        = "jump_self"         // langkah menuju dirinya sendiri
	WarnJumpNotDecision = "jump_not_decision" // lompatan di simbol selain Decision
	WarnFlowNarrow      = "flow_narrow"       // kolom Process Flow lebih sempit dari minFlowWidthMM
)

// PlanWarning adalah satu hal yang perlu diperiksa penyusun sebelum mencetak.
type PlanWarning struct {
	Kind      string
	Operation string  // langkah yang punya lompatan
	Target    string  // nomor tujuan lompatan
	WidthMM   float64 // flow_narrow: lebar kolom sekarang
}

// jumpWarnings memeriksa lompatan setiap langkah: tujuan harus ada di bagian
// yang sama, bukan langkah itu sendiri, dan simbolnya Decision.
func jumpWarnings(ops, sec []string, steps map[string]Step) []PlanWarning {
	var flowing []opGroup
	for _, g := range opGroups(ops) {
		if g.op != "" {
			flowing = append(flowing, g)
		}
	}
	var out []PlanWarning
	seen := map[string]bool{}
	for k, g := range flowing {
		key := stepKey(sectionAt(sec, g.start), g.op)
		step, _ := stepOf(steps, sectionAt(sec, g.start), g.op)
		target := strings.TrimSpace(step.Jump)
		if target == "" || seen[key] {
			continue
		}
		seen[key] = true
		w := PlanWarning{Operation: g.op, Target: target}
		switch {
		case target == g.op:
			w.Kind = WarnJumpSelf
		case jumpTarget(flowing, k, target, sec) < 0:
			w.Kind = WarnJumpUnknown
		case step.Symbol != "decision":
			w.Kind = WarnJumpNotDecision
		default:
			continue
		}
		out = append(out, w)
	}
	return out
}

// jumpPart adalah satu bagian gambar lompatan. Kind: "line" (garis), "arrow"
// (garis berkepala panah di ujung kedua), "conn" (konektor berpusat di X1,
// Y1), "label" (tulisan berpusat di X1, Y1).
type jumpPart struct {
	Kind           string
	X1, Y1, X2, Y2 float64
	Text           string
}

// jumpEnd adalah ujung lompatan di simbol tujuannya: pusat dan setengah ukuran
// simbol, dan tinggi JoinY tempat lompatan bergabung ke garis alur.
type jumpEnd struct {
	X, Y, HalfW, HalfH float64
	JoinY              float64
	Start              bool // langkah pertama: tidak ada garis alur dari atas
	Busy               bool // sisi kanan simbol dipakai lompatannya sendiri
}

// atY memberi tinggi garis mendatar yang masuk. Langkah pertama dimasuki dari
// sisi kanannya, karena tidak ada garis alur untuk digabung.
func (e jumpEnd) atY() float64 {
	if e.Start && !e.Busy {
		return e.Y
	}
	return e.JoinY
}

// parts menggambar garis masuk mulai dari x di kanan.
func (e jumpEnd) parts(x float64) []jumpPart {
	switch {
	case !e.Start:
		return []jumpPart{{Kind: "arrow", X1: x, Y1: e.JoinY, X2: e.X, Y2: e.JoinY}}
	case !e.Busy:
		return []jumpPart{{Kind: "arrow", X1: x, Y1: e.Y, X2: e.X + e.HalfW, Y2: e.Y}}
	}
	return []jumpPart{{Kind: "line", X1: x, Y1: e.JoinY, X2: e.X, Y2: e.JoinY}, {Kind: "arrow", X1: e.X, Y1: e.JoinY, X2: e.X, Y2: e.Y - e.HalfH}}
}

// labelSide: label konektor keluar ada di atasnya (-1), atau di bawahnya (1)
// bila di atasnya sudah ada konektor masuk.
func labelSide(jumpIn string) float64 {
	if jumpIn != "" {
		return 1
	}
	return -1
}

// cpJumpParts menghitung gambar lompatan satu halaman Control Plan. ys: pusat
// setiap simbol, cx: pusat garis alur, u: mengubah milimeter ke satuan ys
// (identitas untuk SVG, piksel untuk Excel).
func cpJumpParts(page PlanPage, ys []float64, cx float64, u func(float64) float64) []jumpPart {
	var out []jumpPart
	half := func(i int) (float64, float64) {
		w, h := flowSize(page.Nodes[i].Symbol)
		return u(w) / 2, u(h) / 2
	}
	// joinY: tempat garis lompatan bergabung ke garis alur di atas simbol i.
	joinY := func(i int) float64 {
		_, hh := half(i)
		top := ys[i] - hh
		above := 0.0
		switch {
		case page.Nodes[i].Start:
			above = ys[i] - u(page.Nodes[i].centerMM()) // atas baris: tidak ada alur dari atas
		case i > 0:
			_, ph := half(i - 1)
			above = ys[i-1] + ph
		case page.In != "":
			above = u(connEdgeMM + connRMM)
		}
		return top - math.Min(u(jumpJoinMM), (top-above)/2)
	}
	r := u(connRMM)
	enter := func(i int) jumpEnd {
		n := page.Nodes[i]
		wh, hh := half(i)
		return jumpEnd{X: cx, Y: ys[i], HalfW: wh, HalfH: hh, JoinY: joinY(i), Start: n.Start, Busy: n.Jump != "" || n.JumpOut != ""}
	}
	for _, l := range page.Lines {
		wh, _ := half(l.From)
		y, lane, end := ys[l.From], cx+u(jumpLaneMM), enter(l.To)
		out = append(out,
			jumpPart{Kind: "line", X1: cx + wh, Y1: y, X2: lane, Y2: y},
			jumpPart{Kind: "line", X1: lane, Y1: y, X2: lane, Y2: end.atY()})
		out = append(out, end.parts(lane)...)
		if n := page.Nodes[l.From]; n.Jump != "" {
			out = append(out, jumpPart{Kind: "label", X1: lane, Y1: y - u(1.6), Text: n.Jump})
		}
	}
	for i, n := range page.Nodes {
		wh, _ := half(i)
		x := cx + u(jumpConnMM)
		if n.JumpOut != "" {
			out = append(out, jumpPart{Kind: "arrow", X1: cx + wh, Y1: ys[i], X2: x - r, Y2: ys[i]},
				jumpPart{Kind: "conn", X1: x, Y1: ys[i], Text: n.JumpOut})
			if n.Jump != "" {
				out = append(out, jumpPart{Kind: "label", X1: x, Y1: ys[i] + labelSide(n.JumpIn)*(r+u(1.4)), Text: n.Jump})
			}
		}
		if n.JumpIn != "" {
			end := enter(i)
			out = append(out, jumpPart{Kind: "conn", X1: x, Y1: end.atY(), Text: n.JumpIn})
			out = append(out, end.parts(x-r)...)
		}
	}
	return out
}

// partsSVG menggambar bagian lompatan ke SVG. r: jari-jari konektor, font
// tinggi huruf label (mm).
func partsSVG(b *strings.Builder, parts []jumpPart, r, font float64) {
	for _, p := range parts {
		switch p.Kind {
		case "line":
			fmt.Fprintf(b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s data-jump="line"/>`, p.X1, p.Y1, p.X2, p.Y2, blackLine)
		case "arrow":
			fmt.Fprintf(b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" %s marker-end="url(#arrow)" data-jump="arrow"/>`, p.X1, p.Y1, p.X2, p.Y2, blackLine)
		case "conn":
			fmt.Fprintf(b, `<circle cx="%.2f" cy="%.2f" r="%.2f" %s data-connector="%s" data-jump="conn"/>`, p.X1, p.Y1, r, strokeStyle, html.EscapeString(p.Text))
			fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="%.2f" font-weight="bold" text-anchor="middle" dominant-baseline="central">%s</text>`, p.X1, p.Y1, r*1.08, html.EscapeString(p.Text))
		case "label":
			fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="%.2f"%s text-anchor="middle" dominant-baseline="central" data-jump-label="%s">%s</text>`, p.X1, p.Y1, font, labelStyle(p.Text), html.EscapeString(p.Text), html.EscapeString(p.Text))
		}
	}
}

// partsXLSX menggambar bagian lompatan sebagai shape Excel. fx dan fy
// mengubah koordinat bagian ke piksel lembar; r jari-jari konektor dalam
// satuan bagian; lw dan lh ukuran kotak label dalam satuan bagian.
func partsXLSX(d *drawer, parts []jumpPart, fx, fy func(float64) float64, r, lw, lh, size float64) error {
	for _, p := range parts {
		var err error
		switch p.Kind {
		case "line", "arrow":
			err = d.line(fx(p.X1), fy(p.Y1), fx(p.X2), fy(p.Y2), p.Kind == "arrow")
		case "conn":
			err = d.shape("ellipse", fx(p.X1-r), fy(p.Y1-r), fx(p.X1+r)-fx(p.X1-r), fy(p.Y1+r)-fy(p.Y1-r), []string{p.Text}, 7)
		case "label":
			err = d.label(fx(p.X1-lw/2), fy(p.Y1-lh/2), fx(p.X1+lw/2)-fx(p.X1-lw/2), fy(p.Y1+lh/2)-fy(p.Y1-lh/2), p.Text, size)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
