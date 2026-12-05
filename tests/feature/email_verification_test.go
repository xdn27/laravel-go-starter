package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestRegistrationSendsAVerificationEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Taylor Otwell"},
		"email":                 {"taylor@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/dashboard")

	if sent := emails.Queued[mails.VerifyEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail")
	client.ActingAs(&user).From("/email/verify").Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify")

	sent := emails.Queued[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Fatal("expected the email to be verified")
	}
}

func TestATamperedVerificationLinkRedirectsToTheNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify/1/not-a-hash").
		AssertRedirect("/email/verify").
		AssertFlash("error", "Link verifikasi sudah kedaluwarsa atau tidak valid. Silakan minta link baru.")
}

func TestUnverifiedUsersCannotManageUsersOrRoles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.AdminRole)
	if err := model.Update(client.Context(), &admin, db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/users").AssertRedirect("/email/verify")
	client.ActingAs(&admin).Get("/dashboard").AssertOK()
}

func verificationDisabled(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"EMAIL_VERIFICATION_ENABLED": "false"}))
}

func TestDisablingVerificationSkipsTheEmailOnRegistration(t *testing.T) {
	client := verificationDisabled(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Taylor Otwell"},
		"email":                 {"taylor@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/dashboard")

	emails.AssertNotSent[mails.VerifyEmail]()
	client.Get("/dashboard").AssertProp("features.emailVerification", false)
}

func TestDisablingVerificationOpensAdminPagesToUnverifiedUsers(t *testing.T) {
	client := verificationDisabled(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, models.AdminRole)
	if err := model.Update(client.Context(), &admin, db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&admin).Get("/email/verify").AssertRedirect("/dashboard")
	client.ActingAs(&admin).Post("/email/verification-notification", nil).AssertRedirect("/dashboard")
	emails.AssertNothingSent()
}

func TestVerificationIsEnabledByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertProp("features.emailVerification", true)
}

func TestTheVerifyEmailCommandVerifiesGivenUsers(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User.State(factories.Unverified))
	second := client.Create(factories.User.State(factories.Unverified))

	client.Command("user:verify-email " + strings.ToUpper(first.Email) + " nobody@example.com").
		AssertSuccessful().
		AssertErrorOutputContains("No user has the email nobody@example.com.").
		AssertErrorOutputContains("Verified 1 email addresses.")

	client.AssertDatabaseMissing("users", db.Values{"id": first.ID, "email_verified_at": nil})
	client.AssertDatabaseHas("users", db.Values{"id": second.ID, "email_verified_at": nil})
}

func TestTheVerifyEmailCommandCanVerifyEveryone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User.State(factories.Unverified))
	client.Create(factories.User.State(factories.Unverified))
	client.Create(factories.User)

	client.Command("user:verify-email --all").AssertSuccessful().AssertErrorOutputContains("Verified 2 email addresses.")

	client.AssertDatabaseMissing("users", db.Values{"email_verified_at": nil})
}

func TestTheVerifyEmailCommandNeedsAnEmailOrAll(t *testing.T) {
	client := tests.New(t)

	client.Command("user:verify-email").AssertFailed()
}
