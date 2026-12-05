package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionTables(ctx context.Context) error {
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("description")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()

		table.Unique("permission_id", "role_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()

		table.Unique("role_id", "user_id")
	})
}
