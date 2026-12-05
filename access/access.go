// Package access decides who may enter the admin area: by permission, verified email, and two-factor
// authentication.
package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Permission lets through only users whose roles grant Name, like spatie's permission: middleware.
type Permission struct {
	Name string
}

func (m Permission) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.HasPermission(m.Name)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// VerifiedEmail requires a verified email only while EMAIL_VERIFICATION_ENABLED is on.
type VerifiedEmail struct{}

func (VerifiedEmail) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).EmailVerification {
		return next(r)
	}

	return auth.RequireVerifiedEmail{}.Handle(r, next)
}

// TwoFactorForAdmins sends admins without two-factor authentication to set it up first, while
// TWO_FACTOR_REQUIRED_FOR_ADMINS is on.
type TwoFactorForAdmins struct{}

func (TwoFactorForAdmins) Handle(r *web.Request, next web.Next) *web.Response {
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
