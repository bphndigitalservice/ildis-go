package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"
)

const (
	DocumentTypeRegulation    int16 = 1
	DocumentTypeMonograph     int16 = 2
	DocumentTypeArticle       int16 = 3
	DocumentTypeCourtDecision int16 = 4
)

func DocumentTypeRouteSegment(code int16) string {
	switch code {
	case DocumentTypeRegulation:
		return "peraturan"
	case DocumentTypeMonograph:
		return "monografi"
	case DocumentTypeArticle:
		return "artikel"
	case DocumentTypeCourtDecision:
		return "putusan"
	default:
		return "dokumen"
	}
}

type Document struct {
	model.Model

	ID               int64      `json:"id"`
	DocumentTypeCode int16      `json:"document_type_code"`
	DocumentTypeID   *int64     `json:"document_type_id"`
	Title            string     `json:"title"`
	Slug             *string    `json:"slug"`
	TEU              *string    `json:"teu"`
	PublicationYear  *string    `json:"publication_year"`
	PublicationPlace *string    `json:"publication_place"`
	PublisherID      *int64     `json:"publisher_id"`
	LanguageID       *int64     `json:"language_id"`
	LegalFieldID     *int64     `json:"legal_field_id"`
	LegalStatusID    *int64     `json:"legal_status_id"`
	Source           *string    `json:"source"`
	Abstract         *string    `json:"abstract"`
	CoverImage       *string    `json:"cover_image"`
	Label            *string    `json:"label"`
	IsPublished      bool       `json:"is_published"`
	IsFeatured       bool       `json:"is_featured"`
	IsHidden         bool       `json:"is_hidden"`
	IsIntegrated     bool       `json:"is_integrated"`
	ViewCount        int32      `json:"view_count"`
	DownloadCount    int32      `json:"download_count"`
	CreatedBy        *int64     `json:"created_by"`
	UpdatedBy        *int64     `json:"updated_by"`
	CreatedAt        *time.Time `json:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at"`
}

type DocumentRegulation struct {
	model.Model

	DocumentID         int64      `json:"document_id"`
	RegulationNumber   *string    `json:"regulation_number"`
	EnactedDate        *time.Time `json:"enacted_date"`
	PromulgatedDate    *time.Time `json:"promulgated_date"`
	ReadDate           *time.Time `json:"read_date"`
	Initiative         *string    `json:"initiative"`
	InitiatorID        *int64     `json:"initiator_id"`
	Signatory          *string    `json:"signatory"`
	GovernmentAffairID *int64     `json:"government_affair_id"`
	RegionID           *int64     `json:"region_id"`
	StatusNote         *string    `json:"status_note"`
	LastStatus         *string    `json:"last_status"`
}

type DocumentPublication struct {
	model.Model

	DocumentID              int64   `json:"document_id"`
	CallNumber              *string `json:"call_number"`
	Edition                 *string `json:"edition"`
	Printing                *string `json:"printing"`
	ISBN                    *string `json:"isbn"`
	PhysicalDescription     *string `json:"physical_description"`
	SeriesTitle             *string `json:"series_title"`
	SpecificDetailInfo      *string `json:"specific_detail_info"`
	BookRegistrationNumber  *string `json:"book_registration_number"`
	ClassificationID        *int64  `json:"classification_id"`
	MaterialDesignationID   *int64  `json:"material_designation_id"`
	PublicationFrequencyID  *int64  `json:"publication_frequency_id"`
	AcquisitionSource       *string `json:"acquisition_source"`
	ResponsibilityStatement *string `json:"responsibility_statement"`
}

type DocumentCourtDecision struct {
	model.Model

	DocumentID        int64   `json:"document_id"`
	CourtInstitution  *string `json:"court_institution"`
	Applicant         *string `json:"applicant"`
	Respondent        *string `json:"respondent"`
	CaseType          *string `json:"case_type"`
	SubClassification *string `json:"sub_classification"`
	VerdictStatus     *string `json:"verdict_status"`
	FinalAndBinding   *string `json:"final_and_binding"`
}

type DocumentAttachment struct {
	model.Model

	ID              int64      `json:"id"`
	DocumentID      int64      `json:"document_id"`
	Title           string     `json:"title"`
	FilePath        *string    `json:"file_path"`
	ExternalURL     *string    `json:"external_url"`
	Description     *string    `json:"description"`
	FulltextPath    *string    `json:"fulltext_path"`
	AccessLevel     *string    `json:"access_level"`
	RestrictionNote *string    `json:"restriction_note"`
	Status          int16      `json:"status"`
	IsIntegrated    bool       `json:"is_integrated"`
	SortOrder       *int32     `json:"sort_order"`
	CreatedBy       *int64     `json:"created_by"`
	UpdatedBy       *int64     `json:"updated_by"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type DocumentAbstract struct {
	model.Model

	ID           int64      `json:"id"`
	DocumentID   int64      `json:"document_id"`
	Subject      *string    `json:"subject"`
	Year         *int16     `json:"year"`
	Abbreviation *string    `json:"abbreviation"`
	Title        *string    `json:"title"`
	FilePath     *string    `json:"file_path"`
	Body1        *string    `json:"body_1"`
	Body2        *string    `json:"body_2"`
	Body3        *string    `json:"body_3"`
	Note1        *string    `json:"note_1"`
	Note2        *string    `json:"note_2"`
	Note3        *string    `json:"note_3"`
	Note4        *string    `json:"note_4"`
	Note5        *string    `json:"note_5"`
	CreatedBy    *int64     `json:"created_by"`
	UpdatedBy    *int64     `json:"updated_by"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type DocumentSubject struct {
	model.Model

	ID           int64      `json:"id"`
	DocumentID   int64      `json:"document_id"`
	Subject      string     `json:"subject"`
	SubjectType  string     `json:"subject_type"`
	SubjectKind  string     `json:"subject_kind"`
	Status       *string    `json:"status"`
	IsIntegrated bool       `json:"is_integrated"`
	CreatedBy    *int64     `json:"created_by"`
	UpdatedBy    *int64     `json:"updated_by"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type DocumentAuthor struct {
	model.Model

	ID               int64      `json:"id"`
	DocumentID       int64      `json:"document_id"`
	AuthorID         *int64     `json:"author_id"`
	AuthorCategoryID *int64     `json:"author_category_id"`
	AuthorTypeID     *int64     `json:"author_type_id"`
	Status           *string    `json:"status"`
	IsIntegrated     bool       `json:"is_integrated"`
	CreatedBy        *int64     `json:"created_by"`
	UpdatedBy        *int64     `json:"updated_by"`
	CreatedAt        *time.Time `json:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at"`
}

type DocumentStatus struct {
	model.Model

	ID                  int64      `json:"id"`
	DocumentID          int64      `json:"document_id"`
	RegulationStatus    *string    `json:"regulation_status"`
	TargetDocumentID    *int64     `json:"target_document_id"`
	TargetReferenceText *string    `json:"target_reference_text"`
	Note                *string    `json:"note"`
	EffectiveAt         *time.Time `json:"effective_at"`
	Status              *string    `json:"status"`
	IsIntegrated        bool       `json:"is_integrated"`
	SortOrder           *int32     `json:"sort_order"`
	CreatedBy           *int64     `json:"created_by"`
	UpdatedBy           *int64     `json:"updated_by"`
	CreatedAt           *time.Time `json:"created_at"`
	UpdatedAt           *time.Time `json:"updated_at"`
}

type DocumentRelation struct {
	model.Model

	ID               int64      `json:"id"`
	SourceDocumentID int64      `json:"source_document_id"`
	TargetDocumentID *int64     `json:"target_document_id"`
	RelationType     string     `json:"relation_type"`
	TargetTitle      *string    `json:"target_title"`
	RelationStatus   *string    `json:"relation_status"`
	Note             *string    `json:"note"`
	ContextDetail    *string    `json:"context_detail"`
	IsIntegrated     bool       `json:"is_integrated"`
	SortOrder        *int32     `json:"sort_order"`
	CreatedBy        *int64     `json:"created_by"`
	UpdatedBy        *int64     `json:"updated_by"`
	CreatedAt        *time.Time `json:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at"`
}

type JudicialReview struct {
	model.Model

	ID              int64      `json:"id"`
	DocumentID      int64      `json:"document_id"`
	DecisionSummary *string    `json:"decision_summary"`
	ReviewStatus    *string    `json:"review_status"`
	Note            *string    `json:"note"`
	IsIntegrated    bool       `json:"is_integrated"`
	SortOrder       *int32     `json:"sort_order"`
	CreatedBy       *int64     `json:"created_by"`
	UpdatedBy       *int64     `json:"updated_by"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type VerificationNote struct {
	model.Model

	ID         int64      `json:"id"`
	DocumentID int64      `json:"document_id"`
	Note       string     `json:"note"`
	CreatedBy  *int64     `json:"created_by"`
	UpdatedBy  *int64     `json:"updated_by"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type ActivityLog struct {
	model.Model

	ID          int64      `json:"id"`
	Controller  *string    `json:"controller"`
	DocumentID  *int64     `json:"document_id"`
	Description *string    `json:"description"`
	Action      *string    `json:"action"`
	CreatedBy   *int64     `json:"created_by"`
	UpdatedBy   *int64     `json:"updated_by"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

const (
	DocumentRelationTypeMengingat      = "MENGINGAT"
	DocumentRelationTypeMemperhatikan  = "MEMPERHATIKAN"
	DocumentRelationTypeMendelegasikan = "MENDELEGASIKAN"
	DocumentRelationTypeMengevaluasi   = "MENGEVALUASI"
	DocumentRelationTypeMenguji        = "MENGUJI"
	DocumentRelationTypeMelandasi      = "MELANDASI"
)

type DocumentRelationTypeOption struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

var documentRelationTypeOptions = []DocumentRelationTypeOption{
	{
		Value:       DocumentRelationTypeMengingat,
		Label:       "Mengingat",
		Description: "Dokumen A menjadikan Dokumen B sebagai dasar hukum pembentukannya (biasanya merujuk ke peraturan yang hierarkinya lebih tinggi).",
		Color:       "success",
	},
	{
		Value:       DocumentRelationTypeMemperhatikan,
		Label:       "Memperhatikan",
		Description: "Dokumen A memperhatikan Dokumen B (biasanya untuk naskah dinas, surat edaran, atau dokumen persetujuan).",
		Color:       "info",
	},
	{
		Value:       DocumentRelationTypeMendelegasikan,
		Label:       "Mendelegasikan",
		Description: "Dokumen A secara eksplisit memerintahkan pembentukan Dokumen B (seringkali mapping saat aturan turunannya belum ada, sebagai placeholder target prolegnas/propemperda).",
		Color:       "warning",
	},
	{
		Value:       DocumentRelationTypeMengevaluasi,
		Label:       "Mengevaluasi",
		Description: "Dokumen A (Laporan Anev / Kajian) mengevaluasi Dokumen B (Peraturan).",
		Color:       "primary",
	},
	{
		Value:       DocumentRelationTypeMenguji,
		Label:       "Menguji",
		Description: "Dokumen A (Putusan MK/MA) melakukan judicial review terhadap Dokumen B.",
		Color:       "danger",
	},
	{
		Value:       DocumentRelationTypeMelandasi,
		Label:       "Melandasi",
		Description: "Dokumen A (Naskah Akademik) menjadi landasan sosiologis/filosofis pembentukan Dokumen B (RUU/Raperda).",
		Color:       "gray",
	},
}

func DocumentRelationTypeOptions() []DocumentRelationTypeOption {
	return slices.Clone(documentRelationTypeOptions)
}

func IsValidDocumentRelationType(value string) bool {
	for _, opt := range documentRelationTypeOptions {
		if opt.Value == value {
			return true
		}
	}

	return false
}

func DocumentRelationTypeLabel(value string) string {
	for _, opt := range documentRelationTypeOptions {
		if opt.Value == value {
			return opt.Label
		}
	}
	switch value {
	case "document":
		return "Dokumen Terkait"
	case "regulation":
		return "Peraturan Terkait"
	default:
		return value
	}
}

const (
	DocumentChangeTypeMencabut         = "Mencabut"
	DocumentChangeTypeDicabutDengan    = "Dicabut Dengan"
	DocumentChangeTypeMenetapkan       = "Menetapkan"
	DocumentChangeTypeDitetapkanDengan = "Ditetapkan Dengan"
	DocumentChangeTypeMengubah         = "Mengubah"
	DocumentChangeTypeDiubahDengan     = "Diubah Dengan"
	DocumentChangeTypeMencabutSebagian = "Mencabut Sebagian"
	DocumentChangeTypeDicabutSebagian  = "Dicabut Sebagian"
)

type DocumentChangeTypeOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Color string `json:"color"`
}

var documentChangeTypeOptions = []DocumentChangeTypeOption{
	{Value: DocumentChangeTypeMencabut, Label: DocumentChangeTypeMencabut, Color: "danger"},
	{Value: DocumentChangeTypeDicabutDengan, Label: DocumentChangeTypeDicabutDengan, Color: "warning"},
	{Value: DocumentChangeTypeMenetapkan, Label: DocumentChangeTypeMenetapkan, Color: "success"},
	{Value: DocumentChangeTypeDitetapkanDengan, Label: DocumentChangeTypeDitetapkanDengan, Color: "info"},
	{Value: DocumentChangeTypeMengubah, Label: DocumentChangeTypeMengubah, Color: "primary"},
	{Value: DocumentChangeTypeDiubahDengan, Label: DocumentChangeTypeDiubahDengan, Color: "gray"},
	{Value: DocumentChangeTypeMencabutSebagian, Label: DocumentChangeTypeMencabutSebagian, Color: "secondary"},
	{Value: DocumentChangeTypeDicabutSebagian, Label: DocumentChangeTypeDicabutSebagian, Color: "dark"},
}

var documentChangeTypeAliases = map[string]string{
	"mencabut":          DocumentChangeTypeMencabut,
	"dicabut":           DocumentChangeTypeDicabutDengan,
	"dicabut dengan":    DocumentChangeTypeDicabutDengan,
	"menetapkan":        DocumentChangeTypeMenetapkan,
	"ditetapkan":        DocumentChangeTypeDitetapkanDengan,
	"ditetapkan dengan": DocumentChangeTypeDitetapkanDengan,
	"mengubah":          DocumentChangeTypeMengubah,
	"diubah":            DocumentChangeTypeDiubahDengan,
	"diubah dengan":     DocumentChangeTypeDiubahDengan,
	"mencabut sebagian": DocumentChangeTypeMencabutSebagian,
	"dicabut sebagian":  DocumentChangeTypeDicabutSebagian,
}

var documentChangeTypeInverses = map[string]string{
	DocumentChangeTypeMencabut:         DocumentChangeTypeDicabutDengan,
	DocumentChangeTypeDicabutDengan:    DocumentChangeTypeMencabut,
	DocumentChangeTypeMenetapkan:       DocumentChangeTypeDitetapkanDengan,
	DocumentChangeTypeDitetapkanDengan: DocumentChangeTypeMenetapkan,
	DocumentChangeTypeMengubah:         DocumentChangeTypeDiubahDengan,
	DocumentChangeTypeDiubahDengan:     DocumentChangeTypeMengubah,
	DocumentChangeTypeMencabutSebagian: DocumentChangeTypeDicabutSebagian,
	DocumentChangeTypeDicabutSebagian:  DocumentChangeTypeMencabutSebagian,
}

func DocumentChangeTypeOptions() []DocumentChangeTypeOption {
	return slices.Clone(documentChangeTypeOptions)
}

func NormalizeDocumentChangeType(value string) (canonical string, ok bool) {
	canonical, ok = documentChangeTypeAliases[strings.ToLower(strings.TrimSpace(value))]

	return canonical, ok
}

func InverseDocumentChangeType(value string) (inverse string, ok bool) {
	canonical, ok := NormalizeDocumentChangeType(value)
	if !ok {
		return "", false
	}
	inverse, ok = documentChangeTypeInverses[canonical]

	return inverse, ok
}
