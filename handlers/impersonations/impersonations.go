package impersonations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/impersonation"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if impersonation.Active(r) {
		return web.Abort(403)
	}

	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := impersonation.Start(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	stopped, err := impersonation.Stop(r)
	if err != nil {
		return web.Fail(err)
	}
	if !stopped {
		return web.RedirectRoute("dashboard")
	}

	inertia.ClearHistory(r)
	inertia.Flash(r, "success", "Anda kembali ke akun Anda.")

	return web.RedirectRoute("users.index")
}
