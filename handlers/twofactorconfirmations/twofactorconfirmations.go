package twofactorconfirmations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type Confirmation struct {
	Code string `json:"code"`
}

func (c *Confirmation) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Code, rules.Required))
}

func Store(r *web.Request) *web.Response {
	confirmation, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}

	valid, err := actions.ConfirmTwoFactor(r, models.CurrentUser(r), confirmation.Code)
	if err != nil {
		return web.Fail(err)
	}
	if !valid {
		return web.Invalid("code", "Kode tidak cocok. Pastikan jam di ponsel Anda tepat, lalu coba kode terbaru.")
	}

	inertia.Flash(r, "success", "Autentikasi dua langkah aktif. Simpan kode pemulihan Anda di tempat aman.")

	return web.RedirectRoute("two-factor.edit")
}
