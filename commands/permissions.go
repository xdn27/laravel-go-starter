package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// SyncPermissions writes the permissions declared in models.Permissions to the database.
type SyncPermissions struct{}

func (*SyncPermissions) Name() string { return "permission:sync" }
func (*SyncPermissions) Description() string {
	return "Sync the application's permissions and the admin role to the database"
}

func (*SyncPermissions) Run(ctx context.Context, c *console.Console) error {
	if err := actions.SyncPermissions(ctx); err != nil {
		return err
	}

	c.Successf("Synced %d permissions.", len(models.Permissions))

	return nil
}

// AssignRole gives a user a role by email address.
type AssignRole struct{}

func (*AssignRole) Name() string        { return "user:assign-role" }
func (*AssignRole) Description() string { return "Assign a role to a user" }

func (*AssignRole) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The user's email address", Required: true},
		{Name: "ROLE", Description: "The role's name, such as admin", Required: true},
	}
}

func (*AssignRole) Run(ctx context.Context, c *console.Console) error {
	email, role := c.Args[0], c.Args[1]

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return err
	}

	if err := actions.AssignRole(ctx, &user, role); err != nil {
		return err
	}

	c.Successf("Assigned the %s role to %s.", role, email)

	return nil
}
