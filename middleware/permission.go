package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Permission lets through only users whose roles grant Name, like spatie's permission: middleware.
type Permission struct {
	Name string
}

func (m Permission) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.HasPermission(m.Name)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
