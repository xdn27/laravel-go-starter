package activities

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[models.ActivityFilters]()
	if err != nil {
		return web.Fail(err)
	}

	activities, err := filters.Query().
		With("user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	actions, err := model.Query[models.Activity]().Distinct().OrderBy("action").Pluck[string](r, "action")
	if err != nil {
		return web.Fail(err)
	}

	actors, err := model.Query[models.User]().
		WhereIn("id", model.Query[models.Activity]().Select("user_id").WhereNotNull("user_id")).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Activities/Index", inertia.Props{
		"activities": activities.Appends(filters.Values()),
		"filters":    filters,
		"actions":    actions,
		"actors":     actors,
	})
}
