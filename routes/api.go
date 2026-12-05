package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/currentuser"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(auth.Via(actions.APITokenUser), middleware.ThrottlePerMinute(60).WithBucket("api")).Group(func(route *routing.Router) {
		route.Get("/user", currentuser.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
