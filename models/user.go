package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/feature"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	SuspendedAt     *time.Time       `json:"suspended_at"`
	AvatarPath      *string          `json:"avatar_path"`
	Provider        *social.Provider `json:"provider"`
	ProviderID      *string          `json:"-"`

	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"two_factor_confirmed_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

// Users keeps suspended accounts out: their sessions end on their next request...
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereNull("suspended_at").Find(ctx, id)

	return auth.Found(&user, err)
}

// FeatureScope stores per-user feature flag values under this user.
func (u *User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}

// InboxUserID routes in-app notifications to this user's inbox.
func (u User) InboxUserID() int64 {
	return u.ID
}

// HasTwoFactor reports whether the user finished setting up an authenticator app. A secret without a
// confirmation is a setup in progress and does not guard logins yet.
func (u User) HasTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt != nil
}

func (u User) HasPassword() bool {
	return u.Password != nil
}

func (u User) IsSuspended() bool {
	return u.SuspendedAt != nil
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func UpdateUser(target *User) auth.Ability[User] {
	return manageUser(target, PermissionUpdateUsers, "mengubah")
}

func SuspendUser(target *User) auth.Ability[User] {
	return manageUser(target, PermissionSuspendUsers, "menonaktifkan")
}

func DeleteUser(target *User) auth.Ability[User] {
	return manageUser(target, PermissionDeleteUsers, "menghapus")
}

// ImpersonateUser never allows taking over an admin, not even for other admins: an admin's session
// could change roles and permissions in their name.
func ImpersonateUser(target *User) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == target.ID {
			return auth.Deny("Anda sudah masuk sebagai diri sendiri.")
		}
		if target.IsSuspended() {
			return auth.Deny("Pengguna yang dinonaktifkan tidak bisa dimasuki.")
		}

		targetIsAdmin, err := HasRole(ctx, target, AdminRole)
		if err != nil {
			return err
		}
		if targetIsAdmin {
			return auth.Deny("Anda tidak dapat masuk sebagai admin.")
		}

		return HasPermission(PermissionImpersonateUsers)(ctx, user)
	}
}

// manageUser keeps admins from acting on their own account here, and non-admins from taking over an admin's...
func manageUser(target *User, permission, action string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == target.ID {
			return auth.Deny("Anda tidak dapat " + action + " akun Anda sendiri dari halaman ini.")
		}

		targetIsAdmin, err := HasRole(ctx, target, AdminRole)
		if err != nil {
			return err
		}
		if targetIsAdmin {
			userIsAdmin, err := HasRole(ctx, user, AdminRole)
			if err != nil {
				return err
			}
			if !userIsAdmin {
				return auth.Deny("Hanya admin yang dapat " + action + " admin lain.")
			}
		}

		return HasPermission(permission)(ctx, user)
	}
}

func HasRole(ctx context.Context, user *User, role string) (bool, error) {
	return model.Query[Role]().WhereEq("name", role).WhereRelationEq("users", "id", user.ID).Exists(ctx)
}
