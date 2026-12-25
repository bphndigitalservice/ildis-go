package visitor

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

	"app/models"
)

func Aggregate(ctx context.Context, targetDate time.Time) error {
	day := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC)

	// ISO week start (Monday)
	offset := (int(day.Weekday()) + 6) % 7
	weekStart := day.AddDate(0, 0, -offset)
	weekEnd := weekStart.AddDate(0, 0, 6)

	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, -1)

	yearStart := time.Date(day.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	yearEnd := time.Date(day.Year(), 12, 31, 0, 0, 0, 0, time.UTC)

	allTimeDate := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)

	return db.Transaction(ctx, func(txCtx context.Context) error {
		periods := []struct {
			statType string
			statDate time.Time
			from     *time.Time
			to       *time.Time
		}{
			{models.VisitorStatDaily, day, &day, &day},
			{models.VisitorStatWeekly, weekStart, &weekStart, &weekEnd},
			{models.VisitorStatMonthly, monthStart, &monthStart, &monthEnd},
			{models.VisitorStatYearly, yearStart, &yearStart, &yearEnd},
			{models.VisitorStatAllTime, allTimeDate, nil, nil},
		}

		for _, p := range periods {
			if err := upsertPeriod(txCtx, p.statType, p.statDate, p.from, p.to); err != nil {
				return err
			}
		}

		return nil
	})
}

func upsertPeriod(ctx context.Context, statType string, statDate time.Time, from, to *time.Time) error {
	dateFilter := ""
	var siteArgs []any
	siteArgs = append(siteArgs, statType, statDate)

	var docArgs []any
	docArgs = append(docArgs, statType, statDate)

	if from != nil && to != nil {
		dateFilter = "WHERE visit_date BETWEEN ? AND ?"
		siteArgs = append(siteArgs, *from, *to)
		docArgs = append(docArgs, *from, *to)
	}

	// 1. Site-wide rollup (document_id IS NULL)
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		INSERT INTO visitor_stats (stat_type, stat_date, document_id, total_visits, unique_visits, updated_at)
		SELECT
			?,
			?,
			NULL,
			COUNT(*)::int,
			COUNT(DISTINCT visitor_fingerprint)::int,
			NOW()
		FROM visitor_logs
		%s
		HAVING COUNT(*) > 0
		ON CONFLICT (stat_type, stat_date, document_id)
		DO UPDATE SET
			total_visits = EXCLUDED.total_visits,
			unique_visits = EXCLUDED.unique_visits,
			updated_at = NOW()
	`, dateFilter), siteArgs...); err != nil {
		return fmt.Errorf("visitor: aggregate site %s: %w", statType, err)
	}

	// 2. Per-document rollup (document_id IS NOT NULL)
	docWhere := "WHERE document_id IS NOT NULL AND document_id <> ''"
	if from != nil && to != nil {
		docWhere += " AND visit_date BETWEEN ? AND ?"
	}
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		INSERT INTO visitor_stats (stat_type, stat_date, document_id, total_visits, unique_visits, updated_at)
		SELECT
			?,
			?,
			document_id,
			COUNT(*)::int,
			COUNT(DISTINCT visitor_fingerprint)::int,
			NOW()
		FROM visitor_logs
		%s
		GROUP BY document_id
		ON CONFLICT (stat_type, stat_date, document_id)
		DO UPDATE SET
			total_visits = EXCLUDED.total_visits,
			unique_visits = EXCLUDED.unique_visits,
			updated_at = NOW()
	`, docWhere), docArgs...); err != nil {
		return fmt.Errorf("visitor: aggregate document %s: %w", statType, err)
	}

	return nil
}
