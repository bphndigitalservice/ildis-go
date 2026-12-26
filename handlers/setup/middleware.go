package setup

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
	appsetup "app/services/setup"
)

type RequireSetup struct{}

func (RequireSetup) Handle(r *web.Request, next web.Next) *web.Response {
	if cfg := config.From(r); cfg != nil && cfg.App.Env == "testing" {
		svc := services.From(r.Context())
		if svc == nil || !svc.SetupWizardEnabled {
			return next(r)
		}
	}

	if isBypassPath(r.URL.Path) {
		return next(r)
	}

	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if !initialized {
		return web.Redirect("/setup")
	}

	return next(r)
}

func isBypassPath(path string) bool {
	if path == "/setup" || path == "/setup/test-mysql" || path == "/up" || path == "/favicon.ico" {
		return true
	}
	for _, prefix := range []string{"/build/", "/images/", "/assets/", "/storage/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
