package migration

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"app/models"
	"app/services/documenttypes"
	"app/services/legislation"
)

type DBOptions struct {
	DryRun    bool
	Only      []string
	Skip      []string
	BatchSize int
	Truncate  bool
}

type TableReport struct {
	Table         string
	SourceCount   int
	UpsertedCount int
	SkippedCount  int
	Warnings      []string
}

type Report struct {
	Tables   []TableReport
	Warnings []string
	DryRun   bool
}

func StageCopyUpsert(
	ctx context.Context,
	tx pgx.Tx,
	targetTable string,
	columns []string,
	conflictCols []string,
	rows [][]any,
) (int64, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	tmpName := "stg_" + strings.ReplaceAll(targetTable, ".", "_")
	if _, err := tx.Exec(ctx, fmt.Sprintf(`CREATE TEMP TABLE IF NOT EXISTS %s (LIKE %s INCLUDING DEFAULTS) ON COMMIT DROP`, tmpName, targetTable)); err != nil {
		return 0, fmt.Errorf("create staging table %s: %w", tmpName, err)
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`TRUNCATE %s`, tmpName)); err != nil {
		return 0, fmt.Errorf("truncate staging table %s: %w", tmpName, err)
	}

	if _, err := tx.CopyFrom(ctx, pgx.Identifier{tmpName}, columns, pgx.CopyFromRows(rows)); err != nil {
		return 0, fmt.Errorf("copy into %s: %w", tmpName, err)
	}

	colList := strings.Join(columns, ", ")
	if len(conflictCols) == 0 {
		tag, err := tx.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (%s) SELECT %s FROM %s`, targetTable, colList, colList, tmpName))
		if err != nil {
			return 0, fmt.Errorf("insert into %s: %w", targetTable, err)
		}
		return tag.RowsAffected(), nil
	}

	conflictSet := make(map[string]bool, len(conflictCols))
	for _, c := range conflictCols {
		conflictSet[c] = true
	}

	var updates []string
	for _, c := range columns {
		if !conflictSet[c] {
			updates = append(updates, fmt.Sprintf("%s = EXCLUDED.%s", c, c))
		}
	}

	var sqlStmt string
	if len(updates) == 0 {
		sqlStmt = fmt.Sprintf(
			`INSERT INTO %s (%s) SELECT %s FROM %s ON CONFLICT (%s) DO NOTHING`,
			targetTable, colList, colList, tmpName, strings.Join(conflictCols, ", "),
		)
	} else {
		sqlStmt = fmt.Sprintf(
			`INSERT INTO %s (%s) SELECT %s FROM %s ON CONFLICT (%s) DO UPDATE SET %s`,
			targetTable, colList, colList, tmpName, strings.Join(conflictCols, ", "), strings.Join(updates, ", "),
		)
	}

	tag, err := tx.Exec(ctx, sqlStmt)
	if err != nil {
		return 0, fmt.Errorf("upsert into %s: %w", targetTable, err)
	}

	return tag.RowsAffected(), nil
}

func ResetSequence(ctx context.Context, tx pgx.Tx, table, idCol string) error {
	if idCol == "" {
		return nil
	}

	_, err := tx.Exec(ctx, fmt.Sprintf(`
		SELECT setval(
			pg_get_serial_sequence($1, $2),
			COALESCE((SELECT MAX(%s) FROM %s), 1),
			(SELECT COUNT(*) > 0 FROM %s)
		)
	`, idCol, table, table), table, idCol)
	if err != nil {
		return fmt.Errorf("reset sequence for %s.%s: %w", table, idCol, err)
	}

	return nil
}

func RunDB(ctx context.Context, pgPool *pgxpool.Pool, mysqlDB *sql.DB, opts DBOptions) (Report, error) {
	if opts.BatchSize <= 0 {
		opts.BatchSize = 500
	}

	report := Report{DryRun: opts.DryRun}
	specs := filterSpecs(AllTableSpecs(), opts.Only, opts.Skip)

	tx, err := pgPool.Begin(ctx)
	if err != nil {
		return report, fmt.Errorf("begin postgres transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if opts.Truncate {
		targets := make([]string, 0, len(specs))
		seen := map[string]bool{}
		for _, s := range specs {
			if !seen[s.TargetTable] {
				seen[s.TargetTable] = true
				targets = append(targets, s.TargetTable)
			}
		}
		if wantsTable(opts, "model_has_roles") && !slices.Contains(targets, "model_has_roles") {
			targets = append(targets, "model_has_roles")
		}
		if len(targets) > 0 {
			if _, err := tx.Exec(ctx, fmt.Sprintf("TRUNCATE %s RESTART IDENTITY CASCADE", strings.Join(targets, ", "))); err != nil {
				return report, fmt.Errorf("truncate target tables: %w", err)
			}
		}
	}

	tc := &TransformContext{
		UserIDs:              map[int64]bool{},
		DocumentIDs:          map[int64]bool{},
		DocumentTypeIDs:      map[int64]bool{},
		LanguageByName:       map[string]int64{},
		LegalFieldByName:     map[string]int64{},
		PublisherByName:      map[string]int64{},
		LegalStatusByName:    map[string]int64{},
		AffairByName:         map[string]int64{},
		InitiatorByName:      map[string]int64{},
		ClassificationByName: map[string]int64{},
		MaterialByName:       map[string]int64{},
		FrequencyByName:      map[string]int64{},
		RegionIDs:            map[int64]bool{},
		RoleIDByName:         map[string]int64{},
	}

	for _, spec := range specs {
		var tableWarnings []string
		tc.Warnings = &tableWarnings

		if err := refreshLookups(ctx, tx, tc, spec.TargetTable); err != nil {
			return report, err
		}

		query := spec.SourceQuery
		if query == "" {
			query = fmt.Sprintf("SELECT * FROM `%s`", spec.SourceTable)
		}

		rows, err := mysqlDB.QueryContext(ctx, query)
		if err != nil {
			tableWarnings = append(tableWarnings, fmt.Sprintf("source query skipped (%s): %v", spec.SourceTable, err))
			report.Tables = append(report.Tables, TableReport{Table: spec.Name, Warnings: tableWarnings})
			report.Warnings = append(report.Warnings, tableWarnings...)
			continue
		}

		cols, err := rows.Columns()
		if err != nil {
			rows.Close()
			return report, fmt.Errorf("read columns for %s: %w", spec.SourceTable, err)
		}

		tr := TableReport{Table: spec.Name}
		batch := make([][]any, 0, opts.BatchSize)

		flush := func() error {
			if len(batch) == 0 {
				return nil
			}
			conflictCols := spec.ConflictCols
			if !slices.Contains(spec.Columns, "id") && len(conflictCols) == 1 && conflictCols[0] == "id" {
				conflictCols = nil
			}
			n, err := StageCopyUpsert(ctx, tx, spec.TargetTable, spec.Columns, conflictCols, batch)
			if err != nil {
				return err
			}
			tr.UpsertedCount += int(n)
			batch = batch[:0]
			return nil
		}

		for rows.Next() {
			tr.SourceCount++
			rawVals := make([]any, len(cols))
			scanArgs := make([]any, len(cols))
			for i := range rawVals {
				scanArgs[i] = &rawVals[i]
			}
			if err := rows.Scan(scanArgs...); err != nil {
				rows.Close()
				return report, fmt.Errorf("scan row from %s: %w", spec.SourceTable, err)
			}

			rowMap := make(RowMap, len(cols))
			for i, c := range cols {
				rowMap[c] = rawVals[i]
			}

			outRow, ok := spec.Transform(rowMap, tc)
			if !ok {
				tr.SkippedCount++
				continue
			}

			batch = append(batch, outRow)
			if len(batch) >= opts.BatchSize {
				if err := flush(); err != nil {
					rows.Close()
					return report, err
				}
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return report, err
		}
		rows.Close()

		if err := flush(); err != nil {
			return report, err
		}

		if spec.SequenceCol != "" {
			if err := ResetSequence(ctx, tx, spec.TargetTable, spec.SequenceCol); err != nil {
				return report, err
			}
		}

		tr.Warnings = tableWarnings
		report.Tables = append(report.Tables, tr)
		report.Warnings = append(report.Warnings, tableWarnings...)
	}

	rolePerms := models.RolePermissions
	if loaded, err := LoadLegacyRolePermissions(ctx, mysqlDB); err != nil {
		report.Warnings = append(report.Warnings, fmt.Sprintf("legacy RBAC mapping skipped: %v", err))
	} else {
		rolePerms = loaded
	}
	if err := GrantMappedPermissions(ctx, tx, rolePerms); err != nil {
		return report, err
	}

	if wantsTable(opts, "model_has_roles") {
		tr, err := importRoleAssignments(ctx, mysqlDB, tx, tc)
		if err != nil {
			return report, err
		}
		report.Tables = append(report.Tables, tr)
		report.Warnings = append(report.Warnings, tr.Warnings...)
	}

	// Rebuild documents.search_vector after documents, subtypes, subjects, and abstracts are imported
	if _, err := tx.Exec(ctx, `
		UPDATE documents d
		SET search_vector =
			setweight(to_tsvector('simple', coalesce(unaccent(d.title), '')), 'A') ||
			setweight(to_tsvector('simple', coalesce(unaccent(d.teu), '')), 'B') ||
			setweight(to_tsvector('simple', coalesce(unaccent(
				(SELECT dr.regulation_number FROM document_regulations dr WHERE dr.document_id = d.id)
			), '')), 'A') ||
			setweight(to_tsvector('simple', coalesce(unaccent(
				(SELECT string_agg(ds.subject, ' ') FROM document_subjects ds WHERE ds.document_id = d.id)
			), '')), 'B') ||
			setweight(to_tsvector('simple', coalesce(unaccent(d.abstract), '')), 'C') ||
			setweight(to_tsvector('simple', coalesce(unaccent(
				(SELECT string_agg(
					coalesce(da.title, '') || ' ' || coalesce(da.body_1, '') || ' ' || coalesce(da.body_2, '') || ' ' || coalesce(da.body_3, ''),
					' '
				) FROM document_abstracts da WHERE da.document_id = d.id)
			), '')), 'C')
	`); err != nil {
		return report, fmt.Errorf("rebuild search_vector: %w", err)
	}

	if opts.DryRun {
		return report, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return report, fmt.Errorf("commit postgres transaction: %w", err)
	}

	if err := documenttypes.Remap(ctx); err != nil {
		return report, fmt.Errorf("remap document types: %w", err)
	}
	if err := legislation.TagFormationTypes(ctx); err != nil {
		return report, fmt.Errorf("tag formation types: %w", err)
	}

	return report, nil
}

func filterSpecs(all []TableSpec, only, skip []string) []TableSpec {
	onlySet := map[string]bool{}
	for _, s := range only {
		if s = strings.TrimSpace(s); s != "" {
			onlySet[s] = true
		}
	}
	skipSet := map[string]bool{}
	for _, s := range skip {
		if s = strings.TrimSpace(s); s != "" {
			skipSet[s] = true
		}
	}

	out := make([]TableSpec, 0, len(all))
	for _, spec := range all {
		if len(onlySet) > 0 && !onlySet[spec.Name] && !onlySet[spec.TargetTable] {
			continue
		}
		if skipSet[spec.Name] || skipSet[spec.TargetTable] {
			continue
		}
		out = append(out, spec)
	}
	return out
}

func wantsTable(opts DBOptions, name string) bool {
	return len(filterSpecs([]TableSpec{{Name: name, TargetTable: name}}, opts.Only, opts.Skip)) == 1
}

func importRoleAssignments(ctx context.Context, mysqlDB *sql.DB, tx pgx.Tx, tc *TransformContext) (TableReport, error) {
	tr := TableReport{Table: "model_has_roles"}
	if err := loadNameMap(ctx, tx, "roles", tc.RoleIDByName); err != nil {
		return tr, err
	}
	if err := loadIDSet(ctx, tx, "users", tc.UserIDs); err != nil {
		return tr, err
	}

	rows, err := mysqlDB.QueryContext(ctx, "SELECT item_name, user_id FROM auth_assignment")
	if err != nil {
		tr.Warnings = append(tr.Warnings, fmt.Sprintf("source query skipped (auth_assignment): %v", err))
		return tr, nil
	}
	defer rows.Close()

	batch := make([][]any, 0)
	direct := map[int64]map[string]bool{}
	for rows.Next() {
		tr.SourceCount++
		var itemName any
		var userID any
		if err := rows.Scan(&itemName, &userID); err != nil {
			return tr, fmt.Errorf("scan auth_assignment: %w", err)
		}

		uid := tc.ValidUserID(userID)
		item := strings.TrimSpace(StringValue(itemName))
		if uid == nil {
			tr.SkippedCount++
			tr.Warnings = append(tr.Warnings, fmt.Sprintf("model_has_roles: skipped orphaned assignment item=%q user=%v", item, userID))
			continue
		}
		if IgnoreLegacyRole(item) {
			tr.SkippedCount++
			continue
		}
		if strings.HasPrefix(item, "/") {
			if direct[*uid] == nil {
				direct[*uid] = map[string]bool{}
			}
			for _, perm := range MapLegacyRoutes([]string{item}) {
				direct[*uid][perm] = true
			}
			continue
		}

		roleID, ok := tc.RoleIDByName[strings.ToLower(models.CanonicalRoleName(item))]
		if !ok {
			tr.SkippedCount++
			tr.Warnings = append(tr.Warnings, fmt.Sprintf("model_has_roles: skipped orphaned assignment item=%q user=%v", item, userID))
			continue
		}
		batch = append(batch, []any{roleID, "user", fmt.Sprintf("%d", *uid), "web", ""})
	}
	if err := rows.Err(); err != nil {
		return tr, err
	}
	if len(batch) > 0 {
		n, err := StageCopyUpsert(ctx, tx, "model_has_roles", []string{"role_id", "model_type", "model_id", "guard_name", "team_id"}, []string{"role_id", "model_type", "model_id", "guard_name", "team_id"}, batch)
		if err != nil {
			return tr, err
		}
		tr.UpsertedCount = int(n)
	}

	for userID, perms := range direct {
		for perm := range perms {
			if _, err := tx.Exec(ctx, `
				INSERT INTO model_has_permissions (permission_id, model_type, model_id, guard_name, team_id)
				SELECT id, 'user', $1, $2, ''
				FROM permissions
				WHERE name = $3 AND guard_name = $2
				ON CONFLICT DO NOTHING
			`, fmt.Sprintf("%d", userID), models.PermissionGuard, perm); err != nil {
				return tr, fmt.Errorf("grant direct permission %s: %w", perm, err)
			}
		}
	}

	return tr, nil
}

func refreshLookups(ctx context.Context, tx pgx.Tx, tc *TransformContext, nextTarget string) error {
	if nextTarget != "users" {
		if err := loadIDSet(ctx, tx, "users", tc.UserIDs); err != nil {
			return err
		}
	}

	switch nextTarget {
	case "documents":
		for _, pair := range []struct {
			table string
			dst   map[string]int64
		}{
			{"languages", tc.LanguageByName},
			{"legal_fields", tc.LegalFieldByName},
			{"publishers", tc.PublisherByName},
			{"legal_statuses", tc.LegalStatusByName},
			{"government_affairs", tc.AffairByName},
			{"initiators", tc.InitiatorByName},
			{"classifications", tc.ClassificationByName},
			{"material_designations", tc.MaterialByName},
			{"publication_frequencies", tc.FrequencyByName},
		} {
			if err := loadNameMap(ctx, tx, pair.table, pair.dst); err != nil {
				return err
			}
		}
		if err := loadIDSet(ctx, tx, "document_types", tc.DocumentTypeIDs); err != nil {
			return err
		}
		return loadIDSet(ctx, tx, "regions", tc.RegionIDs)
	case "document_attachments":
		return loadIDSet(ctx, tx, "documents", tc.DocumentIDs)
	}
	return nil
}

func loadIDSet(ctx context.Context, tx pgx.Tx, table string, dst map[int64]bool) error {
	rows, err := tx.Query(ctx, fmt.Sprintf("SELECT id FROM %s", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		dst[id] = true
	}
	return rows.Err()
}

func loadNameMap(ctx context.Context, tx pgx.Tx, table string, dst map[string]int64) error {
	rows, err := tx.Query(ctx, fmt.Sprintf("SELECT id, name FROM %s", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		dst[strings.ToLower(strings.TrimSpace(name))] = id
	}
	return rows.Err()
}
