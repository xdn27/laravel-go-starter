package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// AdminRole is the super-admin role: it holds every permission without being granted any...
const AdminRole = "admin"

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions      []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	PermissionsCount *int         `json:"permissions_count,omitzero" model:"count"`
	Users            []User       `json:"users,omitzero" model:"belongs_to_many"`
	UsersCount       *int         `json:"users_count,omitzero" model:"count"`
}

func (r *Role) IsAdmin() bool {
	return r.Name == AdminRole
}

func UpdateRole(role *Role) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if role.IsAdmin() {
			return auth.Deny("Role admin tidak dapat diubah.")
		}

		return HasPermission(PermissionUpdateRoles)(ctx, user)
	}
}

func DeleteRole(role *Role) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if role.IsAdmin() {
			return auth.Deny("Role admin tidak dapat dihapus.")
		}

		return HasPermission(PermissionDeleteRoles)(ctx, user)
	}
}

func IsLastAdmin(ctx context.Context, user *User) (bool, error) {
	admins, err := model.Query[User]().WhereRelationEq("roles", "name", AdminRole).Pluck[int64](ctx, "id")
	if err != nil {
		return false, err
	}

	return len(admins) == 1 && admins[0] == user.ID, nil
}
