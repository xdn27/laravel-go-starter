package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminChangesAreRecordedInTheActivityLog(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)
	viewUsers := permissionID(t, client, models.PermissionViewUsers)

	client.ActingAs(&admin).PostJSON("/roles", map[string]any{"name": "editor", "permission_ids": []int64{viewUsers}}).
		AssertRedirect("/roles")

	client.AssertDatabaseHas("activities", db.Values{
		"user_id":     admin.ID,
		"action":      "role.created",
		"description": "Membuat role editor dengan permission: users.view",
	})

	editor := createRole(t, client, "writer")
	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": user.Name, "email": user.Email, "role_ids": []int64{editor.ID}})

	client.AssertDatabaseHas("activities", db.Values{
		"user_id":     admin.ID,
		"action":      "user.updated",
		"description": "Mengubah pengguna " + user.Name + " (" + user.Email + "), role: writer",
	})

	client.ActingAs(&admin).DeleteJSON(rolePath(editor, ""))
	client.AssertDatabaseHas("activities", db.Values{"action": "role.deleted", "description": "Menghapus role writer"})

	client.ActingAs(&admin).Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("activities.total", float64(3)).
		AssertProp("activities.data.0.action", "role.deleted").
		AssertProp("activities.data.0.user.name", admin.Name)
}

func TestTheActivityLogRequiresPermission(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)

	client.ActingAs(&viewer).Get("/activities").AssertForbidden()
}

func activity(t *testing.T, client *laraveltest.Client, user *models.User, action, description string, at time.Time) {
	t.Helper()

	a := models.Activity{Action: action, Description: description, CreatedAt: at, UpdatedAt: at}
	if user != nil {
		a.UserID = &user.ID
	}
	if err := model.Create(client.Context(), &a); err != nil {
		t.Fatal(err)
	}
}

func TestTheActivityLogCanBeFiltered(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	other := client.Create(factories.User)
	activity(t, client, &admin, "role.created", "Membuat role editor", time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))
	activity(t, client, &other, "user.deleted", "Menghapus pengguna Budi", time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC))
	activity(t, client, &admin, "user.deleted", "Menghapus pengguna Siti", time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	client.ActingAs(&admin).Get("/activities").
		AssertProp("activities.total", float64(3)).
		AssertProp("actions", []any{"role.created", "user.deleted"}).
		AssertProp("actors.0.name", admin.Name)

	client.ActingAs(&admin).Get("/activities?action=user.deleted").AssertProp("activities.total", float64(2))
	client.ActingAs(&admin).Get(fmt.Sprintf("/activities?user_id=%d", admin.ID)).AssertProp("activities.total", float64(2))
	client.ActingAs(&admin).Get("/activities?from=2026-11-10&to=2026-11-30").
		AssertProp("activities.total", float64(1)).
		AssertProp("activities.data.0.description", "Menghapus pengguna Budi")

	client.ActingAs(&admin).Get("/activities?action=user.deleted&from=bukan-tanggal").
		AssertOK().
		AssertProp("activities.total", float64(2)).
		AssertProp("filters.from", "")
}

func TestTheActivityLogCanBeExportedAsCSV(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	activity(t, client, &admin, "role.created", "Membuat role editor", time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))
	activity(t, client, nil, "user.deleted", "=HYPERLINK(\"http://evil\")", time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC))
	activity(t, client, &admin, "user.updated", "Tidak ikut filter", time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC))

	client.ActingAs(&admin).Get("/activities/export?to=2026-11-02").
		AssertOK().
		AssertDownload("aktivitas-"+date.Now(client.Context()).Format("2006-01-02")+".csv").
		AssertSeeInOrder("Waktu,Pelaku", admin.Name, "role.created", "Pengguna terhapus", `'=HYPERLINK`).
		AssertDontSee("Tidak ikut filter")
}

func TestExportingActivitiesRequiresPermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/activities/export").AssertForbidden()
}
