package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestAdminsCanInviteUsers(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, models.AdminRole)
	editor := createRole(t, client, "editor")

	client.ActingAs(&admin).Get("/users/create").AssertOK().AssertInertia("Users/Create")

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"name":     "Budi",
		"email":    "Budi@Example.com",
		"role_ids": []int64{editor.ID},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("users", db.Values{"email": "budi@example.com"})
	client.AssertDatabaseHas("activities", db.Values{"action": "user.invited"})
	if sent := emails.Queued[mails.Invitation](); len(sent) != 1 {
		t.Fatalf("queued %d invitation emails, want one", len(sent))
	}
}

func TestSuspendedUsersAreLoggedOutAndCannotLogIn(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.ActingAs(&admin).From("/users").Post(userPath(user, "/suspension"), nil).AssertRedirect("/users")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "suspended_at": nil})

	browser.Get("/dashboard").AssertRedirect("/login")
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "dinonaktifkan").
		AssertGuest()

	client.ActingAs(&admin).From("/users").Delete(userPath(user, "/suspension")).AssertRedirect("/users")
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}

func TestUsersCannotSuspendThemselves(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).Post(userPath(admin, "/suspension"), nil).AssertForbidden()
}

func TestOnlyAdminsCanSuspendAdmins(t *testing.T) {
	client := tests.New(t)
	moderator := userWithPermissions(t, client, "moderator", models.PermissionSuspendUsers)
	admin := client.Create(factories.User)
	if err := actions.AssignRole(client.Context(), &admin, models.AdminRole); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)

	client.ActingAs(&moderator).Post(userPath(admin, "/suspension"), nil).AssertForbidden()
	client.ActingAs(&moderator).From("/users").Post(userPath(user, "/suspension"), nil).AssertRedirect("/users")
}

func TestAWrongPasswordShowsAGenericMessage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "Email atau kata sandi salah.")
}

func TestAdminsCanEditAUsersNameAndEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Get(userPath(user, "/edit")).
		AssertOK().
		AssertInertia("Users/Edit").
		AssertProp("user.email", user.Email)

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": "Nama Baru", "email": user.Email}).
		AssertRedirect("/users")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Nama Baru"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	emails.AssertNotSent[mails.VerifyEmail]()

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": "Nama Baru", "email": "Baru@Example.com"}).
		AssertRedirect("/users")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "baru@example.com", "email_verified_at": nil})
	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return email.HasTo("baru@example.com")
	})
}

func TestEditingAUserValidatesTheEmail(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": "", "email": admin.Email}).
		AssertInvalid("name", "email")
}

func TestAdminsCanDeleteUsers(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).DeleteJSON(userPath(user, "")).AssertRedirect("/users")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseHas("activities", db.Values{
		"action":      "user.deleted",
		"description": "Menghapus pengguna " + user.Name + " (" + user.Email + ")",
	})
}

func TestUsersCannotEditOrDeleteThemselvesFromTheUserList(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).Get(userPath(admin, "/edit")).AssertForbidden()
	client.ActingAs(&admin).DeleteJSON(userPath(admin, "")).AssertForbidden()
}

func TestOnlyAdminsCanEditOrDeleteAdmins(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "manager", models.PermissionUpdateUsers, models.PermissionDeleteUsers)
	admin := client.Create(factories.User)
	if err := actions.AssignRole(client.Context(), &admin, models.AdminRole); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).PutJSON(userPath(admin, ""), map[string]any{"name": admin.Name, "email": "attacker@example.com"}).
		AssertForbidden()
	client.ActingAs(&manager).DeleteJSON(userPath(admin, "")).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "email": admin.Email})
}

func TestDeletingUsersRequiresPermission(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)
	user := client.Create(factories.User)

	client.ActingAs(&viewer).DeleteJSON(userPath(user, "")).AssertForbidden()
}
