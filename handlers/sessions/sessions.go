package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/impersonation"
	"app/models"
	"app/rules"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rules.Required, rules.Email),
		rule.Field(&f.Password, rules.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{"socialProviders": services.From(r).SocialProviders})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan masuk. Silakan coba lagi nanti."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "Email atau kata sandi salah.")
	}

	_ = rate.Clear(r, key)

	if user.IsSuspended() {
		return web.Invalid("email", "Akun ini telah dinonaktifkan. Hubungi administrator.")
	}

	return actions.LogIn(r, user, form.Remember)
}

func Destroy(r *web.Request) *web.Response {
	stopped, err := impersonation.Stop(r)
	if err != nil {
		return web.Fail(err)
	}
	if stopped {
		inertia.ClearHistory(r)

		return web.RedirectRoute("users.index")
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
