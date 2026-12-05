package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type PasswordForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordForm) Rules(r *web.Request) (validation.Rules, error) {
	password := rule.Field(&f.Password, rules.Required, rules.Min(8), rules.Password, rules.Confirmed)
	if !models.CurrentUser(r).HasPassword() {
		return validation.For(f, password), nil
	}

	return validation.For(f,
		rule.Field(&f.CurrentPassword, rules.Required, rules.CurrentPassword),
		password,
	), nil
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Settings/Password", inertia.Props{"hasPassword": models.CurrentUser(r).HasPassword()})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kata sandi berhasil diubah.")

	return web.RedirectRoute("password.edit")
}
