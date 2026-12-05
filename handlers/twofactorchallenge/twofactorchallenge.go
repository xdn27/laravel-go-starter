package twofactorchallenge

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

type Challenge struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func Create(r *web.Request) *web.Response {
	user, _, err := actions.PendingLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge", nil)
}

func Store(r *web.Request) *web.Response {
	user, remember, err := actions.PendingLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	challenge, err := r.Validate[Challenge]()
	if err != nil {
		return web.Fail(err)
	}

	if challenge.RecoveryCode != "" {
		remaining, valid, err := actions.UseRecoveryCode(r, user, challenge.RecoveryCode)
		if err != nil {
			return web.Fail(err)
		}
		if !valid {
			return web.Invalid("recovery_code", "Kode pemulihan tidak valid atau sudah dipakai.")
		}

		if err := actions.CompleteLogin(r, user, remember); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "success", fmt.Sprintf(
			"Anda masuk dengan kode pemulihan. Sisa %d kode; buat yang baru di Pengaturan → 2FA.",
			remaining,
		))

		return auth.RedirectIntendedRoute("dashboard")
	}

	valid, err := actions.CheckAuthenticatorCode(r, user, challenge.Code)
	if err != nil {
		return web.Fail(err)
	}
	if !valid {
		return web.Invalid("code", "Kode autentikasi tidak valid.")
	}

	if err := actions.CompleteLogin(r, user, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
