package bootstrap

import (
	"net/url"
	"path"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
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

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Users: []laravel.UserProvider{
			laravel.Users[models.User](models.Users{}),
		},
		Views: resources.Views,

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
	site, err := sharedSite(r)
	if err != nil {
		return nil, err
	}

	visitor, err := sharedVisitor(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth": map[string]any{
			"user": models.CurrentUser(r),
		},
		"site":    site,
		"visitor": visitor,
	}, nil
}

type sharedSiteProps struct {
	Instansi string `json:"instansi"`
	Alamat   string `json:"alamat"`
	Telepon  string `json:"telepon"`
	Email    string `json:"email"`
	Logo     string `json:"logo"`
}

func sharedSite(r *web.Request) (sharedSiteProps, error) {
	settings, err := model.Query[models.SiteSetting]().
		WhereIn("key", []string{
			"instansi",
			"kontak-alamat-footer",
			"kontak-nomor-footer",
			"kontak-email-footer",
			"logo-header",
		}).
		Get(r)
	if err != nil {
		return sharedSiteProps{}, err
	}

	values := make(map[string]string, len(settings))
	for _, setting := range settings {
		if setting.Value != nil {
			values[setting.Key] = *setting.Value
		}
	}

	return sharedSiteProps{
		Instansi: values["instansi"],
		Alamat:   values["kontak-alamat-footer"],
		Telepon:  values["kontak-nomor-footer"],
		Email:    values["kontak-email-footer"],
		Logo:     dokumenURL(values["logo-header"]),
	}, nil
}

func dokumenURL(filename string) string {
	name := path.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == "/" {
		return ""
	}

	return "/common/dokumen/" + url.PathEscape(name)
}

type sharedVisitorProps struct {
	Today int64 `json:"today"`
	Week  int64 `json:"week"`
	Month int64 `json:"month"`
	Year  int64 `json:"year"`
}

func sharedVisitor(r *web.Request) (sharedVisitorProps, error) {
	now := date.Now(r).UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	yearStart := time.Date(day.Year(), 1, 1, 0, 0, 0, 0, time.UTC)

	today, err := siteUniqueVisits(r, models.VisitorStatDaily, day)
	if err != nil {
		return sharedVisitorProps{}, err
	}
	week, err := siteUniqueVisits(r, models.VisitorStatWeekly, weekStart)
	if err != nil {
		return sharedVisitorProps{}, err
	}
	month, err := siteUniqueVisits(r, models.VisitorStatMonthly, monthStart)
	if err != nil {
		return sharedVisitorProps{}, err
	}
	year, err := siteUniqueVisits(r, models.VisitorStatYearly, yearStart)
	if err != nil {
		return sharedVisitorProps{}, err
	}

	return sharedVisitorProps{
		Today: today,
		Week:  week,
		Month: month,
		Year:  year,
	}, nil
}

func siteUniqueVisits(r *web.Request, statType string, statDate time.Time) (int64, error) {
	stat, err := model.Query[models.VisitorStat]().
		WhereEq("stat_type", statType).
		WhereEq("stat_date", statDate).
		WhereNull("document_id").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}

	return int64(stat.UniqueVisits), nil
}
