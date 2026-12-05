package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheSettingsPagesRender(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("Settings/Profile")
	client.ActingAs(&user).Get("/settings/password").AssertOK().AssertInertia("Settings/Password")
	client.ActingAs(&user).Get("/settings/appearance").AssertOK().AssertInertia("Settings/Appearance")
}

func TestUsersCanUpdateTheirName(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/profile", url.Values{"name": {"New Name"}, "email": {user.Email}}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	if sent := emails.Queued[mails.VerifyEmail](); len(sent) != 0 {
		t.Fatalf("queued %d verification emails, want none", len(sent))
	}
}

func TestChangingTheEmailRequiresVerifyingItAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/profile", url.Values{"name": {user.Name}, "email": {"New@Example.com"}}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.com", "email_verified_at": nil})
	if sent := emails.Queued[mails.VerifyEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}

func TestTheEmailMustStayUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/profile", url.Values{"name": {user.Name}, "email": {other.Email}}).
		AssertInvalid("email")
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("current_password")

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/password")

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticatedAs(&user)
}

func TestUsersCanLogOutTheirOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	laptop := client.NewBrowser()
	phone := client.NewBrowser()
	laptop.Post("/login", login).AssertAuthenticated()
	phone.Post("/login", login).AssertAuthenticated()

	phone.Delete("/settings/sessions").AssertInvalidIn("logoutOthers", "password")

	phone.DeleteJSON("/settings/sessions", map[string]string{"password": "password"}).AssertRedirect("/settings/sessions")

	phone.Get("/dashboard").AssertOK()
	laptop.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.DeleteJSON("/settings/profile", map[string]string{"password": "wrong"}).AssertInvalid("password")
	client.DeleteJSON("/settings/profile", map[string]string{"password": "password"}).AssertRedirect("/").AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestTheLastAdminCannotDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).DeleteJSON("/settings/profile", map[string]string{"password": "password"}).
		AssertInvalidMessage("password", "admin terakhir")

	other := client.Create(factories.User)
	if err := actions.AssignRole(client.Context(), &other, models.AdminRole); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).DeleteJSON("/settings/profile", map[string]string{"password": "password"}).
		AssertRedirect("/")

	if exists, _ := model.Query[models.User]().WhereEq("id", admin.ID).Exists(client.Context()); exists {
		t.Fatal("expected the admin to be deleted")
	}
}
