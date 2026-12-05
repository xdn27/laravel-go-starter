package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func apiToken(t *testing.T, client *laraveltest.Client, user models.User, expiresAt *time.Time) string {
	t.Helper()

	plain, err := actions.CreateAPIToken(client.Context(), &user, "tes", expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	return plain
}

func TestUsersCanCreateATokenAndCallTheAPI(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)

	plain := client.ActingAs(&user).Post("/settings/api-tokens", url.Values{"name": {"Skrip laporan"}, "days": {"30"}}).
		AssertRedirect("/settings/api-tokens").
		AssertProp("tokens.0.name", "Skrip laporan").
		AssertPropMissing("tokens.0.token_hash").
		Flash[string]("token")
	if !strings.HasPrefix(plain, "pat_") {
		t.Fatalf("token = %q, want a pat_ token", plain)
	}
	client.ActingAs(&user).Get("/settings/api-tokens").AssertFlashMissing("token")
	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"token_hash": plain})

	client.NewBrowser().WithHeader("Authorization", "Bearer "+plain).Get("/api/user").
		AssertOK().
		AssertJSONPath("user.email", user.Email).
		AssertJSONPath("permissions", []any{"users.view"})

	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"user_id": user.ID, "last_used_at": nil})
}

func TestTheAPIRejectsMissingExpiredAndUnknownTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	soon := date.Now(client.Context()).Add(time.Hour)
	expiring := apiToken(t, client, user, &soon)

	api := client.NewBrowser()
	api.GetJSON("/api/user").AssertUnauthorized()
	api.WithHeader("Authorization", "Bearer pat_unknown").GetJSON("/api/user").AssertUnauthorized()
	api.WithHeader("Authorization", "Bearer "+expiring).GetJSON("/api/user").AssertOK()

	client.Travel(2 * time.Hour)
	api.WithHeader("Authorization", "Bearer "+expiring).GetJSON("/api/user").AssertUnauthorized()
}

func TestSuspendedUsersTokensStopWorking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain := apiToken(t, client, user, nil)

	if err := model.Update(client.Context(), &user, db.Values{"suspended_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}

	client.NewBrowser().WithHeader("Authorization", "Bearer "+plain).GetJSON("/api/user").AssertUnauthorized()
}

func TestUsersCanRevokeOnlyTheirOwnTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	stranger := client.Create(factories.User)
	plain := apiToken(t, client, user, nil)
	apiToken(t, client, stranger, nil)

	tokens, err := model.Query[models.PersonalAccessToken]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	mine, theirs := tokens[0], tokens[1]

	client.ActingAs(&user).Delete("/settings/api-tokens/" + strconv.FormatInt(theirs.ID, 10)).AssertNotFound()
	client.ActingAs(&user).Delete("/settings/api-tokens/" + strconv.FormatInt(mine.ID, 10)).AssertRedirect("/settings/api-tokens")

	client.NewBrowser().WithHeader("Authorization", "Bearer "+plain).GetJSON("/api/user").AssertUnauthorized()
	client.AssertDatabaseHas("personal_access_tokens", db.Values{"id": theirs.ID})
}

func TestCreatingATokenAsksForThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/settings/api-tokens", url.Values{"name": {"x"}, "days": {"30"}}).
		AssertRedirect("/confirm-password")
	client.AssertDatabaseCount("personal_access_tokens", 0)
}

func TestTokenExpiryMustBeOneOfTheOptions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	confirmPassword(client)

	client.ActingAs(&user).Post("/settings/api-tokens", url.Values{"name": {"x"}, "days": {"7"}}).AssertInvalid("days")
}
