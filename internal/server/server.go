// Package server adalah adapter HTTP: daftar route, handler, dan format error.
// Paket ini tipis dan tidak memuat aturan bisnis (R-API-01). Aturan ada di
// paket domain seperti internal/customer.
package server

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/approval"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/auth"
	"github.com/dkpauzi/revioten/internal/change"
	"github.com/dkpauzi/revioten/internal/customer"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/masterimport"
	"github.com/dkpauzi/revioten/internal/numbering"
	"github.com/dkpauzi/revioten/internal/printout"
	"github.com/dkpauzi/revioten/internal/process"
	"github.com/dkpauzi/revioten/internal/product"
	"github.com/dkpauzi/revioten/internal/settings"
	"github.com/dkpauzi/revioten/internal/template"
)

// Pinger adalah bagian database yang dipakai /health. *pgxpool.Pool memenuhinya.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Setiap operasi domain di bawah menerima aktor dan memeriksa izinnya sendiri
// lewat access.Authorize (R-API-01, M1.2). Adapter HTTP ini hanya meneruskan
// aktor dari sesi.

// CustomerService adalah operasi customer dan Project Group yang dipakai API.
// *customer.Service memenuhinya; test memakai versi palsu.
type CustomerService interface {
	List(ctx context.Context, actor access.Actor) ([]customer.Customer, error)
	Create(ctx context.Context, actor access.Actor, in customer.NewCustomer) (customer.Customer, error)
	Update(ctx context.Context, actor access.Actor, id string, in customer.CustomerUpdate) (customer.Customer, error)
	ChangeCode(ctx context.Context, actor access.Actor, id, code string) (customer.Customer, error)
	ListProjectGroups(ctx context.Context, actor access.Actor) ([]customer.ProjectGroup, error)
	CreateProjectGroup(ctx context.Context, actor access.Actor, in customer.ProjectGroupInput) (customer.ProjectGroup, error)
	UpdateProjectGroup(ctx context.Context, actor access.Actor, id string, in customer.ProjectGroupInput) (customer.ProjectGroup, error)
	SetDefaultRoute(ctx context.Context, actor access.Actor, id, routeID string) (customer.Customer, error)
}

// ProductService adalah operasi group model, model, dan part number yang
// dipakai API (M1.4). *product.Service memenuhinya; test memakai versi palsu.
type ProductService interface {
	ListModelGroups(ctx context.Context, actor access.Actor, customerID string) ([]product.ModelGroup, error)
	CreateModelGroup(ctx context.Context, actor access.Actor, in product.NewModelGroup) (product.ModelGroup, error)
	RenameModelGroup(ctx context.Context, actor access.Actor, id, name string) (product.ModelGroup, error)
	ListModels(ctx context.Context, actor access.Actor, customerID string) ([]product.Model, error)
	CreateModel(ctx context.Context, actor access.Actor, in product.NewModel) (product.Model, error)
	UpdateModel(ctx context.Context, actor access.Actor, id string, in product.ModelUpdate) (product.Model, error)
	ListPartNumbers(ctx context.Context, actor access.Actor, customerID string) ([]product.PartNumber, error)
	CreatePartNumber(ctx context.Context, actor access.Actor, in product.NewPartNumber) (product.PartNumber, error)
	UpdatePartNumber(ctx context.Context, actor access.Actor, id string, in product.PartNumberUpdate) (product.PartNumber, error)
	// SetEOL menandai model end of life (D-200).
	SetEOL(ctx context.Context, actor access.Actor, id string, eol bool) (product.Model, error)
}

// ProcessService adalah operasi master proses yang dipakai API (M1.5).
// *process.Service memenuhinya; test memakai versi palsu.
type ProcessService interface {
	List(ctx context.Context, actor access.Actor) ([]process.Process, error)
	Get(ctx context.Context, actor access.Actor, id string) (process.Process, error)
	Create(ctx context.Context, actor access.Actor, in process.Input) (process.Process, error)
	Update(ctx context.Context, actor access.Actor, id string, in process.Input) (process.Process, error)
	ImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error)
	Import(ctx context.Context, actor access.Actor, data []byte, commit bool) (process.ImportReport, error)
}

// NumberingService adalah operasi nomor dokumen yang dipakai API: bagian nomor
// (M1.6) dan register nomor (Tahap 2). *numbering.Service memenuhinya; test
// memakai versi palsu.
type NumberingService interface {
	GetSettings(ctx context.Context, actor access.Actor) (numbering.Settings, error)
	UpdateSettings(ctx context.Context, actor access.Actor, in numbering.SettingsInput) (numbering.Settings, error)
	Register(ctx context.Context, actor access.Actor, in numbering.NewNumber) (numbering.Registration, error)
	RegisterSet(ctx context.Context, actor access.Actor, in numbering.NewSet) (numbering.Registration, error)
	Import(ctx context.Context, actor access.Actor, in numbering.ImportInput) (numbering.ImportReport, error)
	ImportFile(ctx context.Context, actor access.Actor, in numbering.FileImportInput) (numbering.ImportReport, error)
	ImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error)
	NextNumber(ctx context.Context, actor access.Actor, customerID, documentTypeID string) (string, error)
	ListNumbers(ctx context.Context, actor access.Actor, f numbering.ListFilter) ([]numbering.DocumentNumber, string, error)
	Void(ctx context.Context, actor access.Actor, id, reason string) (numbering.DocumentNumber, error)
	MakeObsolete(ctx context.Context, actor access.Actor, id, reason string) (numbering.DocumentNumber, error)
	ListDocumentTypes(ctx context.Context, actor access.Actor) ([]numbering.DocumentType, error)
	CreateDocumentType(ctx context.Context, actor access.Actor, in numbering.DocumentTypeInput) (numbering.DocumentType, error)
	UpdateDocumentType(ctx context.Context, actor access.Actor, id string, in numbering.DocumentTypeInput) (numbering.DocumentType, error)
	ListSpecialCodes(ctx context.Context, actor access.Actor) ([]numbering.SpecialCode, error)
	CreateSpecialCode(ctx context.Context, actor access.Actor, in numbering.NewSpecialCode) (numbering.SpecialCode, error)
	RenameSpecialCode(ctx context.Context, actor access.Actor, id, name string) (numbering.SpecialCode, error)
}

// ChangeMasterService adalah operasi daftar untuk perubahan yang dipakai API
// (M1.6): jenis perubahan, sumber perubahan, dan kategori 4M.
// *change.Service memenuhinya; test memakai versi palsu.
type ChangeMasterService interface {
	ListChangeTypes(ctx context.Context, actor access.Actor) ([]change.ChangeType, error)
	RenameChangeType(ctx context.Context, actor access.Actor, id, name string) (change.ChangeType, error)
	ListChangeSources(ctx context.Context, actor access.Actor) ([]change.ChangeSource, error)
	CreateChangeSource(ctx context.Context, actor access.Actor, name string) (change.ChangeSource, error)
	UpdateChangeSource(ctx context.Context, actor access.Actor, id string, in change.ChangeSourceUpdate) (change.ChangeSource, error)
	ListFourMCategories(ctx context.Context, actor access.Actor) ([]change.FourMCategory, error)
	RenameFourMCategory(ctx context.Context, actor access.Actor, id, name string) (change.FourMCategory, error)
	SetApprovalRoute(ctx context.Context, actor access.Actor, id, routeID string) (change.ChangeType, error)
}

// ApprovalService adalah operasi jabatan dan rute approval yang dipakai API
// (M1.8). *approval.Service memenuhinya; test memakai versi palsu.
type ApprovalService interface {
	ListPositions(ctx context.Context, actor access.Actor) ([]approval.Position, error)
	ListCandidates(ctx context.Context, actor access.Actor) ([]approval.Candidate, error)
	RenamePosition(ctx context.Context, actor access.Actor, id, name string) (approval.Position, error)
	AddHolder(ctx context.Context, actor access.Actor, positionID string, in approval.NewHolder) (approval.Holder, error)
	RemoveHolder(ctx context.Context, actor access.Actor, positionID, holderID string) error
	ListRoutes(ctx context.Context, actor access.Actor) ([]approval.Route, error)
	CreateRoute(ctx context.Context, actor access.Actor, in approval.RouteInput) (approval.Route, error)
	UpdateRoute(ctx context.Context, actor access.Actor, id string, in approval.RouteInput) (approval.Route, error)
}

// TemplateService adalah operasi format template yang dipakai API (M3.1).
// *template.Service memenuhinya; test memakai versi palsu.
type TemplateService interface {
	ListFormatTemplates(ctx context.Context, actor access.Actor) ([]template.FormatTemplate, error)
	GetFormatVersion(ctx context.Context, actor access.Actor, id string) (template.FormatVersion, error)
	CreateFormatTemplate(ctx context.Context, actor access.Actor, in template.NewTemplate) (template.FormatTemplate, error)
	RenameFormatTemplate(ctx context.Context, actor access.Actor, id, name string) (template.FormatTemplate, error)
	SetFormatTemplateHidden(ctx context.Context, actor access.Actor, id string, hidden bool) (template.FormatTemplate, error)
	SetFormSetHidden(ctx context.Context, actor access.Actor, id string, hidden bool) (template.FormSet, error)
	AddField(ctx context.Context, actor access.Actor, versionID string, in template.NewField) (template.FormatVersion, error)
	UpdateField(ctx context.Context, actor access.Actor, versionID, fieldID string, in template.FieldUpdate) (template.FormatVersion, error)
	SetRatingCriteria(ctx context.Context, actor access.Actor, versionID string, ratings []template.Rating) (template.FormatVersion, error)
	SaveSymbols(ctx context.Context, actor access.Actor, versionID string, symbols []template.Symbol) (template.FormatVersion, error)
	SetHighlights(ctx context.Context, actor access.Actor, versionID string, in template.HighlightSettings) (template.FormatVersion, error)
	SetFormNumber(ctx context.Context, actor access.Actor, versionID, number string) (template.FormatVersion, error)
	// Form set (langkah D, D-133, D-139).
	ListFormSets(ctx context.Context, actor access.Actor) (template.FormSetList, error)
	CreateFormSet(ctx context.Context, actor access.Actor, in template.NewFormSet) (template.FormSet, error)
	SetFormSetSheets(ctx context.Context, actor access.Actor, versionID string, sheets template.FormSetSheets) (template.FormSet, error)
	NewFormSetVersion(ctx context.Context, actor access.Actor, formSetID string) (template.FormSet, error)
	PublishFormSetVersion(ctx context.Context, actor access.Actor, versionID string) (template.FormSet, error)
	SetCustomerFormSet(ctx context.Context, actor access.Actor, customerID, formSetID string) error
	// Tabel AP (form set langkah A, D-134).
	SetAPRules(ctx context.Context, actor access.Actor, versionID string, rules []template.APRule) (template.FormatVersion, error)
	ActionPriorityOf(ctx context.Context, actor access.Actor, versionID string, severity, occurrence, detection int) (string, error)
	// Versi terbit dan versi baru (M3.4, R-TPL-05).
	PublishFormatVersion(ctx context.Context, actor access.Actor, versionID string) (template.FormatVersion, error)
	NewFormatVersion(ctx context.Context, actor access.Actor, templateID string) (template.FormatVersion, error)
}

// ProcessTemplateService adalah operasi process template yang dipakai API
// (M3.2). *template.ProcessService memenuhinya; test memakai versi palsu.
type ProcessTemplateService interface {
	ListProcessTemplates(ctx context.Context, actor access.Actor) ([]template.ProcessTemplate, error)
	GetProcessVersion(ctx context.Context, actor access.Actor, id string) (template.ProcessVersion, error)
	CreateProcessTemplate(ctx context.Context, actor access.Actor, processID string) (template.ProcessTemplate, error)
	AddSubprocess(ctx context.Context, actor access.Actor, versionID, name string) (template.ProcessVersion, error)
	UpdateSubprocess(ctx context.Context, actor access.Actor, versionID, subprocessID string, in template.SubprocessUpdate) (template.ProcessVersion, error)
	AddPoint(ctx context.Context, actor access.Actor, versionID string, in template.NewPoint) (template.ProcessVersion, error)
	UpdatePoint(ctx context.Context, actor access.Actor, versionID, pointID string, in template.PointUpdate) (template.ProcessVersion, error)
	// Cakupan poin dan varian (M3.3, D-129).
	AddVariant(ctx context.Context, actor access.Actor, versionID, pointID string, in template.NewVariant) (template.ProcessVersion, error)
	UpdateVariant(ctx context.Context, actor access.Actor, versionID, variantID string, in template.VariantUpdate) (template.ProcessVersion, error)
	ResolvePoints(ctx context.Context, actor access.Actor, versionID, modelID string) (template.Resolved, error)
	// Versi terbit dan versi baru (M3.4, R-TPL-05).
	PublishProcessVersion(ctx context.Context, actor access.Actor, versionID string) (template.ProcessVersion, error)
	NewProcessVersion(ctx context.Context, actor access.Actor, templateID string) (template.ProcessVersion, error)
	// Import isi dari Excel (I3).
	ContentImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error)
	ImportContent(ctx context.Context, actor access.Actor, data []byte, commit bool) (template.ContentImportReport, error)
}

// DocumentService adalah operasi dokumen yang dipakai API (M4.1).
// *document.Service memenuhinya; test memakai versi palsu.
type DocumentService interface {
	List(ctx context.Context, actor access.Actor, customerID string) ([]document.Summary, error)
	Create(ctx context.Context, actor access.Actor, in document.NewDocument) (document.Document, error)
	Get(ctx context.Context, actor access.Actor, id string) (document.Document, error)
	// Dokumen terbit untuk pembaca dengan L-1 (D-195).
	ListReleased(ctx context.Context, actor access.Actor, customerID string) ([]document.Summary, error)
	Released(ctx context.Context, actor access.Actor, id string) (document.Document, error)
	ReleasedComparison(ctx context.Context, actor access.Actor, id string) (document.Comparison, error)
	// MarkReady memberi tanda siap cetak pada draft (D-202).
	MarkReady(ctx context.Context, actor access.Actor, id string) ([]document.Revision, error)
	SetHeader(ctx context.Context, actor access.Actor, id string, header map[string]any, version int) (document.Document, error)
	SetFrontSheet(ctx context.Context, actor access.Actor, id string, in document.FrontSheetInput) (document.Document, error)
	AddRow(ctx context.Context, actor access.Actor, id string, in document.NewRow) (document.Document, error)
	AddRows(ctx context.Context, actor access.Actor, id string, rows []document.NewRow) (document.Document, error)
	Composition(ctx context.Context, actor access.Actor, id, versionID, sectionKey string) (document.Composition, error)
	Compose(ctx context.Context, actor access.Actor, id string, in document.Compose) (document.Document, error)
	PFDComposition(ctx context.Context, actor access.Actor, id string) (document.PFDComposition, error)
	ComposeFromPFD(ctx context.Context, actor access.Actor, id string, choices []document.StepChoice) (document.Document, error)
	Reorder(ctx context.Context, actor access.Actor, id string, in document.Order) (document.Document, error)
	SetRowCount(ctx context.Context, actor access.Actor, id string, in document.RowCount) (document.Document, error)
	CopyFrom(ctx context.Context, actor access.Actor, id, sourceID string) (document.Document, error)
	Differences(ctx context.Context, actor access.Actor, id string) ([]document.RowDifference, error)
	Comparison(ctx context.Context, actor access.Actor, id string) (document.Comparison, error)
	MarkChecked(ctx context.Context, actor access.Actor, id, sectionKey, processID string, checked bool) (document.Comparison, error)
	AddSection(ctx context.Context, actor access.Actor, id string, in document.NewSection) (document.Document, error)
	UpdateSection(ctx context.Context, actor access.Actor, id, sectionID string, in document.SectionUpdate) (document.Document, error)
	RemoveSection(ctx context.Context, actor access.Actor, id, sectionID string) (document.Document, error)
	Detach(ctx context.Context, actor access.Actor, id, rowID, reason string) (document.Document, error)
	Release(ctx context.Context, actor access.Actor, id string) (document.Document, error)
	Revisions(ctx context.Context, actor access.Actor, id string) ([]document.Revision, error)
	Diff(ctx context.Context, actor access.Actor, id string, from int, to *int, processID string) (document.Diff, error)
	Templates(ctx context.Context, actor access.Actor, id string) ([]document.TemplateLink, error)
	SetTemplateMode(ctx context.Context, actor access.Actor, id, templateID, mode, reason string) ([]document.TemplateLink, error)
	FillReferences(ctx context.Context, actor access.Actor, id string) (document.Document, error)
	UpdateRow(ctx context.Context, actor access.Actor, id, rowID string, in document.RowUpdate) (document.Document, error)
	DeleteRow(ctx context.Context, actor access.Actor, id, rowID string) (document.Document, error)
}

// ChangeRequestService adalah operasi perubahan (Tahap 5).
// *change.RequestService memenuhinya; test memakai versi palsu.
// PrintService adalah operasi cetak, scan, layout, dan verifikasi (Tahap 6).
type PrintService interface {
	Print(ctx context.Context, actor access.Actor, id string, req printout.Request) (printout.File, error)
	Preview(ctx context.Context, actor access.Actor, id string, revision *int) (printout.PageView, error)
	Logs(ctx context.Context, actor access.Actor, id string) ([]printout.Log, error)
	UploadScan(ctx context.Context, actor access.Actor, id, fileName string, r io.Reader) (printout.Scan, error)
	OpenScan(ctx context.Context, actor access.Actor, id string, revision int) (printout.Scan, *os.File, error)
	Verify(ctx context.Context, actor access.Actor, revisionID string) (printout.Verification, error)
	Layouts(ctx context.Context, actor access.Actor) ([]printout.PrintLayout, error)
	CreateLayout(ctx context.Context, actor access.Actor, in printout.LayoutInput) (printout.PrintLayout, error)
	UpdateLayout(ctx context.Context, actor access.Actor, id string, in printout.LayoutInput) (printout.PrintLayout, error)
	SetCustomerLayout(ctx context.Context, actor access.Actor, customerID, documentTypeID, layoutID string) error
	CustomerLayouts(ctx context.Context, actor access.Actor, customerID string) (printout.CustomerChoice, error)
	SetCustomerCover(ctx context.Context, actor access.Actor, customerID, cover string) error
	DefaultCover(ctx context.Context, actor access.Actor, id string) (string, error)
}

type ChangeRequestService interface {
	List(ctx context.Context, actor access.Actor, customerID string) ([]change.Change, error)
	Mine(ctx context.Context, actor access.Actor) ([]change.OwnRequest, error)
	ForDocument(ctx context.Context, actor access.Actor, documentID string) ([]change.Change, error)
	Get(ctx context.Context, actor access.Actor, id string) (change.Change, error)
	Create(ctx context.Context, actor access.Actor, in change.NewChange) (change.Change, error)
	AddDocument(ctx context.Context, actor access.Actor, id, documentID string) (change.Change, error)
	RemoveDocument(ctx context.Context, actor access.Actor, id, documentID string) (change.Change, error)
	AddAttachment(ctx context.Context, actor access.Actor, id, fileName string, r io.Reader) (change.Change, error)
	RemoveAttachment(ctx context.Context, actor access.Actor, id, attachmentID string) (change.Change, error)
	OpenAttachment(ctx context.Context, actor access.Actor, id, attachmentID string) (change.Attachment, *os.File, error)
	Verify(ctx context.Context, actor access.Actor, id string, accept bool, note string) (change.Change, error)
	SaveImpacts(ctx context.Context, actor access.Actor, id string, items []change.ImpactInput) (change.Change, error)
	Preview(ctx context.Context, actor access.Actor, versionID, scope string) ([]change.PreviewItem, error)
	Propagate(ctx context.Context, actor access.Actor, in change.Propagation) ([]change.Change, error)
	CreateYokoten(ctx context.Context, actor access.Actor, in change.NewYokoten) (change.Yokoten, error)
	SubmitSQAM(ctx context.Context, actor access.Actor, in change.SQAMChange) (change.Change, error)
	// Perubahan logo (D-223).
	PendingLogoChange(ctx context.Context, actor access.Actor, customerID string) (*change.PendingLogo, error)
	SubmitLogoChange(ctx context.Context, actor access.Actor, in change.LogoChange) (change.Change, error)
	GetYokoten(ctx context.Context, actor access.Actor, id string) (change.Yokoten, error)
	ListYokotens(ctx context.Context, actor access.Actor) ([]change.Yokoten, error)
	Decide(ctx context.Context, actor access.Actor, yokotenID, targetID, decision, reason string) (change.Yokoten, error)
}

// RefDocService adalah operasi master dokumen terkait (D-130, D-156).
// *template.RefDocService memenuhinya; test memakai versi palsu.
type RefDocService interface {
	List(ctx context.Context, actor access.Actor) ([]template.RefDocument, error)
	Create(ctx context.Context, actor access.Actor, in template.NewRefDocument) (template.RefDocument, error)
	Update(ctx context.Context, actor access.Actor, id string, in template.RefDocumentUpdate) (template.RefDocument, error)
	AddLink(ctx context.Context, actor access.Actor, id string, in template.NewRefLink) (template.RefDocument, error)
	RemoveLink(ctx context.Context, actor access.Actor, id, linkID string) (template.RefDocument, error)
}

// SettingsService adalah operasi pengaturan sistem yang dipakai API (M1.8).
// *settings.Service memenuhinya; test memakai versi palsu.
type SettingsService interface {
	Get(ctx context.Context, actor access.Actor) (settings.Settings, error)
	Apply(ctx context.Context, actor access.Actor, in settings.Update) (settings.Settings, error)
	// Nama perusahaan dan logo cetakan (bagian C, E-144).
	Company(ctx context.Context, actor access.Actor) (settings.Company, error)
	SetCompanyName(ctx context.Context, actor access.Actor, name string) (settings.Company, error)
	Logo(ctx context.Context) ([]byte, error)
	SetLogo(ctx context.Context, actor access.Actor, data []byte, revise bool) (settings.Company, error)
	ResetLogo(ctx context.Context, actor access.Actor, revise bool) (settings.Company, error)
}

// AuthService adalah operasi login, sesi, dan pengelolaan akun yang dipakai API.
// *auth.Service memenuhinya; test memakai versi palsu.
type AuthService interface {
	Login(ctx context.Context, login, password string) (access.Actor, string, error)
	Authenticate(ctx context.Context, token string) (access.Actor, error)
	Logout(ctx context.Context, actor access.Actor, token string) error
	ChangePassword(ctx context.Context, actor access.Actor, current, newPassword string) (string, error)
	ListAccounts(ctx context.Context, actor access.Actor) ([]auth.AccountInfo, error)
	GetAccount(ctx context.Context, actor access.Actor, accountID string) (auth.AccountInfo, error)
	CreateAccount(ctx context.Context, actor access.Actor, in auth.NewAccount) (auth.AccountInfo, string, error)
	ResetPassword(ctx context.Context, actor access.Actor, accountID string) (string, error)
	DisableAccount(ctx context.Context, actor access.Actor, accountID string) (auth.AccountInfo, error)
	EnableAccount(ctx context.Context, actor access.Actor, accountID string) (auth.AccountInfo, error)
	SetRoles(ctx context.Context, actor access.Actor, accountID string, grants []access.RoleGrant) error
	AccountImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error)
	ImportAccounts(ctx context.Context, actor access.Actor, data []byte, commit bool) (auth.AccountImport, error)
}

// MasterImportService adalah import master data dari Excel (I5).
// *masterimport.Service memenuhinya.
type MasterImportService interface {
	Template(ctx context.Context, actor access.Actor) ([]byte, error)
	Import(ctx context.Context, actor access.Actor, data []byte, commit bool) (masterimport.Report, error)
}

// AccessService adalah operasi hak akses yang dipakai API.
// *access.Checker memenuhinya; test memakai versi palsu.
type AccessService interface {
	Permissions(ctx context.Context, actor access.Actor) ([]access.Permission, error)
	ListRoles(ctx context.Context, actor access.Actor) ([]access.Role, error)
}

// AuditService adalah operasi membaca audit log yang dipakai API (M1.3).
// *audit.Service memenuhinya; test memakai versi palsu.
type AuditService interface {
	List(ctx context.Context, actor access.Actor, before int64, limit int) ([]audit.Entry, error)
	Verify(ctx context.Context, actor access.Actor) (audit.Verification, error)
}

// Deps berisi semua yang dibutuhkan handler.
type Deps struct {
	DB        Pinger
	Customers CustomerService
	Auth      AuthService
	Access    AccessService
	Audit     AuditService
	Products  ProductService
	Processes ProcessService
	Numbering NumberingService
	Changes   ChangeMasterService
	Approval  ApprovalService
	Settings  SettingsService
	Templates TemplateService
	// MasterImport adalah import master data dari Excel (I5).
	MasterImport MasterImportService
	// ProcessTemplates adalah pustaka proses (M3.2).
	ProcessTemplates ProcessTemplateService
	// Documents adalah dokumen dan barisnya (M4.1).
	Documents DocumentService
	// RefDocs adalah master dokumen terkait (D-130).
	RefDocs RefDocService
	// ChangeRequests adalah perubahan (Tahap 5).
	ChangeRequests ChangeRequestService
	Printing       PrintService
	// Migration dan Metrics adalah migrasi dokumen lama dan dasbor (Tahap 7).
	Migration MigrationService
	Metrics   MetricsService
	// Roles adalah katalog hak dan isi peran (M8.1).
	Roles RoleService
	// ServiceAccounts dan Integration adalah API integrasi (Tahap 9).
	// Integration adalah handler /integration/v1; nil berarti tidak dipasang.
	ServiceAccounts ServiceAccountService
	Integration     http.Handler
	// Notifications adalah email notifikasi (D-194).
	Notifications NotificationService
	// Reviews adalah review berkala (D-196).
	Reviews ReviewService
	// Inbox adalah daftar "Waiting for you" di Home (D-202).
	Inbox InboxService
	// Signatures adalah tanda tangan digital (D-198).
	Signatures SignatureService
	// Health adalah dasbor admin dan pencatat error server (D-205).
	Health HealthService
	// Submissions adalah Form Control Submission per dokumen (D-207).
	Submissions SubmissionService
	// Logger untuk log server. Bila nil, dipakai slog.Default().
	Logger *slog.Logger
}

// NewHandler menyusun semua route server:
//   - route API dari kontrak api/openapi.yaml (lihat api.gen.go), termasuk /health;
//   - tampilan web (SvelteKit) dari ui untuk alamat lainnya.
//
// Setiap permintaan mendapat request ID (requestid.go), dan permintaan yang
// mengubah data dari situs lain ditolak (cek Origin, brief bagian 16).
func NewHandler(ui fs.FS, deps Deps) http.Handler {
	log := deps.Logger
	if log == nil {
		log = slog.Default()
	}
	a := &apiServer{
		db: deps.DB, customers: deps.Customers, auth: deps.Auth, access: deps.Access,
		audit: deps.Audit, products: deps.Products, processes: deps.Processes,
		numbering: deps.Numbering, changes: deps.Changes, approval: deps.Approval, settings: deps.Settings,
		templates: deps.Templates, processTemplates: deps.ProcessTemplates, documents: deps.Documents, refDocs: deps.RefDocs, changeRequests: deps.ChangeRequests, printing: deps.Printing,
		migration: deps.Migration, metrics: deps.Metrics, reviews: deps.Reviews, inbox: deps.Inbox, signatures: deps.Signatures, health: deps.Health, submissions: deps.Submissions, roles: deps.Roles,
		serviceAccounts: deps.ServiceAccounts, notifications: deps.Notifications, masterImport: deps.MasterImport, log: log,
	}

	// Route dari kontrak didaftarkan oleh kode hasil generate ke mux khusus API.
	// Strict handler membaca body JSON dan menulis jawaban bertipe; error-nya
	// diserahkan ke handler error kita supaya formatnya sesuai R-API-13.
	apiMux := http.NewServeMux()
	strict := NewStrictHandlerWithOptions(a, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  a.requestError,
		ResponseErrorHandlerFunc: a.responseError,
	})
	HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseRouter:       apiMux,
		ErrorHandlerFunc: a.requestError,
		// Semua route API butuh sesi, kecuali publicRoutes (session.go).
		Middlewares: []MiddlewareFunc{a.requireSession},
	})
	api := limitBody(a.routeAPI(apiMux))

	mux := http.NewServeMux()
	// E-17 (diputuskan): /health ada di root sebagai endpoint operasional,
	// di luar /api/v1, dan tercatat di kontrak sejak M0.5.
	mux.Handle("/health", api)
	mux.Handle("/api/", api)
	// API integrasi untuk aplikasi lain (Tahap 9): kontrak, token, dan
	// format error sendiri, tanpa sesi cookie (R-API-02).
	if deps.Integration != nil {
		mux.Handle("/integration/", deps.Integration)
	}
	// Pola "/" sengaja tanpa method. Pola "GET /" ditolak ServeMux karena
	// bentrok dengan "/api/": untuk GET /api/x, yang satu lebih sempit di
	// method, yang lain lebih sempit di path, jadi tidak ada yang menang.
	// Method selain GET dan HEAD ditolak di dalam handleSPA.
	mux.Handle("/", handleSPA(ui, a.loggedIn))

	// CrossOriginProtection (Go 1.25+) menolak POST, PUT, PATCH, dan DELETE
	// yang datang dari situs lain, dengan membaca header Sec-Fetch-Site dan
	// Origin dari browser. Ini perlindungan CSRF untuk cookie sesi.
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(a.crossOriginDenied))
	return withRequestID(csrf.Handler(mux))
}

// apiServer menjalankan operasi di kontrak (StrictServerInterface di api.gen.go).
// Isinya dibagi per file: health.go, session.go, accounts.go, customers.go,
// dan apierror.go.
type apiServer struct {
	db        Pinger
	customers CustomerService
	auth      AuthService
	access    AccessService
	audit     AuditService
	products  ProductService
	// masterImport adalah import master data dari Excel (I5).
	masterImport MasterImportService
	processes    ProcessService
	numbering    NumberingService
	changes      ChangeMasterService
	approval     ApprovalService
	settings     SettingsService
	templates    TemplateService
	// processTemplates adalah pustaka proses (M3.2).
	processTemplates ProcessTemplateService
	documents        DocumentService
	refDocs          RefDocService
	changeRequests   ChangeRequestService
	printing         PrintService
	migration        MigrationService
	metrics          MetricsService
	reviews          ReviewService
	inbox            InboxService
	signatures       SignatureService
	health           HealthService
	submissions      SubmissionService
	roles            RoleService
	serviceAccounts  ServiceAccountService
	notifications    NotificationService
	log              *slog.Logger
}
