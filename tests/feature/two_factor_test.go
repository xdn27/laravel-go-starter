package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/twofactor"
)

func userWithTwoFactor(t *testing.T, client *laraveltest.Client) (models.User, string) {
	t.Helper()

	user := client.Create(factories.User)
	secret := twofactor.NewSecret()
	err := model.Update(client.Context(), &user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": []string{"aaaaa-bbbbb", "ccccc-ddddd"},
		"two_factor_confirmed_at":   date.Now(client.Context()),
	})
	if err != nil {
		t.Fatal(err)
	}

	return reload(t, client, user), secret
}

func reload(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func currentCode(t *testing.T, client *laraveltest.Client, secret string) string {
	t.Helper()

	code, err := twofactor.Code(secret, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}

	return code
}

func TestLoginAsksForTheTwoFactorCode(t *testing.T) {
	client := tests.New(t)
	user, secret := userWithTwoFactor(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge").
		AssertGuest()
	client.Get("/two-factor-challenge").AssertOK().AssertInertia("Auth/TwoFactorChallenge")

	client.Post("/two-factor-challenge", url.Values{"code": {"000000"}}).AssertInvalid("code").AssertGuest()

	client.Post("/two-factor-challenge", url.Values{"code": {currentCode(t, client, secret)}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestTwoFactorCodesWorkOnlyOnce(t *testing.T) {
	client := tests.New(t)
	user, secret := userWithTwoFactor(t, client)
	code := currentCode(t, client, secret)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	client.Post("/login", login)
	client.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertAuthenticated()

	other := client.NewBrowser()
	other.Post("/login", login)
	other.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertInvalid("code").AssertGuest()
}

func TestRecoveryCodesWorkOnceEach(t *testing.T) {
	client := tests.New(t)
	user, _ := userWithTwoFactor(t, client)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	client.Post("/login", login)
	client.Post("/two-factor-challenge", url.Values{"recovery_code": {" AAAAA-bbbbb "}}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()

	if codes := reload(t, client, user).TwoFactorRecoveryCodes.Value; len(codes) != 1 || codes[0] != "ccccc-ddddd" {
		t.Fatalf("recovery codes = %v, want only ccccc-ddddd left", codes)
	}

	other := client.NewBrowser()
	other.Post("/login", login)
	other.Post("/two-factor-challenge", url.Values{"recovery_code": {"aaaaa-bbbbb"}}).
		AssertInvalid("recovery_code").
		AssertGuest()
}

func TestTheChallengeNeedsAPendingLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
	client.Post("/two-factor-challenge", url.Values{"code": {"123456"}}).AssertRedirect("/login")
}

func TestSocialLoginAlsoAsksForTheTwoFactorCode(t *testing.T) {
	client := tests.New(t)
	user, _ := userWithTwoFactor(t, client)

	client.FakeSocial(social.GitHub, &social.Profile{ID: "gh-1", Email: user.Email, EmailVerified: true}).
		Get("/auth/github/callback").
		AssertRedirect("/two-factor-challenge").
		AssertGuest()
}

func TestUsersCanSetUpTwoFactorAuthentication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	confirmPassword(client)

	client.ActingAs(&user).Get("/settings/two-factor").
		AssertOK().
		AssertInertia("Settings/TwoFactor").
		AssertProp("enabled", false).
		AssertProp("setup", nil)

	client.ActingAs(&user).Post("/settings/two-factor", nil).AssertRedirect("/settings/two-factor")
	user = reload(t, client, user)
	secret := client.ActingAs(&user).Get("/settings/two-factor").AssertProp("enabled", false).Prop[string]("setup.secret")
	if user.HasTwoFactor() {
		t.Fatal("two-factor authentication is on before it was confirmed")
	}

	client.ActingAs(&user).Post("/settings/two-factor/confirmation", url.Values{"code": {"000000"}}).AssertInvalid("code")
	client.ActingAs(&user).Post("/settings/two-factor/confirmation", url.Values{"code": {currentCode(t, client, secret)}}).
		AssertRedirect("/settings/two-factor")

	user = reload(t, client, user)
	codes := client.ActingAs(&user).Get("/settings/two-factor").AssertProp("enabled", true).Prop[[]string]("recoveryCodes")
	if len(codes) != 8 {
		t.Fatalf("got %d recovery codes, want 8", len(codes))
	}

	client.ActingAs(&user).Post("/settings/two-factor/recovery-codes", nil).AssertRedirect("/settings/two-factor")
	if fresh := reload(t, client, user).TwoFactorRecoveryCodes.Value; fresh[0] == codes[0] {
		t.Error("the recovery codes were not regenerated")
	}
}

func TestUsersCanTurnOffTwoFactorAuthentication(t *testing.T) {
	client := tests.New(t)
	user, _ := userWithTwoFactor(t, client)
	confirmPassword(client)

	client.ActingAs(&user).Delete("/settings/two-factor").AssertRedirect("/settings/two-factor")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor_secret": nil, "two_factor_confirmed_at": nil})
}

func TestTwoFactorSettingsAskForThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/two-factor").AssertRedirect("/confirm-password")
}

func TestAdminsCanBeRequiredToUseTwoFactor(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TWO_FACTOR_REQUIRED_FOR_ADMINS": "true"}))
	admin := userWithRole(t, client, models.AdminRole)
	viewer := userWithPermissions(t, client, "viewer", models.PermissionViewUsers)

	client.ActingAs(&admin).Get("/users").AssertRedirect("/settings/two-factor")
	client.ActingAs(&viewer).Get("/users").AssertOK()

	if err := model.Update(client.Context(), &admin, db.Values{
		"two_factor_secret":       twofactor.NewSecret(),
		"two_factor_confirmed_at": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}
	admin = reload(t, client, admin)
	client.ActingAs(&admin).Get("/users").AssertOK()
}

func TestTheResetTwoFactorCommand(t *testing.T) {
	client := tests.New(t)
	user, _ := userWithTwoFactor(t, client)

	client.Command("user:reset-two-factor " + user.Email).AssertSuccessful()
	client.Command("user:reset-two-factor nobody@example.com").AssertFailed()

	if reload(t, client, user).HasTwoFactor() {
		t.Error("two-factor authentication is still on")
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}

func TestOldPendingCodesExpireWithTheirStep(t *testing.T) {
	client := tests.New(t)
	user, secret := userWithTwoFactor(t, client)
	code := currentCode(t, client, secret)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.Travel(2 * time.Minute)

	client.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertInvalid("code").AssertGuest()
}
