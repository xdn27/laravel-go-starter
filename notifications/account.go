package notifications

import (
	"fmt"
	"strings"

	"go.laravel.com/notification"

	"app/mails"
	"app/models"
)

type RolesChanged struct {
	Roles        []string
	DashboardURL string
}

func (n RolesChanged) Messages(user *models.User) (notification.Messages, error) {
	roles := "tanpa role"
	if len(n.Roles) > 0 {
		roles = strings.Join(n.Roles, ", ")
	}
	body := fmt.Sprintf("Administrator mengubah role Anda menjadi: %s. Menu dan halaman yang bisa Anda buka mungkin ikut berubah.", roles)

	return notification.Messages{
		Mail: mails.Notice{
			Subject: "Role Anda diperbarui", Name: user.Name, Body: body,
			ActionText: "Buka dashboard", ActionURL: n.DashboardURL,
		},
		Channels: []any{InApp{Title: "Role Anda diperbarui", Body: body, URL: n.DashboardURL}},
	}, nil
}

// AccountSuspended goes by email only: a suspended user can no longer log in to read their inbox.
type AccountSuspended struct{}

func (AccountSuspended) Messages(user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mails.Notice{
			Subject: "Akun Anda dinonaktifkan",
			Name:    user.Name,
			Body:    "Administrator menonaktifkan akun Anda, sehingga Anda tidak bisa masuk untuk sementara. Hubungi administrator jika menurut Anda ini sebuah kesalahan.",
		},
	}, nil
}

type AccountReactivated struct {
	LoginURL string
}

func (n AccountReactivated) Messages(user *models.User) (notification.Messages, error) {
	body := "Administrator mengaktifkan kembali akun Anda. Anda sudah bisa masuk seperti biasa."

	return notification.Messages{
		Mail: mails.Notice{
			Subject: "Akun Anda aktif kembali", Name: user.Name, Body: body,
			ActionText: "Masuk", ActionURL: n.LoginURL,
		},
		Channels: []any{InApp{Title: "Akun Anda aktif kembali", Body: body}},
	}, nil
}
