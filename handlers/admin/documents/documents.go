package documents

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
	"app/services/slug"
	appstorage "app/services/storage"
)

type DocumentForm struct {
	DocumentTypeCode int16  `json:"document_type_code"`
	Title            string `json:"title"`
	PublicationYear  string `json:"publication_year"`
	RegulationNumber string `json:"regulation_number"`
	TEU              string `json:"teu"`
	Abstract         string `json:"abstract"`
	IsPublished      bool   `json:"is_published"`
}

func (f *DocumentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocumentTypeCode, rule.Required, rule.Min(1), rule.Max(4)),
		rule.Field(&f.Title, rule.Required, rule.Max(1000)),
	)
}

type PublishForm struct {
	Note string `json:"note"`
}

func (f *PublishForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Required, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	typeCode := strings.TrimSpace(r.URL.Query().Get("type"))

	query := model.Query[models.Document]()
	if q != "" {
		query = query.WhereGroup(func(b *model.Builder[models.Document]) *model.Builder[models.Document] {
			return b.WhereContains("title", q).OrWhereLike("teu", "%"+q+"%", false)
		})
	}
	if typeCode != "" {
		if n, err := strconv.Atoi(typeCode); err == nil {
			query = query.WhereEq("document_type_code", n)
		}
	}

	docs, err := query.OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/documents/Index", inertia.Props{
		"documents": docs,
		"filters": map[string]string{
			"q":    q,
			"type": typeCode,
		},
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("admin/documents/Form", inertia.Props{
		"document": nil,
	})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	now := time.Now()
	userID := currentUserID(r)

	doc := models.Document{
		DocumentTypeCode: in.DocumentTypeCode,
		Title:            strings.TrimSpace(in.Title),
		PublicationYear:  optStr(in.PublicationYear),
		TEU:              optStr(in.TEU),
		Abstract:         optStr(in.Abstract),
		IsPublished:      in.IsPublished,
		IsIntegrated:     true,
		CreatedBy:        userID,
		UpdatedBy:        userID,
		CreatedAt:        &now,
		UpdatedAt:        &now,
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Create(txCtx, &doc); err != nil {
			return err
		}
		if doc.DocumentTypeCode == models.DocumentTypeRegulation && strings.TrimSpace(in.RegulationNumber) != "" {
			if err := db.Table("document_regulations").Insert(txCtx, db.Values{
				"document_id":       doc.ID,
				"regulation_number": strings.TrimSpace(in.RegulationNumber),
			}); err != nil {
				return err
			}
		}
		baseSlug := slug.Build(doc.Title, "", in.RegulationNumber, in.PublicationYear, slug.DefaultMaxLen)
		uniqueSlug, err := slug.EnsureUnique(txCtx, "documents", baseSlug, doc.ID)
		if err != nil {
			return err
		}
		doc.Slug = &uniqueSlug
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		if err := search.RebuildDocumentVector(txCtx, doc.ID); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", "create", fmt.Sprintf("Created document #%d: %s", doc.ID, doc.Title), userID)
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/documents")
}

func Edit(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	reg, _ := db.SelectOne[models.DocumentRegulation](ctx, `SELECT * FROM document_regulations WHERE document_id = ?`, doc.ID)
	attachments, _ := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).OrderBy("id").Get(ctx)
	notes, _ := model.Query[models.VerificationNote]().WhereEq("document_id", doc.ID).OrderByDesc("id").Get(ctx)

	return inertia.Render("admin/documents/Form", inertia.Props{
		"document":           doc,
		"regulation":         reg,
		"attachments":        attachments,
		"verification_notes": notes,
	})
}

func Update(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	in, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	userID := currentUserID(r)
	doc.DocumentTypeCode = in.DocumentTypeCode
	doc.Title = strings.TrimSpace(in.Title)
	doc.PublicationYear = optStr(in.PublicationYear)
	doc.TEU = optStr(in.TEU)
	doc.Abstract = optStr(in.Abstract)
	doc.IsPublished = in.IsPublished
	doc.UpdatedBy = userID
	doc.UpdatedAt = &now

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if doc.Slug == nil || *doc.Slug == "" {
			baseSlug := slug.Build(doc.Title, "", in.RegulationNumber, in.PublicationYear, slug.DefaultMaxLen)
			uniqueSlug, err := slug.EnsureUnique(txCtx, "documents", baseSlug, doc.ID)
			if err != nil {
				return err
			}
			doc.Slug = &uniqueSlug
		}
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		if doc.DocumentTypeCode == models.DocumentTypeRegulation && strings.TrimSpace(in.RegulationNumber) != "" {
			_, err := db.Exec(txCtx, `
				INSERT INTO document_regulations (document_id, regulation_number)
				VALUES (?, ?)
				ON CONFLICT (document_id) DO UPDATE SET regulation_number = EXCLUDED.regulation_number
			`, doc.ID, strings.TrimSpace(in.RegulationNumber))
			if err != nil {
				return err
			}
		}
		if err := search.RebuildDocumentVector(txCtx, doc.ID); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", "update", fmt.Sprintf("Updated document #%d", doc.ID), userID)
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/admin/documents/%d/edit", doc.ID))
}

func Destroy(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	userID := currentUserID(r)

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Delete(txCtx, &doc); err != nil {
			return err
		}
		return logActivity(txCtx, nil, "documents", "delete", fmt.Sprintf("Deleted document #%d: %s", id, doc.Title), userID)
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/documents")
}

func StoreAttachment(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var form struct {
		Title string      `json:"title"`
		File  *web.Upload `json:"file"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Abortf(http.StatusUnprocessableEntity, "Attachment file is required")
	}

	rc, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return web.Fail(err)
	}

	baseName := filepath.Base(form.File.Name)
	safeKey, err := appstorage.SafeKey("dokumen", fmt.Sprintf("%d-%s", doc.ID, baseName))
	if err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if err := appstorage.Put(ctx, "", safeKey, bytes.NewReader(data), http.DetectContentType(data)); err != nil {
		return web.Fail(err)
	}

	title := strings.TrimSpace(form.Title)
	if title == "" {
		title = baseName
	}
	now := time.Now()
	userID := currentUserID(r)
	att := models.DocumentAttachment{
		DocumentID:   doc.ID,
		Title:        title,
		FilePath:     &safeKey,
		Status:       1,
		IsIntegrated: true,
		CreatedBy:    userID,
		UpdatedBy:    userID,
		CreatedAt:    &now,
		UpdatedAt:    &now,
	}
	if err := model.Create(ctx, &att); err != nil {
		return web.Fail(err)
	}
	_ = logActivity(ctx, &doc.ID, "documents", "upload", fmt.Sprintf("Uploaded attachment %s", safeKey), userID)

	return web.Redirect(fmt.Sprintf("/admin/documents/%d/edit", doc.ID))
}

func DestroyAttachment(r *web.Request) *web.Response {
	ctx := r.Context()
	docID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	attID, err := strconv.ParseInt(r.PathValue("attachmentId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	att, err := model.Find[models.DocumentAttachment](ctx, attID)
	if err != nil || att.DocumentID != docID {
		return web.Abort(http.StatusNotFound)
	}
	if att.FilePath != nil && *att.FilePath != "" {
		_ = appstorage.Delete(ctx, "", *att.FilePath)
	}
	if err := model.Delete(ctx, &att); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/admin/documents/%d/edit", docID))
}

func Publish(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	in, err := r.Validate[PublishForm]()
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	userID := currentUserID(r)
	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		note := models.VerificationNote{
			DocumentID: doc.ID,
			Note:       strings.TrimSpace(in.Note),
			CreatedBy:  userID,
			UpdatedBy:  userID,
			CreatedAt:  &now,
			UpdatedAt:  &now,
		}
		if err := model.Create(txCtx, &note); err != nil {
			return err
		}
		doc.IsPublished = true
		doc.UpdatedBy = userID
		doc.UpdatedAt = &now
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", "publish", fmt.Sprintf("Verified & published document #%d", doc.ID), userID)
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/admin/documents/%d/edit", doc.ID))
}

func logActivity(ctx context.Context, docID *int64, controller, action, desc string, userID *int64) error {
	now := time.Now()
	entry := models.ActivityLog{
		Controller:  &controller,
		DocumentID:  docID,
		Action:      &action,
		Description: &desc,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		CreatedAt:   &now,
		UpdatedAt:   &now,
	}
	return model.Create(ctx, &entry)
}

func currentUserID(r *web.Request) *int64 {
	u := models.CurrentUser(r)
	if u == nil {
		return nil
	}
	id := u.ID
	return &id
}

func optStr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
