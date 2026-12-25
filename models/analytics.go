package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	VisitorStatDaily   = "daily"
	VisitorStatWeekly  = "weekly"
	VisitorStatMonthly = "monthly"
	VisitorStatYearly  = "yearly"
	VisitorStatAllTime = "all_time"
)

type VisitorLog struct {
	model.Model

	ID                 int64     `json:"id"`
	VisitorFingerprint string    `json:"visitor_fingerprint"`
	VisitorCookieID    string    `json:"visitor_cookie_id"`
	DocumentID         *string   `json:"document_id"`
	PageURL            string    `json:"page_url"`
	VisitDate          time.Time `json:"visit_date"`
	VisitTime          time.Time `json:"visit_time"`
	IsUnique           bool      `json:"is_unique"`
	CreatedAt          time.Time `json:"created_at"`
}

type VisitorStat struct {
	model.Model

	ID           int64     `json:"id"`
	StatType     string    `json:"stat_type"`
	StatDate     time.Time `json:"stat_date"`
	DocumentID   *string   `json:"document_id"`
	TotalVisits  int32     `json:"total_visits"`
	UniqueVisits int32     `json:"unique_visits"`
	UpdatedAt    time.Time `json:"updated_at"`
}
