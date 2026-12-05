// Package sudo implements "sudo mode": the user types their password again before a sensitive
// action, and isn't asked again for PASSWORD_TIMEOUT minutes.
package sudo

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// ConfirmedAtKey holds the Unix time the user last confirmed their password.
const ConfirmedAtKey = "auth.password_confirmed_at"

// intendedKey matches the key auth.RedirectIntended reads.
const intendedKey = "url.intended"

func Confirm(r *web.Request) {
	r.Session().Put(ConfirmedAtKey, date.Now(r).Unix())
}

func Forget(r *web.Request) {
	r.Session().Forget(ConfirmedAtKey)
}

func Active(r *web.Request) bool {
	confirmedAt, ok := r.Session().Value[int64](ConfirmedAtKey)
	if !ok {
		return false
	}

	return date.Now(r).Sub(time.Unix(confirmedAt, 0)) < services.From(r).PasswordTimeout
}

// Required sends the user to confirm their password unless sudo mode is active. Users without a
// password (social login only) have nothing to confirm.
type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if Active(r) || !models.CurrentUser(r).HasPassword() {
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
