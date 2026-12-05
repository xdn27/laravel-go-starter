package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password").
		AssertFlash("success", "Jika email tersebut terdaftar, kami telah mengirimkan link untuk mengatur ulang kata sandi.")

	emails.AssertQueued(func(m mails.ResetPassword, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email) &&
			email.Subject == "Atur ulang kata sandi Anda" &&
			strings.Contains(email.HTML, "Halo "+user.Name) &&
			strings.Contains(email.HTML, "Hak cipta dilindungi")
	})

	sent := emails.Queued[mails.ResetPassword]()
	if len(sent) != 1 {
		t.Fatalf("expected one reset email, got %d", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticatedAs(&user)
}

func TestUnknownEmailsGetTheSameResponseWithoutAnEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirect("/forgot-password")

	if sent := emails.Queued[mails.ResetPassword](); len(sent) != 0 {
		t.Fatalf("expected no reset email, got %d", len(sent))
	}
}

func TestAnInvalidResetLinkShowsTheExpiredPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/reset-password/not-a-token?email=" + url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("Auth/ResetLinkExpired")
}

func TestResettingWithAnInvalidTokenShowsAnIndonesianMessage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token":                 {"invalid"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalidMessage("email", "tidak valid atau sudah kedaluwarsa")
}

func TestValidationMessagesAreInIndonesian(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{"email": {"bukan-email"}, "password": {"pendek"}}).
		AssertInvalidMessage("name", "Kolom ini wajib diisi.").
		AssertInvalidMessage("email", "Masukkan alamat email yang valid.").
		AssertInvalidMessage("password", "Minimal 8 karakter.")
}
