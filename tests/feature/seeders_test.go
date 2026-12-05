package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheDemoSeederFillsEveryAdminPage(t *testing.T) {
	client := tests.New(t)
	client.Seed("demo")

	client.AssertDatabaseCount("users", 41)
	client.AssertDatabaseCount("roles", 4)
	client.AssertDatabaseCount("activities", 60)

	client.Post("/login", url.Values{"email": {"test@example.com"}, "password": {"password"}}).AssertAuthenticated()
	client.Get("/users?role=editor").AssertProp("users.total", float64(6))
	client.Get("/dashboard").AssertProp("auth.unreadNotifications", float64(2))
}

func TestTheDemoSeederSkipsProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	client.Seed("demo")

	client.AssertDatabaseCount("users", 0)
}
