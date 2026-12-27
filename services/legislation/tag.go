package legislation

import (
	"context"

	"go.laravel.com/db"
)

// TagFormationTypes tags legacy document_types rows that belong to the
// legislation formation cluster and ensures the default program type exists.
func TagFormationTypes(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		UPDATE document_types
		SET name = 'NASKAH AKADEMIK KEMENKUM',
		    abbreviation = 'NASKAH AKADEMIK KEMENKUM',
		    document_group_label = 'legislation_formation',
		    slug = 'naskah-akademik-kemenkum'
		WHERE id = 76
	`); err != nil {
		return err
	}

	tagged := []struct {
		id   int64
		slug string
	}{
		{77, "naskah-akademik"},
		{78, "penelitian-hukum"},
		{79, "pengkajian-hukum"},
		{80, "pengkajian-konstitusi"},
		{83, "analisis-dan-evaluasi"},
		{84, "rancangan-puu"},
	}
	for _, item := range tagged {
		if _, err := db.Exec(ctx, `
			UPDATE document_types
			SET document_group_label = 'legislation_formation',
			    slug = ?
			WHERE id = ?
		`, item.slug, item.id); err != nil {
			return err
		}
	}

	if _, err := db.Exec(ctx, `
		UPDATE document_types
		SET name = 'RISALAH PEMBAHASAN',
		    abbreviation = 'RISALAH PEMBAHASAN',
		    document_group_label = 'legislation_formation',
		    slug = 'risalah-pembahasan'
		WHERE id = 147 AND LOWER(name) IN ('risalah rapat', 'risalah pembahasan')
	`); err != nil {
		return err
	}

	hasMonographRoot, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM document_types WHERE id = 2)`)
	if err != nil {
		return err
	}
	if hasMonographRoot {
		hasProgram, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM document_types WHERE slug = 'program-penyusunan-puu' OR UPPER(name) = 'PROGRAM PENYUSUNAN PUU')`)
		if err != nil {
			return err
		}
		if !hasProgram {
			if _, err := db.Exec(ctx, `
				INSERT INTO document_types (code, parent_id, name, abbreviation, document_group_label, slug, is_integrated)
				VALUES ('2:148', 2, 'PROGRAM PENYUSUNAN PUU', 'PROGRAM PENYUSUNAN PUU', 'legislation_formation', 'program-penyusunan-puu', true)
			`); err != nil {
				return err
			}
		}
	}

	return nil
}
