package server

// Handler migrasi dan dasbor (Tahap 7). Aturannya ada di internal/document
// (migrate.go, link.go, excelcompare.go) dan internal/metrics.

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/metrics"
	"github.com/dkpauzi/revioten/internal/problem"
)

// MigrationService adalah operasi migrasi dokumen lama (Tahap 7).
type MigrationService interface {
	MigratableNumbers(ctx context.Context, actor access.Actor, customerID string) ([]document.MigratableNumber, error)
	Migrate(ctx context.Context, actor access.Actor, in document.LegacyDocument) (document.Document, error)
	MigrateSet(ctx context.Context, actor access.Actor, in document.LegacySet) ([]document.Document, error)
	MigrationOverview(ctx context.Context, actor access.Actor, customerID string) (document.MigrationOverview, error)
	SetHistory(ctx context.Context, actor access.Actor, id string, entries []document.HistoryEntry) (document.Document, error)
	VerifyMigration(ctx context.Context, actor access.Actor, id string, effortMinutes *int) (document.Document, error)
	MarkMigrationReady(ctx context.Context, actor access.Actor, id string) (document.Document, error)
	ReturnMigration(ctx context.Context, actor access.Actor, id, note string) (document.Document, error)
	ChangeBaseline(ctx context.Context, actor access.Actor, id string, in document.BaselineChange) (document.Document, error)
	CorrectSet(ctx context.Context, actor access.Actor, id string, in document.SetCorrection) ([]document.Document, error)
	SetImportTemplate(ctx context.Context, actor access.Actor) ([]byte, error)
	ImportSets(ctx context.Context, actor access.Actor, data []byte, commit bool) (document.SetImportReport, error)
	LinkSuggestions(ctx context.Context, actor access.Actor, id string) ([]document.LinkSuggestion, error)
	LinkRows(ctx context.Context, actor access.Actor, id string, links []document.RowLink) (document.Document, error)
	CompareExcel(ctx context.Context, actor access.Actor, id, sheet string, r io.Reader) (document.ExcelComparison, error)
}

// MetricsService menghitung ukuran dasbor (M7.7).
type MetricsService interface {
	Get(ctx context.Context, actor access.Actor, customerID string) (metrics.Metrics, error)
	Performance(ctx context.Context, actor access.Actor, kind string, date time.Time, customerID, personID string) (metrics.Performance, error)
	Export(ctx context.Context, actor access.Actor, kind string, date time.Time, customerID, personID string) ([]byte, string, error)
}

// ListMigratableNumbers menjawab GET /api/v1/migration/numbers.
func (a *apiServer) ListMigratableNumbers(ctx context.Context, req ListMigratableNumbersRequestObject) (ListMigratableNumbersResponseObject, error) {
	list, err := a.migration.MigratableNumbers(ctx, actorFrom(ctx), req.Params.CustomerId)
	if err != nil {
		return nil, err
	}
	out := MigratableNumberList{Items: make([]MigratableNumber, 0, len(list))}
	for _, n := range list {
		out.Items = append(out.Items, MigratableNumber{Id: n.ID, Number: n.Number, Status: n.Status, DocumentType: n.DocumentType, Revision: n.Revision})
	}
	return ListMigratableNumbers200JSONResponse(out), nil
}

// MigrateDocument menjawab POST /api/v1/migration/documents.
func (a *apiServer) MigrateDocument(ctx context.Context, req MigrateDocumentRequestObject) (MigrateDocumentResponseObject, error) {
	b := req.Body
	in := document.LegacyDocument{
		NewDocument: document.NewDocument{NumberID: b.DocumentNumberId, ModelIDs: b.ModelIds, FormSetID: deref(b.FormSetId), RouteID: deref(b.RouteId), RouteReason: deref(b.RouteReason)},
		Revision:    b.Revision, EffectiveDate: b.EffectiveDate, PreparedBy: b.PreparedBy, ApprovedBy: b.ApprovedBy,
	}
	if b.PartNumberIds != nil {
		in.PartNumberIDs = *b.PartNumberIds
	}
	d, err := a.migration.Migrate(ctx, actorFrom(ctx), in)
	if err != nil {
		return nil, err
	}
	return MigrateDocument201JSONResponse(toAPIDocument(d)), nil
}

// GetMigrationOverview menjawab GET /api/v1/migration/overview (D-215).
func (a *apiServer) GetMigrationOverview(ctx context.Context, req GetMigrationOverviewRequestObject) (GetMigrationOverviewResponseObject, error) {
	v, err := a.migration.MigrationOverview(ctx, actorFrom(ctx), req.Params.CustomerId)
	if err != nil {
		return nil, err
	}
	out := MigrationOverview{
		MigrationMode: v.MigrationMode, FormSetPublished: v.FormSetPublished, Models: v.Models, Processes: v.Processes,
		Documents: make([]LegacyDocumentSummary, 0, len(v.Documents)),
	}
	for _, d := range v.Documents {
		item := LegacyDocumentSummary{
			Id: d.ID, SetId: d.SetID, Number: d.Number, DocumentTypeKey: d.DocumentTypeKey, DocumentType: d.DocumentType,
			Revision: d.Revision, Rows: d.Rows, EnteredBy: d.EnteredBy, EnteredAt: d.EnteredAt,
			VerifiedAt: d.VerifiedAt, State: LegacyDocumentSummaryState(d.State),
		}
		if d.VerifiedBy != "" {
			item.VerifiedBy = &d.VerifiedBy
		}
		if d.LastCheck != nil {
			c := toAPICheck(*d.LastCheck)
			item.LastCheck = &c
		}
		out.Documents = append(out.Documents, item)
	}
	return GetMigrationOverview200JSONResponse(out), nil
}

// MigrateSet menjawab POST /api/v1/migration/sets (D-215, D-216).
func (a *apiServer) MigrateSet(ctx context.Context, req MigrateSetRequestObject) (MigrateSetResponseObject, error) {
	b := req.Body
	in := document.LegacySet{CustomerID: b.CustomerId, OneSet: b.OneSet, ModelIDs: b.ModelIds, FormSetID: deref(b.FormSetId)}
	if b.PartNumberIds != nil {
		in.PartNumberIDs = *b.PartNumberIds
	}
	for _, d := range b.Documents {
		in.Documents = append(in.Documents, document.LegacySetDocument{
			TypeKey: string(d.DocumentTypeKey), Number: d.Number, Revision: d.Revision,
			EffectiveDate: d.EffectiveDate, PreparedBy: d.PreparedBy, ApprovedBy: d.ApprovedBy,
		})
	}
	docs, err := a.migration.MigrateSet(ctx, actorFrom(ctx), in)
	if err != nil {
		return nil, err
	}
	return MigrateSet201JSONResponse(toAPISet(docs)), nil
}

// toAPISet mengubah dokumen satu set menjadi MigratedSet kontrak API.
func toAPISet(docs []document.Document) MigratedSet {
	out := MigratedSet{Items: make([]Document, 0, len(docs))}
	for _, d := range docs {
		out.Items = append(out.Items, toAPIDocument(d))
	}
	return out
}

// SetDocumentHistory menjawab PUT /api/v1/documents/{documentId}/history.
func (a *apiServer) SetDocumentHistory(ctx context.Context, req SetDocumentHistoryRequestObject) (SetDocumentHistoryResponseObject, error) {
	entries := make([]document.HistoryEntry, 0, len(req.Body.Entries))
	for _, e := range req.Body.Entries {
		entries = append(entries, document.HistoryEntry{Revision: e.Revision, Date: deref(e.Date), Description: e.Description})
	}
	d, err := a.migration.SetHistory(ctx, actorFrom(ctx), req.DocumentId, entries)
	if err != nil {
		return nil, err
	}
	return SetDocumentHistory200JSONResponse(toAPIDocument(d)), nil
}

// VerifyMigration menjawab POST /api/v1/documents/{documentId}/migration/verify.
func (a *apiServer) VerifyMigration(ctx context.Context, req VerifyMigrationRequestObject) (VerifyMigrationResponseObject, error) {
	d, err := a.migration.VerifyMigration(ctx, actorFrom(ctx), req.DocumentId, req.Body.EffortMinutes)
	if err != nil {
		return nil, err
	}
	return VerifyMigration200JSONResponse(toAPIDocument(d)), nil
}

// MarkMigrationReady menjawab POST /api/v1/documents/{documentId}/migration/ready (D-232).
func (a *apiServer) MarkMigrationReady(ctx context.Context, req MarkMigrationReadyRequestObject) (MarkMigrationReadyResponseObject, error) {
	d, err := a.migration.MarkMigrationReady(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return MarkMigrationReady200JSONResponse(toAPIDocument(d)), nil
}

// ChangeMigrationBaseline menjawab PUT /api/v1/documents/{documentId}/migration/baseline
// (D-254): data hardcopy dokumen lama dibetulkan sebelum diverifikasi.
func (a *apiServer) ChangeMigrationBaseline(ctx context.Context, req ChangeMigrationBaselineRequestObject) (ChangeMigrationBaselineResponseObject, error) {
	b := req.Body
	in := document.BaselineChange{
		Revision: b.Revision, EffectiveDate: b.EffectiveDate, PreparedBy: b.PreparedBy, ApprovedBy: b.ApprovedBy,
		ModelIDs: b.ModelIds,
	}
	if b.PartNumberIds != nil {
		in.PartNumberIDs = *b.PartNumberIds
	}
	d, err := a.migration.ChangeBaseline(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return ChangeMigrationBaseline200JSONResponse(toAPIDocument(d)), nil
}

// CorrectMigrationSet menjawab PUT /api/v1/documents/{documentId}/migration/set
// (E-10, D-258).
func (a *apiServer) CorrectMigrationSet(ctx context.Context, req CorrectMigrationSetRequestObject) (CorrectMigrationSetResponseObject, error) {
	var in document.SetCorrection
	for _, d := range req.Body.Documents {
		in.Documents = append(in.Documents, document.DocumentCorrection{
			DocumentID: d.DocumentId, Number: d.Number, Revision: d.Revision,
			EffectiveDate: d.EffectiveDate, PreparedBy: d.PreparedBy, ApprovedBy: d.ApprovedBy,
		})
	}
	if scope := req.Body.Scope; scope != nil {
		in.Scope = &document.SetScope{ModelIDs: scope.ModelIds, PartNumberIDs: scope.PartNumberIds}
	}
	docs, err := a.migration.CorrectSet(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return CorrectMigrationSet200JSONResponse(toAPISet(docs)), nil
}

// ReturnMigration menjawab POST /api/v1/documents/{documentId}/migration/return (D-233).
func (a *apiServer) ReturnMigration(ctx context.Context, req ReturnMigrationRequestObject) (ReturnMigrationResponseObject, error) {
	d, err := a.migration.ReturnMigration(ctx, actorFrom(ctx), req.DocumentId, req.Body.Note)
	if err != nil {
		return nil, err
	}
	return ReturnMigration200JSONResponse(toAPIDocument(d)), nil
}

// ListLinkSuggestions menjawab GET /api/v1/documents/{documentId}/link-suggestions.
func (a *apiServer) ListLinkSuggestions(ctx context.Context, req ListLinkSuggestionsRequestObject) (ListLinkSuggestionsResponseObject, error) {
	list, err := a.migration.LinkSuggestions(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	out := LinkSuggestionList{Items: make([]LinkSuggestion, 0, len(list))}
	for _, s := range list {
		out.Items = append(out.Items, LinkSuggestion{
			RowId: s.RowID, Position: s.Position, RowText: s.RowText, PointId: s.PointID, VersionId: s.VersionID,
			PointText: s.PointText, Matched: s.Matched, Score: s.Score,
		})
	}
	return ListLinkSuggestions200JSONResponse(out), nil
}

// LinkDocumentRows menjawab POST /api/v1/documents/{documentId}/links.
func (a *apiServer) LinkDocumentRows(ctx context.Context, req LinkDocumentRowsRequestObject) (LinkDocumentRowsResponseObject, error) {
	links := make([]document.RowLink, 0, len(req.Body.Links))
	for _, l := range req.Body.Links {
		links = append(links, document.RowLink{RowID: l.RowId, PointID: l.PointId, VersionID: l.VersionId})
	}
	d, err := a.migration.LinkRows(ctx, actorFrom(ctx), req.DocumentId, links)
	if err != nil {
		return nil, err
	}
	return LinkDocumentRows200JSONResponse(toAPIDocument(d)), nil
}

// CompareDocumentWithExcel menjawab POST /api/v1/documents/{documentId}/excel-comparison.
// Bagian "sheet" boleh dikirim sebelum "file".
func (a *apiServer) CompareDocumentWithExcel(ctx context.Context, req CompareDocumentWithExcelRequestObject) (CompareDocumentWithExcelResponseObject, error) {
	sheet := ""
	for {
		part, err := req.Body.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, &problem.ValidationError{Problems: []problem.Problem{{Field: "file", Code: problem.InvalidFormat, Message: "Send the file as multipart form data."}}}
		}
		switch part.FormName() {
		case "sheet":
			name, err := io.ReadAll(io.LimitReader(part, 200))
			if err != nil {
				return nil, err
			}
			sheet = string(name)
		case "file":
			c, err := a.migration.CompareExcel(ctx, actorFrom(ctx), req.DocumentId, sheet, part)
			if err != nil {
				return nil, err
			}
			out := ExcelComparison{Sheets: c.Sheets, Sheet: c.Sheet, Matched: c.Matched, Truncated: c.Truncated}
			out.MissingInExcel = make([]struct {
				Label string `json:"label"`

				// Position The row order; 0 for the header.
				Position int    `json:"position"`
				Text     string `json:"text"`
			}, len(c.MissingInExcel))
			for i, m := range c.MissingInExcel {
				out.MissingInExcel[i].Label, out.MissingInExcel[i].Position, out.MissingInExcel[i].Text = m.Label, m.Position, m.Text
			}
			out.MissingInDocument = make([]struct {
				Cell string `json:"cell"`
				Text string `json:"text"`
			}, len(c.MissingInDocument))
			for i, m := range c.MissingInDocument {
				out.MissingInDocument[i].Cell, out.MissingInDocument[i].Text = m.Cell, m.Text
			}
			return CompareDocumentWithExcel200JSONResponse(out), nil
		}
	}
	return nil, &problem.ValidationError{Problems: []problem.Problem{{Field: "file", Code: problem.Required, Message: "Choose the legacy Excel file."}}}
}

// GetMetrics menjawab GET /api/v1/metrics.
func (a *apiServer) GetMetrics(ctx context.Context, req GetMetricsRequestObject) (GetMetricsResponseObject, error) {
	m, err := a.metrics.Get(ctx, actorFrom(ctx), deref(req.Params.CustomerId))
	if err != nil {
		return nil, err
	}
	var out Metrics
	out.Rows.Total, out.Rows.Linked, out.Rows.Detached, out.Rows.Free = m.Rows.Total, m.Rows.Linked, m.Rows.Detached, m.Rows.Free
	out.Rows.LinkedPercent = float32(m.Rows.LinkedPercent)
	out.Documents = make([]struct {
		Count            int                    `json:"count"`
		DocumentType     string                 `json:"document_type"`
		DocumentTypeName string                 `json:"document_type_name"`
		Status           MetricsDocumentsStatus `json:"status"`
	}, len(m.Documents))
	for i, d := range m.Documents {
		out.Documents[i].Count, out.Documents[i].DocumentType, out.Documents[i].DocumentTypeName = d.Count, d.TypeKey, d.TypeName
		out.Documents[i].Status = MetricsDocumentsStatus(d.Status)
	}
	out.Yokoten = make([]struct {
		Count    int                    `json:"count"`
		Decision MetricsYokotenDecision `json:"decision"`
	}, len(m.Yokoten))
	for i, y := range m.Yokoten {
		out.Yokoten[i].Count, out.Yokoten[i].Decision = y.Count, MetricsYokotenDecision(y.Decision)
	}
	out.Revision.Count, out.Revision.AverageHours, out.Revision.MedianHours = m.Revision.Count, float32(m.Revision.AverageHours), float32(m.Revision.MedianHours)
	out.Migration.Documents, out.Migration.Verified, out.Migration.Measured = m.Migration.Documents, m.Migration.Verified, m.Migration.Measured
	out.Migration.TotalMinutes, out.Migration.AverageMinutes = m.Migration.TotalMinutes, float32(m.Migration.AverageMinutes)
	return GetMetrics200JSONResponse(out), nil
}

// toAPIBaseline mengubah baseline migrasi menjadi bentuk kontrak; nil untuk dokumen baru.
func toAPIBaseline(b *document.Baseline) *DocumentBaseline {
	if b == nil {
		return nil
	}
	out := &DocumentBaseline{
		Revision: b.Revision, EffectiveDate: b.EffectiveDate, PreparedBy: b.PreparedBy, ApprovedBy: b.ApprovedBy,
		CreatedBy: b.CreatedBy, CreatedAt: b.CreatedAt, VerifiedBy: optional(b.VerifiedBy), VerifiedAt: b.VerifiedAt,
		EffortMinutes: b.EffortMinutes, History: make([]HistoryEntry, 0, len(b.History)),
		Ready: b.Ready, Checks: make([]BaselineCheck, 0, len(b.Checks)),
	}
	for _, h := range b.History {
		out.History = append(out.History, HistoryEntry{Revision: h.Revision, Date: optional(h.Date), Description: h.Description})
	}
	for _, c := range b.Checks {
		out.Checks = append(out.Checks, toAPICheck(c))
	}
	return out
}

// toAPICheck mengubah satu kejadian pemeriksaan dokumen lama menjadi bentuk kontrak.
func toAPICheck(c document.BaselineCheck) BaselineCheck {
	return BaselineCheck{Kind: BaselineCheckKind(c.Kind), PersonId: c.PersonID, By: c.By, At: c.At, Note: optional(c.Note)}
}
