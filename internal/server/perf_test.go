package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/auth"
	"github.com/dkpauzi/revioten/internal/change"
	"github.com/dkpauzi/revioten/internal/customer"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/db/dbtest"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/inbox"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/process"
	"github.com/dkpauzi/revioten/internal/product"
	"github.com/dkpauzi/revioten/internal/template"
)

// Uji performa (D-228, usulan E-148). Setiap endpoint baca utama dipanggil
// dua kali: dengan data kecil dan dengan data besar. Dua syaratnya:
//
//   - Bebas N+1: jumlah query per request tidak boleh naik mengikuti jumlah
//     baris atau dokumen. Selisih kecil (perfQueryGrowth) diizinkan untuk
//     query yang memang bergantung pada jenis isi, bukan banyaknya.
//   - Cepat: request dengan data besar selesai di bawah perfLimit di
//     localhost (median tiga kali panggil, sesudah satu pemanasan).
//
// Data besar: satu set PFD 40 langkah, PFMEA 300 baris, CP 220 baris, dan
// 51 dokumen untuk satu customer. Data kecil: PFD 4 langkah, PFMEA 30 baris,
// CP 22 baris, dan 6 dokumen.
//
// Jalur tulis (tambah banyak baris sekaligus, rakit dari PFD) hanya diukur,
// karena jumlah query-nya memang naik sedikit mengikuti isi: AddRows menulis
// semua baris dengan satu INSERT, tetapi memeriksa setiap proses berbeda
// satu kali, dan rakit dari PFD menulis dua query per langkah. Syaratnya
// hanya waktu di bawah perfWriteLimit.
//
// Hasilnya ditulis ke tabel di log test (go test -v -run TestPerformance).
// Bila REVIOTEN_PERF_OUT diisi, tabelnya juga ditulis ke berkas itu.

const (
	perfLimit       = 500 * time.Millisecond
	perfWriteLimit  = 2 * time.Second
	perfQueryGrowth = 2
)

func TestPerformance(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	deps, checker := realDeps(t, pool)
	handler := NewHandler(fstest.MapFS{}, deps)
	authSvc := deps.Auth.(*auth.Service)
	customers := deps.Customers.(*customer.Service)
	products := deps.Products.(*product.Service)
	processes := deps.Processes.(*process.Service)
	numbers := deps.Numbering.(*numbering.Service)
	docs := deps.Documents.(*document.Service)
	templates := template.NewService(pool, checker)

	// Akun: admin pertama dan satu PPAP Engineer Supervisor (semua hak kerja).
	if _, err := authSvc.CreateFirstAdmin(ctx, "Admin Uji", "admin.uji", "kuda terbang di atas sawah"); err != nil {
		t.Fatal(err)
	}
	admin, _, err := authSvc.Login(ctx, "admin.uji", "kuda terbang di atas sawah")
	if err != nil {
		t.Fatal(err)
	}
	_, temporary, err := authSvc.CreateAccount(ctx, admin, auth.NewAccount{
		PersonName: "Supervisor Uji", Kind: auth.KindWork, Login: "supervisor.uji",
		Roles: []access.RoleGrant{{Role: access.RolePPAPEngineerSupervisor, Scope: access.ScopeAll}},
	})
	if err != nil {
		t.Fatal(err)
	}
	engineer, _, err := authSvc.Login(ctx, "supervisor.uji", temporary)
	if err != nil {
		t.Fatal(err)
	}
	token, err := authSvc.ChangePassword(ctx, engineer, temporary, "perahu kertas di sungai jernih")
	if err != nil {
		t.Fatal(err)
	}

	// Master data: satu customer, satu model, dan 40 proses.
	group, err := customers.CreateProjectGroup(ctx, engineer, customer.ProjectGroupInput{Code: "GR1", Name: "Project Group 1"})
	if err != nil {
		t.Fatal(err)
	}
	cust, err := customers.Create(ctx, engineer, customer.NewCustomer{Code: "XY", Name: "Customer Uji", ProjectGroupID: group.ID})
	if err != nil {
		t.Fatal(err)
	}
	model, err := products.CreateModel(ctx, engineer, product.NewModel{CustomerID: cust.ID, Name: "X100"})
	if err != nil {
		t.Fatal(err)
	}
	var procs []string
	for i := range 40 {
		p, err := processes.Create(ctx, engineer, process.Input{Name: fmt.Sprintf("Proses %02d", i+1)})
		if err != nil {
			t.Fatal(err)
		}
		procs = append(procs, p.ID)
	}

	// Form set bawaan (AIAG 4th) diterbitkan.
	sets, err := templates.ListFormSets(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	v1 := sets.Sets[0].Versions[0]
	for _, id := range []string{v1.PFD.FormatVersionID, v1.PFMEA.FormatVersionID, v1.CP.FormatVersionID} {
		if _, err := templates.PublishFormatVersion(ctx, engineer, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := templates.PublishFormSetVersion(ctx, engineer, v1.ID); err != nil {
		t.Fatal(err)
	}

	// newSet membuat satu set dokumen. steps langkah PFD; baris PFMEA dan CP
	// dibagi rata ke langkah-langkah itu.
	type write struct {
		name    string
		queries int64
		took    time.Duration
	}
	var writes []write
	setNo, formSet := 0, "" // formSet "" berarti form set bawaan
	newSet := func(steps, pfmeaRows, cpRows int) map[string]document.Document {
		setNo++
		reg, err := numbers.RegisterSet(ctx, engineer, numbering.NewSet{CustomerID: cust.ID, IdempotencyKey: fmt.Sprintf("perf-%d", setNo)})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]document.Document{}
		for _, n := range reg.Numbers {
			if n.Status != "reserved" {
				continue
			}
			d, err := docs.Create(ctx, engineer, document.NewDocument{NumberID: n.ID, ModelIDs: []string{model.ID}, FormSetID: formSet})
			if err != nil {
				t.Fatal(err)
			}
			out[d.DocumentType.Key] = d
		}
		fill := func(d document.Document, count int, content func(field map[string]string, i int) map[string]any) {
			if count == 0 {
				return
			}
			format, err := template.LoadFormatVersion(ctx, db.New(pool), d.FormatVersionID)
			if err != nil {
				t.Fatal(err)
			}
			field := map[string]string{}
			for _, f := range format.Fields {
				field[f.Key] = f.ID
			}
			var rows []document.NewRow
			for i := range count {
				step := i * steps / count
				rows = append(rows, document.NewRow{
					OperationNumber: fmt.Sprint((step + 1) * 10), ProcessID: procs[step%len(procs)], Content: content(field, i),
				})
			}
			cctx, n := dbtest.CountQueries(ctx)
			start := time.Now()
			if _, err := docs.AddRows(cctx, engineer, d.ID, rows); err != nil {
				t.Fatal(err)
			}
			if setNo <= 2 {
				writes = append(writes, write{fmt.Sprintf("Tambah %d baris %s", count, d.DocumentType.Key), n.Load(), time.Since(start)})
			}
		}
		fill(out["pfd"], steps, func(f map[string]string, i int) map[string]any {
			if i%4 == 3 {
				return map[string]any{f["flow_symbol"]: "decision", f["ng_disposition"]: "scrap"}
			}
			return map[string]any{f["flow_symbol"]: "process"}
		})
		fill(out["pfmea"], pfmeaRows, func(f map[string]string, i int) map[string]any {
			return map[string]any{
				f["failure_mode"]: fmt.Sprintf("Failure mode %d", i), f["failure_effect"]: "Product NG",
				f["severity"]: 7, f["failure_cause"]: "Setting salah", f["occurrence"]: 4, f["detection"]: 5,
			}
		})
		fill(out["cp"], cpRows, func(f map[string]string, i int) map[string]any {
			if point := f["control_point"]; point != "" { // QCPC Koito
				return map[string]any{point: fmt.Sprintf("Karakteristik %d", i), f["reaction_plan"]: "Stop, lapor leader"}
			}
			return map[string]any{
				f["machine_tool"]: "Mesin", f["process_characteristic"]: fmt.Sprintf("Karakteristik %d", i),
				f["process_specification"]: "Sesuai WI", f["sample_frequency"]: "Setiap lot", f["reaction_plan"]: "Stop, lapor leader",
			}
		})
		return out
	}

	// measure memanggil satu GET: satu pemanasan, lalu tiga kali. Hasilnya
	// jumlah query pada panggilan terakhir dan median waktunya.
	measure := func(path string) (int64, time.Duration) {
		var queries int64
		var times []time.Duration
		for i := range 4 {
			cctx, n := dbtest.CountQueries(ctx)
			req := httptest.NewRequestWithContext(cctx, http.MethodGet, path, nil)
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
			rec := httptest.NewRecorder()
			start := time.Now()
			handler.ServeHTTP(rec, req)
			took := time.Since(start)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d %s", path, rec.Code, rec.Body.String())
			}
			if i > 0 {
				times = append(times, took)
			}
			queries = n.Load()
		}
		slices.Sort(times)
		return queries, times[1]
	}

	type result struct {
		name           string
		small, big     int64
		smallMS, bigMS time.Duration
	}
	var results []result
	compare := func(name, smallPath, bigPath string) {
		sq, st := measure(smallPath)
		bq, bt := measure(bigPath)
		results = append(results, result{name, sq, bq, st, bt})
		if bq > sq+perfQueryGrowth {
			t.Errorf("%s: query naik dari %d ke %d (dugaan N+1)", name, sq, bq)
		}
		if bt > perfLimit {
			t.Errorf("%s: %v dengan data besar, batas %v", name, bt, perfLimit)
		}
	}

	small := newSet(4, 30, 22)
	big := newSet(40, 300, 220)
	for _, key := range []string{"pfd", "pfmea", "cp"} {
		s, b := small[key].ID, big[key].ID
		compare("Buka dokumen "+key, "/api/v1/documents/"+s, "/api/v1/documents/"+b)
		compare("Pratinjau "+key, "/api/v1/documents/"+s+"/page-preview", "/api/v1/documents/"+b+"/page-preview")
		compare("Riwayat revisi "+key, "/api/v1/documents/"+s+"/revisions", "/api/v1/documents/"+b+"/revisions")
		compare("Beda dengan template "+key, "/api/v1/documents/"+s+"/differences", "/api/v1/documents/"+b+"/differences")
	}
	compare("Rakit dari PFD (CP)", "/api/v1/documents/"+small["cp"].ID+"/pfd-composition", "/api/v1/documents/"+big["cp"].ID+"/pfd-composition")
	compare("PFMEA dan CP berdampingan", "/api/v1/documents/"+small["pfmea"].ID+"/pfmea-cp", "/api/v1/documents/"+big["pfmea"].ID+"/pfmea-cp")

	// Daftar: 6 dokumen (dua set di atas), lalu 51 dokumen.
	lists := []struct{ name, path string }{
		{"Daftar dokumen", "/api/v1/documents?customer_id=" + cust.ID},
		{"Register nomor", "/api/v1/document-numbers?customer_id=" + cust.ID},
		{"Dokumen lama (migrasi)", "/api/v1/migration/overview?customer_id=" + cust.ID},
		{"Dokumen terbit", "/api/v1/released-documents?customer_id=" + cust.ID},
		{"Review 3 tahun", "/api/v1/periodic-reviews/sets?customer_id=" + cust.ID + "&all=true"},
		{"Dasbor", "/api/v1/metrics?customer_id=" + cust.ID},
		{"Kotak masuk", "/api/v1/inbox"},
		{"Permintaan saya", "/api/v1/change-requests"},
		{"Terakhir dibuka", "/api/v1/recent-documents"},
		{"Kinerja PPAP", "/api/v1/performance?period=year&date=2026-11-30"},
	}
	// Terakhir dibuka: satu dokumen, lalu lima (batasnya, K-9).
	open := func(id string) {
		t.Helper()
		cctx, n := dbtest.CountQueries(db.WithSubject(ctx, engineer.AccountID))
		start := time.Now()
		if err := deps.Inbox.Remember(cctx, engineer, id, inbox.ViewDraft); err != nil {
			t.Fatal(err)
		}
		if len(writes) == 0 || writes[len(writes)-1].name != "Catat dokumen yang dibuka" {
			writes = append(writes, write{"Catat dokumen yang dibuka", n.Load(), time.Since(start)})
		}
	}
	open(small["cp"].ID)
	// Permintaan saya (D-244): satu permintaan, lalu 16.
	var trigger, content string
	if err := pool.QueryRow(ctx, "SELECT s.id, t.id FROM change_sources s, change_types t WHERE s.name = 'Customer claim' AND t.key = 'content'").Scan(&trigger, &content); err != nil {
		t.Fatal(err)
	}
	ask := func(set map[string]document.Document) {
		t.Helper()
		if _, err := deps.ChangeRequests.Create(ctx, engineer, change.NewChange{CustomerID: cust.ID, TriggerID: trigger, ChangeTypeID: content,
			Reason: "Uji", DocumentIDs: []string{set["pfd"].ID, set["pfmea"].ID, set["cp"].ID}}); err != nil {
			t.Fatal(err)
		}
	}
	ask(small)
	before := map[string][2]any{}
	for _, l := range lists {
		q, d := measure(l.path)
		before[l.name] = [2]any{q, d}
	}
	for i := range 15 {
		set := newSet(4, 6, 4)
		ask(set)
		if i < 5 {
			open(set["cp"].ID)
		}
	}
	for _, l := range lists {
		q, d := measure(l.path)
		sq, st := before[l.name][0].(int64), before[l.name][1].(time.Duration)
		results = append(results, result{l.name + " (6 lalu 51 dokumen)", sq, q, st, d})
		if q > sq+perfQueryGrowth {
			t.Errorf("%s: query naik dari %d ke %d (dugaan N+1)", l.name, sq, q)
		}
		if d > perfLimit {
			t.Errorf("%s: %v dengan 51 dokumen, batas %v", l.name, d, perfLimit)
		}
	}

	// Rakit dari PFD: semua langkah dipilih, tanpa process template (baris "--").
	for _, steps := range []int{4, 40} {
		set := newSet(steps, 0, 0)
		comp, err := docs.PFDComposition(ctx, engineer, set["cp"].ID)
		if err != nil {
			t.Fatal(err)
		}
		var choices []document.StepChoice
		for _, st := range comp.Steps {
			choices = append(choices, document.StepChoice{SectionKey: st.SectionKey, Operation: st.Operation, ProcessID: st.ProcessID})
		}
		cctx, n := dbtest.CountQueries(ctx)
		start := time.Now()
		if _, err := docs.ComposeFromPFD(cctx, engineer, set["cp"].ID, choices); err != nil {
			t.Fatal(err)
		}
		writes = append(writes, write{fmt.Sprintf("Rakit CP dari PFD, %d langkah", len(choices)), n.Load(), time.Since(start)})
	}

	// QCPC Koito (sesi Q2): halamannya disusun dan ditulis dengan jalur sendiri.
	for _, fs := range sets.Sets {
		if fs.Name != "Koito set" {
			continue
		}
		v := fs.Versions[0]
		for _, id := range []string{v.PFMEA.FormatVersionID, v.CP.FormatVersionID} {
			if _, err := templates.PublishFormatVersion(ctx, engineer, id); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := templates.PublishFormSetVersion(ctx, engineer, v.ID); err != nil {
			t.Fatal(err)
		}
		formSet = fs.ID
	}
	if formSet == "" {
		t.Fatal("Koito set tidak ada")
	}
	qs, qb := newSet(4, 0, 22)["cp"].ID, newSet(40, 0, 220)["cp"].ID
	compare("Pratinjau QCPC", "/api/v1/documents/"+qs+"/page-preview", "/api/v1/documents/"+qb+"/page-preview")
	// Lembar depan (sesi Q3): 40 langkah dan daftar part terpanjang.
	{
		d, err := docs.Get(ctx, engineer, qb)
		if err != nil {
			t.Fatal(err)
		}
		in := document.FrontSheetInput{Version: d.FrontSheet.Version, Symbols: map[string]string{}}
		for _, s := range d.Flow {
			in.Symbols[s.RowID] = "storage"
		}
		for i := range 300 {
			in.Parts = append(in.Parts, document.FrontPart{Number: fmt.Sprintf("PART-%04d", i), Name: "Part", Sourcing: document.SourcingOut, Supplier: "PT. CONTOH"})
		}
		cctx, n := dbtest.CountQueries(ctx)
		start := time.Now()
		if _, err := docs.SetFrontSheet(cctx, engineer, qb, in); err != nil {
			t.Fatal(err)
		}
		writes = append(writes, write{fmt.Sprintf("Simpan lembar depan, %d langkah dan %d part", len(in.Symbols), len(in.Parts)), n.Load(), time.Since(start)})
	}
	compare("Buka dokumen QCPC", "/api/v1/documents/"+qs, "/api/v1/documents/"+qb)

	var b strings.Builder
	b.WriteString("| Endpoint | Query kecil | Query besar | Waktu kecil | Waktu besar |\n|---|---|---|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | %d | %d | %.1f ms | %.1f ms |\n", r.name, r.small, r.big,
			float64(r.smallMS.Microseconds())/1000, float64(r.bigMS.Microseconds())/1000)
	}
	b.WriteString("\n| Jalur tulis | Query | Waktu |\n|---|---|---|\n")
	for _, w := range writes {
		fmt.Fprintf(&b, "| %s | %d | %.1f ms |\n", w.name, w.queries, float64(w.took.Microseconds())/1000)
		if w.took > perfWriteLimit {
			t.Errorf("%s: %v, batas %v", w.name, w.took, perfWriteLimit)
		}
	}
	t.Log("\n" + b.String())
	if out := os.Getenv("REVIOTEN_PERF_OUT"); out != "" {
		if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
			t.Error(err)
		}
	}
}
