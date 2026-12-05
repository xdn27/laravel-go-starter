package readnotifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store marks every unread notification read.
func Store(r *web.Request) *web.Response {
	_, err := model.Query[models.Notification]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("notifications.index")
}
