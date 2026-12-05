package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSuspendedAtToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
	})
}
