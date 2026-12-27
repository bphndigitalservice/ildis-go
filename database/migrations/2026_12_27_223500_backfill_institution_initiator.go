package migrations

import (
	"context"

	"app/services/site"
)

func backfillInstitutionInitiator(ctx context.Context) error {
	return site.EnsureInstitutionInitiator(ctx, nil)
}
