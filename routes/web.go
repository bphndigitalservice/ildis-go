package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	admincms "app/handlers/admin/cms"
	admindash "app/handlers/admin/dashboard"
	admindocs "app/handlers/admin/documents"
	admindtypes "app/handlers/admin/documenttypes"
	adminleg "app/handlers/admin/legislation"
	adminref "app/handlers/admin/reference"
	adminreports "app/handlers/admin/reports"
	adminusers "app/handlers/admin/users"
	appauth "app/handlers/auth"
	"app/handlers/files"
	pubcommunity "app/handlers/public/community"
	pubdocs "app/handlers/public/documents"
	pubhome "app/handlers/public/home"
	publeg "app/handlers/public/legislation"
	pubnews "app/handlers/public/news"
	pubnewscovers "app/handlers/public/newscovers"
	pubpages "app/handlers/public/pages"
	appsetup "app/handlers/setup"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public site
	route.Get("/", pubhome.Show).Name("home")
	route.Get("/common/dokumen/{filename}", files.ShowDokumen).Name("files.dokumen")
	route.Get("/feed/document.json", files.ShowFeed).Name("files.feed")
	route.Get("/sitemap.xml", pubpages.Sitemap).Name("sitemap")

	route.Redirect("/tipe-dokumen", "/admin/document-types")
	route.Redirect("/tipe-dokumen/index", "/admin/document-types")
	route.Get("/tipe-dokumen/create", admindtypes.LegacyCreate)
	route.Get("/tipe-dokumen/view", admindtypes.LegacyShow)
	route.Get("/tipe-dokumen/update", admindtypes.LegacyEdit)

	// Legal document catalog & slug detail routes
	route.Get("/dokumen", pubdocs.Index).Name("documents.index")
	route.Get("/dokumen/{slug}", pubdocs.Show).Name("documents.show")
	route.Get("/peraturan", pubdocs.IndexByType(models.DocumentTypeRegulation, "Peraturan Perundang-undangan"))
	route.Get("/peraturan/{slug}", pubdocs.ShowByType(models.DocumentTypeRegulation))
	route.Get("/monografi", pubdocs.IndexByType(models.DocumentTypeMonograph, "Monografi Hukum"))
	route.Get("/monografi/{slug}", pubdocs.ShowByType(models.DocumentTypeMonograph))
	route.Get("/artikel", pubdocs.IndexByType(models.DocumentTypeArticle, "Artikel Hukum"))
	route.Get("/artikel/{slug}", pubdocs.ShowByType(models.DocumentTypeArticle))
	route.Get("/putusan", pubdocs.IndexByType(models.DocumentTypeCourtDecision, "Putusan Pengadilan"))
	route.Get("/putusan/{slug}", pubdocs.ShowByType(models.DocumentTypeCourtDecision))

	// Legislation formation (Pembentukan PUU)
	route.Get("/pembentukan-puu", publeg.Index).Name("legislation.index")
	route.Get("/pembentukan-puu/{slug}", publeg.Show).Name("legislation.show")

	// News
	route.Get("/berita", pubnews.Index).Name("news.index")
	route.Get("/berita/{slug}", pubnews.Show).Name("news.show")
	route.Get("/berita/{slug}/sampul", pubnewscovers.Show).Name("news.cover")

	// Profile, Statistics, Community
	route.Get("/tentang-kami", pubpages.Profile).Name("profile")
	route.Redirect("/profil", "/tentang-kami")
	route.Get("/statistik", pubpages.Statistics).Name("statistics")
	route.Get("/masukan-masyarakat", pubcommunity.FeedbackCreate).Name("feedback.create")
	route.Post("/masukan-masyarakat", pubcommunity.FeedbackStore).Name("feedback.store")
	route.Get("/survey-kepuasan", pubcommunity.SurveyCreate).Name("survey.create")
	route.Post("/survey-kepuasan", pubcommunity.SurveyStore).Name("survey.store")

	// First-run setup wizard (locked once users exist)
	route.Get("/setup", appsetup.Create).Name("setup.create")
	route.Post("/setup", appsetup.Store).Name("setup.store")
	route.Post("/setup/test-mysql", appsetup.TestMySQL).Name("setup.test_mysql")

	// Authentication
	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(guest *routing.Router) {
		guest.Get("/login", appauth.Create).Name("login")
		guest.Post("/login", appauth.Store)
	})
	route.Post("/logout", appauth.Destroy).Name("logout").Middleware(laravelauth.Authenticate{})

	// Admin CMS (RBAC-protected)
	route.Prefix("/admin").Middleware(laravelauth.Authenticate{}).Group(func(admin *routing.Router) {
		admin.Get("", admindash.Index).Name("dashboard")

		admin.Prefix("/documents").Middleware(appauth.RequirePermission("documents.manage")).Group(func(docs *routing.Router) {
			docs.Get("", admindocs.Index).Name("admin.documents.index")
			docs.Get("/create", admindocs.Create).Name("admin.documents.create")
			docs.Post("", admindocs.Store).Name("admin.documents.store")
			docs.Get("/{id}/edit", admindocs.Edit).Name("admin.documents.edit")
			docs.Put("/{id}", admindocs.Update).Name("admin.documents.update")
			docs.Delete("/{id}", admindocs.Destroy).Name("admin.documents.destroy")
			docs.Post("/{id}/attachments", admindocs.StoreAttachment).Name("admin.documents.attachments.store")
			docs.Delete("/{id}/attachments/{attachmentId}", admindocs.DestroyAttachment).Name("admin.documents.attachments.destroy")
		})

		admin.Prefix("/legislation").Middleware(appauth.RequirePermission("legislation.manage")).Group(func(leg *routing.Router) {
			leg.Get("", adminleg.Index).Name("admin.legislation.index")
			leg.Get("/create", adminleg.CreateDocument).Name("admin.legislation.documents.create")
			leg.Post("/documents", adminleg.StoreDocument).Name("admin.legislation.documents.store")
			leg.Get("/documents/{id}/edit", adminleg.EditDocument).Name("admin.legislation.documents.edit")
			leg.Put("/documents/{id}", adminleg.UpdateDocument).Name("admin.legislation.documents.update")
			leg.Post("/documents/{id}/toggle-publish", adminleg.TogglePublish).Name("admin.legislation.documents.toggle")
			leg.Delete("/documents/{id}", adminleg.DestroyDocument).Name("admin.legislation.documents.destroy")
			leg.Post("/documents/{id}/attachments", adminleg.StoreDocumentAttachment).Name("admin.legislation.documents.attachments.store")
			leg.Delete("/documents/{id}/attachments/{attachmentId}", adminleg.DestroyDocumentAttachment).Name("admin.legislation.documents.attachments.destroy")
			leg.Post("", adminleg.Store).Name("admin.legislation.store")
			leg.Delete("/{id}", adminleg.Destroy).Name("admin.legislation.destroy")
		})

		admin.Prefix("/document-types").Middleware(appauth.RequirePermission("documents.manage")).Group(func(types *routing.Router) {
			types.Get("", admindtypes.Index).Name("admin.document_types.index")
			types.Get("/create", admindtypes.Create).Name("admin.document_types.create")
			types.Post("", admindtypes.Store).Name("admin.document_types.store")
			types.Get("/{id}", admindtypes.Show).Name("admin.document_types.show")
			types.Get("/{id}/edit", admindtypes.Edit).Name("admin.document_types.edit")
			types.Put("/{id}", admindtypes.Update).Name("admin.document_types.update")
			types.Delete("/{id}", admindtypes.Destroy).Name("admin.document_types.destroy")
		})

		admin.Prefix("/reference").Middleware(appauth.RequirePermission("reference.manage")).Group(func(ref *routing.Router) {
			ref.Get("", adminref.Index).Name("admin.reference.index")
			ref.Get("/languages", adminref.Languages).Name("admin.reference.languages.index")
			ref.Get("/publishers", adminref.Publishers).Name("admin.reference.publishers.index")
			ref.Get("/initiators", adminref.Initiators).Name("admin.reference.initiators.index")
			ref.Get("/legal-fields", adminref.LegalFields).Name("admin.reference.legal_fields.index")
			ref.Post("/legal-fields", adminref.StoreLegalField).Name("admin.reference.legal_fields.store")
			ref.Delete("/legal-fields/{id}", adminref.DestroyLegalField).Name("admin.reference.legal_fields.destroy")
		})

		admin.Prefix("/cms").Middleware(appauth.RequirePermission("cms.manage")).Group(func(c *routing.Router) {
			c.Get("", admincms.Index).Name("admin.cms.index")
			c.Get("/news", admincms.NewsIndex).Name("admin.cms.news.index")
			c.Post("/news", admincms.StoreNews).Name("admin.cms.news.store")
			c.Get("/settings", admincms.SettingsIndex).Name("admin.cms.settings.index")
			c.Post("/settings", admincms.UpdateSetting).Name("admin.cms.settings.update")
			c.Get("/feedback", admincms.FeedbackIndex).Name("admin.cms.feedback.index")
			c.Post("/feedback/{id}/approve", admincms.ApproveFeedback).Name("admin.cms.feedback.approve")
		})

		admin.Prefix("/users").Middleware(appauth.RequirePermission("users.manage")).Group(func(u *routing.Router) {
			u.Get("", adminusers.Index).Name("admin.users.index")
			u.Post("", adminusers.Store).Name("admin.users.store")
			u.Post("/{id}/toggle-status", adminusers.ToggleStatus).Name("admin.users.toggle")
		})

		admin.Prefix("/reports").Middleware(appauth.RequirePermission("reports.view")).Group(func(rep *routing.Router) {
			rep.Get("", adminreports.Index).Name("admin.reports.index")
			rep.Post("/feed", adminreports.GenerateFeed).Name("admin.reports.feed")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
