package othersessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/rules"
)

type LogoutOthersForm struct {
	Password string `json:"password"`
}

func (f *LogoutOthersForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rules.Required, rules.CurrentPassword))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.ValidateIn[LogoutOthersForm]("logoutOthers")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Anda telah keluar dari semua perangkat lain.")

	return web.RedirectRoute("sessions.index")
}
