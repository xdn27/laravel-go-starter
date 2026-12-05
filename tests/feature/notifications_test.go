package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/notifications"
	"app/tests"
)

func TestChangingRolesNotifiesTheUser(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)
	editor := createRole(t, client, "editor")

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{"name": "Nama Baru", "email": user.Email}).
		AssertRedirect("/users")
	sent.AssertNothingSent()

	client.ActingAs(&admin).PutJSON(userPath(user, ""), map[string]any{
		"name": "Nama Baru", "email": user.Email, "role_ids": []int64{editor.ID},
	}).AssertRedirect("/users")

	user = reload(t, client, user)
	sent.AssertSentTo(&user, func(changed notificationtest.Sent[notifications.RolesChanged]) bool {
		email, ok := changed.Mailable[mails.Notice]()

		return changed.Queued && ok && email.Subject == "Role Anda diperbarui" &&
			len(changed.Notification.Roles) == 1 && changed.Notification.Roles[0] == "editor"
	})
}

func TestSuspendingAndReactivatingNotifiesTheUser(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Post(userPath(user, "/suspension"), nil)
	sent.AssertSentTo(&user, func(n notificationtest.Sent[notifications.AccountSuspended]) bool { return n.Mail != nil })

	client.ActingAs(&admin).Delete(userPath(user, "/suspension"))
	sent.AssertSentTo(&user, func(n notificationtest.Sent[notifications.AccountReactivated]) bool { return n.Mail != nil })
}

func TestTheDatabaseChannelFillsTheInbox(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	err := notification.Send(client.Context(), notifications.RolesChanged{Roles: []string{"editor"}, DashboardURL: "/dashboard"}, &user)
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("notifications", db.Values{"user_id": user.ID, "title": "Role Anda diperbarui", "url": "/dashboard", "read_at": nil})
	client.ActingAs(&user).Get("/dashboard").AssertProp("auth.unreadNotifications", float64(1))
}

func TestUsersCanReadTheirNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	stranger := client.Create(factories.User)
	link := "/settings/profile"
	withLink := inboxItem(t, client, user, &link)
	withoutLink := inboxItem(t, client, user, nil)
	strangers := inboxItem(t, client, stranger, nil)

	client.ActingAs(&user).Get("/notifications").
		AssertOK().
		AssertInertia("Notifications/Index").
		AssertProp("notifications.total", float64(2))

	client.ActingAs(&user).Get("/notifications/" + strconv.FormatInt(withLink.ID, 10)).AssertRedirect("/settings/profile")
	client.ActingAs(&user).Get("/notifications/" + strconv.FormatInt(withoutLink.ID, 10)).AssertRedirect("/notifications")
	client.AssertDatabaseMissing("notifications", db.Values{"user_id": user.ID, "read_at": nil})

	client.ActingAs(&user).Get("/notifications/" + strconv.FormatInt(strangers.ID, 10)).AssertNotFound()
}

func TestUsersCanMarkAllNotificationsRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	inboxItem(t, client, user, nil)
	inboxItem(t, client, user, nil)

	client.ActingAs(&user).Post("/notifications/read", nil).AssertRedirect("/notifications")

	client.AssertDatabaseMissing("notifications", db.Values{"read_at": nil})
	client.ActingAs(&user).Get("/dashboard").AssertProp("auth.unreadNotifications", float64(0))
}

func inboxItem(t *testing.T, client interface{ Context() context.Context }, user models.User, url *string) models.Notification {
	t.Helper()

	n := models.Notification{UserID: user.ID, Title: "Halo", Body: "Isi", URL: url}
	if err := model.Create(client.Context(), &n); err != nil {
		t.Fatal(err)
	}
	return n
}
