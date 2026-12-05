package events

import "fmt"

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
