package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Taylor Otwell",
		Email:         "taylor@example.com",
		EmailVerified: true,
	})

	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "provider": "google", "provider_id": "google-123"})
	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@example.com", "email_verified_at": nil})
}

func TestSocialLoginLinksAnExistingAccountByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	github := client.FakeSocial(social.GitHub, &social.Profile{ID: "gh-1", Email: user.Email, EmailVerified: true})

	github.Get("/auth/github/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider": "github", "provider_id": "gh-1"})
	client.AssertDatabaseCount("users", 1)
}

func TestSocialLoginRefusesUnverifiedEmails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	github := client.FakeSocial(social.GitHub, &social.Profile{ID: "gh-1", Email: user.Email})

	github.Get("/auth/github/callback").AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider": nil})
}

func TestSuspendedUsersCannotLogInWithAProvider(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := model.Update(client.Context(), &user, db.Values{"suspended_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}
	google := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: true})

	google.Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertFlash("error", "Akun ini telah dinonaktifkan. Hubungi administrator.").
		AssertGuest()
}

func TestCancellingASocialLoginReturnsToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Microsoft).Get("/auth/microsoft/callback").AssertRedirect("/login")
}

func TestLoginPageListsOnlyConfiguredProviders(t *testing.T) {
	tests.New(t).Get("/login").AssertProp("socialProviders", []any{})

	configured := tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret"}))
	configured.Get("/login").AssertProp("socialProviders", []any{"google"})
	configured.Get("/register").AssertProp("socialProviders", []any{"google"})
}

func TestSocialUsersCanCreateAPasswordAndDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Name: "Sosial", Email: "sosial@example.com", EmailVerified: true})
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/settings/password").AssertProp("hasPassword", false)
	client.Put("/settings/password", url.Values{"password": {"new-password"}, "password_confirmation": {"new-password"}}).
		AssertRedirect("/settings/password")
	client.Get("/settings/password").AssertProp("hasPassword", true)

	other := tests.New(t)
	other.FakeSocial(social.GitHub, &social.Profile{ID: "gh-2", Email: "dua@example.com", EmailVerified: true}).
		Get("/auth/github/callback").AssertRedirect("/dashboard")
	other.DeleteJSON("/settings/profile").AssertRedirect("/").AssertGuest()
	other.AssertDatabaseMissing("users", db.Values{"email": "dua@example.com"})
}

func TestSocialUsersWithoutAPasswordGetAnInvalidLogin(t *testing.T) {
	client := tests.New(t)
	client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: "sosial@example.com", EmailVerified: true}).
		Get("/auth/google/callback")

	client.AssertDatabaseHas("users", db.Values{"email": "sosial@example.com", "password": nil})

	client.NewBrowser().Post("/login", url.Values{"email": {"sosial@example.com"}, "password": {"anything"}}).
		AssertInvalid("email").
		AssertGuest()
}
