package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSensitivePagesAskForThePasswordAndReturnAfterwards(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	client.WithSession(map[string]any{})

	client.ActingAs(&admin).Get("/users/create").AssertRedirect("/confirm-password")
	client.ActingAs(&admin).Get("/confirm-password").AssertOK().AssertInertia("Auth/ConfirmPassword")

	client.ActingAs(&admin).Post("/confirm-password", url.Values{"password": {"wrong"}}).AssertInvalid("password")
	client.ActingAs(&admin).Post("/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirectContains("/users/create")

	client.ActingAs(&admin).Get("/users/create").AssertOK()
}

func TestListPagesDoNotAskForThePassword(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	client.WithSession(map[string]any{})

	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&admin).Get("/roles").AssertOK()
}

func TestPasswordConfirmationExpires(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)

	client.ActingAs(&admin).Get("/users/create").AssertOK()

	client.Travel(16 * time.Minute)
	client.ActingAs(&admin).Get("/users/create").AssertRedirect("/confirm-password")
}

func TestThePasswordTimeoutIsConfigurable(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PASSWORD_TIMEOUT": "60"}))
	admin := userWithRole(t, client, models.AdminRole)

	client.Travel(30 * time.Minute)
	client.ActingAs(&admin).Get("/users/create").AssertOK()
}

func TestJSONRequestsGetALockedResponseInsteadOfARedirect(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	user := client.Create(factories.User)
	client.WithSession(map[string]any{})

	client.ActingAs(&admin).DeleteJSON(userPath(user, "")).AssertStatus(423)
}
