package features

import (
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// OpenRegistration closes the registration pages while the registration feature is off.
func OpenRegistration() web.Middleware {
	return middleware.RequireFeature(Registration).Otherwise(func(r *web.Request) *web.Response {
		inertia.Flash(r, "error", "Pendaftaran sedang ditutup. Minta undangan kepada administrator.")

		return web.RedirectRoute("login")
	})
}
