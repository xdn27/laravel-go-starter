package middleware

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// PasswordConfirmedKey holds the Unix time the user last confirmed their password.
const PasswordConfirmedKey = "auth.password_confirmed_at"

// intendedKey matches the key auth.RedirectIntended reads.
const intendedKey = "url.intended"

// RequirePassword asks the user to type their password again before a sensitive action,
// unless they confirmed it within PASSWORD_TIMEOUT minutes.
type RequirePassword struct{}

func (RequirePassword) Handle(r *web.Request, next web.Next) *web.Response {
	if PasswordRecentlyConfirmed(r) || !models.CurrentUser(r).HasPassword() {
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

func PasswordRecentlyConfirmed(r *web.Request) bool {
	confirmedAt, ok := r.Session().Value[int64](PasswordConfirmedKey)
	if !ok {
		return false
	}

	return date.Now(r).Sub(time.Unix(confirmedAt, 0)) < services.From(r).PasswordTimeout
}
