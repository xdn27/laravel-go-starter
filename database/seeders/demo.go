package seeders

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// demoRoles are example roles beside admin, so the role and user pages have something to show.
var demoRoles = map[string][]string{
	"editor":  {models.PermissionViewUsers, models.PermissionUpdateUsers, models.PermissionViewActivities},
	"support": {models.PermissionViewUsers, models.PermissionSuspendUsers, models.PermissionImpersonateUsers},
	"viewer":  {models.PermissionViewUsers, models.PermissionViewRoles},
}

// demo fills a development database with users, roles, an activity history, and notifications. It
// never runs in production, so `migrate --seed` there only creates the admin.
func demo(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return nil
	}
	if err := laravel.CallSeeder(ctx, "database"); err != nil {
		return err
	}

	// A fixed seed gives the same demo data on every migrate:fresh --seed.
	random := rand.New(rand.NewPCG(2026, 12))
	now := date.Now(ctx)

	roles, err := seedDemoRoles(ctx)
	if err != nil {
		return err
	}

	users, err := factories.User.CreateMany(ctx, 40)
	if err != nil {
		return err
	}
	for i := range users {
		user := &users[i]
		switch {
		case i < 6:
			err = model.Attach(ctx, user, "roles", roles["editor"].ID)
		case i < 9:
			err = model.Attach(ctx, user, "roles", roles["support"].ID)
		case i < 14:
			err = model.Attach(ctx, user, "roles", roles["viewer"].ID)
		case i < 17:
			err = model.Update(ctx, user, db.Values{"suspended_at": now.Add(-time.Duration(i) * 24 * time.Hour)})
		case i < 21:
			err = model.Update(ctx, user, db.Values{"email_verified_at": nil})
		}
		if err != nil {
			return err
		}
	}

	admin, err := model.Query[models.User]().WhereEq("email", "test@example.com").First(ctx)
	if err != nil {
		return err
	}
	if err := seedDemoActivities(ctx, random, now, admin, users); err != nil {
		return err
	}

	return seedDemoNotifications(ctx, now, admin)
}

func seedDemoRoles(ctx context.Context) (map[string]models.Role, error) {
	roles := map[string]models.Role{}
	for name, permissions := range demoRoles {
		role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return nil, err
		}

		ids, err := model.Query[models.Permission]().WhereIn("name", permissions).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}
		if _, err := model.Sync(ctx, &role, "permissions", ids); err != nil {
			return nil, err
		}

		roles[name] = role
	}

	return roles, nil
}

func seedDemoActivities(ctx context.Context, random *rand.Rand, now time.Time, admin models.User, users []models.User) error {
	actors := []models.User{admin, users[0], users[6]}
	templates := []struct{ action, description string }{
		{"user.invited", "Mengundang %s (%s)"},
		{"user.updated", "Mengubah pengguna %s (%s), role: editor"},
		{"user.suspended", "Menonaktifkan %s (%s)"},
		{"user.reactivated", "Mengaktifkan kembali %s (%s)"},
		{"impersonation.started", "Mulai masuk sebagai %s (%s)"},
		{"user.deleted", "Menghapus pengguna %s (%s)"},
	}

	for i := range 60 {
		actor := actors[random.IntN(len(actors))]
		target := users[random.IntN(len(users))]
		template := templates[random.IntN(len(templates))]
		at := now.Add(-time.Duration(i*11+random.IntN(10)) * time.Hour)

		activity := models.Activity{
			UserID:      &actor.ID,
			Action:      template.action,
			Description: fmt.Sprintf(template.description, target.Name, target.Email),
			CreatedAt:   at,
			UpdatedAt:   at,
		}
		if err := model.Create(ctx, &activity); err != nil {
			return err
		}
	}

	return nil
}

func seedDemoNotifications(ctx context.Context, now time.Time, admin models.User) error {
	dashboard := "/dashboard"
	readAt := now.Add(-20 * time.Hour)
	notifications := []models.Notification{
		{Title: "Selamat datang", Body: "Ini data demo. Jalankan `laravel migrate:fresh --seed` untuk mengulangnya dari awal.", URL: &dashboard, CreatedAt: now.Add(-10 * time.Minute)},
		{Title: "Role Anda diperbarui", Body: "Administrator mengubah role Anda menjadi: admin.", URL: &dashboard, CreatedAt: now.Add(-3 * time.Hour)},
		{Title: "Akun Anda aktif kembali", Body: "Administrator mengaktifkan kembali akun Anda.", ReadAt: &readAt, CreatedAt: now.Add(-26 * time.Hour)},
	}

	for _, n := range notifications {
		n.UserID = admin.ID
		n.UpdatedAt = n.CreatedAt
		if err := model.Create(ctx, &n); err != nil {
			return err
		}
	}

	return nil
}
