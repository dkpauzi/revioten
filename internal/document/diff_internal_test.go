package document

import (
	"testing"
)

// TestRowChangesMoved: memindah satu baris hanya menandai baris itu (LCS).
func TestRowChangesMoved(t *testing.T) {
	row := func(id string, pos int) SnapshotRow {
		return SnapshotRow{ID: id, Position: pos, Content: map[string]any{}}
	}
	old := []SnapshotRow{row("a", 1), row("b", 2), row("c", 3), row("d", 4)}
	cur := []SnapshotRow{row("d", 1), row("a", 2), row("b", 3), row("c", 4)}
	got := rowChanges(old, cur, nil, "")
	if len(got) != 1 || got[0].RowID != "d" || got[0].Status != RowMoved || got[0].OldPosition != 4 || got[0].NewPosition != 1 {
		t.Errorf("dipindah: %+v", got)
	}
	// Baris baru di atas tidak membuat baris lain dianggap dipindah.
	cur = []SnapshotRow{row("x", 1), row("a", 2), row("b", 3), row("c", 4), row("d", 5)}
	got = rowChanges(old, cur, nil, "")
	if len(got) != 1 || got[0].Status != RowAdded {
		t.Errorf("baris baru: %+v", got)
	}
}

// TestChangedRows: baris yang ditambah, diubah, dan dihapus dihitung satu-satu;
// baris yang hanya berpindah tidak (TOT ITEM di QCPC, sesi Q2).
func TestChangedRows(t *testing.T) {
	row := func(id string, pos int, text string) SnapshotRow {
		return SnapshotRow{ID: id, Position: pos, Content: map[string]any{"f": text}}
	}
	old := Snapshot{Rows: []SnapshotRow{row("a", 1, "x"), row("b", 2, "x"), row("c", 3, "x"), row("d", 4, "x")}}
	cur := Snapshot{Rows: []SnapshotRow{row("d", 1, "x"), row("a", 2, "y"), row("b", 3, "x"), row("e", 4, "x")}}
	if got := ChangedRows(old, cur); got != 3 {
		t.Errorf("baris berubah: %d, ingin 3", got)
	}
	if got := ChangedRows(old, old); got != 0 {
		t.Errorf("tanpa perubahan: %d", got)
	}
}
