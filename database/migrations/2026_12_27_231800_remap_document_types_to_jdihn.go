package migrations

import (
	"context"

	"app/services/documenttypes"
	"app/services/legislation"
)

func remapDocumentTypesToJdihn(ctx context.Context) error {
	if err := documenttypes.Remap(ctx); err != nil {
		return err
	}
	return legislation.TagFormationTypes(ctx)
}
