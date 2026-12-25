package document

// Isi lembar depan QCPC (sesi Q3, D-248, D-251). Lembar depan memuat alur
// proses dengan delapan lambang form QCPC dan daftar part per bagian PCB.
// Langkahnya selalu dari PFD satu set (Document.Flow), tidak diketik lagi.
// Yang disimpan di dokumen Control Plan hanya dua hal: lambang langkah yang
// berbeda dari bawaannya, dan daftar part.
//
// Lambang menempel pada ID baris PFD, bukan nomor langkahnya, karena nomor
// bisa berubah saat langkah diurutkan ulang (R-DOC-02).

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
	"github.com/dkpauzi/revioten/internal/template"
)

// Kolom SOURCING di daftar part form QCPC. Satu part hanya satu pilihan.
const (
	SourcingIn  = "in_plant"
	SourcingOut = "out_plant"
)

// maxFrontParts membatasi daftar part satu dokumen (ASUMSI E-189).
const maxFrontParts = 300

// FlowSymbol adalah satu lambang alur di form QCPC. Label sama dengan tulisan
// di form, jadi tidak diterjemahkan.
type FlowSymbol struct {
	Key   string
	Label string
}

// FlowSymbols adalah delapan lambang form QCPC, menurut urutan di form.
var FlowSymbols = []FlowSymbol{
	{"process", "PROSES"},
	{"quality", "QUALITY INSPECTION"},
	{"quantity", "QUANTITY INSPECTION"},
	{"storage", "STORAGE"},
	{"wip", "WIP STOCK STATION"},
	{"quantity_quality", "Quantity & Quality Inspection"},
	{"process_quality", "Process & Quality Inspection"},
	{"shipment", "SHIPMENT/DELIVERY"},
}

// symbolLabel memberi tulisan form untuk satu lambang; "" bila tidak dikenal.
func symbolLabel(key string) string {
	for _, s := range FlowSymbols {
		if s.Key == key {
			return s.Label
		}
	}
	return ""
}

// DefaultFlowSymbol memberi lambang bawaan menurut simbol PFD: Decision adalah
// quality inspection, simbol lain proses.
func DefaultFlowSymbol(pfdSymbol string) string {
	if pfdSymbol == "decision" {
		return "quality"
	}
	return "process"
}

// FrontPart adalah satu baris daftar part di lembar depan.
type FrontPart struct {
	SectionKey string `json:"section_key,omitempty"` // bagian per PCB (D-155); "" tanpa bagian
	Number     string `json:"number,omitempty"`
	Name       string `json:"name,omitempty"`
	Material   string `json:"material,omitempty"`
	Sourcing   string `json:"sourcing,omitempty"` // in_plant, out_plant, atau "" bila belum dipilih
	Supplier   string `json:"supplier,omitempty"`
}

// blank melaporkan baris yang tidak berisi apa pun selain bagiannya.
func (p FrontPart) blank() bool { return p == FrontPart{SectionKey: p.SectionKey} }

// FrontSheet adalah isi lembar depan yang disimpan di dokumen.
type FrontSheet struct {
	Version int // versi yang dibaca penyusun (penguncian optimistik, M4.3)
	// Symbols: ID baris PFD ke lambang, hanya yang berbeda dari bawaan.
	Symbols map[string]string
	Parts   []FrontPart // tidak pernah nil
}

// frontSheetData adalah bentuk FrontSheet di kolom documents.front_sheet.
type frontSheetData struct {
	Symbols map[string]string `json:"symbols,omitempty"`
	Parts   []FrontPart       `json:"parts,omitempty"`
}

// readFrontSheet membaca kolom front_sheet. Dokumen yang formatnya bukan
// QCPC tidak punya lembar depan, jadi hasilnya nil.
func readFrontSheet(printForm string, version int32, data []byte) (*FrontSheet, error) {
	if printForm != template.PrintQCPC {
		return nil, nil
	}
	var in frontSheetData
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("membaca lembar depan: %w", err)
	}
	out := &FrontSheet{Version: int(version), Symbols: in.Symbols, Parts: in.Parts}
	if out.Symbols == nil {
		out.Symbols = map[string]string{}
	}
	if out.Parts == nil {
		out.Parts = []FrontPart{}
	}
	return out, nil
}

// saveFrontSheet menulis isi lembar depan bila versinya belum berubah.
func saveFrontSheet(ctx context.Context, q *db.Queries, documentID string, f FrontSheet) error {
	data, err := json.Marshal(frontSheetData{Symbols: f.Symbols, Parts: f.Parts})
	if err != nil {
		return err
	}
	changed, err := q.SetDocumentFrontSheet(ctx, db.SetDocumentFrontSheetParams{ID: documentID, FrontSheet: data, ExpectedVersion: int32(f.Version)})
	if err != nil {
		return err
	}
	if changed == 0 {
		return conflict("front_sheet_version", "Someone else changed the front sheet. The latest content is shown; enter your change again.")
	}
	return nil
}

// frontFlow melengkapi langkah PFD untuk lembar depan: ID baris PFD dan
// lambangnya. Tanpa lembar depan keduanya dikosongkan, supaya snapshot
// Control Plan biasa tidak berubah (R-REV-02).
func frontFlow(steps []FlowStep, front *FrontSheet) []FlowStep {
	for i := range steps {
		if front == nil {
			steps[i].RowID = ""
			continue
		}
		steps[i].QCPCSymbol = front.Symbols[steps[i].RowID]
		if steps[i].QCPCSymbol == "" {
			steps[i].QCPCSymbol = DefaultFlowSymbol(steps[i].Symbol)
		}
	}
	return steps
}

// FrontSheetInput adalah isian lembar depan: isi lengkap yang menggantikan
// isi lama. Lambang langkah yang tidak disebut kembali ke bawaannya.
type FrontSheetInput struct {
	Version int
	Symbols map[string]string // ID baris PFD ke lambang
	Parts   []FrontPart
}

// SetFrontSheet mengganti isi lembar depan QCPC (E-2).
func (s *Service) SetFrontSheet(ctx context.Context, actor access.Actor, id string, in FrontSheetInput) (Document, error) {
	return s.edit(ctx, actor, id, func(q *db.Queries, d Document, _ template.FormatVersion) (string, map[string]string, error) {
		if d.FrontSheet == nil {
			return "", nil, problems(invalid("front_sheet", problem.NotAllowed, "Only a document in the QCPC format has a front sheet."))
		}
		symbols, symbolProblem := cleanSymbols(d.Flow, in.Symbols)
		parts, list := cleanParts(d, in.Parts)
		if err := problems(append(list, symbolProblem)...); err != nil {
			return "", nil, err
		}
		if err := saveFrontSheet(ctx, q, id, FrontSheet{Version: in.Version, Symbols: symbols, Parts: parts}); err != nil {
			return "", nil, err
		}
		return audit.ActionDocumentFrontSheetChanged, map[string]string{"symbols": strconv.Itoa(len(symbols)), "parts": strconv.Itoa(len(parts))}, nil
	})
}

// cleanSymbols memeriksa lambang yang dipilih. Yang disimpan hanya lambang
// langkah yang masih ada di PFD dan berbeda dari bawaannya, jadi langkah lain
// tetap mengikuti simbol PFD.
func cleanSymbols(steps []FlowStep, chosen map[string]string) (map[string]string, *problem.Problem) {
	for _, key := range chosen {
		if symbolLabel(key) == "" {
			return nil, invalid("symbols", problem.InvalidFormat, "Choose one of the eight symbols of the form.")
		}
	}
	out := map[string]string{}
	for _, s := range steps {
		if key := chosen[s.RowID]; key != "" && key != DefaultFlowSymbol(s.Symbol) {
			out[s.RowID] = key
		}
	}
	return out, nil
}

// cleanParts merapikan dan memeriksa daftar part. Baris kosong dilewati;
// masalahnya menunjuk baris isian, misalnya "parts[2].number".
func cleanParts(d Document, parts []FrontPart) ([]FrontPart, []*problem.Problem) {
	var list []*problem.Problem
	out := []FrontPart{}
	for i, p := range parts {
		text := func(name string, value *string, max int) {
			clean, bad := problem.Text(fmt.Sprintf("parts[%d].%s", i, name), *value, false, max)
			*value = clean
			if bad != nil {
				list = append(list, bad)
			}
		}
		before := len(list)
		text("number", &p.Number, 100)
		text("name", &p.Name, 200)
		text("material", &p.Material, 200)
		text("supplier", &p.Supplier, 200)
		if len(list) == before && p.blank() {
			continue
		}
		if len(list) == before && p.Number == "" && p.Name == "" {
			list = append(list, invalid(fmt.Sprintf("parts[%d].number", i), problem.Required, "Enter the part number or the part name."))
		}
		if p.Sourcing != "" && p.Sourcing != SourcingIn && p.Sourcing != SourcingOut {
			list = append(list, invalid(fmt.Sprintf("parts[%d].sourcing", i), problem.InvalidFormat, "Choose in plant or out plant."))
		}
		if bad := partSection(d, p.SectionKey); bad != nil {
			bad.Field = fmt.Sprintf("parts[%d].section", i)
			list = append(list, bad)
		}
		out = append(out, p)
	}
	if len(out) > maxFrontParts {
		return nil, []*problem.Problem{invalid("parts", problem.NotAllowed, fmt.Sprintf("The front sheet has at most %d parts.", maxFrontParts))}
	}
	return out, list
}

// partSection memeriksa bagian satu part: wajib bila dokumen punya bagian per
// PCB (D-155), dan harus bagian dokumen itu.
func partSection(d Document, key string) *problem.Problem {
	switch {
	case len(d.Sections) == 0 && key == "":
		return nil
	case len(d.Sections) == 0:
		return invalid("", problem.NotAllowed, "This document has no sections.")
	case key == "":
		return invalid("", problem.Required, "Choose the section of the part.")
	case !slices.ContainsFunc(d.Sections, func(s Section) bool { return s.Key == key }):
		return invalid("", problem.InvalidFormat, "Choose a section of this document.")
	}
	return nil
}

// Jenis perubahan lembar depan di perbandingan revisi.
const (
	FrontSymbol = "symbol" // langkah alur
	FrontParts  = "part"   // daftar part
)

// FrontChange adalah satu langkah atau part lembar depan yang berubah di
// antara dua revisi.
type FrontChange struct {
	Kind    string // symbol atau part
	Status  string // seperti RowChange: added, removed, changed, moved
	Section string // nama bagian per PCB; "" tanpa bagian
	Number  string // nomor langkah atau nomor part
	Name    string // nama proses atau nama part
	Cells   []CellChange
}

// frontLabels memberi judul sel yang tampil di perbandingan revisi. Judul
// kolom daftar part sama dengan di form QCPC.
var frontLabels = map[string]string{
	"symbol": "Symbol", "number": "NOMOR PART", "name": "NAMA PART", "material": "MATERIAL", "sourcing": "SOURCING", "supplier": "SUPPLIER",
}

// sourcingLabels memberi tulisan form untuk kolom SOURCING.
var sourcingLabels = map[string]string{SourcingIn: "IN PLANT", SourcingOut: "OUT PLANT"}

// frontChanges membandingkan lembar depan dua revisi dengan cara yang sama
// seperti baris tabel (rowChanges). Langkah dicocokkan lewat ID baris PFD,
// part lewat bagian dan nomornya. processID menyaring langkah satu proses;
// daftar part tidak punya proses, jadi tidak ikut saat disaring.
func frontChanges(old, cur Snapshot, sections []Section, processID string) []FrontChange {
	names := map[string]string{}
	for _, s := range sections {
		names[s.Key] = s.Name
	}
	about := map[string]FrontChange{}
	collect := func(kind string, before, after []SnapshotRow) []FrontChange {
		out := []FrontChange{}
		for _, r := range rowChanges(before, after, frontLabels, processID) {
			item := about[r.RowID]
			item.Kind, item.Status, item.Cells = kind, r.Status, r.Cells
			out = append(out, item)
		}
		return out
	}
	steps := func(flow []FlowStep) []SnapshotRow {
		var out []SnapshotRow
		for i, s := range flow {
			id := s.RowID
			if id == "" {
				id = s.key()
			}
			symbol := s.QCPCSymbol
			if symbol == "" {
				symbol = DefaultFlowSymbol(s.Symbol)
			}
			about[id] = FrontChange{Section: names[s.SectionKey], Number: s.Operation, Name: s.ProcessName}
			out = append(out, SnapshotRow{ID: id, Position: i + 1, ProcessID: s.ProcessID, ProcessName: s.ProcessName, OperationNumber: s.Operation,
				Content: map[string]any{"symbol": symbolLabel(symbol)}})
		}
		return out
	}
	parts := func(list []FrontPart) []SnapshotRow {
		var out []SnapshotRow
		seen := map[string]int{}
		for i, p := range list {
			id := p.SectionKey + "\x00" + p.Number
			if p.Number == "" {
				id += "\x00" + p.Name
			}
			// Nomor yang sama dua kali di satu bagian dicocokkan menurut urutannya.
			seen[id]++
			id += "\x00" + strconv.Itoa(seen[id])
			about[id] = FrontChange{Section: names[p.SectionKey], Number: p.Number, Name: p.Name}
			out = append(out, SnapshotRow{ID: id, Position: i + 1, Content: map[string]any{
				"number": p.Number, "name": p.Name, "material": p.Material, "sourcing": sourcingLabels[p.Sourcing], "supplier": p.Supplier,
			}})
		}
		return out
	}
	out := collect(FrontSymbol, steps(old.Flow), steps(cur.Flow))
	if processID == "" {
		out = append(out, collect(FrontParts, parts(old.Parts), parts(cur.Parts))...)
	}
	return out
}
