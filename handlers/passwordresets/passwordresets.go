package passwordresets

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rules.Required),
		rule.Field(&f.Email, rules.Required, rules.Email),
		rule.Field(&f.Password, rules.Required, rules.Min(8), rules.Password, rules.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return inertia.Render("Auth/ResetLinkExpired")
	}

	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": token, "email": email})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if _, invalid := errors.AsType[*web.InputError](err); invalid {
		return web.Invalid("email", "Link reset kata sandi ini tidak valid atau sudah kedaluwarsa.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kata sandi Anda berhasil diatur ulang. Silakan masuk.")

	return web.RedirectRoute("login")
}
