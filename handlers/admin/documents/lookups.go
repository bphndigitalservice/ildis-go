package documents

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/documenttypes"
)

type documentTypeOption struct {
	ID           int64  `json:"id"`
	ParentID     *int64 `json:"parent_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	RootTypeCode int16  `json:"root_type_code"`
}

type namedOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type formLookups struct {
	Languages         []namedOption `json:"languages"`
	LegalFields       []namedOption `json:"legal_fields"`
	Regions           []namedOption `json:"regions"`
	GovernmentAffairs []namedOption `json:"government_affairs"`
}

func loadFormLookups(ctx context.Context) (formLookups, error) {
	languages, err := queryNamedOptions(ctx, "languages")
	if err != nil {
		return formLookups{}, err
	}
	fields, err := queryNamedOptions(ctx, "legal_fields")
	if err != nil {
		return formLookups{}, err
	}
	regions, err := queryNamedOptions(ctx, "regions")
	if err != nil {
		return formLookups{}, err
	}
	affairs, err := queryNamedOptions(ctx, "government_affairs")
	if err != nil {
		return formLookups{}, err
	}
	return formLookups{
		Languages:         languages,
		LegalFields:       fields,
		Regions:           regions,
		GovernmentAffairs: affairs,
	}, nil
}

func queryNamedOptions(ctx context.Context, table string) ([]namedOption, error) {
	rows, err := db.Select[namedOption](ctx, "SELECT id, name FROM "+table+" ORDER BY name")
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []namedOption{}, nil
	}
	return rows, nil
}

func documentTypeOptions(ctx context.Context) ([]documentTypeOption, error) {
	items, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]models.DocumentType, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}

	out := make([]documentTypeOption, 0, len(items))
	for _, item := range items {
		rootID := item.ID
		seen := map[int64]struct{}{rootID: {}}
		curr := item
		for curr.ParentID != nil {
			parent, ok := byID[*curr.ParentID]
			if !ok {
				break
			}
			if _, loop := seen[parent.ID]; loop {
				break
			}
			seen[parent.ID] = struct{}{}
			curr = parent
			rootID = parent.ID
		}
		out = append(out, documentTypeOption{
			ID:           item.ID,
			ParentID:     item.ParentID,
			Code:         item.Code,
			Name:         item.Name,
			RootTypeCode: documenttypes.PublicCodeForRoot(rootID),
		})
	}
	return out, nil
}

func resolveDocumentTypeID(r *web.Request, in DocumentForm) (*int64, *web.Response) {
	ctx := r.Context()
	if in.DocumentTypeID == 0 {
		hasJenis, err := catalogHasJenis(ctx, in.DocumentTypeCode)
		if err != nil {
			return nil, web.Fail(err)
		}
		if hasJenis {
			return nil, web.Invalid("document_type_id", "Pilih jenis dokumen.")
		}
		return nil, nil
	}

	item, err := model.Find[models.DocumentType](ctx, in.DocumentTypeID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Invalid("document_type_id", "Jenis dokumen tidak ditemukan.")
		}
		return nil, web.Fail(err)
	}
	belongs, err := typeBelongsToPublicCode(ctx, item, in.DocumentTypeCode)
	if err != nil {
		return nil, web.Fail(err)
	}
	if !belongs {
		return nil, web.Invalid("document_type_id", "Jenis dokumen tidak sesuai dengan tipe yang dipilih.")
	}
	children, err := model.Query[models.DocumentType]().WhereEq("parent_id", item.ID).Count(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	if children > 0 {
		return nil, web.Invalid("document_type_id", "Pilih bentuk dokumen.")
	}
	id := item.ID
	return &id, nil
}

func catalogHasJenis(ctx context.Context, code int16) (bool, error) {
	roots := documenttypes.RootsForPublicCode(code)
	if len(roots) == 0 {
		return false, nil
	}
	count, err := model.Query[models.DocumentType]().WhereIn("parent_id", roots).Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func typeBelongsToPublicCode(ctx context.Context, item models.DocumentType, code int16) (bool, error) {
	current := item
	seen := map[int64]struct{}{current.ID: {}}
	for current.ParentID != nil {
		if _, loop := seen[*current.ParentID]; loop {
			return false, nil
		}
		seen[*current.ParentID] = struct{}{}
		parent, err := model.Find[models.DocumentType](ctx, *current.ParentID)
		if err != nil {
			if db.IsNotFound(err) {
				return false, nil
			}
			return false, err
		}
		current = parent
	}
	if documenttypes.PublicCodeForRoot(current.ID) != code {
		return false, nil
	}
	for _, rootID := range documenttypes.RootsForPublicCode(code) {
		if current.ID == rootID {
			return true, nil
		}
	}
	return false, nil
}
