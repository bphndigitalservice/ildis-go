package migrations

import (
	"context"

	"go.laravel.com/db"
)

func updateDocumentRelationsForContextAndTypes(ctx context.Context) error {
	for _, stmt := range []string{
		`ALTER TABLE document_relations DROP CONSTRAINT IF EXISTS document_relations_type_check`,
		`ALTER TABLE document_relations ADD CONSTRAINT document_relations_type_check CHECK (relation_type IN ('document', 'regulation', 'MENGINGAT', 'MEMPERHATIKAN', 'MENDELEGASIKAN', 'MENGEVALUASI', 'MENGUJI', 'MELANDASI'))`,
		`ALTER TABLE document_relations ADD COLUMN IF NOT EXISTS context_detail TEXT`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}

	return nil
}
