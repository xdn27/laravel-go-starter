// Package impersonation lets admins log in as another user to see what they see, then return.
package impersonation

import (
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/sudo"
)

const (
	impersonatorIDKey   = "impersonator.id"
	impersonatorNameKey = "impersonator.name"
)

// Start logs the current user in as target, remembering who they really are. The "remember me"
// cookie is skipped, so the borrowed login ends with the browser session.
func Start(r *web.Request, target *models.User) error {
	admin := models.CurrentUser(r)
	if err := event.Dispatch(r, events.ImpersonationStarted{User: target.Name, Email: target.Email}); err != nil {
		return err
	}

	if err := auth.Login(r, target, false); err != nil {
		return err
	}
	// The admin confirmed their own password, not the target's.
	sudo.Forget(r)
	r.Session().Put(impersonatorIDKey, admin.ID)
	r.Session().Put(impersonatorNameKey, admin.Name)

	return nil
}

// Active reports whether an admin is acting as the current user.
func Active(r *web.Request) bool {
	_, ok := Impersonator(r)

	return ok
}

// Impersonator returns the name of the admin behind the current login, if any.
func Impersonator(r *web.Request) (string, bool) {
	if !r.HasSession() {
		return "", false
	}

	return r.Session().Value[string](impersonatorNameKey)
}

// Stop logs the admin back in. It never calls auth.Logout, which would also end the
// impersonated user's "remember me" logins on their own devices.
func Stop(r *web.Request) (bool, error) {
	adminID, ok := r.Session().Value[int64](impersonatorIDKey)
	if !ok {
		return false, nil
	}
	target := models.CurrentUser(r)
	r.Session().Forget(impersonatorIDKey, impersonatorNameKey)
	sudo.Forget(r)

	admin, err := model.Query[models.User]().WhereNull("suspended_at").Find(r, adminID)
	if errors.Is(err, sql.ErrNoRows) {
		return true, auth.Logout(r)
	}
	if err != nil {
		return true, err
	}

	if err := auth.Login(r, &admin, false); err != nil {
		return true, err
	}

	return true, event.Dispatch(r, events.ImpersonationEnded{User: target.Name, Email: target.Email})
}
