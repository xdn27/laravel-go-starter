package impersonations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if _, impersonating := actions.Impersonator(r); impersonating {
		return web.Abort(403)
	}

	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := actions.Impersonate(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	stopped, err := actions.StopImpersonating(r)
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
