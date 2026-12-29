package server

// Import set dokumen lama dari berkas Excel (I6, D-256). Handler tipis:
// membaca berkas dari multipart, lalu meneruskannya ke document.Service.

import (
	"bytes"
	"context"
	"io"

	"github.com/dkpauzi/revioten/internal/document"
)

// GetLegacySetImportTemplate menjawab GET /api/v1/migration/set-import-template.
func (a *apiServer) GetLegacySetImportTemplate(ctx context.Context, _ GetLegacySetImportTemplateRequestObject) (GetLegacySetImportTemplateResponseObject, error) {
	data, err := a.migration.SetImportTemplate(ctx, actorFrom(ctx))
	if err != nil {
		return nil, err
	}
	disposition := `attachment; filename="legacy-sets-import-template.xlsx"`
	return GetLegacySetImportTemplate200ApplicationoctetStreamResponse{
		Body: bytes.NewReader(data), ContentLength: int64(len(data)),
		Headers: GetLegacySetImportTemplate200ResponseHeaders{ContentDisposition: &disposition},
	}, nil
}

// ImportLegacySets menjawab POST /api/v1/migration/set-imports?commit=.
// Berkas yang tidak terbaca diteruskan sebagai berkas kosong, supaya
// pemeriksaan hak tetap lebih dulu daripada pesan "pilih berkas".
func (a *apiServer) ImportLegacySets(ctx context.Context, req ImportLegacySetsRequestObject) (ImportLegacySetsResponseObject, error) {
	var data []byte
	for {
		part, err := req.Body.NextPart()
		if err != nil {
			break // io.EOF, atau bukan multipart
		}
		if part.FormName() != "file" {
			continue
		}
		// Satu byte lebih dari batas, supaya berkas yang terlalu besar dikenali layanan.
		if data, err = io.ReadAll(io.LimitReader(part, document.MaxSetImportBytes+1)); err != nil {
			return nil, err
		}
		break
	}
	report, err := a.migration.ImportSets(ctx, actorFrom(ctx), data, req.Params.Commit)
	if err != nil {
		return nil, err
	}
	return ImportLegacySets200JSONResponse(toAPILegacySetImport(report)), nil
}

func toAPILegacySetImport(r document.SetImportReport) LegacySetImport {
	out := LegacySetImport{Rows: make([]LegacySetImportRow, 0, len(r.Rows)), New: r.New, Existing: r.Existing, Invalid: r.Invalid, Committed: r.Committed}
	for _, row := range r.Rows {
		problems := make([]ErrorDetail, 0, len(row.Problems))
		for _, p := range row.Problems {
			problems = append(problems, ErrorDetail{Field: p.Field, Code: ErrorDetailCode(p.Code), Message: p.Message})
		}
		numbers := row.Numbers
		if numbers == nil {
			numbers = []string{}
		}
		out.Rows = append(out.Rows, LegacySetImportRow{
			Row: row.Row, CustomerCode: row.CustomerCode, Numbers: numbers, Status: LegacySetImportRowStatus(row.Status), Problems: problems,
		})
	}
	return out
}
