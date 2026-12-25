package printout

// HTML lembar depan QCPC (sesi Q4), dari qcpcfront.go dan qcpcfrontflow.go.
// Setiap kotak diletakkan menurut ukurannya, jadi pembagian baris tulisannya
// sama di PDF, pratinjau, dan Excel.

import (
	"fmt"
	"html"
	"html/template"
	"strings"
)

// frontLinePt: tebal garis kotak.
const frontLinePt = 0.5

// frontPageHTML menulis setiap lembar depan, tanpa gayanya (frontStyle).
func frontPageHTML(sh Sheet) []template.HTML {
	q := qcpcLayout(sh)
	mark := qcpcNumber(sh.MarkLabel)
	var out []template.HTML
	for i, f := range q.Front {
		var b strings.Builder
		b.WriteString(`<div class="qc qf"><div class="qf-o">`)
		for _, c := range f.Cells {
			c.html(&b, mark)
		}
		b.WriteString(frontLines(f.Cells))
		fmt.Fprintf(&b, `<svg class="qf-d" style="top:%.2fmm;width:%.2fmm;height:%.2fmm" viewBox="0 0 %.2f %.2f">%s</svg>`,
			frontDrawY, frontLeftW, frontH-frontDrawY, frontLeftW, frontH-frontDrawY, frontSVG(f.Drawing, mark))
		if len(sh.Logo) > 0 {
			b.WriteString(`<span class="qc-logo qf-logo" role="img" aria-label="logo"></span>`)
		}
		if f.QR {
			fmt.Fprintf(&b, `<img class="qf-qr" alt="QR" src="%s">`, pngURL(sh.QRPNG))
		}
		b.WriteString(`</div>`)
		if sh.Watermark != "" {
			b.WriteString(`<div class="wm">` + html.EscapeString(sh.Watermark) + `</div>`)
		}
		note := ""
		if sh.ReleaseNote != "" {
			note = " · " + sh.ReleaseNote
		}
		if hash := sh.ContentHash; hash != "" {
			note += " · SHA-256 " + hash[:min(16, len(hash))]
		}
		fmt.Fprintf(&b, `<div class="qf-ft"><span>%s</span><span>%s · <b>%s</b>%s</span><span>Page %d of %d</span></div></div>`,
			html.EscapeString(sh.Format.FormNumber), html.EscapeString(sh.Number+sh.RevisionLabel), html.EscapeString(sh.Status), html.EscapeString(note), i+1, q.Count())
		out = append(out, template.HTML(b.String()))
	}
	return out
}

// html menulis isi satu kotak. Garisnya ada di frontLines.
func (c frontCell) html(b *strings.Builder, mark string) {
	if c.Text == "" && c.Fill == "" {
		return
	}
	class := "qf-c"
	for _, x := range []struct {
		on   bool
		name string
	}{{c.Bold, "qf-b"}, {c.Italic, "qf-i"}, {c.Arial, "qf-a"}, {c.Left, "qf-l"}} {
		if x.on {
			class += " " + x.name
		}
	}
	style := fmt.Sprintf("left:%.2fmm;top:%.2fmm;width:%.2fmm;height:%.2fmm;font-size:%gpt", c.X, c.Y, c.W, c.H, c.Pt)
	if c.Fill != "" {
		style += ";background:#" + c.Fill
	}
	fmt.Fprintf(b, `<div class="%s" style="%s"><span>%s</span>`, class, style, html.EscapeString(c.Text))
	if c.Mark {
		b.WriteString(qcpcMarkSVG(mark, fmt.Sprintf(`class="qf-m" style="width:%gmm;height:%gmm"`, frontMarkW, frontMarkH)))
	}
	b.WriteString(`</div>`)
}

// frontLines menggambar garis semua kotak, setiap garis satu kali. Bila setiap
// kotak menggambar tepinya sendiri, garis yang dipakai dua kotak tercetak lebih
// tebal karena dibulatkan berbeda.
func frontLines(cells []frontCell) string {
	var b strings.Builder
	seen := map[string]bool{}
	for _, c := range cells {
		right, bottom := c.X+c.W, c.Y+c.H
		for _, l := range []struct {
			side           int
			x1, y1, x2, y2 float64
		}{{sideTop, c.X, c.Y, right, c.Y}, {sideRight, right, c.Y, right, bottom}, {sideBottom, c.X, bottom, right, bottom}, {sideLeft, c.X, c.Y, c.X, bottom}} {
			path := fmt.Sprintf("M%.2f %.2fL%.2f %.2f", l.x1, l.y1, l.x2, l.y2)
			if c.Sides&l.side != 0 && !seen[path] {
				seen[path] = true
				b.WriteString(path)
			}
		}
	}
	return fmt.Sprintf(`<svg class="qf-n" viewBox="0 0 %g %g"><path d="%s" fill="none" stroke="#000" stroke-width="%.3f"/></svg>`, frontW, frontH, b.String(), frontLinePt*ptMM)
}

// frontSVG menggambar legenda dan alur satu lembar.
func frontSVG(parts []frontPart, mark string) string {
	var b strings.Builder
	b.WriteString(arrowDefs)
	for _, p := range parts {
		switch p.Kind {
		case drawLine, drawArrow:
			end := ""
			if p.Kind == drawArrow {
				end = ` marker-end="url(#arrow)"`
			}
			fmt.Fprintf(&b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#000" stroke-width="0.3"%s/>`, p.X, p.Y, p.X2, p.Y2, end)
		case drawSymbol:
			fmt.Fprintf(&b, `<g data-flow="%s" transform="translate(%.2f %.2f) scale(%g)" fill="#fff" stroke="#000" stroke-width="%.3f">%s</g>`,
				p.Symbol, p.X, p.Y, p.K, 0.3/p.K, frontSymbolSVG[p.Symbol])
		case drawText:
			anchor := ""
			if p.Center {
				anchor = ` text-anchor="middle"`
			}
			fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" font-size="%.2f" dominant-baseline="central"%s>%s</text>`, p.X, p.Y, p.Size, anchor, html.EscapeString(p.Text))
		case drawMark:
			b.WriteString(qcpcMarkSVG(mark, fmt.Sprintf(`x="%.2f" y="%.2f" width="%.2f" height="%.2f"`, p.X, p.Y, p.X2-p.X, p.Y2-p.Y)))
		}
	}
	return b.String()
}

const frontStyle = `
.qc.qf { width: 287mm; height: 200mm; overflow: hidden; }
.qf .qf-o { position: relative; height: 196mm; }
.qf .qf-o::after { content: ""; position: absolute; inset: 0; border: 0.8pt solid #000; pointer-events: none; }
.qf .qf-c { position: absolute; display: flex; align-items: center; justify-content: center; text-align: center; padding: 0 0.7mm; line-height: 1.2; overflow: hidden; white-space: pre; }
.qf .qf-b { font-weight: bold; }
.qf .qf-i { font-style: italic; }
.qf .qf-a { font-family: Arial, sans-serif; }
.qf .qf-l { justify-content: flex-start; text-align: left; }
.qf .qf-m { flex: none; margin-left: 0.4mm; font-family: Arial, sans-serif; }
.qf .qf-d { position: absolute; left: 0; display: block; }
.qf .qf-n { position: absolute; left: 0; top: 0; width: 287mm; height: 196mm; display: block; }
.qf .qf-logo { left: 1.5mm; top: 2mm; width: 16mm; height: 8mm; object-fit: contain; }
.qf .qf-qr { position: absolute; right: 1.5mm; top: 13.5mm; width: 12mm; height: 12mm; }
.qf .qf-ft { display: flex; justify-content: space-between; gap: 6mm; font: 6.5pt/4mm Arial, sans-serif; white-space: nowrap; }
.qf .qf-ft span:nth-child(2) { flex: 1; overflow: hidden; text-align: right; text-overflow: ellipsis; }
`
