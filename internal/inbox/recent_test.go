package inbox

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/document/doctest"
	"github.com/dkpauzi/revioten/internal/problem"
)

// K-9 (D-240): Opened recently disimpan per akun, paling banyak lima, dan
// hanya terlihat oleh pemiliknya.
func TestRecentDocuments(t *testing.T) {
	e := doctest.Setup(t)
	s := NewService(e.Pool, e.Checker)
	staff := doctest.NewActor(t, e.Pool, "ppap.staff", "work", doctest.All(access.RolePPAPEngineer))
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	first := e.NewSet(t, "satu", e.CustomerAB, e.ModelK125)
	second := e.NewSet(t, "dua", e.CustomerAB, e.ModelK200)

	open := func(a access.Actor, id, view string) error {
		t.Helper()
		return s.Remember(db.WithSubject(t.Context(), a.AccountID), a, id, view)
	}
	list := func(a access.Actor) []string {
		t.Helper()
		items, err := s.Recent(db.WithSubject(t.Context(), a.AccountID), a)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, d := range items {
			out = append(out, fmt.Sprintf("%s %s rev %d terbit %t", d.Number, d.View, d.Revision, d.Released))
		}
		return out
	}
	expect := func(step string, a access.Actor, want ...string) {
		t.Helper()
		if got := list(a); !slices.Equal(got, want) {
			t.Errorf("%s: %q, ingin %q", step, got, want)
		}
	}
	draft := func(number string) string { return number + " draft rev 0 terbit false" }

	expect("belum membuka apa pun", staff)
	for _, id := range []string{first["pfd"].ID, first["pfmea"].ID, first["pfd"].ID} {
		if err := open(staff, id, ViewDraft); err != nil {
			t.Fatal(err)
		}
	}
	// Dibuka lagi: pindah ke atas, tidak dobel. Akun lain tidak melihatnya.
	expect("dibuka lagi", staff, draft(first["pfd"].Number), draft(first["pfmea"].Number))
	expect("akun lain", other)

	// Paling banyak lima; yang tertua dilupakan, juga di database.
	for _, id := range []string{first["cp"].ID, second["pfd"].ID, second["pfmea"].ID, second["cp"].ID} {
		if err := open(staff, id, ViewDraft); err != nil {
			t.Fatal(err)
		}
	}
	expect("lima terakhir", staff, draft(second["cp"].Number), draft(second["pfmea"].Number), draft(second["pfd"].Number), draft(first["cp"].Number), draft(first["pfd"].Number))
	var stored int
	if err := e.Pool.QueryRow(db.WithSubject(t.Context(), staff.AccountID), `SELECT count(*) FROM recent_documents`).Scan(&stored); err != nil || stored != 5 {
		t.Errorf("tersimpan %d, %v", stored, err)
	}

	// Halaman yang tidak dikenal ditolak sebagai isian salah, bukan error server.
	var invalid *problem.ValidationError
	if err := open(staff, first["cp"].ID, "print"); !errors.As(err, &invalid) || invalid.Problems[0].Field != "view" {
		t.Errorf("halaman tidak dikenal: %v", err)
	}

	// Viewer: draft tidak terlihat, dokumen yang belum terbit tidak ada.
	for _, view := range []string{ViewDraft, ViewReleased} {
		if err := open(e.Viewer, first["cp"].ID, view); !errors.Is(err, problem.ErrNotFound) {
			t.Errorf("viewer membuka %s: %v", view, err)
		}
	}
	// Statusnya selalu yang terbaru: sesudah rilis, baris yang sama berubah.
	doctest.AttachScan(t, e.Pool, second["cp"].ID)
	dcc := doctest.NewActor(t, e.Pool, "dcc.uji", "work", doctest.All(access.RoleDocumentControl))
	if _, err := e.Docs.Release(t.Context(), dcc, second["cp"].ID); err != nil {
		t.Fatal(err)
	}
	if got := list(staff)[0]; got != second["cp"].Number+" draft rev 0 terbit true" {
		t.Errorf("sesudah rilis: %s", got)
	}
	if err := open(e.Viewer, second["cp"].ID, ViewReleased); err != nil {
		t.Fatal(err)
	}
	expect("viewer", e.Viewer, second["cp"].Number+" released rev 0 terbit true")
	// Workbook dokumen terbit tetap butuh L-4.
	if err := open(e.Viewer, second["cp"].ID, ViewDraft); !errors.Is(err, access.ErrForbidden) {
		t.Errorf("viewer membuka workbook: %v", err)
	}
}

// Pagar kedua di database: akun lain tidak bisa membaca, menulis, atau
// menghapus daftar ini, walau query-nya salah.
func TestRecentDocumentsRowLevelSecurity(t *testing.T) {
	e := doctest.Setup(t)
	s := NewService(e.Pool, e.Checker)
	staff := doctest.NewActor(t, e.Pool, "ppap.staff", "work", doctest.All(access.RolePPAPEngineer))
	other := doctest.NewActor(t, e.Pool, "ppap.dua", "work", doctest.All(access.RolePPAPEngineer))
	cp := e.NewSet(t, "satu", e.CustomerAB, e.ModelK125)["cp"]
	own, foreign := db.WithSubject(t.Context(), staff.AccountID), db.WithSubject(t.Context(), other.AccountID)
	if err := s.Remember(own, staff, cp.ID, ViewDraft); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.Pool.QueryRow(foreign, `SELECT count(*) FROM recent_documents`).Scan(&n); err != nil || n != 0 {
		t.Errorf("akun lain membaca %d baris, %v", n, err)
	}
	if tag, err := e.Pool.Exec(foreign, `DELETE FROM recent_documents`); err != nil || tag.RowsAffected() != 0 {
		t.Errorf("akun lain menghapus: %v, %v", tag, err)
	}
	if _, err := e.Pool.Exec(foreign, `INSERT INTO recent_documents (account_id, document_id, view) VALUES ($1, $2, 'draft')`, staff.AccountID, cp.ID); err == nil {
		t.Error("akun lain menulis atas nama pemilik")
	}
	if err := e.Pool.QueryRow(own, `SELECT count(*) FROM recent_documents`).Scan(&n); err != nil || n != 1 {
		t.Errorf("pemilik membaca %d baris, %v", n, err)
	}
}
