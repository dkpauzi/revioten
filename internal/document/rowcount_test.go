package document

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/template"
)

// D-243 · Jumlah baris: penyusun mengisi perkiraan jumlah baris, dan server
// menambah baris kosong atau membuang baris kosong paling bawah. Baris yang
// berisi tidak pernah dibuang.

// lastAudit membaca entri audit terakhir.
func (f fixture) lastAudit(t *testing.T) (action, details string) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), "SELECT action, details FROM audit_log ORDER BY seq DESC LIMIT 1").Scan(&action, &details); err != nil {
		t.Fatal(err)
	}
	return action, details
}

func TestSetRowCount(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: f.cpNumber.ID, ModelIDs: []string{f.k125}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SetRowCount(ctx, f.viewer, d.ID, RowCount{Count: 3}); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("viewer mengubah jumlah baris: %v", err)
	}

	// Menambah: baris kosong di akhir, urutannya menyambung.
	if d, err = f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 5}); err != nil {
		t.Fatal(err)
	}
	if len(d.Rows) != 5 {
		t.Fatalf("jumlah baris %d, ingin 5", len(d.Rows))
	}
	for i, r := range d.Rows {
		if r.Position != i+1 || r.ProcessID != "" || r.OperationNumber != "" || len(r.Content) != 0 {
			t.Errorf("baris %d: %+v", i+1, r)
		}
	}
	if action, details := f.lastAudit(t); action != "document.row_count_set" || details != `{"from":"0","to":"5"}` {
		t.Errorf("audit: %s %s", action, details)
	}

	// Permintaan yang sama dua kali tidak menggandakan baris, dan tidak
	// tercatat sebagai perubahan.
	var before, after int
	count := func(n *int) {
		if err := f.pool.QueryRow(ctx, "SELECT count(*) FROM audit_log").Scan(n); err != nil {
			t.Fatal(err)
		}
	}
	count(&before)
	again, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 5})
	if err != nil || len(again.Rows) != 5 || !again.UpdatedAt.Equal(d.UpdatedAt) {
		t.Errorf("jumlah yang sama: %d baris, %v", len(again.Rows), err)
	}
	if count(&after); after != before {
		t.Errorf("jumlah yang sama tercatat di audit log: %d menjadi %d", before, after)
	}

	// Mengurangi: hanya baris kosong paling bawah yang dibuang.
	format, err := template.LoadFormatVersion(ctx, f.q, d.FormatVersionID)
	if err != nil {
		t.Fatal(err)
	}
	product := fieldID(t, format, template.AreaRow, "Product Characteristics")
	third := d.Rows[2]
	if d, err = f.s.UpdateRow(ctx, f.author, d.ID, third.ID, RowUpdate{Content: map[string]any{product: "Solder joint"}, Version: third.Version}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 2}); !slices.Contains(codes(t, err), "count:not_allowed") {
		t.Errorf("membuang baris berisi: %v", err)
	}
	if d, err = f.s.Get(ctx, f.author, d.ID); err != nil || len(d.Rows) != 5 {
		t.Fatalf("sesudah ditolak: %d baris, %v", len(d.Rows), err)
	}
	if d, err = f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 3}); err != nil {
		t.Fatal(err)
	}
	if len(d.Rows) != 3 || d.Rows[2].ID != third.ID {
		t.Errorf("sesudah dikurangi: %+v", d.Rows)
	}
	if _, details := f.lastAudit(t); details != `{"from":"5","to":"3"}` {
		t.Errorf("audit kurang: %s", details)
	}

	// Batasnya 0 sampai 1000 baris per dokumen.
	for _, n := range []int{-1, maxRows + 1} {
		if _, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: n}); !slices.Contains(codes(t, err), "count:invalid_format") {
			t.Errorf("jumlah %d: %v", n, err)
		}
	}
	if d, err = f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: maxRows}); err != nil || len(d.Rows) != maxRows {
		t.Errorf("seribu baris: %d, %v", len(d.Rows), err)
	}
}

// TestRowIsEmpty: baris dianggap berisi bila ada proses, nomor yang diketik,
// atau isi di salah satu kolomnya.
func TestRowIsEmpty(t *testing.T) {
	for name, c := range map[string]struct {
		row  Row
		want bool
	}{
		"baru":               {Row{}, true},
		"isi dikosongkan":    {Row{Content: map[string]any{"a": "", "b": nil, "c": "  "}}, true},
		"nomor otomatis":     {Row{OperationNumber: "30"}, true},
		"nomor yang diketik": {Row{OperationNumber: "30", OperationManual: true}, false},
		"proses":             {Row{ProcessID: "p"}, false},
		"teks":               {Row{Content: map[string]any{"a": "x"}}, false},
		"angka":              {Row{Content: map[string]any{"a": float64(3)}}, false},
		"poin template":      {Row{TemplatePointID: "t"}, false},
	} {
		if got := c.row.empty(); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// TestSetRowCountBySection: jumlahnya milik satu bagian (D-155). Baris bagian
// lain tidak hilang, dan urutan seluruh dokumen tetap rapat.
func TestSetRowCountBySection(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	set, _ := f.pcbSet(t)
	d := set["pfd"]
	var err error
	for _, name := range []string{"PCB A", "PCB B"} {
		if d, err = f.s.AddSection(ctx, f.author, d.ID, NewSection{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	a, b := d.Sections[0].ID, d.Sections[1].ID
	if _, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 2}); !slices.Contains(codes(t, err), "section_id:required") {
		t.Errorf("tanpa bagian: %v", err)
	}
	for _, step := range []struct {
		section string
		count   int
	}{{a, 3}, {b, 2}, {a, 4}, {a, 1}} {
		if d, err = f.s.SetRowCount(ctx, f.author, d.ID, RowCount{SectionID: step.section, Count: step.count}); err != nil {
			t.Fatal(err)
		}
	}
	if len(rowsIn(d, a)) != 1 || len(rowsIn(d, b)) != 2 {
		t.Errorf("baris per bagian: %d dan %d", len(rowsIn(d, a)), len(rowsIn(d, b)))
	}
	for i, r := range d.Rows {
		if r.Position != i+1 {
			t.Errorf("urutan baris %d: %d", i+1, r.Position)
		}
	}
	// Batas 1000 baris berlaku untuk seluruh dokumen.
	if _, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{SectionID: a, Count: maxRows - 1}); !slices.Contains(codes(t, err), "count:not_allowed") {
		t.Errorf("melewati batas dokumen: %v", err)
	}
}

// TestSetRowCountAtOnce: dua orang meminta jumlah yang sama bersamaan, dan
// hasilnya tetap jumlah itu.
func TestSetRowCountAtOnce(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: f.cpNumber.ID, ModelIDs: []string{f.k125}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	for range 8 {
		go func() {
			_, err := f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 30})
			done <- err
		}()
	}
	for range 8 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if d, err = f.s.Get(ctx, f.author, d.ID); err != nil || len(d.Rows) != 30 {
		t.Errorf("sesudah delapan permintaan: %d baris, %v", len(d.Rows), err)
	}
}

// TestRenumberSkipsEmptyRows: penomoran otomatis melewati baris kosong, dan
// membuang nomor otomatis yang pernah diberikan ke baris kosong.
func TestRenumberSkipsEmptyRows(t *testing.T) {
	row := func(process, operation string, manual bool) Row {
		return Row{ProcessID: process, OperationNumber: operation, OperationManual: manual}
	}
	rows := []Row{row("a", "", false), row("a", "", false), row("", "", false), row("b", "", false), row("", "45", true), row("", "60", false)}
	if got := operationNumbers(rows); !slices.Equal(got, []string{"10", "10", "", "20", "30", ""}) {
		t.Errorf("nomor otomatis: %v", got)
	}

	f := newFixture(t)
	ctx := t.Context()
	d, err := f.s.Create(ctx, f.author, NewDocument{NumberID: f.cpNumber.ID, ModelIDs: []string{f.k125}})
	if err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.AddRow(ctx, f.author, d.ID, NewRow{ProcessID: f.process}); err != nil {
		t.Fatal(err)
	}
	if d, err = f.s.SetRowCount(ctx, f.author, d.ID, RowCount{Count: 3}); err != nil {
		t.Fatal(err)
	}
	// Nomor otomatis dari versi lama aplikasi, yang juga menomori baris kosong.
	if _, err := f.pool.Exec(ctx, "UPDATE document_rows SET operation_number = '20' WHERE id = $1", d.Rows[1].ID); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(d.Rows))
	for _, r := range d.Rows {
		ids = append(ids, r.ID)
	}
	if d, err = f.s.Reorder(ctx, f.author, d.ID, Order{RowIDs: ids, Renumber: true}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(operations(d), []string{strconv.Itoa(operationStep), "", ""}) {
		t.Errorf("sesudah dinomori: %v", operations(d))
	}
}
