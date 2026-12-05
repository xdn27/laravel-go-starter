package actions

import (
	"context"
	"crypto/subtle"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/twofactor"
)

const recoveryCodeCount = 8

// StartTwoFactorSetup gives the user a new secret and recovery codes. Logins ignore them until
// ConfirmTwoFactor proves the authenticator app holds the secret.
func StartTwoFactorSetup(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{
		"two_factor_secret":         twofactor.NewSecret(),
		"two_factor_recovery_codes": twofactor.RecoveryCodes(recoveryCodeCount),
		"two_factor_confirmed_at":   nil,
	})
}

func ConfirmTwoFactor(ctx context.Context, user *models.User, code string) (bool, error) {
	valid, err := CheckAuthenticatorCode(ctx, user, code)
	if err != nil || !valid {
		return false, err
	}

	return true, model.Update(ctx, user, db.Values{"two_factor_confirmed_at": date.Now(ctx)})
}

func DisableTwoFactor(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{
		"two_factor_secret":         nil,
		"two_factor_recovery_codes": nil,
		"two_factor_confirmed_at":   nil,
	})
}

func RegenerateRecoveryCodes(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{"two_factor_recovery_codes": twofactor.RecoveryCodes(recoveryCodeCount)})
}

// CheckAuthenticatorCode accepts each code once: someone who watched it being typed cannot reuse it
// in the seconds it stays valid.
func CheckAuthenticatorCode(ctx context.Context, user *models.User, code string) (bool, error) {
	if user.TwoFactorSecret == nil {
		return false, nil
	}

	step, ok := twofactor.Verify(user.TwoFactorSecret.Value, code, date.Now(ctx))
	if !ok {
		return false, nil
	}

	return cache.Add(ctx, fmt.Sprintf("two-factor-used:%d:%d", user.ID, step), true, 2*time.Minute)
}

// UseRecoveryCode accepts a recovery code once, then removes it, and returns how many codes are left.
func UseRecoveryCode(ctx context.Context, user *models.User, code string) (remaining int, valid bool, err error) {
	if user.TwoFactorRecoveryCodes == nil {
		return 0, false, nil
	}

	code = twofactor.NormalizeRecoveryCode(code)
	codes := user.TwoFactorRecoveryCodes.Value
	index := slices.IndexFunc(codes, func(c string) bool {
		return subtle.ConstantTimeCompare([]byte(c), []byte(code)) == 1
	})
	if index < 0 {
		return 0, false, nil
	}

	left := slices.Delete(slices.Clone(codes), index, index+1)

	return len(left), true, model.Update(ctx, user, db.Values{"two_factor_recovery_codes": left})
}
