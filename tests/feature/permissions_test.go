package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/middleware"
	"app/models"
	"app/tests"
)

func TestGuestsAndUsersWithoutPermissionCannotSeeUsersOrRoles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/users").AssertRedirect("/login")
	client.ActingAs(&user).Get("/users").AssertForbidden()
	client.ActingAs(&user).Get("/roles").AssertForbidden()
}

func TestAdminsHaveEveryPermission(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).Get("/dashboard").
		AssertProp("auth.permissions", []any{"activities.view", "features.manage", "roles.create", "roles.delete", "roles.update", "roles.view", "users.create", "users.delete", "users.impersonate", "users.suspend", "users.update", "users.view"})
}

func TestPermissionsComeFromTheUsersRoles(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)

	client.ActingAs(&viewer).Get("/users").
		AssertOK().
		AssertInertia("Users/Index").
		AssertProp("users.total", float64(1)).
		AssertProp("users.data.0.roles.0.name", "viewer").
		AssertProp("can.update", false)

	client.ActingAs(&viewer).Get("/roles").AssertForbidden()
}

func TestAdminsCanAssignRolesToOtherUsers(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)
	editor := createRole(t, client, "editor")

	client.ActingAs(&admin).Get(userPath(user, "/edit")).AssertOK().AssertInertia("Users/Edit")

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": user.Name, "email": user.Email, "role_ids": []int64{editor.ID}}).
		AssertRedirect("/users")

	client.AssertDatabaseHas("role_user", db.Values{"user_id": user.ID, "role_id": editor.ID})
}

func TestUsersCannotChangeTheirOwnRoles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).PutJSON(userPath(admin, ""), map[string]any{"role_ids": []int64{}}).
		AssertForbidden()
}

func TestAdminsCanCreateUpdateAndDeleteRoles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	viewUsers := permissionID(t, client, models.PermissionViewUsers)
	viewRoles := permissionID(t, client, models.PermissionViewRoles)

	client.ActingAs(&admin).Get("/roles/create").AssertOK().AssertInertia("Roles/Create")

	client.ActingAs(&admin).PostJSON("/roles", map[string]any{"name": "Editor", "permission_ids": []int64{viewUsers}}).
		AssertRedirect("/roles")

	editor, err := model.Query[models.Role]().WhereEq("name", "editor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("permission_role", db.Values{"role_id": editor.ID, "permission_id": viewUsers})

	client.ActingAs(&admin).Get(rolePath(editor, "/edit")).
		AssertOK().
		AssertProp("role.permissions.0.name", models.PermissionViewUsers)

	client.ActingAs(&admin).PutJSON(rolePath(editor, ""), map[string]any{"name": "editor", "permission_ids": []int64{viewRoles}}).
		AssertRedirect("/roles")

	client.AssertDatabaseMissing("permission_role", db.Values{"role_id": editor.ID, "permission_id": viewUsers})
	client.AssertDatabaseHas("permission_role", db.Values{"role_id": editor.ID, "permission_id": viewRoles})

	client.ActingAs(&admin).Get("/roles").
		AssertOK().
		AssertProp("roles.1.name", "editor").
		AssertProp("roles.1.permissions_count", float64(1))

	client.ActingAs(&admin).DeleteJSON(rolePath(editor, "")).AssertRedirect("/roles")

	client.AssertDatabaseMissing("roles", db.Values{"name": "editor"})
}

func TestRoleNamesMustBeUniqueAndNotAdmin(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	createRole(t, client, "editor")

	client.ActingAs(&admin).PostJSON("/roles", map[string]any{"name": "editor"}).AssertInvalid("name")
	client.ActingAs(&admin).PostJSON("/roles", map[string]any{"name": "Admin"}).AssertInvalid("name")
}

func TestTheAdminRoleCannotBeEditedOrDeleted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	adminRole, err := model.Query[models.Role]().WhereEq("name", models.AdminRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get(rolePath(adminRole, "/edit")).AssertForbidden()
	client.ActingAs(&admin).DeleteJSON(rolePath(adminRole, "")).AssertForbidden()
}

func TestPermissionSyncCommandIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Command("permission:sync").AssertSuccessful()
	client.Command("permission:sync").AssertSuccessful()

	client.AssertDatabaseCount("permissions", len(models.Permissions))
	client.AssertDatabaseCount("roles", 1)
}

func TestAssignRoleCommand(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Command("permission:sync").AssertSuccessful()
	client.Command("user:assign-role " + user.Email + " admin").AssertSuccessful()
	client.Command("user:assign-role " + user.Email + " admin").AssertSuccessful()

	client.AssertDatabaseCount("role_user", 1)
}

func userWithRole(t *testing.T, client *laraveltest.Client, role string) models.User {
	t.Helper()

	if err := actions.SyncPermissions(client.Context()); err != nil {
		t.Fatal(err)
	}
	if role != models.AdminRole {
		createRole(t, client, role)
	}

	user := client.Create(factories.User)
	if err := actions.AssignRole(client.Context(), &user, role); err != nil {
		t.Fatal(err)
	}

	// Admin actions ask for the password again; password_confirmation_test.go covers that flow.
	confirmPassword(client)

	return user
}

func confirmPassword(client *laraveltest.Client) {
	client.WithSession(map[string]any{middleware.PasswordConfirmedKey: date.Now(client.Context()).Unix()})
}

func userWithPermissions(t *testing.T, client *laraveltest.Client, role string, permissions ...string) models.User {
	t.Helper()

	user := userWithRole(t, client, role)

	r, err := model.Query[models.Role]().WhereEq("name", role).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	ids, err := model.Query[models.Permission]().WhereIn("name", permissions).Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := model.Sync(client.Context(), &r, "permissions", ids); err != nil {
		t.Fatal(err)
	}

	return user
}

func createRole(t *testing.T, client *laraveltest.Client, name string) models.Role {
	t.Helper()

	role := models.Role{Name: name}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}

	return role
}

func permissionID(t *testing.T, client *laraveltest.Client, name string) int64 {
	t.Helper()

	permission, err := model.Query[models.Permission]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return permission.ID
}

func userPath(user models.User, suffix string) string {
	return fmt.Sprintf("/users/%d%s", user.ID, suffix)
}

func rolePath(role models.Role, suffix string) string {
	return fmt.Sprintf("/roles/%d%s", role.ID, suffix)
}

func TestTheUserListCanBeSearchedAndFilteredByRole(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	client.Create(factories.User, func(user *models.User) {
		user.Name = "Budi Santoso"
		user.Email = "budi@example.com"
	})
	editor := client.Create(factories.User, func(user *models.User) {
		user.Name = "Siti Rahma"
		user.Email = "siti@contoh.id"
	})
	createRole(t, client, "editor")
	if err := actions.AssignRole(client.Context(), &editor, "editor"); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/users?search=BUDI").
		AssertProp("users.total", float64(1)).
		AssertProp("users.data.0.name", "Budi Santoso").
		AssertProp("filters.search", "BUDI")

	client.ActingAs(&admin).Get("/users?search=contoh.id").AssertProp("users.data.0.name", "Siti Rahma")

	client.ActingAs(&admin).Get("/users?role=editor").
		AssertProp("users.total", float64(1)).
		AssertProp("users.data.0.name", "Siti Rahma")

	client.ActingAs(&admin).Get("/users?role=none").
		AssertProp("users.total", float64(1)).
		AssertProp("users.data.0.name", "Budi Santoso")
}
