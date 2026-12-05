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

func list(names []string) string {
	if len(names) == 0 {
		return "(tidak ada)"
	}

	return strings.Join(names, ", ")
}
