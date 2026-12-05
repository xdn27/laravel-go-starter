package passwordconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/rules"
	"app/sudo"
)

type ConfirmPasswordForm struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rules.Required, rules.CurrentPassword))
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword", nil)
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmPasswordForm](); err != nil {
		return web.Fail(err)
	}

	sudo.Confirm(r)

	return auth.RedirectIntendedRoute("dashboard")
}
