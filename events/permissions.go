package events

import (
	"fmt"
	"strings"
)

type RoleCreated struct {
	Role        string
	Permissions []string
}

func (e RoleCreated) Activity() (string, string) {
	return "role.created", fmt.Sprintf("Membuat role %s dengan permission: %s", e.Role, list(e.Permissions))
}

type RoleUpdated struct {
	Role        string
	Permissions []string
}

func (e RoleUpdated) Activity() (string, string) {
	return "role.updated", fmt.Sprintf("Mengubah role %s, permission sekarang: %s", e.Role, list(e.Permissions))
}

type RoleDeleted struct {
	Role string
}

func (e RoleDeleted) Activity() (string, string) {
	return "role.deleted", "Menghapus role " + e.Role
}

type UserInvited struct {
	User  string
	Email string
}

func (e UserInvited) Activity() (string, string) {
	return "user.invited", fmt.Sprintf("Mengundang %s (%s)", e.User, e.Email)
}

type UserSuspended struct {
	User string
}

func (e UserSuspended) Activity() (string, string) {
	return "user.suspended", "Menonaktifkan " + e.User
}

type UserReactivated struct {
	User string
}

func (e UserReactivated) Activity() (string, string) {
	return "user.reactivated", "Mengaktifkan kembali " + e.User
}

type UserUpdated struct {
	User  string
	Email string
	Roles []string
}

func (e UserUpdated) Activity() (string, string) {
	return "user.updated", fmt.Sprintf("Mengubah pengguna %s (%s), role: %s", e.User, e.Email, list(e.Roles))
}

type UserDeleted struct {
	User  string
	Email string
}

func (e UserDeleted) Activity() (string, string) {
	return "user.deleted", fmt.Sprintf("Menghapus pengguna %s (%s)", e.User, e.Email)
}

type ImpersonationStarted struct {
	User  string
	Email string
}

func (e ImpersonationStarted) Activity() (string, string) {
	return "impersonation.started", fmt.Sprintf("Mulai masuk sebagai %s (%s)", e.User, e.Email)
}

type ImpersonationEnded struct {
	User  string
	Email string
}

func (e ImpersonationEnded) Activity() (string, string) {
	return "impersonation.ended", fmt.Sprintf("Selesai masuk sebagai %s (%s)", e.User, e.Email)
}

type FeatureToggled struct {
	Feature string
	Active  bool
}

func (e FeatureToggled) Activity() (string, string) {
	if e.Active {
		return "feature.activated", "Menyalakan fitur " + e.Feature
	}

	return "feature.deactivated", "Mematikan fitur " + e.Feature
}

func list(names []string) string {
	if len(names) == 0 {
		return "(tidak ada)"
	}

	return strings.Join(names, ", ")
}
