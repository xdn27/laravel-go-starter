package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	PermissionViewUsers    = "users.view"
	PermissionCreateUsers  = "users.create"
	PermissionUpdateUsers  = "users.update"
	PermissionSuspendUsers = "users.suspend"
	PermissionDeleteUsers  = "users.delete"

	PermissionImpersonateUsers = "users.impersonate"
	PermissionViewRoles        = "roles.view"
	PermissionCreateRoles      = "roles.create"
	PermissionUpdateRoles      = "roles.update"
	PermissionDeleteRoles      = "roles.delete"

	PermissionViewActivities = "activities.view"

	PermissionManageFeatures = "features.manage"
)

// Permissions lists every permission the application checks; permission:sync writes them to the database.
var Permissions = []Permission{
	{Name: PermissionViewUsers, Description: "Melihat daftar pengguna"},
	{Name: PermissionCreateUsers, Description: "Mengundang pengguna baru"},
	{Name: PermissionUpdateUsers, Description: "Mengubah data dan role pengguna"},
	{Name: PermissionSuspendUsers, Description: "Menonaktifkan dan mengaktifkan kembali pengguna"},
	{Name: PermissionDeleteUsers, Description: "Menghapus pengguna"},
	{Name: PermissionImpersonateUsers, Description: "Masuk sebagai pengguna lain untuk membantu mereka"},
	{Name: PermissionViewRoles, Description: "Melihat daftar role"},
	{Name: PermissionCreateRoles, Description: "Membuat role baru"},
	{Name: PermissionUpdateRoles, Description: "Mengubah role dan permission-nya"},
	{Name: PermissionDeleteRoles, Description: "Menghapus role"},
	{Name: PermissionViewActivities, Description: "Melihat log aktivitas admin"},
	{Name: PermissionManageFeatures, Description: "Menyalakan dan mematikan fitur aplikasi"},
}

type Permission struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func HasPermission(name string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		names, err := PermissionsOf(ctx, user)
		if err != nil {
			return err
		}

		if !slices.Contains(names, name) {
			return auth.Deny("Anda tidak memiliki izin untuk melakukan tindakan ini.")
		}

		return nil
	}
}

func PermissionsOf(ctx context.Context, user *User) ([]string, error) {
	isAdmin, err := HasRole(ctx, user, AdminRole)
	if err != nil {
		return nil, err
	}

	permissions := model.Query[Permission]()
	if !isAdmin {
		permissions = permissions.WhereRelationEq("roles.users", "id", user.ID)
	}

	return permissions.OrderBy("name").Pluck[string](ctx, "name")
}
