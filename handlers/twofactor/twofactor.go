package twofactor

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/twofactor"
)

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	props := inertia.Props{"enabled": user.HasTwoFactor(), "setup": nil, "recoveryCodes": []string{}}

	switch {
	case user.HasTwoFactor():
		props["recoveryCodes"] = user.TwoFactorRecoveryCodes.Value
	case user.TwoFactorSecret != nil:
		secret := user.TwoFactorSecret.Value
		qr, err := twofactor.QRCodeSVG(twofactor.URI(config.From(r).App.Name, user.Email, secret))
		if err != nil {
			return web.Fail(err)
		}
		props["setup"] = map[string]string{"qr": qr, "secret": secret}
	}

	return inertia.Render("Settings/TwoFactor", props)
}

func Store(r *web.Request) *web.Response {
	if err := actions.StartTwoFactorSetup(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.edit")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.DisableTwoFactor(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Autentikasi dua langkah dinonaktifkan.")

	return web.RedirectRoute("two-factor.edit")
}
