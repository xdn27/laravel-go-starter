package commands

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// VerifyEmail marks users' email addresses as verified without sending them a link.
type VerifyEmail struct {
	all bool
}

func (*VerifyEmail) Name() string        { return "user:verify-email" }
func (*VerifyEmail) Description() string { return "Mark users' email addresses as verified" }

func (v *VerifyEmail) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&v.all, "all", false, "Verify every user whose email isn't verified yet")
}

func (*VerifyEmail) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The email addresses to verify", Many: true},
	}
}

func (v *VerifyEmail) Run(ctx context.Context, c *console.Console) error {
	if !v.all && len(c.Args) == 0 {
		return errors.New("give at least one email address, or use --all")
	}

	emails := make([]string, len(c.Args))
	for i, email := range c.Args {
		emails[i] = strings.ToLower(email)
	}

	unverified := model.Query[models.User]().WhereNull("email_verified_at")
	if !v.all {
		missing, err := missingEmails(ctx, emails)
		if err != nil {
			return err
		}
		for _, email := range missing {
			c.Warnf("No user has the email %s.", email)
		}

		unverified = unverified.WhereIn("email", emails)
	}

	verified, err := unverified.Update(ctx, db.Values{"email_verified_at": date.Now(ctx)})
	if err != nil {
		return err
	}

	c.Successf("Verified %d email addresses.", verified)

	return nil
}

func missingEmails(ctx context.Context, emails []string) ([]string, error) {
	found, err := model.Query[models.User]().WhereIn("email", emails).Pluck[string](ctx, "email")
	if err != nil {
		return nil, err
	}

	var missing []string
	for _, email := range emails {
		if !slices.Contains(found, email) {
			missing = append(missing, email)
		}
	}

	return missing, nil
}

// ResetTwoFactor turns off two-factor authentication for a user who lost both their phone and their
// recovery codes.
type ResetTwoFactor struct{}

func (*ResetTwoFactor) Name() string { return "user:reset-two-factor" }
func (*ResetTwoFactor) Description() string {
	return "Turn off a user's two-factor authentication so they can log in with their password"
}

func (*ResetTwoFactor) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The user's email address"}}
}

func (*ResetTwoFactor) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(c.Args[0])
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no user has the email %s", email)
	}
	if err != nil {
		return err
	}

	if err := actions.DisableTwoFactor(ctx, &user); err != nil {
		return err
	}

	c.Successf("Two-factor authentication is off for %s.", email)

	return nil
}
