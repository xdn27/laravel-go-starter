package passwordresetlinks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/rules"
)

type ResetLinkRequest struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ResetLinkRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rules.Required, rules.Email))
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ResetLinkRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SendResetLink(r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Jika email tersebut terdaftar, kami telah mengirimkan link untuk mengatur ulang kata sandi.")

	return web.Back()
}
