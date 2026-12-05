package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "demo", Run: demo},
}

func database(ctx context.Context) error {
	if err := actions.SyncPermissions(ctx); err != nil {
		return err
	}

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	return actions.AssignRole(ctx, &user, models.AdminRole)
}
