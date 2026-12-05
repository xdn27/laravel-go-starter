package emailverification

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil || !services.From(r).EmailVerification {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil || !services.From(r).EmailVerification {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := actions.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Link verifikasi baru telah dikirim ke email Anda.")

	return web.Back()
}
