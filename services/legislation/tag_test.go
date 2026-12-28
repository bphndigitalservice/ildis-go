package legislation_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/documenttypes"
	"app/services/legislation"
	"app/tests"
)

func TestTagFormationTypesTagsCanonicalNamesAndKeepsPublicSlugs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if _, err := db.Exec(ctx, `
		UPDATE document_types
		SET document_group_label = NULL, slug = NULL
	`); err != nil {
		t.Fatal(err)
	}

	if err := legislation.TagFormationTypes(ctx); err != nil {
		t.Fatal(err)
	}

	want := []struct {
		id   int64
		name string
		slug string
	}{
		{79, "NASKAH AKADEMIK", "naskah-akademik"},
		{624, "PENELITIAN HUKUM", "penelitian-hukum"},
		{80, "PENELITIAN HUKUM DAN HAM", "penelitian-hukum-dan-ham"},
		{81, "PENGKAJIAN HUKUM", "pengkajian-hukum"},
		{82, "PENGKAJIAN KONSTITUSI", "pengkajian-konstitusi"},
		{85, "ANALISIS DAN EVALUASI", "analisis-dan-evaluasi"},
		{94, "RANCANGAN", "rancangan-puu"},
		{688, "RISALAH SIDANG", "risalah-sidang"},
		{720, "RISALAH DPRD", "risalah-dprd"},
		{documenttypes.InternalProgramTypeID, "PROGRAM PENYUSUNAN PUU", "program-penyusunan-puu"},
	}

	for _, item := range want {
		dt, err := model.Find[models.DocumentType](ctx, item.id)
		if err != nil {
			t.Fatalf("missing type id %d: %v", item.id, err)
		}
		if dt.Name != item.name {
			t.Errorf("id %d name = %q, want %q", item.id, dt.Name, item.name)
		}
		if dt.DocumentGroupLabel == nil || *dt.DocumentGroupLabel != models.DocumentGroupLegislationFormation {
			t.Errorf("id %d group = %#v, want %q", item.id, dt.DocumentGroupLabel, models.DocumentGroupLegislationFormation)
		}
		if dt.Slug == nil || *dt.Slug != item.slug {
			t.Errorf("id %d slug = %#v, want %q", item.id, dt.Slug, item.slug)
		}
	}

	if _, err := model.Query[models.DocumentType]().WhereEq("name", "NASKAH AKADEMIK KEMENKUM").First(ctx); err == nil {
		t.Fatal("TagFormationTypes must not rename a row to NASKAH AKADEMIK KEMENKUM")
	}

	program, err := model.Find[models.DocumentType](ctx, documenttypes.InternalProgramTypeID)
	if err != nil {
		t.Fatal(err)
	}
	if program.ParentID == nil || *program.ParentID != 4 {
		t.Fatalf("internal program type parent = %#v, want 4", program.ParentID)
	}
}

func TestTagFormationTypesEnsuresInternalProgramTypeUnderMonografi(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if _, err := db.Exec(ctx, `DELETE FROM document_types WHERE id = ?`, documenttypes.InternalProgramTypeID); err != nil {
		t.Fatal(err)
	}

	if err := legislation.TagFormationTypes(ctx); err != nil {
		t.Fatal(err)
	}

	program, err := model.Find[models.DocumentType](ctx, documenttypes.InternalProgramTypeID)
	if err != nil {
		t.Fatalf("expected id %d after tagging: %v", documenttypes.InternalProgramTypeID, err)
	}
	if program.Name != "PROGRAM PENYUSUNAN PUU" {
		t.Fatalf("expected PROGRAM PENYUSUNAN PUU, got %q", program.Name)
	}
	if program.ParentID == nil || *program.ParentID != 4 {
		t.Fatalf("expected parent 4, got %#v", program.ParentID)
	}
	if program.ParentID != nil && *program.ParentID == 2 {
		t.Fatal("must not insert internal program type under old parent 2")
	}
}
