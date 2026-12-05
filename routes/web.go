package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activities"
	"app/handlers/activityexports"
	"app/handlers/apitokens"
	"app/handlers/avatars"
	"app/handlers/browsersessions"
	"app/handlers/dashboard"
	"app/handlers/emailverification"
	"app/handlers/featureflags"
	"app/handlers/impersonations"
	"app/handlers/notifications"
	"app/handlers/othersessions"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/readnotifications"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/suspensions"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenge"
	"app/handlers/twofactorconfirmations"
	"app/handlers/users"
	"app/handlers/verifiedemails"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Middleware(appmiddleware.OpenRegistration()).Group(func(route *routing.Router) {
			route.Get("/register", registrations.Create).Name("register")
			route.Post("/register", registrations.Store)
		})

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-links"))
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store)

		route.Get("/two-factor-challenge", twofactorchallenge.Create).Name("two-factor.login")
		route.Post("/two-factor-challenge", twofactorchallenge.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("two-factor-challenge"))

		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Delete("/impersonation", impersonations.Destroy).Name("impersonation.destroy")

		route.Resource("notifications", routing.Resource{Index: notifications.Index, Show: notifications.Show})
		route.Post("/notifications/read", readnotifications.Store)

		route.Get("/confirm-password", passwordconfirmations.Show).Name("password.confirm")
		route.Post("/confirm-password", passwordconfirmations.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-confirmation"))

		route.Get("/email/verify", emailverification.Show).Name("verification.notice")
		route.Post("/email/verification-notification", emailverification.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verifiedemails.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Prefix("/settings").Middleware(appmiddleware.ReadOnlyWhileImpersonating{}).Group(func(route *routing.Router) {
			route.Get("/profile", profile.Edit).Name("profile.edit")
			route.Put("/profile", profile.Update)
			route.Delete("/profile", profile.Destroy)

			route.Post("/avatar", avatars.Store)
			route.Delete("/avatar", avatars.Destroy)

			route.Inertia("/appearance", "Settings/Appearance").Name("appearance.edit")

			route.Get("/password", passwords.Edit).Name("password.edit")
			route.Put("/password", passwords.Update).Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
			route.Get("/sessions", browsersessions.Index).Name("sessions.index")
			route.Delete("/sessions", othersessions.Destroy).Middleware(middleware.ThrottlePerMinute(6).WithBucket("other-sessions"))
			route.Delete("/sessions/{session}", browsersessions.Destroy).Middleware(appmiddleware.RequirePassword{})

			route.Get("/api-tokens", apitokens.Index).Name("api-tokens.index")
			route.Post("/api-tokens", apitokens.Store).Middleware(appmiddleware.RequirePassword{})
			route.Delete("/api-tokens/{token}", apitokens.Destroy)

			route.Middleware(appmiddleware.RequirePassword{}).Prefix("/two-factor").Group(func(route *routing.Router) {
				route.Get("", twofactor.Edit).Name("two-factor.edit")
				route.Post("", twofactor.Store)
				route.Delete("", twofactor.Destroy)
				route.Post("/confirmation", twofactorconfirmations.Store).
					Middleware(middleware.ThrottlePerMinute(6).WithBucket("two-factor-confirmation"))
				route.Post("/recovery-codes", recoverycodes.Store)
			})
		})
	})

	route.Middleware(auth.Authenticate{}, appmiddleware.VerifiedEmail{}, appmiddleware.RequireTwoFactor{}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermissionViewUsers)).Resource("users", routing.Resource{Index: users.Index})
		route.Middleware(can(models.PermissionViewRoles)).Resource("roles", routing.Resource{Index: roles.Index})
		route.Middleware(can(models.PermissionViewActivities)).Group(func(route *routing.Router) {
			route.Resource("activities", routing.Resource{Index: activities.Index})
			route.Get("/activities/export", activityexports.Index).Name("activities.export")
		})
		route.Middleware(can(models.PermissionManageFeatures)).Resource("features", routing.Resource{Index: featureflags.Index})
		route.Middleware(can(models.PermissionManageFeatures), appmiddleware.RequirePassword{}).
			Resource("features", routing.Resource{Update: featureflags.Update})

		route.Middleware(appmiddleware.RequirePassword{}).Group(func(route *routing.Router) {
			route.Middleware(can(models.PermissionCreateUsers)).Resource("users", routing.Resource{
				Create: users.Create,
				Store:  users.Store,
			})
			route.Middleware(can(models.PermissionSuspendUsers)).Prefix("/users/{user}").Group(func(route *routing.Router) {
				route.Post("/suspension", suspensions.Store)
				route.Delete("/suspension", suspensions.Destroy)
			})
			route.Middleware(can(models.PermissionUpdateUsers)).Resource("users", routing.Resource{
				Edit:   users.Edit,
				Update: users.Update,
			})
			route.Middleware(can(models.PermissionDeleteUsers)).Resource("users", routing.Resource{Destroy: users.Destroy})
			route.Middleware(can(models.PermissionImpersonateUsers)).Post("/users/{user}/impersonation", impersonations.Store)

			route.Middleware(can(models.PermissionCreateRoles)).Resource("roles", routing.Resource{
				Create: roles.Create,
				Store:  roles.Store,
			})
			route.Middleware(can(models.PermissionUpdateRoles)).Resource("roles", routing.Resource{
				Edit:   roles.Edit,
				Update: roles.Update,
			})
			route.Middleware(can(models.PermissionDeleteRoles)).Resource("roles", routing.Resource{Destroy: roles.Destroy})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func can(permission string) appmiddleware.Permission {
	return appmiddleware.Permission{Name: permission}
}
