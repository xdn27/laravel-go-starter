package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	notifications, err := model.Query[models.Notification]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{"notifications": notifications})
}

// Show marks the notification read and follows its link.
func Show(r *web.Request) *web.Response {
	notification, err := model.Query[models.Notification]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Find(r, r.PathValue("notification"))
	if err != nil {
		return web.Fail(err)
	}

	if notification.ReadAt == nil {
		if err := model.Update(r, &notification, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	if notification.URL == nil {
		return web.RedirectRoute("notifications.index")
	}

	return web.Redirect(*notification.URL)
}
