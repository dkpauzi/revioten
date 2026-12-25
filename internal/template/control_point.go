package template

// Kolom POINT dan STANDARD di format QCPC (D-248).
//
// Control Plan v1 dan v2 memisahkan karakteristik produk dan proses. QCPC
// hanya punya satu kolom POINT dan satu kolom STANDARD. Supaya isi process
// template yang sudah ada terpakai ulang, kedua kolom itu membaca kunci
// karakteristik bila poin tidak mengisi control_point sendiri. Aturannya
// dipakai rowContents di internal/document/compose.go.

// KeyControlPoint adalah key kolom POINT, KeySpecification kolom STANDARD.
const (
	KeyControlPoint  = "control_point"
	KeySpecification = "specification_tolerance"
)

// CharacteristicSide adalah satu karakteristik Control Plan beserta key
// spesifikasinya di Control Plan v1. Control Plan v2 memakai
// KeySpecification untuk kedua karakteristik.
type CharacteristicSide struct {
	Characteristic string
	Specification  string
}

// CharacteristicSides: karakteristik produk dulu, lalu proses.
var CharacteristicSides = []CharacteristicSide{
	{"product_characteristic", "product_specification"},
	{"process_characteristic", "process_specification"},
}
