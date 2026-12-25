package printout

// Lambang alur di lembar depan QCPC (sesi Q3, D-251). Kuncinya ada di
// document.FlowSymbols. Gambarnya dibuat di server, supaya tab Front sheet di
// layar dan cetakannya (qcpcfront.go) memakai bentuk yang sama. Bentuknya sama
// dengan mockup yang disetujui (docs/rencana/mockup-qcpc.html).

// frontSymbolSVG menggambar setiap lambang di sekitar titik tengah 0,0,
// selebar 12,4 dan setinggi 8,8.
var frontSymbolSVG = map[string]string{
	"process":          `<ellipse cx="0" cy="0" rx="5.7" ry="4.4"/>`,
	"quality":          `<path d="M0 -4.4L6.2 0L0 4.4L-6.2 0Z"/>`,
	"quantity":         `<rect x="-6.2" y="-3.5" width="12.4" height="7"/>`,
	"storage":          `<path d="M0 -4.4L6.2 4.4L-6.2 4.4Z"/>`,
	"wip":              `<ellipse cx="0" cy="0" rx="3.4" ry="2.2"/>`,
	"quantity_quality": `<rect x="-6.2" y="-4.4" width="12.4" height="8.8"/><path d="M0 -4.4L6.2 0L0 4.4L-6.2 0Z"/>`,
	"process_quality":  `<ellipse cx="0" cy="0" rx="6.2" ry="4.4"/><path d="M0 -2.7L5.7 0L0 2.7L-5.7 0Z"/>`,
	"shipment":         `<path d="M-6.2 -4.4H6.2"/><path d="M-6.2 -3.5H6.2L0 4.4Z"/>`,
}

// FrontSymbolSVG memberi gambar satu lambang; "" bila lambang tidak dikenal.
func FrontSymbolSVG(key string) string {
	drawing := frontSymbolSVG[key]
	if drawing == "" {
		return ""
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-7 -5 14 10" fill="#fff" stroke="#000" stroke-width="0.3" aria-hidden="true">` + drawing + `</svg>`
}
