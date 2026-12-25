package server

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/printout"
)

// fakePrinting meniru printout.Service (Tahap 6).
type fakePrinting struct {
	got    called
	gotReq printout.Request
	sheets []printout.PageSheet
	cover  string // cover bawaan dokumen dan customer (D-252)
	err    error
}

func (f *fakePrinting) Preview(_ context.Context, _ access.Actor, id string, _ *int) (printout.PageView, error) {
	f.got = called{method: "Preview", id: id}
	return printout.PageView{Title: "CONTROL PLAN", FlowColumn: -1, Sheets: f.sheets}, f.err
}

func (f *fakePrinting) Print(_ context.Context, _ access.Actor, id string, req printout.Request) (printout.File, error) {
	f.got, f.gotReq = called{method: "Print", id: id}, req
	return printout.File{Name: "SC-AB-001-00-draft.xlsx", ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Body: []byte("PK")}, f.err
}

func (f *fakePrinting) Logs(_ context.Context, _ access.Actor, id string) ([]printout.Log, error) {
	n := 2
	return []printout.Log{{ID: "l-1", Revision: 0, Purpose: "controlled", Format: "pdf", CopyNumber: &n, SHA256: "ab", PrintedBy: "DCC", PrintedAt: time.Date(2026, 11, 14, 8, 0, 0, 0, time.UTC)}}, f.err
}

func (f *fakePrinting) UploadScan(_ context.Context, _ access.Actor, id, fileName string, r io.Reader) (printout.Scan, error) {
	body, _ := io.ReadAll(r)
	f.got = called{method: "UploadScan", id: id, input: fileName + ":" + string(body)}
	return printout.Scan{FileName: fileName}, f.err
}

func (f *fakePrinting) OpenScan(_ context.Context, _ access.Actor, id string, revision int) (printout.Scan, *os.File, error) {
	return printout.Scan{}, nil, f.err
}

func (f *fakePrinting) Verify(_ context.Context, _ access.Actor, revisionID string) (printout.Verification, error) {
	return printout.Verification{RevisionID: revisionID, Number: "SC-AB-001", Status: "effective"}, f.err
}

func (f *fakePrinting) Layouts(context.Context, access.Actor) ([]printout.PrintLayout, error) {
	return nil, f.err
}

func (f *fakePrinting) CreateLayout(_ context.Context, _ access.Actor, in printout.LayoutInput) (printout.PrintLayout, error) {
	f.got = called{method: "CreateLayout", input: in.Name + ":" + string(in.Layout)}
	return printout.PrintLayout{Name: in.Name}, f.err
}

func (f *fakePrinting) UpdateLayout(_ context.Context, _ access.Actor, id string, in printout.LayoutInput) (printout.PrintLayout, error) {
	return printout.PrintLayout{ID: id}, f.err
}

func (f *fakePrinting) SetCustomerLayout(_ context.Context, _ access.Actor, customerID, documentTypeID, layoutID string) error {
	f.got = called{method: "SetCustomerLayout", id: customerID, input: documentTypeID + ":" + layoutID}
	return f.err
}

func (f *fakePrinting) CustomerLayouts(context.Context, access.Actor, string) (printout.CustomerChoice, error) {
	return printout.CustomerChoice{Layouts: map[string]string{"t-3": "l-9"}, QCPCCover: f.cover}, f.err
}

func (f *fakePrinting) SetCustomerCover(_ context.Context, _ access.Actor, customerID, cover string) error {
	f.got = called{method: "SetCustomerCover", id: customerID, input: cover}
	return f.err
}

func (f *fakePrinting) DefaultCover(context.Context, access.Actor, string) (string, error) {
	return f.cover, f.err
}

// TestPrintEndpoints: cetak mengirim berkas sebagai unduhan, catatan cetak,
// scan multipart, verifikasi, dan layout customer (Tahap 6).
func TestPrintEndpoints(t *testing.T) {
	fake := &fakePrinting{}
	srv := newTestServer(t, nil, Deps{Printing: fake})
	rec := srv.do(http.MethodPost, "/api/v1/documents/d-1/print", `{"purpose":"controlled","format":"pdf","revision":1}`)
	if rec.Code != http.StatusOK || rec.Body.String() != "PK" || rec.Header().Get("Content-Disposition") != "attachment; filename*=UTF-8''SC-AB-001-00-draft.xlsx" ||
		fake.gotReq.Purpose != "controlled" || fake.gotReq.Format != "pdf" || fake.gotReq.Revision == nil || *fake.gotReq.Revision != 1 {
		t.Errorf("cetak: status %d, %+v, %v", rec.Code, fake.gotReq, rec.Header())
	}
	rec = srv.do(http.MethodGet, "/api/v1/documents/d-1/prints", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"copy_number":2`) {
		t.Errorf("catatan cetak: %d %s", rec.Code, rec.Body.String())
	}
	body := "--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"signed.pdf\"\r\n\r\n%PDF\r\n--b--\r\n"
	rec = srv.do(http.MethodPost, "/api/v1/documents/d-1/scan", body, "Content-Type", "multipart/form-data; boundary=b")
	if rec.Code != http.StatusCreated || fake.got != (called{method: "UploadScan", id: "d-1", input: "signed.pdf:%PDF"}) {
		t.Errorf("scan: %d %+v", rec.Code, fake.got)
	}
	rec = srv.do(http.MethodGet, "/api/v1/verify/r-1", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"effective"`) {
		t.Errorf("verifikasi: %d %s", rec.Code, rec.Body.String())
	}
	rec = srv.do(http.MethodPut, "/api/v1/customers/cu-1/print-layouts/t-3", `{"layout_id":"l-9"}`)
	if rec.Code != http.StatusOK || fake.got != (called{method: "SetCustomerLayout", id: "cu-1", input: "t-3:l-9"}) || !strings.Contains(rec.Body.String(), `"layout_id":"l-9"`) {
		t.Errorf("layout customer: %d %+v", rec.Code, fake.got)
	}
}

// TestPrintCover: pilihan cover QCPC (D-252) diteruskan ke layanan cetak, dan
// tidak tampil sama sekali untuk form lain.
func TestPrintCover(t *testing.T) {
	fake := &fakePrinting{}
	srv := newTestServer(t, nil, Deps{Printing: fake})
	if rec := srv.do(http.MethodGet, "/api/v1/documents/d-1/prints", ""); strings.Contains(rec.Body.String(), "cover") {
		t.Errorf("form biasa: %s", rec.Body.String())
	}
	if rec := srv.do(http.MethodGet, "/api/v1/customers/cu-1/print-layouts", ""); strings.Contains(rec.Body.String(), "cover") {
		t.Errorf("customer tanpa pilihan: %s", rec.Body.String())
	}
	fake.cover = "internal_qcpc"
	if rec := srv.do(http.MethodGet, "/api/v1/documents/d-1/prints", ""); !strings.Contains(rec.Body.String(), `"default_cover":"internal_qcpc"`) {
		t.Errorf("form QCPC: %s", rec.Body.String())
	}
	rec := srv.do(http.MethodPost, "/api/v1/documents/d-1/print", `{"purpose":"draft","format":"pdf","cover":"qcpc"}`)
	if rec.Code != http.StatusOK || fake.gotReq.Cover != "qcpc" {
		t.Errorf("cetak: %d %+v", rec.Code, fake.gotReq)
	}
	rec = srv.do(http.MethodPut, "/api/v1/customers/cu-1/qcpc-cover", `{"cover":"qcpc"}`)
	if rec.Code != http.StatusOK || fake.got != (called{method: "SetCustomerCover", id: "cu-1", input: "qcpc"}) || !strings.Contains(rec.Body.String(), `"qcpc_cover":"internal_qcpc"`) {
		t.Errorf("cover customer: %d %+v %s", rec.Code, fake.got, rec.Body.String())
	}
	rec = srv.do(http.MethodPut, "/api/v1/customers/cu-1/qcpc-cover", `{}`)
	if rec.Code != http.StatusOK || fake.got.input != "" {
		t.Errorf("cover customer dikosongkan: %d %+v", rec.Code, fake.got)
	}

	// Halaman QCPC membawa ukuran kertasnya sendiri.
	fake.sheets = []printout.PageSheet{{HTML: "<div>a</div>", PaperW: 297, PaperH: 210, Top: 5, Right: 5, Bottom: 5, Left: 5}, {HTML: "<div>b</div>", PaperW: 420, PaperH: 297, Top: 7, Right: 7, Bottom: 7, Left: 7}}
	rec = srv.do(http.MethodGet, "/api/v1/documents/d-1/page-preview", "")
	for _, want := range []string{`"paper":{"bottom_mm":5,"h_mm":210,"left_mm":5,"right_mm":5,"top_mm":5,"w_mm":297}`, `"paper":{"bottom_mm":7,"h_mm":297,`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("pratinjau tanpa %s: %s", want, rec.Body.String())
		}
	}
}
