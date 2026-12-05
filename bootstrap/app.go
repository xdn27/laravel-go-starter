package bootstrap

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/notifications"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	var proxies []string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			// The load balancers whose X-Forwarded-* headers to believe, e.g. TRUSTED_PROXIES=10.0.0.0/8 or *.
			proxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(proxies) > 0 {
				m.Proxies = proxies
			}
			m.Global.Append(appmiddleware.SecurityHeaders{})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,

		NotificationChannels: []notification.Channel{notifications.Database},
		Features:             features.All,
		Jobs:                 jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":                       config.From(r).App.Name,
		"status":                     r.Session().Get("status"),
		"auth.user":                  models.CurrentUser(r),
		"auth.permissions":           inertia.Lazy(currentPermissions(r)),
		"auth.impersonator":          impersonator(r),
		"auth.unreadNotifications":   inertia.Lazy(unreadNotifications(r)),
		"features.emailVerification": services.From(r).EmailVerification,
		"features.registration":      inertia.Lazy(registrationOpen),
	}, nil
}

func registrationOpen(ctx context.Context) (bool, error) {
	return feature.Active(ctx, features.Registration)
}

func impersonator(r *web.Request) any {
	if name, ok := actions.Impersonator(r); ok {
		return name
	}

	return nil
}

func unreadNotifications(r *web.Request) func(context.Context) (int, error) {
	return func(ctx context.Context) (int, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return 0, nil
		}

		return model.Query[models.Notification]().WhereEq("user_id", user.ID).WhereNull("read_at").Count(ctx)
	}
}

func currentPermissions(r *web.Request) func(context.Context) ([]string, error) {
	return func(ctx context.Context) ([]string, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return []string{}, nil
		}

		return models.PermissionsOf(ctx, user)
	}
}
