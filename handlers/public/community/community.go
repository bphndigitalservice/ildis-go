package community

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type GuestbookForm struct {
	GuestName   string  `json:"guest_name"`
	Institution *string `json:"institution"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Purpose     *string `json:"purpose"`
}

func (f *GuestbookForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GuestName, rule.Required, rule.Max(255)),
	)
}

func GuestbookCreate(r *web.Request) *web.Response {
	return inertia.Render("public/Guestbook", inertia.Props{})
}

func GuestbookStore(r *web.Request) *web.Response {
	form, err := r.Validate[GuestbookForm]()
	if err != nil {
		return web.Fail(err)
	}

	today := date.Now(r).UTC()
	entry := models.GuestbookEntry{
		GuestName:   form.GuestName,
		Institution: form.Institution,
		VisitDate:   &today,
		Phone:       form.Phone,
		Email:       form.Email,
		Purpose:     form.Purpose,
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/buku-tamu").With("status", "Terima kasih telah mengisi buku tamu.")
}

type FeedbackForm struct {
	DraftRegulationID *int64  `json:"draft_regulation_id"`
	DocumentID        *int64  `json:"document_id"`
	SenderName        string  `json:"sender_name"`
	SenderEmail       *string `json:"sender_email"`
	SenderPhone       *string `json:"sender_phone"`
	Institution       *string `json:"institution"`
	Comment           string  `json:"comment"`
}

func (f *FeedbackForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SenderName, rule.Required, rule.Max(255)),
		rule.Field(&f.Comment, rule.Required),
	)
}

func FeedbackCreate(r *web.Request) *web.Response {
	return inertia.Render("public/Feedback", inertia.Props{})
}

func FeedbackStore(r *web.Request) *web.Response {
	form, err := r.Validate[FeedbackForm]()
	if err != nil {
		return web.Fail(err)
	}

	fb := models.PublicFeedback{
		DraftRegulationID: form.DraftRegulationID,
		DocumentID:        form.DocumentID,
		SenderName:        form.SenderName,
		SenderEmail:       form.SenderEmail,
		SenderPhone:       form.SenderPhone,
		Institution:       form.Institution,
		Comment:           form.Comment,
		Status:            "pending",
	}
	if err := model.Create(r, &fb); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/masukan-masyarakat").With("status", "Masukan Anda telah dikirim.")
}

type SurveyForm struct {
	SatisfactionOptionID int64   `json:"satisfaction_option_id"`
	Comment              *string `json:"comment"`
}

func (f *SurveyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SatisfactionOptionID, rule.Required, rule.Min(1)),
	)
}

func SurveyCreate(r *web.Request) *web.Response {
	options, err := model.Query[models.SatisfactionOption]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/Survey", inertia.Props{
		"options": options,
	})
}

func SurveyStore(r *web.Request) *web.Response {
	form, err := r.Validate[SurveyForm]()
	if err != nil {
		return web.Fail(err)
	}

	optID := form.SatisfactionOptionID
	ip := r.IP()
	survey := models.SatisfactionSurvey{
		SatisfactionOptionID: &optID,
		IPAddress:            &ip,
		Comment:              form.Comment,
	}
	if err := model.Create(r, &survey); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/survey-kepuasan").With("status", "Terima kasih atas partisipasi survei Anda.")
}
