package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	DocumentGroupLegislationFormation = "legislation_formation"
)

type DocumentType struct {
	model.Model

	ID                 int64      `json:"id"`
	Code               string     `json:"code"`
	ParentID           *int64     `json:"parent_id"`
	Name               string     `json:"name"`
	Abbreviation       string     `json:"abbreviation"`
	DocumentGroupLabel *string    `json:"document_group_label"`
	Slug               *string    `json:"slug"`
	Status             *string    `json:"status"`
	IsIntegrated       bool       `json:"is_integrated"`
	CreatedBy          *int64     `json:"created_by"`
	UpdatedBy          *int64     `json:"updated_by"`
	CreatedAt          *time.Time `json:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at"`
}

type Language struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type LegalField struct {
	model.Model

	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Status       *string    `json:"status"`
	IsIntegrated bool       `json:"is_integrated"`
	CreatedBy    *int64     `json:"created_by"`
	UpdatedBy    *int64     `json:"updated_by"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type Region struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Province struct {
	model.Model

	ID        string     `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Regency struct {
	model.Model

	ID          string     `json:"id"`
	ProvinceID  string     `json:"province_id"`
	Name        string     `json:"name"`
	RegencyCode *string    `json:"regency_code"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type District struct {
	model.Model

	ID           string     `json:"id"`
	RegencyID    string     `json:"regency_id"`
	Name         string     `json:"name"`
	DistrictCode *string    `json:"district_code"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type GovernmentAffair struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Publisher struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Author struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type AuthorType struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	SortOrder *string    `json:"sort_order"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type AuthorCategory struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	SortOrder *string    `json:"sort_order"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type CollectionType struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type KeywordType struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	SortOrder *string    `json:"sort_order"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Classification struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type MaterialDesignation struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type PublicationFrequency struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Initiator struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Status    *string    `json:"status"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type LegalStatus struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type NamedReference interface {
	RefID() int64
	ApplyNamed(name string, status *string, userID *int64, now time.Time, creating bool)
}

func (m *Language) RefID() int64 { return m.ID }
func (m *Language) ApplyNamed(name string, status *string, userID *int64, now time.Time, creating bool) {
	m.Name = name
	m.Status = status
	m.UpdatedBy = userID
	m.UpdatedAt = &now
	if creating {
		m.CreatedBy = userID
		m.CreatedAt = &now
	}
}

func (m *Publisher) RefID() int64 { return m.ID }
func (m *Publisher) ApplyNamed(name string, status *string, userID *int64, now time.Time, creating bool) {
	m.Name = name
	m.Status = status
	m.UpdatedBy = userID
	m.UpdatedAt = &now
	if creating {
		m.CreatedBy = userID
		m.CreatedAt = &now
	}
}

func (m *Initiator) RefID() int64 { return m.ID }
func (m *Initiator) ApplyNamed(name string, status *string, userID *int64, now time.Time, creating bool) {
	m.Name = name
	m.Status = status
	m.UpdatedBy = userID
	m.UpdatedAt = &now
	if creating {
		m.CreatedBy = userID
		m.CreatedAt = &now
	}
}

func (m *LegalField) RefID() int64 { return m.ID }
func (m *LegalField) ApplyNamed(name string, status *string, userID *int64, now time.Time, creating bool) {
	m.Name = name
	m.Status = status
	m.UpdatedBy = userID
	m.UpdatedAt = &now
	if creating {
		m.IsIntegrated = true
		m.CreatedBy = userID
		m.CreatedAt = &now
	}
}
