package migration_test

import (
	"slices"
	"testing"

	"app/models"
	"app/services/migration"
)

func TestMapLegacyRoutesToEquivalentPermissions(t *testing.T) {
	cases := []struct {
		name   string
		routes []string
		want   []string
	}{
		{
			name:   "superadmin wildcards",
			routes: []string{"/*", "/admin/*"},
			want:   []string{"documents.view", "documents.manage", "legislation.manage", "reference.manage", "cms.manage", "users.manage", "reports.view"},
		},
		{
			name:   "peraturan manages regulations and document types",
			routes: []string{"/peraturan/*", "/peraturan/index", "/tipe-dokumen/*", "/site/index"},
			want:   []string{"documents.view", "documents.manage"},
		},
		{
			name: "pustakawan documents reference cms and reports",
			routes: []string{
				"/monografi/index", "/monografi/create", "/artikel/*", "/berita/*",
				"/bahasa/index", "/jenis-rancangan/*", "/laporan/koleksi", "/saran/*",
			},
			want: []string{"documents.view", "documents.manage", "reference.manage", "cms.manage", "reports.view"},
		},
		{
			name: "koordinator adds users legislation and reports",
			routes: []string{
				"/peraturan/*", "/user/*", "/admin/user/index", "/pembahasan/*",
				"/pemrakarsa/index", "/berita/index", "/log-pustakawan/*", "/verifikasi/*",
			},
			want: []string{"documents.view", "documents.manage", "legislation.manage", "cms.manage", "users.manage", "reports.view"},
		},
		{
			name:   "kepala perpus views and manages articles plus language master data",
			routes: []string{"/admin/permission/*", "/artikel/*", "/bahasa/*"},
			want:   []string{"documents.view", "documents.manage", "reference.manage"},
		},
		{
			name:   "index only is view",
			routes: []string{"/putusan/index", "/putusan/view"},
			want:   []string{"documents.view"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := migration.MapLegacyRoutes(tc.routes)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("MapLegacyRoutes() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCanonicalRolePermissionsMatchLegacyEquivalents(t *testing.T) {
	want := map[string][]string{
		"superadmin":             {"documents.view", "documents.manage", "legislation.manage", "reference.manage", "cms.manage", "users.manage", "reports.view"},
		"Regulation Officer":     {"documents.view", "documents.manage"},
		"Librarian":              {"documents.view", "documents.manage", "reference.manage", "cms.manage", "reports.view"},
		"Coordinating Librarian": {"documents.view", "documents.manage", "legislation.manage", "reference.manage", "cms.manage", "users.manage", "reports.view"},
		"Library Head":           {"documents.view", "documents.manage", "reference.manage"},
	}

	if len(models.RolePermissions) != len(want) {
		t.Fatalf("role count = %d, want %d", len(models.RolePermissions), len(want))
	}
	for role, perms := range want {
		got := models.RolePermissions[role]
		if !slices.Equal(got, perms) {
			t.Fatalf("%s grants = %v, want %v", role, got, perms)
		}
	}
}

func TestLegacyRolePermissionsFlattensChildRoles(t *testing.T) {
	children := map[string][]string{
		"editor":     {"reviewer", "/berita/index"},
		"reviewer":   {"/artikel/index", "/artikel/view"},
		"superadmin": {"/*"},
	}

	got := migration.LegacyRolePermissions("editor", children)
	want := []string{"documents.view", "cms.manage"}
	if !slices.Equal(got, want) {
		t.Fatalf("LegacyRolePermissions(editor) = %v, want %v", got, want)
	}
}

func TestRemovedLegacyRolesAreIgnored(t *testing.T) {
	if !migration.IgnoreLegacyRole("iswi") {
		t.Fatal("expected iswi to be ignored")
	}
	if migration.IgnoreLegacyRole("pustakawan") {
		t.Fatal("expected pustakawan to be kept")
	}
}

func TestCanonicalRoleNameMapsLegacyRolesToEnglish(t *testing.T) {
	cases := map[string]string{
		"superadmin":             "superadmin",
		"peraturan":              "Regulation Officer",
		"pustakawan":             "Librarian",
		"koordinator pustakawan": "Coordinating Librarian",
		"Kepala Perpus":          "Library Head",
		"Librarian":              "Librarian",
	}
	for legacy, want := range cases {
		if got := models.CanonicalRoleName(legacy); got != want {
			t.Fatalf("CanonicalRoleName(%q) = %q, want %q", legacy, got, want)
		}
	}
}
