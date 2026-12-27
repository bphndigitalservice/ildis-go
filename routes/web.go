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
	adminlegdocs "app/handlers/admin/legislation/documents"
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
	"app/services/visitor"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Untracked public endpoints (files, feeds, sitemap, covers, redirects, POST actions)
	route.Get("/common/dokumen/{filename}", files.ShowDokumen).Name("files.dokumen")
	route.Get("/feed/document.json", files.ShowFeed).Name("files.feed")
	route.Get("/sitemap.xml", pubpages.Sitemap).Name("sitemap")
	route.Get("/berita/{slug}/cover", pubnewscovers.Show).Name("news.cover")
	route.Get("/berita/{slug}/cover/thumb", pubnewscovers.ShowThumb).Name("news.cover.thumb")
	route.Get("/berita/{slug}/sampul", pubnewscovers.RedirectSampul)
	route.Redirect("/profil", "/tentang-kami")
	route.Post("/masukan-masyarakat", pubcommunity.FeedbackStore).Name("feedback.store")
	route.Post("/survey-kepuasan", pubcommunity.SurveyStore).Name("survey.store")

	route.Redirect("/tipe-dokumen", "/admin/document-types")
	route.Redirect("/tipe-dokumen/index", "/admin/document-types")
	route.Get("/tipe-dokumen/create", admindtypes.LegacyCreate)
	route.Get("/tipe-dokumen/view", admindtypes.LegacyShow)
	route.Get("/tipe-dokumen/update", admindtypes.LegacyEdit)

	// Tracked public pages
	route.Middleware(visitor.Track{}).Group(func(pub *routing.Router) {
		pub.Get("/", pubhome.Show).Name("home")

		// Legal document catalog & slug detail routes
		pub.Get("/dokumen", pubdocs.Index).Name("documents.index")
		pub.Get("/dokumen/{slug}", pubdocs.Show).Name("documents.show")
		pub.Get("/peraturan", pubdocs.IndexByType(models.DocumentTypeRegulation, "Peraturan Perundang-undangan"))
		pub.Get("/peraturan/{slug}", pubdocs.ShowByType(models.DocumentTypeRegulation))
		pub.Get("/monografi", pubdocs.IndexByType(models.DocumentTypeMonograph, "Monografi Hukum"))
		pub.Get("/monografi/{slug}", pubdocs.ShowByType(models.DocumentTypeMonograph))
		pub.Get("/artikel", pubdocs.IndexByType(models.DocumentTypeArticle, "Artikel Hukum"))
		pub.Get("/artikel/{slug}", pubdocs.ShowByType(models.DocumentTypeArticle))
		pub.Get("/putusan", pubdocs.IndexByType(models.DocumentTypeCourtDecision, "Putusan Pengadilan"))
		pub.Get("/putusan/{slug}", pubdocs.ShowByType(models.DocumentTypeCourtDecision))

		// Legislation formation (Pembentukan PUU)
		pub.Get("/pembentukan-puu", publeg.Index).Name("legislation.index")
		pub.Get("/pembentukan-puu/{slug}", publeg.Show).Name("legislation.show")

		// News
		pub.Get("/berita", pubnews.Index).Name("news.index")
		pub.Get("/berita/{slug}", pubnews.Show).Name("news.show")

		// Profile, Statistics, Community
		pub.Get("/tentang-kami", pubpages.Profile).Name("profile")
		pub.Get("/statistik", pubpages.Statistics).Name("statistics")
		pub.Get("/masukan-masyarakat", pubcommunity.FeedbackCreate).Name("feedback.create")
		pub.Get("/survey-kepuasan", pubcommunity.SurveyCreate).Name("survey.create")
	})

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
			docs.Get("/{id}/relation-targets", admindocs.SearchRelationTargets).Name("admin.documents.relation_targets")
			docs.Post("/{id}/relations", admindocs.StoreRelation).Name("admin.documents.relations.store")
			docs.Put("/{id}/relations/{relationId}", admindocs.UpdateRelation).Name("admin.documents.relations.update")
			docs.Delete("/{id}/relations/{relationId}", admindocs.DestroyRelation).Name("admin.documents.relations.destroy")
			docs.Post("/{id}/relations/bulk-delete", admindocs.BulkDestroyRelations).Name("admin.documents.relations.bulk_destroy")
			docs.Post("/{id}/statuses", admindocs.StoreStatus).Name("admin.documents.statuses.store")
			docs.Put("/{id}/statuses/{statusId}", admindocs.UpdateStatus).Name("admin.documents.statuses.update")
			docs.Delete("/{id}/statuses/{statusId}", admindocs.DestroyStatus).Name("admin.documents.statuses.destroy")
			docs.Post("/{id}/statuses/bulk-delete", admindocs.BulkDestroyStatuses).Name("admin.documents.statuses.bulk_destroy")
		})

		admin.Prefix("/legislation").Middleware(appauth.RequirePermission("legislation.manage")).Group(func(leg *routing.Router) {
			leg.Get("", adminleg.Index).Name("admin.legislation.index")
			leg.Get("/create", adminlegdocs.Create).Name("admin.legislation.documents.create")
			leg.Post("/documents", adminlegdocs.Store).Name("admin.legislation.documents.store")
			leg.Get("/documents/{id}/edit", adminlegdocs.Edit).Name("admin.legislation.documents.edit")
			leg.Put("/documents/{id}", adminlegdocs.Update).Name("admin.legislation.documents.update")
			leg.Post("/documents/{id}/toggle-publish", adminlegdocs.TogglePublish).Name("admin.legislation.documents.toggle")
			leg.Delete("/documents/{id}", adminlegdocs.Destroy).Name("admin.legislation.documents.destroy")
			leg.Post("/documents/{id}/attachments", adminlegdocs.StoreAttachment).Name("admin.legislation.documents.attachments.store")
			leg.Delete("/documents/{id}/attachments/{attachmentId}", adminlegdocs.DestroyAttachment).Name("admin.legislation.documents.attachments.destroy")
			leg.Get("/documents/{id}/relation-targets", adminlegdocs.SearchRelationTargets).Name("admin.legislation.documents.relation_targets")
			leg.Post("/documents/{id}/relations", adminlegdocs.StoreRelation).Name("admin.legislation.documents.relations.store")
			leg.Put("/documents/{id}/relations/{relationId}", adminlegdocs.UpdateRelation).Name("admin.legislation.documents.relations.update")
			leg.Delete("/documents/{id}/relations/{relationId}", adminlegdocs.DestroyRelation).Name("admin.legislation.documents.relations.destroy")
			leg.Post("/documents/{id}/relations/bulk-delete", adminlegdocs.BulkDestroyRelations).Name("admin.legislation.documents.relations.bulk_destroy")
			leg.Post("/documents/{id}/statuses", adminlegdocs.StoreStatus).Name("admin.legislation.documents.statuses.store")
			leg.Put("/documents/{id}/statuses/{statusId}", adminlegdocs.UpdateStatus).Name("admin.legislation.documents.statuses.update")
			leg.Delete("/documents/{id}/statuses/{statusId}", adminlegdocs.DestroyStatus).Name("admin.legislation.documents.statuses.destroy")
			leg.Post("/documents/{id}/statuses/bulk-delete", adminlegdocs.BulkDestroyStatuses).Name("admin.legislation.documents.statuses.bulk_destroy")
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
			c.Get("/news/create", admincms.NewsCreate).Name("admin.cms.news.create")
			c.Post("/news", admincms.StoreNews).Name("admin.cms.news.store")
			c.Get("/news/{id}", admincms.NewsShow).Name("admin.cms.news.show")
			c.Get("/news/{id}/edit", admincms.NewsEdit).Name("admin.cms.news.edit")
			c.Get("/news/{id}/cover", admincms.NewsCover).Name("admin.cms.news.cover")
			c.Get("/news/{id}/cover/thumb", admincms.NewsCoverThumb).Name("admin.cms.news.cover.thumb")
			c.Put("/news/{id}", admincms.UpdateNews).Name("admin.cms.news.update")
			c.Delete("/news/{id}", admincms.DestroyNews).Name("admin.cms.news.destroy")
			c.Get("/settings", admincms.SettingsIndex).Name("admin.cms.settings.index")
			c.Get("/settings/{section}", admincms.SettingsShow).Name("admin.cms.settings.show")
			c.Post("/settings/{section}", admincms.UpdateSetting).Name("admin.cms.settings.update")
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
