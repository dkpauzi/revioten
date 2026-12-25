package server

// Handler dokumen (M4.1). Aturannya ada di internal/document; handler hanya
// menerjemahkan bentuk data.

import (
	"context"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/dkpauzi/revioten/internal/document"
	"github.com/dkpauzi/revioten/internal/printout"
)

// ListDocuments menjawab GET /api/v1/documents?customer_id=.
func (a *apiServer) ListDocuments(ctx context.Context, req ListDocumentsRequestObject) (ListDocumentsResponseObject, error) {
	list, err := a.documents.List(ctx, actorFrom(ctx), req.Params.CustomerId)
	if err != nil {
		return nil, err
	}
	out := DocumentList{Items: make([]DocumentSummary, 0, len(list))}
	for _, d := range list {
		out.Items = append(out.Items, DocumentSummary{
			Id: d.ID, Number: d.Number, DocumentType: DocumentTypeRef{Id: d.DocumentType.ID, Key: DocumentTypeRefKey(d.DocumentType.Key), Name: d.DocumentType.Name},
			Revision: d.Revision, Status: DocumentSummaryStatus(d.Status), FormSetName: d.FormSetName, FormSetVersionId: d.FormSetVersionID, BatchId: d.BatchID, RowCount: d.RowCount, UpdatedAt: d.UpdatedAt, Models: orEmpty(d.Models),
			Origin: DocumentSummaryOrigin(orNew(d.Origin)), ReleasedMigrated: d.ReleasedMigrated,
		})
	}
	return ListDocuments200JSONResponse(out), nil
}

// CreateDocument menjawab POST /api/v1/documents.
func (a *apiServer) CreateDocument(ctx context.Context, req CreateDocumentRequestObject) (CreateDocumentResponseObject, error) {
	b := req.Body
	var parts []string
	if b.PartNumberIds != nil {
		parts = *b.PartNumberIds
	}
	d, err := a.documents.Create(ctx, actorFrom(ctx), document.NewDocument{
		NumberID: b.DocumentNumberId, ModelIDs: b.ModelIds, PartNumberIDs: parts,
		FormSetID: deref(b.FormSetId), RouteID: deref(b.RouteId), RouteReason: deref(b.RouteReason),
	})
	if err != nil {
		return nil, err
	}
	return CreateDocument201JSONResponse(toAPIDocument(d)), nil
}

// GetDocument menjawab GET /api/v1/documents/{documentId}.
func (a *apiServer) GetDocument(ctx context.Context, req GetDocumentRequestObject) (GetDocumentResponseObject, error) {
	d, err := a.documents.Get(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return GetDocument200JSONResponse(toAPIDocument(d)), nil
}

// SetDocumentHeader menjawab PUT /api/v1/documents/{documentId}/header.
func (a *apiServer) SetDocumentHeader(ctx context.Context, req SetDocumentHeaderRequestObject) (SetDocumentHeaderResponseObject, error) {
	d, err := a.documents.SetHeader(ctx, actorFrom(ctx), req.DocumentId, req.Body.Header, req.Body.HeaderVersion)
	if err != nil {
		return nil, err
	}
	return SetDocumentHeader200JSONResponse(toAPIDocument(d)), nil
}

// SetFrontSheet menjawab PUT /api/v1/documents/{documentId}/front-sheet (sesi Q3).
func (a *apiServer) SetFrontSheet(ctx context.Context, req SetFrontSheetRequestObject) (SetFrontSheetResponseObject, error) {
	in := document.FrontSheetInput{Version: req.Body.Version, Symbols: map[string]string{}, Parts: make([]document.FrontPart, 0, len(req.Body.Parts))}
	for _, s := range req.Body.Symbols {
		in.Symbols[s.RowId] = s.Symbol
	}
	for _, p := range req.Body.Parts {
		in.Parts = append(in.Parts, document.FrontPart{
			SectionKey: deref(p.SectionKey), Number: deref(p.Number), Name: deref(p.Name), Material: deref(p.Material),
			Sourcing: deref(p.Sourcing), Supplier: deref(p.Supplier),
		})
	}
	d, err := a.documents.SetFrontSheet(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return SetFrontSheet200JSONResponse(toAPIDocument(d)), nil
}

// toAPIFrontSheet menulis lembar depan beserta gambar kedelapan lambangnya;
// nil untuk dokumen tanpa lembar depan.
func toAPIFrontSheet(d document.Document) *FrontSheet {
	if d.FrontSheet == nil {
		return nil
	}
	out := FrontSheet{
		Version: d.FrontSheet.Version, Symbols: make([]FrontSheetSymbol, 0, len(document.FlowSymbols)),
		Steps: make([]FrontSheetStep, 0, len(d.Flow)), Parts: make([]FrontSheetPart, 0, len(d.FrontSheet.Parts)),
	}
	for _, s := range document.FlowSymbols {
		out.Symbols = append(out.Symbols, FrontSheetSymbol{Key: s.Key, Label: s.Label, Svg: printout.FrontSymbolSVG(s.Key)})
	}
	for _, s := range d.Flow {
		_, chosen := d.FrontSheet.Symbols[s.RowID]
		out.Steps = append(out.Steps, FrontSheetStep{
			RowId: s.RowID, SectionKey: s.SectionKey, Operation: s.Operation, ProcessName: s.ProcessName, FlowSymbol: s.Symbol, Symbol: s.QCPCSymbol, Chosen: chosen,
		})
	}
	for _, p := range d.FrontSheet.Parts {
		out.Parts = append(out.Parts, FrontSheetPart{
			SectionKey: optional(p.SectionKey), Number: optional(p.Number), Name: optional(p.Name), Material: optional(p.Material),
			Sourcing: optional(p.Sourcing), Supplier: optional(p.Supplier),
		})
	}
	return &out
}

// AddDocumentRow menjawab POST /api/v1/documents/{documentId}/rows.
func (a *apiServer) AddDocumentRow(ctx context.Context, req AddDocumentRowRequestObject) (AddDocumentRowResponseObject, error) {
	b := req.Body
	d, err := a.documents.AddRow(ctx, actorFrom(ctx), req.DocumentId, document.NewRow{
		ProcessID: deref(b.ProcessId), OperationNumber: deref(b.OperationNumber), Content: b.Content, SectionID: deref(b.SectionId),
	})
	if err != nil {
		return nil, err
	}
	return AddDocumentRow201JSONResponse(toAPIDocument(d)), nil
}

// AddDocumentRows menjawab POST /api/v1/documents/{documentId}/rows/batch (M4.4).
func (a *apiServer) AddDocumentRows(ctx context.Context, req AddDocumentRowsRequestObject) (AddDocumentRowsResponseObject, error) {
	rows := make([]document.NewRow, 0, len(req.Body.Rows))
	for _, b := range req.Body.Rows {
		rows = append(rows, document.NewRow{ProcessID: deref(b.ProcessId), OperationNumber: deref(b.OperationNumber), Content: b.Content, SectionID: deref(b.SectionId)})
	}
	d, err := a.documents.AddRows(ctx, actorFrom(ctx), req.DocumentId, rows)
	if err != nil {
		return nil, err
	}
	return AddDocumentRows201JSONResponse(toAPIDocument(d)), nil
}

// SetDocumentRowCount menjawab PUT /api/v1/documents/{documentId}/row-count (D-243).
func (a *apiServer) SetDocumentRowCount(ctx context.Context, req SetDocumentRowCountRequestObject) (SetDocumentRowCountResponseObject, error) {
	// Jumlah yang tidak dikirim bukan nol baris: -1 di luar batas, jadi ditolak layanan.
	count := -1
	if req.Body.Count != nil {
		count = *req.Body.Count
	}
	d, err := a.documents.SetRowCount(ctx, actorFrom(ctx), req.DocumentId, document.RowCount{SectionID: deref(req.Body.SectionId), Count: count})
	if err != nil {
		return nil, err
	}
	return SetDocumentRowCount200JSONResponse(toAPIDocument(d)), nil
}

// UpdateDocumentRow menjawab PUT /api/v1/documents/{documentId}/rows/{rowId}.
func (a *apiServer) UpdateDocumentRow(ctx context.Context, req UpdateDocumentRowRequestObject) (UpdateDocumentRowResponseObject, error) {
	b := req.Body
	// Versi yang tidak dikirim menjadi 0, dan layanan menolaknya (version:required).
	version := 0
	if b.Version != nil {
		version = *b.Version
	}
	d, err := a.documents.UpdateRow(ctx, actorFrom(ctx), req.DocumentId, req.RowId, document.RowUpdate{
		ProcessID: deref(b.ProcessId), OperationNumber: deref(b.OperationNumber), Content: b.Content, Version: version,
	})
	if err != nil {
		return nil, err
	}
	return UpdateDocumentRow200JSONResponse(toAPIDocument(d)), nil
}

// DeleteDocumentRow menjawab DELETE /api/v1/documents/{documentId}/rows/{rowId} (M4.2).
func (a *apiServer) DeleteDocumentRow(ctx context.Context, req DeleteDocumentRowRequestObject) (DeleteDocumentRowResponseObject, error) {
	d, err := a.documents.DeleteRow(ctx, actorFrom(ctx), req.DocumentId, req.RowId)
	if err != nil {
		return nil, err
	}
	return DeleteDocumentRow200JSONResponse(toAPIDocument(d)), nil
}

// toAPIDocument mengubah Document domain menjadi Document kontrak API.
func toAPIDocument(d document.Document) Document {
	out := Document{
		Id: d.ID, DocumentNumberId: d.NumberID, Number: d.Number, CustomerId: d.CustomerID, CustomerCode: d.CustomerCode,
		DocumentType: DocumentTypeRef{Id: d.DocumentType.ID, Key: DocumentTypeRefKey(d.DocumentType.Key), Name: d.DocumentType.Name},
		Revision:     d.Revision, ReleasedRevision: d.ReleasedRevision, Status: DocumentStatus(d.Status), FormSetVersionId: d.FormSetVersionID, FormSetName: d.FormSetName,
		FormatVersionId: d.FormatVersionID, Header: d.Header, HeaderVersion: d.HeaderVersion, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
		Models: make([]NamedRef, 0, len(d.Models)), PartNumbers: make([]DocumentPartNumber, 0, len(d.PartNumbers)),
		Rows: make([]DocumentRow, 0, len(d.Rows)), RouteReason: optional(d.RouteReason),
		Set: make([]DocumentSetMember, 0, len(d.Set)), Sections: make([]DocumentSection, 0, len(d.Sections)),
		Origin: DocumentOrigin(orNew(d.Origin)), ReleasedMigrated: d.ReleasedMigrated, Baseline: toAPIBaseline(d.Baseline),
		FrontSheet: toAPIFrontSheet(d),
	}
	if d.Signing != "" {
		signing := DocumentSigning(d.Signing)
		out.Signing = &signing
	}
	for _, s := range d.Sections {
		section := DocumentSection{Id: s.ID, Key: s.Key, Position: s.Position, Name: s.Name, PartNumbers: make([]DocumentPartNumber, 0, len(s.PartNumbers))}
		for _, p := range s.PartNumbers {
			section.PartNumbers = append(section.PartNumbers, DocumentPartNumber{Id: p.ID, Number: p.Number, Name: optional(p.Name)})
		}
		out.Sections = append(out.Sections, section)
	}
	for _, m := range d.Set {
		out.Set = append(out.Set, DocumentSetMember{Id: m.ID, Number: m.Number, DocumentType: DocumentTypeRef{Id: m.DocumentType.ID, Key: DocumentTypeRefKey(m.DocumentType.Key), Name: m.DocumentType.Name}, FrontSheet: m.FrontSheet})
	}
	if out.Header == nil {
		out.Header = map[string]any{}
	}
	if d.Route != nil {
		out.Route = &NamedRef{Id: d.Route.ID, Name: d.Route.Name}
	}
	for _, m := range d.Models {
		out.Models = append(out.Models, NamedRef{Id: m.ID, Name: m.Name})
	}
	for _, p := range d.PartNumbers {
		out.PartNumbers = append(out.PartNumbers, DocumentPartNumber{Id: p.ID, Number: p.Number, Name: optional(p.Name)})
	}
	for _, r := range d.Rows {
		content := r.Content
		if content == nil {
			content = map[string]any{}
		}
		out.Rows = append(out.Rows, DocumentRow{
			Id: r.ID, Position: r.Position, Version: r.Version, ProcessId: optional(r.ProcessID), ProcessName: optional(r.ProcessName),
			OperationNumber: optional(r.OperationNumber), Content: content, TemplatePointId: optional(r.TemplatePointID), OperationManual: r.OperationManual, Detached: r.Detached, DetachReason: optional(r.DetachReason), SectionId: optional(r.SectionID),
		})
	}
	return out
}

// GetDocumentComposition menjawab GET /api/v1/documents/{documentId}/composition (M4.5).
func (a *apiServer) GetDocumentComposition(ctx context.Context, req GetDocumentCompositionRequestObject) (GetDocumentCompositionResponseObject, error) {
	c, err := a.documents.Composition(ctx, actorFrom(ctx), req.DocumentId, req.Params.ProcessTemplateVersionId, deref(req.Params.SectionKey))
	if err != nil {
		return nil, err
	}
	out := Composition{
		ProcessTemplateVersionId: c.VersionID, Version: c.Version, Process: NamedRef{Id: c.Process.ID, Name: c.Process.Name},
		Subprocesses: make([]ComposedSubprocess, 0, len(c.Subprocesses)),
	}
	for _, s := range c.Subprocesses {
		sub := ComposedSubprocess{Id: s.ID, Name: s.Name, Points: make([]ComposedPoint, 0, len(s.Points))}
		for _, p := range s.Points {
			sub.Points = append(sub.Points, ComposedPoint{
				PointId: p.PointID, Text: p.Text, DocumentId: p.DocumentID, State: ComposedPointState(p.State), Reason: optional(p.Reason),
				DocumentType: DocumentTypeRef{Id: p.DocumentType.ID, Key: DocumentTypeRefKey(p.DocumentType.Key), Name: p.DocumentType.Name},
			})
		}
		out.Subprocesses = append(out.Subprocesses, sub)
	}
	return GetDocumentComposition200JSONResponse(out), nil
}

// ComposeDocument menjawab PUT /api/v1/documents/{documentId}/composition (M4.5).
func (a *apiServer) ComposeDocument(ctx context.Context, req ComposeDocumentRequestObject) (ComposeDocumentResponseObject, error) {
	b := req.Body
	in := document.Compose{VersionID: b.ProcessTemplateVersionId, SectionKey: deref(b.SectionKey)}
	if b.Include != nil {
		in.Include = *b.Include
	}
	if b.Exclude != nil {
		for _, e := range *b.Exclude {
			in.Exclude = append(in.Exclude, document.Exclusion{PointID: e.PointId, Reason: deref(e.Reason)})
		}
	}
	d, err := a.documents.Compose(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return ComposeDocument200JSONResponse(toAPIDocument(d)), nil
}

// ReorderDocumentRows menjawab PUT /api/v1/documents/{documentId}/order (M4.6).
func (a *apiServer) ReorderDocumentRows(ctx context.Context, req ReorderDocumentRowsRequestObject) (ReorderDocumentRowsResponseObject, error) {
	in := document.Order{SectionID: deref(req.Body.SectionId), RowIDs: req.Body.RowIds, Renumber: req.Body.Renumber != nil && *req.Body.Renumber}
	d, err := a.documents.Reorder(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return ReorderDocumentRows200JSONResponse(toAPIDocument(d)), nil
}

// CopyDocumentComposition menjawab POST /api/v1/documents/{documentId}/copy (M4.7).
func (a *apiServer) CopyDocumentComposition(ctx context.Context, req CopyDocumentCompositionRequestObject) (CopyDocumentCompositionResponseObject, error) {
	d, err := a.documents.CopyFrom(ctx, actorFrom(ctx), req.DocumentId, req.Body.SourceDocumentId)
	if err != nil {
		return nil, err
	}
	return CopyDocumentComposition200JSONResponse(toAPIDocument(d)), nil
}

// orEmpty mengganti daftar nil dengan daftar kosong, supaya JSON-nya [] dan bukan null.
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// GetDocumentDifferences menjawab GET /api/v1/documents/{documentId}/differences (M4.8).
func (a *apiServer) GetDocumentDifferences(ctx context.Context, req GetDocumentDifferencesRequestObject) (GetDocumentDifferencesResponseObject, error) {
	list, err := a.documents.Differences(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	out := RowDifferenceList{Items: make([]RowDifference, 0, len(list))}
	for _, d := range list {
		item := RowDifference{
			RowId: d.RowID, Position: d.Position, PointId: d.PointID, PointText: d.PointText,
			Status: RowDifferenceStatus(d.Status), Reason: optional(d.Reason), Fields: make([]FieldDifference, 0, len(d.Fields)),
		}
		for _, f := range d.Fields {
			item.Fields = append(item.Fields, FieldDifference{FieldId: optional(f.FieldID), Label: f.Label, Template: f.Template, Row: f.Row})
		}
		out.Items = append(out.Items, item)
	}
	return GetDocumentDifferences200JSONResponse(out), nil
}

// DetachDocumentRow menjawab POST /api/v1/documents/{documentId}/rows/{rowId}/detach (M4.8).
func (a *apiServer) DetachDocumentRow(ctx context.Context, req DetachDocumentRowRequestObject) (DetachDocumentRowResponseObject, error) {
	d, err := a.documents.Detach(ctx, actorFrom(ctx), req.DocumentId, req.RowId, req.Body.Reason)
	if err != nil {
		return nil, err
	}
	return DetachDocumentRow200JSONResponse(toAPIDocument(d)), nil
}

// GetPfmeaCpComparison menjawab GET /api/v1/documents/{documentId}/pfmea-cp (M4.9).
func (a *apiServer) GetPfmeaCpComparison(ctx context.Context, req GetPfmeaCpComparisonRequestObject) (GetPfmeaCpComparisonResponseObject, error) {
	c, err := a.documents.Comparison(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return GetPfmeaCpComparison200JSONResponse(toAPIComparison(c)), nil
}

// MarkPfmeaCpChecked menjawab PUT /api/v1/documents/{documentId}/pfmea-cp (M4.9).
func (a *apiServer) MarkPfmeaCpChecked(ctx context.Context, req MarkPfmeaCpCheckedRequestObject) (MarkPfmeaCpCheckedResponseObject, error) {
	c, err := a.documents.MarkChecked(ctx, actorFrom(ctx), req.DocumentId, deref(req.Body.SectionKey), req.Body.ProcessId, req.Body.Checked)
	if err != nil {
		return nil, err
	}
	return MarkPfmeaCpChecked200JSONResponse(toAPIComparison(c)), nil
}

// toAPIComparison mengubah perbandingan domain menjadi bentuk kontrak API.
func toAPIComparison(c document.Comparison) PfmeaCpComparison {
	out := PfmeaCpComparison{Pfmea: toAPIDocument(c.PFMEA), Cp: toAPIDocument(c.CP), Processes: make([]PfmeaCpProcess, 0, len(c.Processes))}
	ids := func(rows []document.Row) []string {
		list := make([]string, 0, len(rows))
		for _, r := range rows {
			list = append(list, r.ID)
		}
		return list
	}
	for _, g := range c.Processes {
		item := PfmeaCpProcess{SectionKey: optional(g.SectionKey), SectionName: optional(g.SectionName), ProcessId: optional(g.ProcessID), ProcessName: optional(g.ProcessName), PfmeaRowIds: ids(g.PFMEARows), CpRowIds: ids(g.CPRows)}
		if g.Check != nil {
			item.Check = &PfmeaCpCheck{CheckedBy: g.Check.By, CheckedAt: g.Check.At, PfmeaRevision: g.Check.PFMEARevision, CpRevision: g.Check.CPRevision, Stale: g.Check.Stale}
		}
		out.Processes = append(out.Processes, item)
	}
	return out
}

// AddDocumentSection menjawab POST /api/v1/documents/{documentId}/sections (D-155).
func (a *apiServer) AddDocumentSection(ctx context.Context, req AddDocumentSectionRequestObject) (AddDocumentSectionResponseObject, error) {
	in := document.NewSection{Name: req.Body.Name}
	if req.Body.PartNumberIds != nil {
		in.PartNumberIDs = *req.Body.PartNumberIds
	}
	d, err := a.documents.AddSection(ctx, actorFrom(ctx), req.DocumentId, in)
	if err != nil {
		return nil, err
	}
	return AddDocumentSection201JSONResponse(toAPIDocument(d)), nil
}

// UpdateDocumentSection menjawab PUT /api/v1/documents/{documentId}/sections/{sectionId} (D-155).
func (a *apiServer) UpdateDocumentSection(ctx context.Context, req UpdateDocumentSectionRequestObject) (UpdateDocumentSectionResponseObject, error) {
	b := req.Body
	d, err := a.documents.UpdateSection(ctx, actorFrom(ctx), req.DocumentId, req.SectionId, document.SectionUpdate{
		Name: b.Name, Position: b.Position, PartNumberIDs: b.PartNumberIds,
	})
	if err != nil {
		return nil, err
	}
	return UpdateDocumentSection200JSONResponse(toAPIDocument(d)), nil
}

// RemoveDocumentSection menjawab DELETE /api/v1/documents/{documentId}/sections/{sectionId} (D-155).
func (a *apiServer) RemoveDocumentSection(ctx context.Context, req RemoveDocumentSectionRequestObject) (RemoveDocumentSectionResponseObject, error) {
	d, err := a.documents.RemoveSection(ctx, actorFrom(ctx), req.DocumentId, req.SectionId)
	if err != nil {
		return nil, err
	}
	return RemoveDocumentSection200JSONResponse(toAPIDocument(d)), nil
}

// ReleaseDocument menjawab POST /api/v1/documents/{documentId}/release (M5.5).
func (a *apiServer) ReleaseDocument(ctx context.Context, req ReleaseDocumentRequestObject) (ReleaseDocumentResponseObject, error) {
	d, err := a.documents.Release(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return ReleaseDocument200JSONResponse(toAPIDocument(d)), nil
}

// ListDocumentRevisions menjawab GET /api/v1/documents/{documentId}/revisions (M5.5).
func (a *apiServer) ListDocumentRevisions(ctx context.Context, req ListDocumentRevisionsRequestObject) (ListDocumentRevisionsResponseObject, error) {
	list, err := a.documents.Revisions(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return ListDocumentRevisions200JSONResponse(toAPIRevisions(list)), nil
}

// toAPIRevisions mengubah daftar revisi domain menjadi bentuk kontrak API.
func toAPIRevisions(list []document.Revision) DocumentRevisionList {
	out := DocumentRevisionList{Items: make([]DocumentRevision, 0, len(list))}
	for _, r := range list {
		out.Items = append(out.Items, DocumentRevision{
			Id: r.ID, Revision: r.Revision, Status: DocumentRevisionStatus(r.Status), CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt,
			ReleasedBy: optional(r.ReleasedBy), ReleasedAt: r.ReleasedAt, Sha256: optional(r.SHA256), Changes: r.Changes,
			ScanFileName: optional(r.ScanFileName), ReleaseDate: releaseDate(r.ReleaseDate), Migrated: &r.Migrated, ReadyAt: r.ReadyAt,
		})
	}
	return out
}

// GetDocumentDiff menjawab GET /api/v1/documents/{documentId}/diff (M5.6).
func (a *apiServer) GetDocumentDiff(ctx context.Context, req GetDocumentDiffRequestObject) (GetDocumentDiffResponseObject, error) {
	p := req.Params
	d, err := a.documents.Diff(ctx, actorFrom(ctx), req.DocumentId, p.From, p.To, deref(p.ProcessId))
	if err != nil {
		return nil, err
	}
	cells := func(list []document.CellChange) []DocumentCellChange {
		out := make([]DocumentCellChange, 0, len(list))
		for _, c := range list {
			out = append(out, DocumentCellChange{FieldId: c.FieldID, Label: c.Label, Old: c.Old, New: c.New})
		}
		return out
	}
	out := DocumentDiff{From: d.From, To: d.To, ToDraft: d.ToDraft, ProcessId: optional(d.ProcessID), Header: cells(d.Header), Rows: make([]DocumentRowChange, 0, len(d.Rows)),
		FrontSheet: make([]FrontSheetChange, 0, len(d.FrontSheet))}
	for _, c := range d.FrontSheet {
		out.FrontSheet = append(out.FrontSheet, FrontSheetChange{
			Kind: FrontSheetChangeKind(c.Kind), Status: FrontSheetChangeStatus(c.Status), Section: optional(c.Section),
			Number: optional(c.Number), Name: optional(c.Name), Cells: cells(c.Cells),
		})
	}
	for _, r := range d.Rows {
		item := DocumentRowChange{
			RowId: r.RowID, Status: DocumentRowChangeStatus(r.Status), ProcessId: optional(r.ProcessID), ProcessName: optional(r.ProcessName),
			OperationNumber: optional(r.OperationNumber), Cells: cells(r.Cells),
		}
		if r.OldPosition > 0 {
			item.OldPosition = &r.OldPosition
		}
		if r.NewPosition > 0 {
			item.NewPosition = &r.NewPosition
		}
		out.Rows = append(out.Rows, item)
	}
	return GetDocumentDiff200JSONResponse(out), nil
}

// ListDocumentTemplates menjawab GET /api/v1/documents/{documentId}/templates (M5.8).
func (a *apiServer) ListDocumentTemplates(ctx context.Context, req ListDocumentTemplatesRequestObject) (ListDocumentTemplatesResponseObject, error) {
	list, err := a.documents.Templates(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	return ListDocumentTemplates200JSONResponse(toAPITemplateLinks(list)), nil
}

// SetDocumentTemplateMode menjawab PUT /api/v1/documents/{documentId}/templates/{processTemplateId} (M5.8).
func (a *apiServer) SetDocumentTemplateMode(ctx context.Context, req SetDocumentTemplateModeRequestObject) (SetDocumentTemplateModeResponseObject, error) {
	list, err := a.documents.SetTemplateMode(ctx, actorFrom(ctx), req.DocumentId, req.ProcessTemplateId, req.Body.Mode, deref(req.Body.Reason))
	if err != nil {
		return nil, err
	}
	return SetDocumentTemplateMode200JSONResponse(toAPITemplateLinks(list)), nil
}

func toAPITemplateLinks(list []document.TemplateLink) DocumentTemplateList {
	out := DocumentTemplateList{Items: make([]DocumentTemplate, 0, len(list))}
	for _, l := range list {
		out.Items = append(out.Items, DocumentTemplate{
			ProcessTemplateId: l.TemplateID, ProcessName: l.ProcessName, Version: l.Version, Mode: DocumentTemplateMode(l.Mode), Reason: optional(l.Reason),
		})
	}
	return out
}

// releaseDate mengubah tanggal YYYY-MM-DD menjadi tanggal kontrak; "" berarti tidak ada.
func releaseDate(s string) *openapi_types.Date {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil
	}
	return &openapi_types.Date{Time: t}
}

// orNew memberi asal dokumen; kosong berarti dokumen baru.
func orNew(origin string) string {
	if origin == "" {
		return document.OriginNew
	}
	return origin
}

// GetPfdComposition menjawab GET /api/v1/documents/{documentId}/pfd-composition (C4).
func (a *apiServer) GetPfdComposition(ctx context.Context, req GetPfdCompositionRequestObject) (GetPfdCompositionResponseObject, error) {
	c, err := a.documents.PFDComposition(ctx, actorFrom(ctx), req.DocumentId)
	if err != nil {
		return nil, err
	}
	out := PfdComposition{PfdId: c.PFDID, Documents: []PfdTargetDocument{}, Steps: []PfdStep{}, Extra: []PfdStepOutside{}, Repeated: []PfdRepeatedProcess{}}
	for _, r := range c.Repeated {
		out.Repeated = append(out.Repeated, PfdRepeatedProcess{SectionKey: r.SectionKey, ProcessName: r.ProcessName, Operations: r.Operations})
	}
	for _, d := range c.Documents {
		out.Documents = append(out.Documents, PfdTargetDocument{Id: d.ID, DocumentTypeKey: d.Key, DocumentTypeName: d.Name})
	}
	for _, s := range c.Steps {
		step := PfdStep{SectionKey: s.SectionKey, Operation: s.Operation, ProcessId: s.ProcessID, ProcessName: s.ProcessName,
			Symbol: s.Symbol, Ng: s.NG, TemplateVersionId: s.TemplateVersionID, TemplateVersion: s.TemplateVersion, Targets: []PfdStepTarget{}}
		for _, t := range s.Targets {
			step.Targets = append(step.Targets, PfdStepTarget{DocumentId: t.DocumentID, DocumentTypeKey: t.DocumentType, Points: t.Points, State: PfdStepTargetState(t.State)})
		}
		out.Steps = append(out.Steps, step)
	}
	for _, e := range c.Extra {
		out.Extra = append(out.Extra, PfdStepOutside{DocumentId: e.DocumentID, DocumentTypeKey: e.DocumentType, SectionKey: e.SectionKey, Operation: e.Operation, ProcessName: e.ProcessName})
	}
	return GetPfdComposition200JSONResponse(out), nil
}

// ComposeFromPfd menjawab POST /api/v1/documents/{documentId}/pfd-composition (C4).
func (a *apiServer) ComposeFromPfd(ctx context.Context, req ComposeFromPfdRequestObject) (ComposeFromPfdResponseObject, error) {
	choices := make([]document.StepChoice, 0, len(req.Body.Steps))
	for _, s := range req.Body.Steps {
		choices = append(choices, document.StepChoice{SectionKey: s.SectionKey, Operation: s.Operation, ProcessID: s.ProcessId})
	}
	d, err := a.documents.ComposeFromPFD(ctx, actorFrom(ctx), req.DocumentId, choices)
	if err != nil {
		return nil, err
	}
	return ComposeFromPfd200JSONResponse(toAPIDocument(d)), nil
}
