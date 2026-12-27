package documents

import (
	"context"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type documentTypeOption struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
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
	languages, err := namedOptions[models.Language](ctx)
	if err != nil {
		return formLookups{}, err
	}
	fields, err := namedOptions[models.LegalField](ctx)
	if err != nil {
		return formLookups{}, err
	}
	regions, err := namedOptions[models.Region](ctx)
	if err != nil {
		return formLookups{}, err
	}
	affairs, err := namedOptions[models.GovernmentAffair](ctx)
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

func namedOptions[T any](ctx context.Context) ([]namedOption, error) {
	items, err := model.Query[T]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]namedOption, 0, len(items))
	for _, item := range items {
		switch row := any(item).(type) {
		case models.Language:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.LegalField:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.Region:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.GovernmentAffair:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		}
	}
	return out, nil
}

func documentTypeOptions(ctx context.Context) ([]documentTypeOption, error) {
	items, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]documentTypeOption, 0, len(items))
	for _, item := range items {
		out = append(out, documentTypeOption{ID: item.ID, ParentID: item.ParentID, Code: item.Code, Name: item.Name})
	}
	return out, nil
}

func resolveDocumentTypeID(r *web.Request, in DocumentForm) (*int64, *web.Response) {
	rootID, err := rootTypeID(r, in.DocumentTypeCode)
	if err != nil {
		return nil, web.Fail(err)
	}
	childCount, err := model.Query[models.DocumentType]().WhereEq("parent_id", rootID).Count(r.Context())
	if err != nil {
		return nil, web.Fail(err)
	}
	if in.DocumentTypeID == 0 {
		if childCount > 0 {
			return nil, web.Invalid("document_type_id", "Pilih jenis dokumen.")
		}
		return nil, nil
	}

	item, err := model.Find[models.DocumentType](r.Context(), in.DocumentTypeID)
	if err != nil {
		return nil, web.Invalid("document_type_id", "Jenis dokumen tidak ditemukan.")
	}
	if item.ID == rootID || !typeBelongsToRoot(r, item, rootID) {
		return nil, web.Invalid("document_type_id", "Jenis dokumen tidak sesuai dengan tipe yang dipilih.")
	}
	grandChildren, err := model.Query[models.DocumentType]().WhereEq("parent_id", item.ID).Count(r.Context())
	if err != nil {
		return nil, web.Fail(err)
	}
	if grandChildren > 0 {
		return nil, web.Invalid("document_type_id", "Pilih bentuk dokumen.")
	}
	id := item.ID
	return &id, nil
}

func rootTypeID(r *web.Request, code int16) (int64, error) {
	item, err := model.Find[models.DocumentType](r.Context(), int64(code))
	if err == nil && item.ParentID == nil {
		return item.ID, nil
	}
	root, err := model.Query[models.DocumentType]().
		WhereNull("parent_id").
		WhereEq("code", strconv.Itoa(int(code))).
		First(r.Context())
	if err == nil {
		return root.ID, nil
	}
	return int64(code), nil
}

func typeBelongsToRoot(r *web.Request, item models.DocumentType, rootID int64) bool {
	current := item
	for range 8 {
		if current.ID == rootID {
			return true
		}
		if current.ParentID == nil {
			return false
		}
		if *current.ParentID == rootID {
			return true
		}
		parent, err := model.Find[models.DocumentType](r.Context(), *current.ParentID)
		if err != nil {
			return false
		}
		current = parent
	}
	return false
}

func currentUserID(r *web.Request) *int64 {
	u := models.CurrentUser(r)
	if u == nil {
		return nil
	}
	id := u.ID
	return &id
}
