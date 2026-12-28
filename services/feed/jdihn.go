package feed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/models"
	"app/services/documenttypes"
	appstorage "app/services/storage"
)

var ErrEmptyFeed = errors.New("feed: zero published documents available; refusing to overwrite feed")

type JDIHNItem struct {
	IDData              string `json:"idData"`
	TahunPengundangan   string `json:"tahun_pengundangan"`
	TanggalPenetapan    string `json:"tanggal_penetapan"`
	TanggalPengundangan string `json:"tanggal_pengundangan"`
	Jenis               string `json:"jenis"`
	NoPeraturan         string `json:"noPeraturan"`
	Judul               string `json:"judul"`
	NoPanggil           string `json:"noPanggil"`
	SingkatanJenis      string `json:"singkatanJenis"`
	TempatTerbit        string `json:"tempatTerbit"`
	Penerbit            string `json:"penerbit"`
	DeskripsiFisik      string `json:"deskripsiFisik"`
	Sumber              string `json:"sumber"`
	ISBN                string `json:"isbn"`
	Status              string `json:"status"`
	Bahasa              string `json:"bahasa"`
	BidangHukum         string `json:"bidangHukum"`
	TEUBadan            string `json:"teuBadan"`
	NomorIndukBuku      string `json:"nomorIndukBuku"`
	Abstrak             string `json:"abstrak"`
	URLAbstrak          string `json:"urlAbstrak"`
	URLDetailPeraturan  string `json:"urlDetailPeraturan"`
	FileDownload        string `json:"fileDownload"`
	URLDownload         string `json:"urlDownload"`
	Subjek              string `json:"subjek"`
	Operasi             string `json:"operasi"`
	Display             string `json:"display"`
	LastUpdated         string `json:"last_updated"`
}

type Options struct {
	BaseURL        string
	Disk           string
	OutputKey      string
	TypeCode       int16
	DocumentTypeID int64
	DateField      string
	From           string
	To             string
}

type rawFeedRow struct {
	ID                     int64
	DocumentTypeCode       int16
	DocumentTypeID         *int64
	Title                  string
	Slug                   *string
	TEU                    *string
	PublicationYear        *string
	PublicationPlace       *string
	Source                 *string
	Abstract               *string
	UpdatedAt              *time.Time
	DocumentTypeName       *string
	DocumentTypeAbbr       *string
	PublisherName          *string
	LanguageName           *string
	LegalFieldName         *string
	LegalStatusName        *string
	RegulationNumber       *string
	EnactedDate            *time.Time
	PromulgatedDate        *time.Time
	CallNumber             *string
	PhysicalDescription    *string
	ISBN                   *string
	BookRegistrationNumber *string
	AttachmentFile         *string
	AbstractFile           *string
	Subjects               *string
}

func QueryItems(ctx context.Context, opts Options) ([]JDIHNItem, error) {
	baseURL := strings.TrimRight(opts.BaseURL, "/")
	if baseURL == "" {
		if cfg := config.From(ctx); cfg != nil {
			baseURL = strings.TrimRight(cfg.App.URL, "/")
		}
	}

	where := []string{"d.is_published = true", "d.is_integrated = true"}
	var args []any

	if opts.TypeCode > 0 {
		where = append(where, "d.document_type_code = ?")
		args = append(args, opts.TypeCode)
	}
	if opts.DocumentTypeID > 0 {
		where = append(where, "d.document_type_id = ?")
		args = append(args, opts.DocumentTypeID)
	}

	dateCol := "d.updated_at"
	switch opts.DateField {
	case "created_at":
		dateCol = "d.created_at"
	case "enacted_date":
		dateCol = "dr.enacted_date"
	case "promulgated_date":
		dateCol = "dr.promulgated_date"
	}
	if strings.TrimSpace(opts.From) != "" {
		where = append(where, fmt.Sprintf("%s >= ?", dateCol))
		args = append(args, opts.From)
	}
	if strings.TrimSpace(opts.To) != "" {
		where = append(where, fmt.Sprintf("%s <= ?", dateCol))
		args = append(args, opts.To)
	}

	rows, err := db.Select[rawFeedRow](ctx, `
		SELECT
			d.id,
			d.document_type_code,
			d.document_type_id,
			d.title,
			d.slug,
			d.teu,
			d.publication_year,
			d.publication_place,
			d.source,
			d.abstract,
			d.updated_at,
			dt.name AS document_type_name,
			dt.abbreviation AS document_type_abbr,
			p.name AS publisher_name,
			l.name AS language_name,
			lf.name AS legal_field_name,
			ls.name AS legal_status_name,
			dr.regulation_number,
			dr.enacted_date,
			dr.promulgated_date,
			dp.call_number,
			dp.physical_description,
			dp.isbn,
			dp.book_registration_number,
			(SELECT da.file_path FROM document_attachments da WHERE da.document_id = d.id AND da.file_path IS NOT NULL ORDER BY da.sort_order NULLS LAST, da.id ASC LIMIT 1) AS attachment_file,
			(SELECT ab.file_path FROM document_abstracts ab WHERE ab.document_id = d.id AND ab.file_path IS NOT NULL ORDER BY ab.id ASC LIMIT 1) AS abstract_file,
			(SELECT string_agg(ds.subject, ', ' ORDER BY ds.id) FROM document_subjects ds WHERE ds.document_id = d.id) AS subjects
		FROM documents d
		LEFT JOIN document_types dt ON dt.id = d.document_type_id
		LEFT JOIN publishers p ON p.id = d.publisher_id
		LEFT JOIN languages l ON l.id = d.language_id
		LEFT JOIN legal_fields lf ON lf.id = d.legal_field_id
		LEFT JOIN legal_statuses ls ON ls.id = d.legal_status_id
		LEFT JOIN document_regulations dr ON dr.document_id = d.id
		LEFT JOIN document_publications dp ON dp.document_id = d.id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY d.id DESC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("feed: query published documents: %w", err)
	}

	items := make([]JDIHNItem, 0, len(rows))
	for _, r := range rows {
		if r.DocumentTypeID == nil || !documenttypes.IsFeedTypeID(*r.DocumentTypeID) {
			continue
		}

		seg := models.DocumentTypeRouteSegment(r.DocumentTypeCode)
		detailPath := fmt.Sprintf("/%s/%d", seg, r.ID)
		if r.Slug != nil && strings.TrimSpace(*r.Slug) != "" {
			detailPath = fmt.Sprintf("/%s/%s", seg, strings.TrimSpace(*r.Slug))
		}

		fileDownload := ""
		urlDownload := ""
		if r.AttachmentFile != nil && strings.TrimSpace(*r.AttachmentFile) != "" {
			fileDownload = path.Base(strings.TrimSpace(*r.AttachmentFile))
			urlDownload = baseURL + "/common/dokumen/" + fileDownload
		}

		urlAbstrak := ""
		if r.AbstractFile != nil && strings.TrimSpace(*r.AbstractFile) != "" {
			urlAbstrak = baseURL + "/common/dokumen/" + path.Base(strings.TrimSpace(*r.AbstractFile))
		}

		items = append(items, JDIHNItem{
			IDData:              strconv.FormatInt(r.ID, 10),
			TahunPengundangan:   deref(r.PublicationYear),
			TanggalPenetapan:    formatDate(r.EnactedDate),
			TanggalPengundangan: formatDate(r.PromulgatedDate),
			Jenis:               deref(r.DocumentTypeName),
			NoPeraturan:         deref(r.RegulationNumber),
			Judul:               r.Title,
			NoPanggil:           deref(r.CallNumber),
			SingkatanJenis:      deref(r.DocumentTypeAbbr),
			TempatTerbit:        deref(r.PublicationPlace),
			Penerbit:            deref(r.PublisherName),
			DeskripsiFisik:      deref(r.PhysicalDescription),
			Sumber:              deref(r.Source),
			ISBN:                deref(r.ISBN),
			Status:              deref(r.LegalStatusName),
			Bahasa:              deref(r.LanguageName),
			BidangHukum:         deref(r.LegalFieldName),
			TEUBadan:            deref(r.TEU),
			NomorIndukBuku:      deref(r.BookRegistrationNumber),
			Abstrak:             deref(r.Abstract),
			URLAbstrak:          urlAbstrak,
			URLDetailPeraturan:  baseURL + detailPath,
			FileDownload:        fileDownload,
			URLDownload:         urlDownload,
			Subjek:              deref(r.Subjects),
			Operasi:             "4",
			Display:             "1",
			LastUpdated:         formatDateTime(r.UpdatedAt),
		})
	}

	return items, nil
}

func Generate(ctx context.Context, opts Options) (int, error) {
	items, err := QueryItems(ctx, opts)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, ErrEmptyFeed
	}

	payload, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return 0, fmt.Errorf("feed: marshal json: %w", err)
	}

	key := opts.OutputKey
	if strings.TrimSpace(key) == "" {
		key = "feed/document.json"
	}

	if err := appstorage.Put(ctx, opts.Disk, key, bytes.NewReader(payload), "application/json"); err != nil {
		return 0, fmt.Errorf("feed: write %s: %w", key, err)
	}

	return len(items), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func formatDate(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

func formatDateTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02 15:04:05")
}
