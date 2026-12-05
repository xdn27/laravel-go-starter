package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type listedSession struct {
	Key     string `json:"key"`
	Current bool   `json:"current"`
}

func databaseSessions(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
}

func sessionsOn(client *laraveltest.Client) []listedSession {
	return client.Get("/settings/sessions").AssertOK().Prop[[]listedSession]("sessions")
}

func logIn(client *laraveltest.Client, user models.User, remember bool) {
	values := url.Values{"email": {user.Email}, "password": {"password"}}
	if remember {
		values.Set("remember", "1")
	}
	client.Post("/login", values).AssertAuthenticated()
}

func TestUsersSeeOnlyTheirOwnSessions(t *testing.T) {
	client := databaseSessions(t)
	user := client.Create(factories.User)
	logIn(client.NewBrowser(), client.Create(factories.User), false)
	logIn(client, user, false)

	client.Get("/settings/sessions").
		AssertInertia("Settings/Sessions").
		AssertProp("supported", true).
		AssertPropMissing("sessions.0.id")

	sessions := sessionsOn(client)
	if len(sessions) != 1 || !sessions[0].Current {
		t.Fatalf("sessions = %+v, want only the current one", sessions)
	}
}

func TestUsersCanLogOutASingleOtherSession(t *testing.T) {
	client := databaseSessions(t)
	user := client.Create(factories.User)
	phone := client.NewBrowser()
	logIn(phone, user, true)
	logIn(client, user, false)
	confirmPasswordIn(client)

	var other string
	for _, session := range sessionsOn(client) {
		if !session.Current {
			other = session.Key
		}
	}

	client.Delete("/settings/sessions/" + other).AssertRedirect("/settings/sessions")

	if sessions := sessionsOn(client); len(sessions) != 1 {
		t.Fatalf("sessions = %+v, want one left", sessions)
	}
	phone.Get("/dashboard").AssertRedirect("/login")

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.RememberToken == nil || user.RememberToken != nil && *fresh.RememberToken == *user.RememberToken {
		t.Error("the remember token was not cycled")
	}
}

func TestUsersCannotLogOutTheirCurrentSessionOrSomeoneElses(t *testing.T) {
	client := databaseSessions(t)
	stranger := client.NewBrowser()
	logIn(stranger, client.Create(factories.User), false)
	strangerKey := sessionsOn(stranger)[0].Key

	logIn(client, client.Create(factories.User), false)
	confirmPasswordIn(client)
	current := sessionsOn(client)[0].Key

	client.Delete("/settings/sessions/" + current).AssertRedirect("/settings/sessions")
	client.Get("/dashboard").AssertOK()

	client.Delete("/settings/sessions/" + strangerKey).AssertNotFound()
	stranger.Get("/dashboard").AssertOK()
}

func TestTheSessionListNeedsTheDatabaseDriver(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/sessions").AssertOK().AssertProp("supported", false)
}

// confirmPasswordIn confirms the password inside the browser's own logged-in session.
func confirmPasswordIn(client *laraveltest.Client) {
	client.Post("/confirm-password", url.Values{"password": {"password"}}).AssertRedirect("/dashboard")
}
