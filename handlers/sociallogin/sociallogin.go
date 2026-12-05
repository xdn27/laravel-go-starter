package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if errors.Is(err, errRegistrationClosed) {
		inertia.Flash(r, "error", "Belum ada akun untuk email ini, dan pendaftaran sedang ditutup. Minta undangan kepada administrator.")

		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "error", "Kami tidak dapat memastikan alamat email Anda. Pastikan email di akun tersebut sudah terverifikasi.")

		return web.RedirectRoute("login")
	}
	if user.IsSuspended() {
		inertia.Flash(r, "error", "Akun ini telah dinonaktifkan. Hubungi administrator.")

		return web.RedirectRoute("login")
	}

	return actions.LogIn(r, user, true)
}

// errRegistrationClosed stops social login from creating accounts while registration is off. People
// who already have an account still log in.
var errRegistrationClosed = errors.New("registration is closed")

// findOrCreateUser looks users up by their provider ID first, and links existing accounts only by a verified email...
func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		open, err := feature.Active(ctx, features.Registration)
		if err != nil {
			return nil, err
		}
		if !open {
			return nil, errRegistrationClosed
		}

		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, profile.Nickname, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		if err := model.Update(ctx, &user, db.Values{"password": nil, "email_verified_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		if err := model.Update(ctx, &user, db.Values{"provider": profile.Provider, "provider_id": profile.ID}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
