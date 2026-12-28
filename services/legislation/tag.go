package legislation

import (
	"context"

	"go.laravel.com/db"

	"app/models"
	"app/services/documenttypes"
)

// TagFormationTypes tags catalog document_types rows that belong to the
// legislation formation cluster and ensures the internal program type exists.
func TagFormationTypes(ctx context.Context) error {
	return db.Transaction(ctx, tagFormationTypes)
}

func tagFormationTypes(ctx context.Context) error {
	tagged := []struct {
		id   int64
		slug string
	}{
		{79, "naskah-akademik"},
		{624, "penelitian-hukum"},
		{80, "penelitian-hukum-dan-ham"},
		{81, "pengkajian-hukum"},
		{82, "pengkajian-konstitusi"},
		{85, "analisis-dan-evaluasi"},
		{94, "rancangan-puu"},
		{688, "risalah-sidang"},
		{720, "risalah-dprd"},
		{documenttypes.InternalProgramTypeID, "program-penyusunan-puu"},
	}
	for _, item := range tagged {
		if _, err := db.Exec(ctx, `
			UPDATE document_types
			SET document_group_label = ?,
			    slug = ?
			WHERE id = ?
		`, models.DocumentGroupLegislationFormation, item.slug, item.id); err != nil {
			return err
		}
	}

	return ensureInternalProgramType(ctx)
}

func ensureInternalProgramType(ctx context.Context) error {
	hasID, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM document_types WHERE id = ?)`, documenttypes.InternalProgramTypeID)
	if err != nil {
		return err
	}
	if hasID {
		_, err := db.Exec(ctx, `
			UPDATE document_types
			SET document_group_label = ?,
			    slug = COALESCE(NULLIF(slug, ''), 'program-penyusunan-puu')
			WHERE id = ?
		`, models.DocumentGroupLegislationFormation, documenttypes.InternalProgramTypeID)
		return err
	}

	hasProgram, err := db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM document_types
			WHERE slug = 'program-penyusunan-puu' OR UPPER(name) = 'PROGRAM PENYUSUNAN PUU'
		)
	`)
	if err != nil {
		return err
	}
	if hasProgram {
		return nil
	}

	hasMonographRoot, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM document_types WHERE id = 4)`)
	if err != nil {
		return err
	}
	if !hasMonographRoot {
		return nil
	}

	program := documenttypes.InternalProgramType()
	if _, err := db.Exec(ctx, `
		INSERT INTO document_types (id, code, parent_id, name, abbreviation, status, document_group_label, slug, is_integrated)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'program-penyusunan-puu', true)
	`, program.ID, program.Code, program.ParentID, program.Name, program.Abbreviation, program.Status, models.DocumentGroupLegislationFormation); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		SELECT setval(pg_get_serial_sequence('document_types', 'id'), COALESCE((SELECT MAX(id) FROM document_types), 1), true)
	`)
	return err
}
