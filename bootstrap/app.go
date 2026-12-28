package bootstrap

import (
	"context"
	"strings"

	"github.com/spatie/laravel-medialibrary-go"
	"github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	appsetup "app/handlers/setup"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/legislation"
	"app/services/newscover"
	"app/services/site"
	"app/services/visitor"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{Username: "username"})

			m.Web.Append(appsetup.RequireSetup{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Users: []laravel.UserProvider{
			laravel.Users[models.User](models.Users{}),
		},
		Views: resources.Views,
		Packages: []laravel.Package{
			permission.New(func(c *permission.Config) {
				c.Before = models.AllowSuperAdmin
			}),
			medialibrary.New(func(cfg *medialibrary.Config) {
				cfg.Disk = "local"
				cfg.MaxFileSize = newscover.MaxFileSize
				cfg.QueueConversions = false
				cfg.Profiles["news"] = medialibrary.StaticProfile{
					MediaCollections: []medialibrary.Collection{{
						Name:             newscover.Collection,
						Disk:             "local",
						OnlyKeepLatest:   1,
						AcceptsMIMETypes: newscover.AllowedMIMETypes,
					}},
					MediaConversions: []medialibrary.Conversion{{
						Name:        newscover.Thumb,
						Width:       800,
						Height:      450,
						Fit:         "crop",
						Collections: []string{newscover.Collection},
					}},
				}
			}),
		},
		Morphs: []any{models.News{}},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	siteProps, err := site.LoadProps(r)
	if err != nil {
		return nil, err
	}

	props := inertia.Props{
		"name":    config.From(r).App.Name,
		"version": CurrentVersion(),
		"status":  r.Session().Get("status"),
		"auth": map[string]any{
			"user": models.CurrentUser(r),
		},
		"site": siteProps,
	}

	isSetup := strings.HasPrefix(r.URL.Path, "/setup")
	isAdminOrAuth := strings.HasPrefix(r.URL.Path, "/admin") || r.URL.Path == "/login" || isSetup
	if !isAdminOrAuth {
		props["visitor"] = inertia.Func(func(ctx context.Context) (any, error) {
			return visitor.LoadSiteSummary(ctx, date.Now(r))
		})
	}

	if r.URL.Path != "/login" && !isSetup {
		props["legislationTypes"] = inertia.Func(func(ctx context.Context) (any, error) {
			return legislation.LoadNavTypes(ctx)
		})
	}

	return props, nil
}
