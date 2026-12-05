package middleware

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

// ReadOnlyWhileImpersonating lets an impersonating admin look at the user's settings but not change
// them. A new email, password, or API token would outlive the impersonation and hand the admin a
// permanent way back into the account.
type ReadOnlyWhileImpersonating struct{}

func (ReadOnlyWhileImpersonating) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || !actions.Impersonating(r) {
		return next(r)
	}

	inertia.Flash(r, "error", "Pengaturan akun tidak bisa diubah saat masuk sebagai pengguna lain.")

	return web.RedirectRoute("profile.edit")
}
