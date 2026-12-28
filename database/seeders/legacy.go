package seeders

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services/documenttypes"
	"app/services/legislation"
	"app/services/migration"
	"app/services/search"
	"app/services/slug"
)

//go:embed legacy/seed_data.sql
var legacySeedSQL string

var seededTables = []string{
	"languages",
	"legal_fields",
	"regions",
	"provinces",
	"regencies",
	"districts",
	"government_affairs",
	"publishers",
	"authors",
	"author_types",
	"author_categories",
	"collection_types",
	"keyword_types",
	"classifications",
	"material_designations",
	"publication_frequencies",
	"legal_statuses",
	"document_types",
	"documents",
	"document_regulations",
	"document_publications",
	"document_court_decisions",
	"document_attachments",
	"document_abstracts",
	"document_subjects",
	"document_authors",
	"document_statuses",
	"judicial_reviews",
	"news",
	"satisfaction_options",
	"site_settings",
}

func legacy(ctx context.Context) error {
	dump, err := parseMySQLDump(legacySeedSQL)
	if err != nil {
		return err
	}

	if err := seedRolesAndPermissions(ctx); err != nil {
		return err
	}
	if err := seedAdminUser(ctx); err != nil {
		return err
	}

	tc, err := seedContext(ctx)
	if err != nil {
		return err
	}

	specs := map[string]migration.TableSpec{}
	for _, spec := range migration.AllTableSpecs() {
		specs[spec.Name] = spec
	}

	for _, name := range seededTables {
		spec, ok := specs[name]
		if !ok {
			return fmt.Errorf("missing table spec %s", name)
		}
		source := dump[spec.SourceTable]
		if name == "document_types" {
			if err := clearSeededDocumentTypes(ctx); err != nil {
				return err
			}
		}
		if err := seedSpec(ctx, spec, rowsForSpec(spec, source.Rows), tc); err != nil {
			return fmt.Errorf("seed %s: %w", name, err)
		}
		if spec.SequenceCol != "" {
			if err := resetSequence(ctx, spec.TargetTable, spec.SequenceCol); err != nil {
				return err
			}
		}
		if err := refreshSeedContext(ctx, tc); err != nil {
			return err
		}
	}

	if err := documenttypes.Remap(ctx); err != nil {
		return err
	}
	if err := legislation.TagFormationTypes(ctx); err != nil {
		return err
	}
	if err := uniquifyDocumentSlugs(ctx); err != nil {
		return err
	}
	if err := uniquifyNewsSlugs(ctx); err != nil {
		return err
	}

	docs, err := model.Query[models.Document]().Get(ctx)
	if err != nil {
		return err
	}
	for _, doc := range docs {
		if err := search.RebuildDocumentVector(ctx, doc.ID); err != nil {
			return err
		}
	}

	return nil
}

func seedRolesAndPermissions(ctx context.Context) error {
	if err := models.SyncRolesAndPermissions(ctx); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `DELETE FROM permissions WHERE name LIKE '/%'`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `DELETE FROM roles WHERE lower(name) = 'iswi'`)
	return err
}

func seedAdminUser(ctx context.Context) error {
	user, err := model.Query[models.User]().WhereEq("username", "admin").First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		created, err := actions.CreateUser(ctx, actions.NewUser{
			Username: "admin",
			Name:     "Administrator",
			Email:    "admin@ildis.local",
			Password: "password",
			RoleName: "superadmin",
		})
		if err != nil {
			return err
		}
		user = *created
	}

	hasRole, err := permission.HasRole(ctx, &user, permission.Name("superadmin"))
	if err != nil || hasRole {
		return err
	}

	return permission.AssignRole(ctx, &user, permission.Name("superadmin"))
}

func rowsForSpec(spec migration.TableSpec, rows []map[string]any) []map[string]any {
	switch spec.Name {
	case "document_regulations":
		return filterDocumentType(rows, 1)
	case "document_publications":
		return filterDocumentType(rows, 2, 3)
	case "document_court_decisions":
		return filterDocumentType(rows, 4)
	default:
		return rows
	}
}

func filterDocumentType(rows []map[string]any, codes ...int64) []map[string]any {
	allowed := map[int64]bool{}
	for _, code := range codes {
		allowed[code] = true
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		code := migration.NullableInt64(row["tipe_dokumen"])
		if code != nil && allowed[*code] {
			out = append(out, row)
		}
	}
	return out
}

func seedSpec(ctx context.Context, spec migration.TableSpec, rows []map[string]any, tc *migration.TransformContext) error {
	values := make([]db.Values, 0, len(rows))
	usedSlugs := map[string]bool{}
	authorIDs, err := idSet(ctx, "authors")
	if err != nil {
		return err
	}
	authorTypeIDs, err := idSet(ctx, "author_types")
	if err != nil {
		return err
	}
	authorCategoryIDs, err := idSet(ctx, "author_categories")
	if err != nil {
		return err
	}
	provinceIDs, err := stringIDSet(ctx, "provinces")
	if err != nil {
		return err
	}
	regencyIDs, err := stringIDSet(ctx, "regencies")
	if err != nil {
		return err
	}

	for _, row := range rows {
		transformed, ok := spec.Transform(migration.RowMap(row), tc)
		if !ok {
			continue
		}
		item := db.Values{}
		for i, col := range spec.Columns {
			item[col] = transformed[i]
		}
		if spec.TargetTable == "regencies" && !provinceIDs[strings.TrimSpace(migration.StringValue(item["province_id"]))] {
			continue
		}
		if spec.TargetTable == "districts" && !regencyIDs[strings.TrimSpace(migration.StringValue(item["regency_id"]))] {
			continue
		}
		if spec.TargetTable == "documents" {
			item["slug"] = uniqueSeedSlug(item, usedSlugs)
		}
		if spec.TargetTable == "document_authors" {
			nullMissingID(item, "author_id", authorIDs)
			nullMissingID(item, "author_type_id", authorTypeIDs)
			nullMissingID(item, "author_category_id", authorCategoryIDs)
		}
		values = append(values, item)
	}
	return insertIgnore(ctx, spec.TargetTable, values)
}

func uniqueSeedSlug(item db.Values, used map[string]bool) string {
	base := ""
	if slugVal, _ := item["slug"].(*string); slugVal != nil {
		base = strings.TrimSpace(*slugVal)
	}
	if base == "" {
		base = slug.Build(migration.StringValue(item["title"]), "", "", migration.StringValue(item["publication_year"]), slug.DefaultMaxLen)
	}
	candidate := base
	for n := 2; used[candidate]; n++ {
		candidate = fmt.Sprintf("%s-%d", base, n)
	}
	used[candidate] = true
	return candidate
}

func nullMissingID(item db.Values, column string, ids map[int64]bool) {
	id := migration.NullableInt64(item[column])
	if id == nil {
		item[column] = nil
		return
	}
	if !ids[*id] {
		item[column] = nil
	}
}

func idSet(ctx context.Context, table string) (map[int64]bool, error) {
	out := map[int64]bool{}
	return out, loadIDSet(ctx, table, out)
}

func stringIDSet(ctx context.Context, table string) (map[string]bool, error) {
	ids, err := db.Select[string](ctx, fmt.Sprintf(`SELECT id FROM %s`, table))
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[strings.TrimSpace(id)] = true
	}
	return out, nil
}

func seedContext(ctx context.Context) (*migration.TransformContext, error) {
	tc := &migration.TransformContext{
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
	return tc, refreshSeedContext(ctx, tc)
}

func refreshSeedContext(ctx context.Context, tc *migration.TransformContext) error {
	if err := loadIDSet(ctx, "users", tc.UserIDs); err != nil {
		return err
	}
	if err := loadIDSet(ctx, "documents", tc.DocumentIDs); err != nil {
		return err
	}
	if err := loadIDSet(ctx, "document_types", tc.DocumentTypeIDs); err != nil {
		return err
	}
	if err := loadIDSet(ctx, "regions", tc.RegionIDs); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "languages", tc.LanguageByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "legal_fields", tc.LegalFieldByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "publishers", tc.PublisherByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "initiators", tc.InitiatorByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "legal_statuses", tc.LegalStatusByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "government_affairs", tc.AffairByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "classifications", tc.ClassificationByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "material_designations", tc.MaterialByName); err != nil {
		return err
	}
	if err := loadNameMap(ctx, "publication_frequencies", tc.FrequencyByName); err != nil {
		return err
	}
	return loadNameMap(ctx, "roles", tc.RoleIDByName)
}

func uniquifyDocumentSlugs(ctx context.Context) error {
	docs, err := model.Query[models.Document]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, doc := range docs {
		base := ""
		if doc.Slug != nil {
			base = *doc.Slug
		}
		if strings.TrimSpace(base) == "" {
			base = slug.Build(doc.Title, "", "", deref(doc.PublicationYear), slug.DefaultMaxLen)
		}
		unique, err := slug.EnsureUnique(ctx, "documents", base, doc.ID)
		if err != nil {
			return err
		}
		if doc.Slug == nil || *doc.Slug != unique {
			doc.Slug = &unique
			if err := model.Save(ctx, &doc); err != nil {
				return err
			}
		}
	}
	return nil
}

func uniquifyNewsSlugs(ctx context.Context) error {
	items, err := model.Query[models.News]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		base := slug.Normalize(item.Title, slug.DefaultMaxLen)
		unique, err := slug.EnsureUnique(ctx, "news", base, item.ID)
		if err != nil {
			return err
		}
		if item.Slug == nil || *item.Slug != unique {
			item.Slug = &unique
			if err := model.Save(ctx, &item); err != nil {
				return err
			}
		}
	}
	return nil
}

func clearSeededDocumentTypes(ctx context.Context) error {
	for _, stmt := range []string{
		`UPDATE documents SET document_type_id = NULL WHERE document_type_id IS NOT NULL`,
		`UPDATE draft_regulations SET document_type_id = NULL WHERE document_type_id IS NOT NULL`,
		`UPDATE document_types SET parent_id = NULL WHERE parent_id IS NOT NULL`,
		`DELETE FROM document_types`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func insertIgnore(ctx context.Context, table string, rows []db.Values) error {
	if len(rows) == 0 {
		return nil
	}
	for chunk := range slices.Chunk(rows, 200) {
		if _, err := db.Table(table).InsertOrIgnore(ctx, chunk...); err != nil {
			return err
		}
	}
	return nil
}

func resetSequence(ctx context.Context, table, column string) error {
	_, err := db.Exec(ctx, fmt.Sprintf(
		`SELECT setval(pg_get_serial_sequence('%s', '%s'), COALESCE((SELECT MAX(%s) FROM %s), 1), true)`,
		table, column, column, table,
	))
	return err
}

func loadNameMap(ctx context.Context, table string, dest map[string]int64) error {
	rows, err := db.Select[struct {
		ID   int64
		Name string
	}](ctx, fmt.Sprintf(`SELECT id, name FROM %s`, table))
	if err != nil {
		return err
	}
	for k := range dest {
		delete(dest, k)
	}
	for _, row := range rows {
		dest[row.Name] = row.ID
		dest[strings.ToLower(strings.TrimSpace(row.Name))] = row.ID
	}
	return nil
}

func loadIDSet(ctx context.Context, table string, dest map[int64]bool) error {
	ids, err := db.Select[int64](ctx, fmt.Sprintf(`SELECT id FROM %s`, table))
	if err != nil {
		return err
	}
	for k := range dest {
		delete(dest, k)
	}
	for _, id := range ids {
		dest[id] = true
	}
	if len(dest) == 0 {
		dest[0] = false
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
