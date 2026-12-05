package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func SyncPermissions(ctx context.Context) error {
	for _, permission := range models.Permissions {
		_, _, err := model.UpdateOrCreate[models.Permission](ctx,
			db.Values{"name": permission.Name},
			db.Values{"description": permission.Description},
		)
		if err != nil {
			return fmt.Errorf("sync permission %s: %w", permission.Name, err)
		}
	}

	_, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": models.AdminRole}, nil)
	if err != nil {
		return fmt.Errorf("create admin role: %w", err)
	}

	return nil
}

func AssignRole(ctx context.Context, user *models.User, roleName string) error {
	role, err := model.Query[models.Role]().WhereEq("name", roleName).First(ctx)
	if err != nil {
		return fmt.Errorf("find role %s: %w", roleName, err)
	}

	assigned, err := model.Query[models.User]().WhereEq("id", user.ID).WhereRelationEq("roles", "id", role.ID).Exists(ctx)
	if err != nil || assigned {
		return err
	}

	if err := model.Attach(ctx, user, "roles", role.ID); err != nil {
		return fmt.Errorf("assign role %s: %w", roleName, err)
	}

	return nil
}
