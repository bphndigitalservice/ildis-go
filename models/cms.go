package models

import (
	"time"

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
}

func (News) TableName() string { return "news" }

type GuestbookEntry struct {
	model.Model

	ID          int64      `json:"id"`
	GuestName   string     `json:"guest_name"`
	Institution *string    `json:"institution"`
	VisitDate   *time.Time `json:"visit_date"`
	Membership  *string    `json:"membership"`
	Phone       *string    `json:"phone"`
	Email       *string    `json:"email"`
	Purpose     *string    `json:"purpose"`
	CreatedBy   *int64     `json:"created_by"`
	UpdatedBy   *int64     `json:"updated_by"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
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
