package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
	"app/handlers/files"
	pubcommunity "app/handlers/public/community"
	pubdocs "app/handlers/public/documents"
	pubhome "app/handlers/public/home"
	publeg "app/handlers/public/legislation"
	pubnews "app/handlers/public/news"
	pubpages "app/handlers/public/pages"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public site
	route.Get("/", pubhome.Show).Name("home")
	route.Get("/common/dokumen/{filename}", files.ShowDokumen).Name("files.dokumen")
	route.Get("/feed/document.json", files.ShowFeed).Name("files.feed")
	route.Get("/sitemap.xml", pubpages.Sitemap).Name("sitemap")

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

	// Profile, Statistics, Community
	route.Get("/profil", pubpages.Profile).Name("profile")
	route.Get("/statistik", pubpages.Statistics).Name("statistics")
	route.Get("/buku-tamu", pubcommunity.GuestbookCreate).Name("guestbook.create")
	route.Post("/buku-tamu", pubcommunity.GuestbookStore).Name("guestbook.store")
	route.Get("/masukan-masyarakat", pubcommunity.FeedbackCreate).Name("feedback.create")
	route.Post("/masukan-masyarakat", pubcommunity.FeedbackStore).Name("feedback.store")
	route.Get("/survey-kepuasan", pubcommunity.SurveyCreate).Name("survey.create")
	route.Post("/survey-kepuasan", pubcommunity.SurveyStore).Name("survey.store")

	// Authentication
	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(guest *routing.Router) {
		guest.Get("/login", appauth.Create).Name("login")
		guest.Post("/login", appauth.Store)
	})
	route.Post("/logout", appauth.Destroy).Name("logout").Middleware(laravelauth.Authenticate{})

	// Admin CMS (expanded in Task 10)
	route.Prefix("/admin").Middleware(laravelauth.Authenticate{}).Group(func(admin *routing.Router) {
		admin.Get("", func(r *web.Request) *web.Response {
			return web.JSON(map[string]any{"status": "ok"})
		}).Name("dashboard")

		admin.Get("/documents", func(r *web.Request) *web.Response {
			return web.JSON(map[string]any{"documents": []any{}})
		}).Middleware(appauth.RequirePermission("documents.manage"))
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
