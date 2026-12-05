package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsCanImpersonateUsersAndReturn(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Get("/users").AssertProp("can.impersonate", true)

	client.ActingAs(&admin).Post(userPath(user, "/impersonation"), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
	client.Get("/dashboard").
		AssertProp("auth.user.id", float64(user.ID)).
		AssertProp("auth.impersonator", admin.Name)

	client.Delete("/impersonation").AssertRedirect("/users").AssertAuthenticatedAs(&admin)
	client.Get("/dashboard").AssertProp("auth.impersonator", nil)

	client.AssertDatabaseHas("activities", db.Values{"user_id": admin.ID, "action": "impersonation.started"})
	client.AssertDatabaseHas("activities", db.Values{"user_id": admin.ID, "action": "impersonation.ended"})
}

func TestLoggingOutWhileImpersonatingReturnsToTheAdmin(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Post(userPath(user, "/impersonation"), nil)
	client.Post("/logout", nil).AssertRedirect("/users").AssertAuthenticatedAs(&admin)
}

func TestAdminsAndSuspendedUsersCannotBeImpersonated(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	otherAdmin := client.Create(factories.User)
	if err := actions.AssignRole(client.Context(), &otherAdmin, models.AdminRole); err != nil {
		t.Fatal(err)
	}
	suspended := client.Create(factories.User)
	client.ActingAs(&admin).Post(userPath(suspended, "/suspension"), nil)

	client.ActingAs(&admin).Post(userPath(otherAdmin, "/impersonation"), nil).AssertForbidden()
	client.ActingAs(&admin).Post(userPath(suspended, "/impersonation"), nil).AssertForbidden()
	client.ActingAs(&admin).Post(userPath(admin, "/impersonation"), nil).AssertForbidden()
}

func TestImpersonatingRequiresPermission(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "manager", models.PermissionViewUsers, models.PermissionUpdateUsers)
	user := client.Create(factories.User)

	client.ActingAs(&manager).Post(userPath(user, "/impersonation"), nil).AssertForbidden()
}

func TestLeavingWithoutImpersonatingDoesNothing(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Delete("/impersonation").AssertRedirect("/dashboard")
}

func TestImpersonatorsCannotChangeTheUsersCredentials(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User, func(user *models.User) { user.Password = nil })

	client.ActingAs(&admin).Post(userPath(user, "/impersonation"), nil).AssertAuthenticatedAs(&user)

	client.Post("/settings/api-tokens", url.Values{"name": {"pintu belakang"}, "days": {"0"}}).AssertRedirect("/settings/profile")
	client.Put("/settings/profile", url.Values{"name": {user.Name}, "email": {"admin@evil.test"}}).AssertRedirect("/settings/profile")
	client.Put("/settings/password", url.Values{"password": {"password123"}, "password_confirmation": {"password123"}}).AssertRedirect("/settings/profile")
	client.Post("/settings/two-factor", nil).AssertRedirect("/settings/profile")
	client.Delete("/settings/profile").AssertRedirect("/settings/profile")

	client.Get("/settings/profile").AssertOK()
	client.AssertDatabaseCount("personal_access_tokens", 0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email, "password": nil, "two_factor_secret": nil})
}

func TestImpersonatingDoesNotInheritTheAdminsPasswordConfirmation(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Post(userPath(user, "/impersonation"), nil)
	client.Delete("/impersonation").AssertAuthenticatedAs(&admin)

	client.Get(userPath(user, "/edit")).AssertRedirect("/confirm-password")
}
