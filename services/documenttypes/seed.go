package documenttypes

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func Seed(ctx context.Context) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		for _, entry := range Catalog() {
			if err := upsertType(txCtx, entry); err != nil {
				return err
			}
		}
		if err := upsertType(txCtx, InternalProgramType()); err != nil {
			return err
		}
		return resetSequence(txCtx)
	})
}

func upsertType(ctx context.Context, entry Entry) error {
	_, err := db.Exec(ctx, `
		INSERT INTO document_types (id, code, parent_id, name, abbreviation, status, is_integrated)
		VALUES (?, ?, ?, ?, ?, ?, true)
		ON CONFLICT (id) DO UPDATE SET
			code = EXCLUDED.code,
			parent_id = EXCLUDED.parent_id,
			name = EXCLUDED.name,
			abbreviation = EXCLUDED.abbreviation,
			status = EXCLUDED.status
	`, entry.ID, entry.Code, entry.ParentID, entry.Name, entry.Abbreviation, entry.Status)
	if err != nil {
		return fmt.Errorf("seed document type %d: %w", entry.ID, err)
	}
	return nil
}

func resetSequence(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		SELECT setval(pg_get_serial_sequence('document_types', 'id'), COALESCE((SELECT MAX(id) FROM document_types), 1), true)
	`)
	if err != nil {
		return fmt.Errorf("reset document_types sequence: %w", err)
	}
	return nil
}
