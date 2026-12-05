package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/feature"

	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
)

func TestClosingRegistrationMakesTheAppInviteOnly(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.Registration, false)

	client.Get("/login").AssertProp("features.registration", false)
	client.Get("/register").AssertRedirect("/login")
	client.Post("/register", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"taylor@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/login").AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@example.com"})
}

func TestClosedRegistrationStillLetsExistingSocialUsersIn(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.Registration, false)
	user := client.Create(factories.User)

	client.FakeSocial(social.Google, &social.Profile{ID: "g-new", Email: "baru@example.com", EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "baru@example.com"})

	client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: "g-old", Email: user.Email, EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard").
		AssertAuthenticated()
}

func TestAdminsCanToggleFeatures(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).Get("/features").
		AssertOK().
		AssertInertia("Features/Index").
		AssertProp("toggles.0.name", "registration").
		AssertProp("toggles.0.active", true)

	client.ActingAs(&admin).PutJSON("/features/registration", map[string]bool{"active": false}).AssertRedirect("/features")
	client.Get("/register").AssertRedirect("/login")
	client.AssertDatabaseHas("activities", db.Values{"user_id": admin.ID, "action": "feature.deactivated"})

	client.ActingAs(&admin).PutJSON("/features/registration", map[string]bool{"active": true}).AssertRedirect("/features")
	client.NewBrowser().Get("/register").AssertOK()

	client.ActingAs(&admin).PutJSON("/features/nope", map[string]bool{"active": true}).AssertNotFound()
}

func TestManagingFeaturesRequiresPermission(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)

	client.ActingAs(&viewer).Get("/features").AssertForbidden()
	client.ActingAs(&viewer).PutJSON("/features/registration", map[string]bool{"active": false}).AssertForbidden()
}
