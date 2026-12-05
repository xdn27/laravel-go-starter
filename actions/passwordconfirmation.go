package actions

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/services"
)

// PasswordConfirmedKey holds the Unix time the user last confirmed their password.
const PasswordConfirmedKey = "auth.password_confirmed_at"

func ConfirmPassword(r *web.Request) {
	r.Session().Put(PasswordConfirmedKey, date.Now(r).Unix())
}

func PasswordRecentlyConfirmed(r *web.Request) bool {
	confirmedAt, ok := r.Session().Value[int64](PasswordConfirmedKey)
	if !ok {
		return false
	}

	return date.Now(r).Sub(time.Unix(confirmedAt, 0)) < services.From(r).PasswordTimeout
}
