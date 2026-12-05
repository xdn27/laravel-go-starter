package suspensions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/notifications"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.SuspendUser(&user)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, db.Values{"suspended_at": date.Now(ctx)}); err != nil {
			return err
		}

		if err := notification.Queue(ctx, notifications.AccountSuspended{}, &user); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UserSuspended{User: user.Name})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", user.Name+" telah dinonaktifkan.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.SuspendUser(&user)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, db.Values{"suspended_at": nil}); err != nil {
			return err
		}

		reactivated := notifications.AccountReactivated{LoginURL: urls.To(ctx, "/login")}
		if err := notification.Queue(ctx, reactivated, &user); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UserReactivated{User: user.Name})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", user.Name+" telah diaktifkan kembali.")

	return web.Back()
}
