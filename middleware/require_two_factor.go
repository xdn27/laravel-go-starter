package middleware

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// RequireTwoFactor sends admins without two-factor authentication to set it up first, while
// TWO_FACTOR_REQUIRED_FOR_ADMINS is on.
type RequireTwoFactor struct{}

func (RequireTwoFactor) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if !services.From(r).TwoFactorRequiredForAdmins || user.HasTwoFactor() {
		return next(r)
	}

	admin, err := models.HasRole(r, user, models.AdminRole)
	if err != nil {
		return web.Fail(err)
	}
	if !admin {
		return next(r)
	}

	inertia.Flash(r, "error", "Admin wajib mengaktifkan autentikasi dua langkah sebelum membuka halaman ini.")

	return web.RedirectRoute("two-factor.edit")
}
