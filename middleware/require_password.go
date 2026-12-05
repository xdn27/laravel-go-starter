package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// intendedKey matches the key auth.RedirectIntended reads.
const intendedKey = "url.intended"

// RequirePassword asks the user to type their password again before a sensitive action,
// unless they confirmed it within PASSWORD_TIMEOUT minutes.
type RequirePassword struct{}

func (RequirePassword) Handle(r *web.Request, next web.Next) *web.Response {
	if actions.PasswordRecentlyConfirmed(r) || !models.CurrentUser(r).HasPassword() {
		return next(r)
	}

	if r.ExpectsJSON() {
		return web.Fail(&web.Error{Status: http.StatusLocked, Message: "Konfirmasi kata sandi diperlukan."})
	}

	intended := r.FullURL()
	if r.Method != http.MethodGet {
		intended = r.Session().PreviousURL()
	}
	if intended != "" {
		r.Session().Put(intendedKey, intended)
	}

	return web.RedirectRoute("password.confirm")
}
