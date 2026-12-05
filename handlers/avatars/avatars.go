package avatars

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type AvatarForm struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *AvatarForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar,
		rules.Required,
		rule.Image.Message("Pilih gambar JPEG, PNG, GIF, atau WebP."),
		rule.Max(2048).Message("Ukuran gambar maksimal 2 MB."),
	))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ReplaceAvatar(r, models.CurrentUser(r), form.Avatar); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Foto profil diperbarui.")

	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RemoveAvatar(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Foto profil dihapus.")

	return web.RedirectRoute("profile.edit")
}
