package models

import (
	"time"

	"go.laravel.com/model"
)

type DraftStatus struct {
	model.Model

	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	SortOrder   int32      `json:"sort_order"`
	CreatedBy   *int64     `json:"created_by"`
	UpdatedBy   *int64     `json:"updated_by"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type DraftRegulation struct {
	model.Model

	ID                int64      `json:"id"`
	Title             string     `json:"title"`
	Slug              *string    `json:"slug"`
	DocumentTypeID    *int64     `json:"document_type_id"`
	DraftStatusID     *int64     `json:"draft_status_id"`
	InitiatorID       *int64     `json:"initiator_id"`
	Year              *string    `json:"year"`
	Summary           *string    `json:"summary"`
	FilePath          *string    `json:"file_path"`
	AcademicPaperPath *string    `json:"academic_paper_path"`
	IsPublished       bool       `json:"is_published"`
	CreatedBy         *int64     `json:"created_by"`
	UpdatedBy         *int64     `json:"updated_by"`
	CreatedAt         *time.Time `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at"`
}

type DraftRequest struct {
	model.Model

	ID                int64      `json:"id"`
	DraftRegulationID *int64     `json:"draft_regulation_id"`
	RequesterName     string     `json:"requester_name"`
	RequesterEmail    *string    `json:"requester_email"`
	RequesterPhone    *string    `json:"requester_phone"`
	Institution       *string    `json:"institution"`
	Subject           *string    `json:"subject"`
	Message           *string    `json:"message"`
	AttachmentPath    *string    `json:"attachment_path"`
	Status            string     `json:"status"`
	CreatedBy         *int64     `json:"created_by"`
	UpdatedBy         *int64     `json:"updated_by"`
	CreatedAt         *time.Time `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at"`
}
