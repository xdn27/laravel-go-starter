package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// SocialProviders lists the social login providers whose credentials are configured...
	SocialProviders []string

	// EmailVerification turns email verification on: sending links and requiring a verified email for admin pages...
	EmailVerification bool

	// PasswordTimeout is how long a password confirmation lasts before sensitive actions ask again.
	PasswordTimeout time.Duration

	// TwoFactorRequiredForAdmins keeps admins out of admin pages until they turn on two-factor authentication.
	TwoFactorRequiredForAdmins bool
}

func New(env *config.Env, app *laravel.App) Services {
	var providers []string
	for _, provider := range []string{"google", "github", "microsoft"} {
		if env.String(strings.ToUpper(provider)+"_CLIENT_ID", "") != "" {
			providers = append(providers, provider)
		}
	}

	return Services{
		SocialProviders:   providers,
		EmailVerification: env.Bool("EMAIL_VERIFICATION_ENABLED", true),
		PasswordTimeout:   time.Duration(env.Int("PASSWORD_TIMEOUT", 15)) * time.Minute,

		TwoFactorRequiredForAdmins: env.Bool("TWO_FACTOR_REQUIRED_FOR_ADMINS", false),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
