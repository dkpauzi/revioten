package server

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/approval"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/auth"
	"github.com/dkpauzi/revioten/internal/change"
	"github.com/dkpauzi/revioten/internal/customer"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/health"
	"github.com/dkpauzi/revioten/internal/inbox"
	"github.com/dkpauzi/revioten/internal/integration"
	"github.com/dkpauzi/revioten/internal/masterimport"
	"github.com/dkpauzi/revioten/internal/metrics"
	"github.com/dkpauzi/revioten/internal/notify"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/printout"
	"github.com/dkpauzi/revioten/internal/process"
	"github.com/dkpauzi/revioten/internal/product"
	"github.com/dkpauzi/revioten/internal/review"
	"github.com/dkpauzi/revioten/internal/settings"
	"github.com/dkpauzi/revioten/internal/signature"
	"github.com/dkpauzi/revioten/internal/storage"
	"github.com/dkpauzi/revioten/internal/submission"
	"github.com/dkpauzi/revioten/internal/template"
)

// realDeps menyusun semua service sungguhan di atas satu database test, untuk
// test yang memanggil handler lengkap (izin per operasi, uji performa D-228).
func realDeps(t *testing.T, pool *pgxpool.Pool) (Deps, *access.Checker) {
	t.Helper()
	checker := access.NewChecker(pool)
	attachmentStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	authSvc := auth.NewService(pool, checker)
	customers := customer.NewService(pool, checker)
	products := product.NewService(pool, checker)
	return Deps{
		DB: pool, Customers: customers, Auth: authSvc, Access: checker,
		Audit: audit.NewService(pool, checker), Products: products, Processes: process.NewService(pool, checker),
		Numbering: numbering.NewService(pool, checker), Changes: change.NewService(pool, checker),
		Approval: approval.NewService(pool, checker), Settings: settings.NewService(pool, checker, authSvc),
		Templates: template.NewService(pool, checker), ProcessTemplates: template.NewProcessService(pool, checker),
		Documents: document.NewService(pool, checker), RefDocs: template.NewRefDocService(pool, checker),
		ChangeRequests: change.NewRequestService(pool, checker).WithStorage(attachmentStore),
		Printing:       printout.NewService(pool, checker, document.NewService(pool, checker), attachmentStore, "missing-browser"),
		Migration:      document.NewService(pool, checker), Metrics: metrics.NewService(pool, checker), Roles: authSvc,
		ServiceAccounts: integration.NewService(pool, checker, nil, nil),
		Notifications:   notify.NewService(pool, checker, nil, notify.Config{}, nil),
		Reviews:         review.NewService(pool, checker),
		Inbox:           inbox.NewService(pool, checker),
		Signatures:      signature.NewService(pool, checker, authSvc),
		Health:          health.NewService(pool, checker, ""),
		Submissions:     submission.NewService(pool, checker, attachmentStore, "missing-browser"),
		MasterImport:    masterimport.NewService(checker, customers, products),
	}, checker
}
