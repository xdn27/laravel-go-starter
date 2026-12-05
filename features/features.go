// Package features defines the application's feature flags.
package features

import (
	"context"

	"go.laravel.com/feature"
)

// Registration lets anyone create an account, by form or by social login. Turned off, the app is
// invite-only: admins add people from the user list.
var Registration = feature.Define("registration", func(context.Context, feature.Global) (bool, error) {
	return true, nil
})

var All = []feature.Definition{Registration}

// Toggle is an application-wide flag admins may switch on the features page.
type Toggle struct {
	Flag        *feature.Flag[feature.Global, bool]
	Label       string
	Description string
}

var Toggles = []Toggle{
	{
		Flag:        Registration,
		Label:       "Pendaftaran terbuka",
		Description: "Siapa pun bisa membuat akun, lewat formulir atau login sosial. Jika dimatikan, hanya pengguna yang diundang admin yang bisa bergabung.",
	},
}

func FindToggle(name string) (Toggle, bool) {
	for _, toggle := range Toggles {
		if toggle.Flag.Name() == name {
			return toggle, true
		}
	}

	return Toggle{}, false
}
