package recoverycodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.HasTwoFactor() {
		return web.RedirectRoute("two-factor.edit")
	}

	if err := actions.RegenerateRecoveryCodes(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kode pemulihan baru dibuat. Kode lama tidak berlaku lagi.")

	return web.RedirectRoute("two-factor.edit")
}
