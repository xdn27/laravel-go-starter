package actions

import (
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Session keys for a login waiting on its two-factor code.
const (
	pendingLoginKey    = "login.id"
	pendingRememberKey = "login.remember"
)

// LogIn finishes a login whose password or social account already checked out. Users with two-factor
// authentication are only remembered as pending, and are sent on to enter their code.
func LogIn(r *web.Request, user *models.User, remember bool) *web.Response {
	if user.HasTwoFactor() {
		r.Session().Put(pendingLoginKey, user.ID)
		r.Session().Put(pendingRememberKey, remember)

		return web.RedirectRoute("two-factor.login")
	}

	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// PendingLogin returns the user waiting on a two-factor code, or nil when there is none.
func PendingLogin(r *web.Request) (*models.User, bool, error) {
	id, ok := r.Session().Value[int64](pendingLoginKey)
	if !ok {
		return nil, false, nil
	}

	user, err := model.Query[models.User]().WhereNull("suspended_at").Find(r, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	remember, _ := r.Session().Value[bool](pendingRememberKey)

	return &user, remember, nil
}

// CompleteLogin logs in the pending user once their code checked out.
func CompleteLogin(r *web.Request, user *models.User, remember bool) error {
	r.Session().Forget(pendingLoginKey, pendingRememberKey)

	return auth.Login(r, user, remember)
}
