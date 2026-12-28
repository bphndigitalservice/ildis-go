package models

import (
	"context"
	"strconv"
	"time"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type NewsCategory struct {
	model.Model

	ID        int64      `json:"id"`
	ParentID  *int64     `json:"parent_id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type News struct {
	model.Model

	ID            int64      `json:"id"`
	CategoryID    *int64     `json:"category_id"`
	PublishedDate time.Time  `json:"published_date"`
	Title         string     `json:"title"`
	Slug          *string    `json:"slug"`
	Body          string     `json:"body"`
	ImagePath     *string    `json:"image_path"`
	IsPublished   bool       `json:"is_published"`
	CreatedBy     *int64     `json:"created_by"`
	UpdatedBy     *int64     `json:"updated_by"`
	CreatedAt     *time.Time `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`

	Media []medialibrary.Media `json:"-" model:"morph_many,name=owner"`
}

func (News) TableName() string { return "news" }

func (News) MorphName() string { return "news" }

// FindPublishedNews looks up a published article by slug, falling back to its ID.
func FindPublishedNews(ctx context.Context, slugOrID string) (News, error) {
	item, err := model.Query[News]().
		WhereEq("is_published", true).
		WhereEq("slug", slugOrID).
		First(ctx)
	if err == nil {
		return item, nil
	}
	if !db.IsNotFound(err) {
		return News{}, err
	}
	id, parseErr := strconv.ParseInt(slugOrID, 10, 64)
	if parseErr != nil {
		return News{}, err
	}

	return model.Query[News]().
		WhereEq("is_published", true).
		WhereEq("id", id).
		First(ctx)
}

type PublicFeedback struct {
	model.Model

	ID                int64      `json:"id"`
	DraftRegulationID *int64     `json:"draft_regulation_id"`
	DocumentID        *int64     `json:"document_id"`
	SenderName        string     `json:"sender_name"`
	SenderEmail       *string    `json:"sender_email"`
	SenderPhone       *string    `json:"sender_phone"`
	Institution       *string    `json:"institution"`
	Comment           string     `json:"comment"`
	AttachmentPath    *string    `json:"attachment_path"`
	Status            string     `json:"status"`
	CreatedBy         *int64     `json:"created_by"`
	UpdatedBy         *int64     `json:"updated_by"`
	CreatedAt         *time.Time `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at"`
}

func (PublicFeedback) TableName() string { return "public_feedback" }

type Suggestion struct {
	model.Model

	ID            int64      `json:"id"`
	Name          *string    `json:"name"`
	Email         *string    `json:"email"`
	Message       *string    `json:"message"`
	SubmittedDate *time.Time `json:"submitted_date"`
	Status        int16      `json:"status"`
	CreatedAt     *time.Time `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`
}

type SatisfactionOption struct {
	model.Model

	ID        int64      `json:"id"`
	Label     string     `json:"label"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type SatisfactionSurvey struct {
	model.Model

	ID                   int64      `json:"id"`
	SatisfactionOptionID *int64     `json:"satisfaction_option_id"`
	IPAddress            *string    `json:"ip_address"`
	Comment              *string    `json:"comment"`
	CreatedAt            *time.Time `json:"created_at"`
	UpdatedAt            *time.Time `json:"updated_at"`
}

type SiteSetting struct {
	model.Model

	ID           int64      `json:"id"`
	Key          string     `json:"key"`
	Value        *string    `json:"value"`
	DefaultValue *string    `json:"default_value"`
	Kind         *string    `json:"kind"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type FooterSection struct {
	model.Model

	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	SectionType string     `json:"section_type"`
	SortOrder   int32      `json:"sort_order"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type FooterLink struct {
	model.Model

	ID           int64      `json:"id"`
	SectionID    int64      `json:"section_id"`
	Label        string     `json:"label"`
	URL          string     `json:"url"`
	IconClass    *string    `json:"icon_class"`
	SortOrder    int32      `json:"sort_order"`
	IsActive     bool       `json:"is_active"`
	OpenInNewTab bool       `json:"open_in_new_tab"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}
