package migration

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"app/models"
)

var documentControllers = map[string]bool{
	"peraturan": true, "monografi": true, "artikel": true, "putusan": true,
	"dokumen": true, "verifikasi": true, "catatan-verifikasi": true, "tipe-dokumen": true,
}

var legislationControllers = map[string]bool{
	"dokumen-pembentukan-puu": true, "perencanaan": true, "penyusunan": true,
	"pembahasan": true, "program": true, "rancangan": true, "pemrakarsa": true,
}

var referenceControllers = map[string]bool{
	"bahasa": true, "penerbit": true, "pengarang": true, "bidang-hukum": true,
	"klasifikasi": true, "daerah": true, "kabupaten": true, "kecamatan": true,
	"provinsi": true, "urusan-pemerintahan": true, "kala-terbit": true,
	"jenis-pengarang": true, "tipe-pengarang": true, "tipe-kata-kunci": true,
	"tipe-koleksi": true, "gmd": true, "status": true, "inisialisasi": true,
	"jenis-rancangan": true, "status-rancangan": true,
}

var cmsControllers = map[string]bool{
	"berita": true, "kategori": true, "frontend-config": true,
	"masukan-masyarakat": true, "saran": true,
}

var userControllers = map[string]bool{
	"user": true, "admin/user": true, "admin/role": true,
	"admin/assignment": true, "admin/route": true,
}

var reportControllers = map[string]bool{
	"laporan": true, "counter": true, "log-pustakawan": true,
}

var manageActions = map[string]bool{
	"create": true, "create2": true, "update": true, "delete": true,
	"publish": true, "unpublish": true, "inactive": true, "bulkdelete": true,
}

func IgnoreLegacyRole(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "iswi")
}

func MapLegacyRoutes(routes []string) []string {
	granted := map[string]bool{}
	for _, route := range routes {
		route = strings.TrimSpace(route)
		if route == "/*" || route == "/admin/*" {
			return slices.Clone(models.AppPermissions)
		}

		controller, action := splitLegacyRoute(route)
		wildcard := action == "*" || strings.HasSuffix(route, "/*")

		if documentControllers[controller] {
			granted["documents.view"] = true
			if wildcard || manageActions[action] || strings.HasPrefix(action, "tambah") || strings.HasPrefix(action, "ubah") || strings.HasPrefix(action, "hapus") {
				granted["documents.manage"] = true
			}
		}
		if legislationControllers[controller] {
			granted["legislation.manage"] = true
		}
		if referenceControllers[controller] {
			granted["reference.manage"] = true
		}
		if cmsControllers[controller] {
			granted["cms.manage"] = true
		}
		if userControllers[controller] {
			granted["users.manage"] = true
		}
		if reportControllers[controller] {
			granted["reports.view"] = true
		}
	}

	out := make([]string, 0, len(models.AppPermissions))
	for _, name := range models.AppPermissions {
		if granted[name] {
			out = append(out, name)
		}
	}
	return out
}

func LegacyRolePermissions(role string, children map[string][]string) []string {
	return MapLegacyRoutes(collectLegacyRoutes(role, children, map[string]bool{}))
}

func collectLegacyRoutes(item string, children map[string][]string, seen map[string]bool) []string {
	if seen[item] {
		return nil
	}
	seen[item] = true

	var routes []string
	for _, child := range children[item] {
		child = strings.TrimSpace(child)
		if child == "" {
			continue
		}
		if strings.HasPrefix(child, "/") {
			routes = append(routes, child)
			continue
		}
		routes = append(routes, collectLegacyRoutes(child, children, seen)...)
	}
	return routes
}

func LoadLegacyRolePermissions(ctx context.Context, mysqlDB *sql.DB) (map[string][]string, error) {
	roleNames := map[string]bool{}

	roleRows, err := mysqlDB.QueryContext(ctx, "SELECT name FROM auth_item WHERE type = 1")
	if err != nil {
		return nil, err
	}
	for roleRows.Next() {
		var name any
		if err := roleRows.Scan(&name); err != nil {
			roleRows.Close()
			return nil, err
		}
		if trimmed := strings.TrimSpace(StringValue(name)); trimmed != "" && !IgnoreLegacyRole(trimmed) {
			roleNames[trimmed] = true
		}
	}
	if err := roleRows.Err(); err != nil {
		roleRows.Close()
		return nil, err
	}
	roleRows.Close()

	childRows, err := mysqlDB.QueryContext(ctx, "SELECT parent, child FROM auth_item_child")
	if err != nil {
		return nil, err
	}
	children := map[string][]string{}
	for childRows.Next() {
		var parent, child any
		if err := childRows.Scan(&parent, &child); err != nil {
			childRows.Close()
			return nil, err
		}
		parentName := strings.TrimSpace(StringValue(parent))
		childName := strings.TrimSpace(StringValue(child))
		if parentName == "" || childName == "" {
			continue
		}
		children[parentName] = append(children[parentName], childName)
		if !strings.HasPrefix(parentName, "/") && !IgnoreLegacyRole(parentName) {
			roleNames[parentName] = true
		}
	}
	if err := childRows.Err(); err != nil {
		childRows.Close()
		return nil, err
	}
	childRows.Close()

	assignRows, err := mysqlDB.QueryContext(ctx, "SELECT DISTINCT item_name FROM auth_assignment")
	if err != nil {
		return nil, err
	}
	for assignRows.Next() {
		var name any
		if err := assignRows.Scan(&name); err != nil {
			assignRows.Close()
			return nil, err
		}
		trimmed := strings.TrimSpace(StringValue(name))
		if trimmed != "" && !strings.HasPrefix(trimmed, "/") && !IgnoreLegacyRole(trimmed) {
			roleNames[trimmed] = true
		}
	}
	if err := assignRows.Err(); err != nil {
		assignRows.Close()
		return nil, err
	}
	assignRows.Close()

	out := make(map[string][]string, len(roleNames)+len(models.RolePermissions))
	for role := range models.RolePermissions {
		out[role] = slices.Clone(models.RolePermissions[role])
	}
	for role := range roleNames {
		out[models.CanonicalRoleName(role)] = LegacyRolePermissions(role, children)
	}
	return out, nil
}

func GrantMappedPermissions(ctx context.Context, tx pgx.Tx, rolePerms map[string][]string) error {
	if err := renameLegacyRoles(ctx, tx); err != nil {
		return err
	}

	for _, name := range models.AppPermissions {
		if _, err := tx.Exec(ctx, `
			INSERT INTO permissions (name, guard_name)
			VALUES ($1, $2)
			ON CONFLICT (name, guard_name) DO NOTHING
		`, name, models.PermissionGuard); err != nil {
			return fmt.Errorf("sync permission %s: %w", name, err)
		}
	}

	for roleName, perms := range rolePerms {
		if _, err := tx.Exec(ctx, `
			INSERT INTO roles (name, guard_name, team_id)
			VALUES ($1, $2, '')
			ON CONFLICT (name, guard_name, team_id) DO NOTHING
		`, roleName, models.PermissionGuard); err != nil {
			return fmt.Errorf("sync role %s: %w", roleName, err)
		}

		var roleID int64
		if err := tx.QueryRow(ctx, `
			SELECT id FROM roles WHERE name = $1 AND guard_name = $2 AND team_id = ''
		`, roleName, models.PermissionGuard).Scan(&roleID); err != nil {
			return fmt.Errorf("lookup role %s: %w", roleName, err)
		}

		if _, err := tx.Exec(ctx, `DELETE FROM role_has_permissions WHERE role_id = $1`, roleID); err != nil {
			return fmt.Errorf("reset grants for %s: %w", roleName, err)
		}

		for _, perm := range perms {
			if _, err := tx.Exec(ctx, `
				INSERT INTO role_has_permissions (role_id, permission_id)
				SELECT $1, id FROM permissions WHERE name = $2 AND guard_name = $3
				ON CONFLICT DO NOTHING
			`, roleID, perm, models.PermissionGuard); err != nil {
				return fmt.Errorf("grant %s to %s: %w", perm, roleName, err)
			}
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM permissions WHERE name LIKE '/%'`); err != nil {
		return fmt.Errorf("remove legacy route permissions: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM roles WHERE lower(name) = 'iswi'`); err != nil {
		return fmt.Errorf("remove iswi role: %w", err)
	}

	return nil
}

func renameLegacyRoles(ctx context.Context, tx pgx.Tx) error {
	renames := [][2]string{
		{"peraturan", "Regulation Officer"},
		{"pustakawan", "Librarian"},
		{"koordinator pustakawan", "Coordinating Librarian"},
		{"Kepala Perpus", "Library Head"},
	}
	for _, pair := range renames {
		oldName, canonical := pair[0], pair[1]
		var oldID int64
		err := tx.QueryRow(ctx, `
			SELECT id FROM roles WHERE lower(name) = lower($1) AND guard_name = $2 AND team_id = ''
		`, oldName, models.PermissionGuard).Scan(&oldID)
		if err != nil {
			continue
		}

		var newID int64
		err = tx.QueryRow(ctx, `
			SELECT id FROM roles WHERE lower(name) = lower($1) AND guard_name = $2 AND team_id = ''
		`, canonical, models.PermissionGuard).Scan(&newID)
		if err != nil {
			if _, err := tx.Exec(ctx, `UPDATE roles SET name = $1 WHERE id = $2`, canonical, oldID); err != nil {
				return fmt.Errorf("rename role %s: %w", oldName, err)
			}
			continue
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO model_has_roles (role_id, model_type, model_id, guard_name, team_id)
			SELECT $1, model_type, model_id, guard_name, team_id
			FROM model_has_roles
			WHERE role_id = $2
			ON CONFLICT DO NOTHING
		`, newID, oldID); err != nil {
			return fmt.Errorf("reassign role %s: %w", oldName, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM roles WHERE id = $1`, oldID); err != nil {
			return fmt.Errorf("remove legacy role %s: %w", oldName, err)
		}
	}
	return nil
}

func splitLegacyRoute(route string) (string, string) {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", ""
	}
	if parts[0] == "admin" && len(parts) > 1 {
		action := ""
		if len(parts) > 2 {
			action = parts[2]
		}
		return "admin/" + parts[1], action
	}
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	return parts[0], action
}
