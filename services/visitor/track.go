package visitor

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

const (
	visitorCookieName = "ildis_visitor"
	visitorCookieTTL  = 365 * 24 * time.Hour
)

// Track records public page visits into visitor_logs and updates visitor_stats
// rollups before Inertia shares the footer summary with the response.
type Track struct{}

func (Track) Handle(r *web.Request, next web.Next) *web.Response {
	if !shouldTrack(r) {
		return next(r)
	}

	cookieID := strings.TrimSpace(r.CookieValue(visitorCookieName))
	newCookie := false
	if cookieID == "" || len(cookieID) > 64 {
		cookieID = generateCookieID()
		newCookie = true
	}

	fingerprint := computeFingerprint(r.IP(), r.Header.Get("User-Agent"))
	if err := RecordVisit(r.Context(), date.Now(r), fingerprint, cookieID, r.URL.Path); err != nil {
		slog.WarnContext(r, "visitor: record visit failed", "error", err, "path", r.URL.Path)
	}

	res := next(r)
	if newCookie && cookieID != "" {
		c := cookie.New(visitorCookieName, cookieID, visitorCookieTTL)
		c.HttpOnly = true
		c.SameSite = http.SameSiteLaxMode
		res = res.WithCookie(c)
	}
	return res
}

func RecordVisit(ctx context.Context, now time.Time, fingerprint, cookieID, pageURL string) error {
	nowUTC := now.UTC()
	day, weekStart, monthStart, yearStart := periodDates(nowUTC)
	allTimeDate := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)

	if len(pageURL) > 500 {
		pageURL = pageURL[:500]
	}
	if pageURL == "" {
		pageURL = "/"
	}

	return db.Transaction(ctx, func(txCtx context.Context) error {
		type lastVisitRow struct {
			LastVisitDate *time.Time `db:"last_visit_date"`
		}
		lastRow, err := db.SelectOne[lastVisitRow](txCtx, `
			SELECT MAX(visit_date) AS last_visit_date
			FROM visitor_logs
			WHERE visitor_fingerprint = ?
		`, fingerprint)
		if err != nil {
			return err
		}

		var lastDate *time.Time
		if lastRow.LastVisitDate != nil {
			d := lastRow.LastVisitDate.UTC().Truncate(24 * time.Hour)
			lastDate = &d
		}

		isUniqueToday := lastDate == nil || lastDate.Before(day)

		if err := db.Table("visitor_logs").Insert(txCtx, db.Values{
			"visitor_fingerprint": fingerprint,
			"visitor_cookie_id":   cookieID,
			"document_id":         nil,
			"page_url":            pageURL,
			"visit_date":          day,
			"visit_time":          nowUTC,
			"is_unique":           isUniqueToday,
		}); err != nil {
			return err
		}

		periods := []struct {
			statType string
			statDate time.Time
			isUnique bool
		}{
			{models.VisitorStatDaily, day, isUniqueToday},
			{models.VisitorStatWeekly, weekStart, lastDate == nil || lastDate.Before(weekStart)},
			{models.VisitorStatMonthly, monthStart, lastDate == nil || lastDate.Before(monthStart)},
			{models.VisitorStatYearly, yearStart, lastDate == nil || lastDate.Before(yearStart)},
			{models.VisitorStatAllTime, allTimeDate, lastDate == nil},
		}

		for _, p := range periods {
			uniqueInc := 0
			if p.isUnique {
				uniqueInc = 1
			}
			if _, err := db.Exec(txCtx, `
				INSERT INTO visitor_stats (stat_type, stat_date, document_id, total_visits, unique_visits, updated_at)
				VALUES (?, ?, NULL, 1, ?, NOW())
				ON CONFLICT (stat_type, stat_date, document_id)
				DO UPDATE SET
					total_visits = visitor_stats.total_visits + 1,
					unique_visits = visitor_stats.unique_visits + EXCLUDED.unique_visits,
					updated_at = NOW()
			`, p.statType, p.statDate, uniqueInc); err != nil {
				return err
			}
		}

		return nil
	})
}

func shouldTrack(r *web.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	if r.IsPrefetch() || r.Header.Get("X-Inertia-Partial-Data") != "" {
		return false
	}

	path := r.URL.Path
	switch path {
	case "/login", "/logout", "/up", "/favicon.ico", "/robots.txt", "/sitemap.xml", "/setup":
		return false
	}

	for _, prefix := range []string{
		"/admin",
		"/setup/",
		"/common/",
		"/feed/",
		"/build/",
		"/images/",
		"/assets/",
		"/storage/",
		"/tipe-dokumen",
	} {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}

	if strings.HasPrefix(path, "/berita/") && strings.HasSuffix(path, "/sampul") {
		return false
	}

	return true
}

func computeFingerprint(ip, userAgent string) string {
	sum := sha256.Sum256([]byte(ip + "|" + userAgent))
	return hex.EncodeToString(sum[:])
}

func generateCookieID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}
