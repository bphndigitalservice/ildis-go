package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	appauth "app/handlers/auth"
	"app/handlers/files"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/common/dokumen/{filename}", files.ShowDokumen).Name("files.dokumen")
	route.Get("/feed/document.json", files.ShowFeed).Name("files.feed")

	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(guest *routing.Router) {
		guest.Get("/login", appauth.Create).Name("login")
		guest.Post("/login", appauth.Store)
	})

	route.Post("/logout", appauth.Destroy).Name("logout").Middleware(laravelauth.Authenticate{})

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
