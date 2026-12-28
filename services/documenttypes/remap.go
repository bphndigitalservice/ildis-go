package documenttypes

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

type typeSnapshot struct {
	ID         int64
	ParentID   *int64
	ParentName string
	RootID     int64
	RootName   string
	Name       string
}

type typeRow struct {
	ID       int64
	ParentID *int64
	Name     string
}

type foreignKey struct {
	Name      string
	TableName string
	Def       string
}

func Remap(ctx context.Context) error {
	return db.Transaction(ctx, remap)
}

func remap(ctx context.Context) error {
	rows, err := db.Select[typeRow](ctx, `SELECT id, parent_id, name FROM document_types`)
	if err != nil {
		return fmt.Errorf("list document types: %w", err)
	}
	if len(rows) == 0 || allCanonical(rows) {
		return Seed(ctx)
	}

	snapshot := snapshotTypes(rows)
	shift := computeIDShift(rows)
	if err := shiftIDs(ctx, shift); err != nil {
		return err
	}
	if err := Seed(ctx); err != nil {
		return err
	}
	if err := rewriteMappedIDs(ctx, snapshot, shift); err != nil {
		return err
	}
	if err := recomputeDocumentTypeCodes(ctx); err != nil {
		return err
	}
	return deleteNonCanonical(ctx)
}

func computeIDShift(rows []typeRow) int64 {
	shift := int64(IDShift)
	for _, row := range rows {
		if row.ID+1 > shift {
			shift = row.ID + 1
		}
	}
	return shift
}

func allCanonical(rows []typeRow) bool {
	keep := canonicalIDs()
	names := canonicalNames()
	for _, row := range rows {
		if _, ok := keep[row.ID]; !ok {
			return false
		}
		if names[row.ID] != row.Name {
			return false
		}
	}
	return true
}

func canonicalNames() map[int64]string {
	names := make(map[int64]string, len(Catalog())+1)
	for _, entry := range Catalog() {
		names[entry.ID] = entry.Name
	}
	program := InternalProgramType()
	names[program.ID] = program.Name
	return names
}

func canonicalIDs() map[int64]struct{} {
	keep := make(map[int64]struct{}, len(Catalog())+1)
	for _, entry := range Catalog() {
		keep[entry.ID] = struct{}{}
	}
	keep[InternalProgramTypeID] = struct{}{}
	return keep
}

func snapshotTypes(rows []typeRow) []typeSnapshot {
	byID := make(map[int64]typeRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	snapshot := make([]typeSnapshot, 0, len(rows))
	for _, row := range rows {
		parentName := ""
		if row.ParentID != nil {
			if parent, ok := byID[*row.ParentID]; ok {
				parentName = parent.Name
			}
		}
		root := row
		seen := map[int64]struct{}{row.ID: {}}
		for root.ParentID != nil {
			parent, ok := byID[*root.ParentID]
			if !ok {
				break
			}
			if _, loop := seen[parent.ID]; loop {
				break
			}
			seen[parent.ID] = struct{}{}
			root = parent
		}
		snapshot = append(snapshot, typeSnapshot{
			ID:         row.ID,
			ParentID:   row.ParentID,
			ParentName: parentName,
			RootID:     root.ID,
			RootName:   root.Name,
			Name:       row.Name,
		})
	}
	return snapshot
}

func shiftIDs(ctx context.Context, shift int64) error {
	fks, err := documentTypeForeignKeys(ctx)
	if err != nil {
		return err
	}
	for _, fk := range fks {
		if _, err := db.Exec(ctx, fmt.Sprintf(`ALTER TABLE %s DROP CONSTRAINT %s`, fk.TableName, fk.Name)); err != nil {
			return fmt.Errorf("drop foreign key %s: %w", fk.Name, err)
		}
	}

	if _, err := db.Exec(ctx, `
		UPDATE document_types
		SET id = id + ?,
		    parent_id = parent_id + ?
	`, shift, shift); err != nil {
		return fmt.Errorf("shift document type ids: %w", err)
	}
	if _, err := db.Exec(ctx, `
		UPDATE documents
		SET document_type_id = document_type_id + ?
		WHERE document_type_id IS NOT NULL
	`, shift); err != nil {
		return fmt.Errorf("shift documents.document_type_id: %w", err)
	}
	if _, err := db.Exec(ctx, `
		UPDATE draft_regulations
		SET document_type_id = document_type_id + ?
		WHERE document_type_id IS NOT NULL
	`, shift); err != nil {
		return fmt.Errorf("shift draft_regulations.document_type_id: %w", err)
	}

	for _, fk := range fks {
		if _, err := db.Exec(ctx, fmt.Sprintf(
			`ALTER TABLE %s ADD CONSTRAINT %s %s`,
			fk.TableName, fk.Name, fk.Def,
		)); err != nil {
			return fmt.Errorf("restore foreign key %s: %w", fk.Name, err)
		}
	}
	return nil
}

func documentTypeForeignKeys(ctx context.Context) ([]foreignKey, error) {
	fks, err := db.Select[foreignKey](ctx, `
		SELECT quote_ident(con.conname) AS name,
		       quote_ident(ns.nspname) || '.' || quote_ident(cls.relname) AS table_name,
		       pg_get_constraintdef(con.oid) AS def
		FROM pg_constraint con
		JOIN pg_class cls ON cls.oid = con.conrelid
		JOIN pg_namespace ns ON ns.oid = cls.relnamespace
		WHERE con.confrelid = 'document_types'::regclass
		  AND con.contype = 'f'
	`)
	if err != nil {
		return nil, fmt.Errorf("list document_types foreign keys: %w", err)
	}
	return fks, nil
}

func rewriteMappedIDs(ctx context.Context, snapshot []typeSnapshot, shift int64) error {
	for _, old := range snapshot {
		mapped := MapType(LegacyType{
			ID:         old.ID,
			ParentID:   old.ParentID,
			ParentName: old.ParentName,
			RootID:     old.RootID,
			RootName:   old.RootName,
			Name:       old.Name,
		})
		shifted := old.ID + shift
		if _, err := db.Exec(ctx, `
			UPDATE documents SET document_type_id = ? WHERE document_type_id = ?
		`, mapped, shifted); err != nil {
			return fmt.Errorf("rewrite documents from type %d: %w", old.ID, err)
		}
		if _, err := db.Exec(ctx, `
			UPDATE draft_regulations SET document_type_id = ? WHERE document_type_id = ?
		`, mapped, shifted); err != nil {
			return fmt.Errorf("rewrite drafts from type %d: %w", old.ID, err)
		}
	}
	return nil
}

func recomputeDocumentTypeCodes(ctx context.Context) error {
	rows, err := db.Select[typeRow](ctx, `SELECT id, parent_id, name FROM document_types`)
	if err != nil {
		return fmt.Errorf("load remapped document types: %w", err)
	}
	byID := make(map[int64]typeRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	idsByCode := make(map[int16][]int64, 4)
	for _, row := range rows {
		code := PublicCodeForRoot(walkRoot(row.ID, byID))
		idsByCode[code] = append(idsByCode[code], row.ID)
	}
	for code, typeIDs := range idsByCode {
		if _, err := db.Table("documents").
			WhereIn("document_type_id", typeIDs).
			Update(ctx, db.Values{"document_type_code": code}); err != nil {
			return fmt.Errorf("recompute document_type_code %d: %w", code, err)
		}
	}
	return nil
}

func walkRoot(id int64, byID map[int64]typeRow) int64 {
	seen := map[int64]struct{}{}
	for {
		if _, loop := seen[id]; loop {
			return id
		}
		seen[id] = struct{}{}
		row, ok := byID[id]
		if !ok || row.ParentID == nil {
			return id
		}
		id = *row.ParentID
	}
}

func deleteNonCanonical(ctx context.Context) error {
	keep := make([]int64, 0, len(Catalog())+1)
	for _, entry := range Catalog() {
		keep = append(keep, entry.ID)
	}
	keep = append(keep, InternalProgramTypeID)
	if _, err := db.Table("document_types").WhereNotIn("id", keep).Delete(ctx); err != nil {
		return fmt.Errorf("delete non-canonical document types: %w", err)
	}
	return nil
}
