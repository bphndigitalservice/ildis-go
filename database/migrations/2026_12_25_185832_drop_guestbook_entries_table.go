package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropGuestbookEntriesTable(ctx context.Context) error {
	return schema.DropIfExists(ctx, "guestbook_entries")
}
