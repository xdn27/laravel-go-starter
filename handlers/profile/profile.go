package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type ProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *ProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.Max(255)),
		rule.Field(&f.Email, rules.Required, rules.Email, rules.Max(255), rules.Unique[models.User]().Ignore(models.CurrentUser(r))),
	), nil
}

type DeleteAccountForm struct {
	Password string `json:"password"`
}

func (f *DeleteAccountForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rules.Required, rules.CurrentPassword))
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Settings/Profile", inertia.Props{"hasPassword": models.CurrentUser(r).HasPassword()})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	values := db.Values{"name": form.Name}
	emailChanged := form.Email != user.Email
	if emailChanged {
		values["email"] = form.Email
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		if err := actions.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Profil berhasil diperbarui.")

	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasPassword() {
		if _, err := r.Validate[DeleteAccountForm](); err != nil {
			return web.Fail(err)
		}
	}

	lastAdmin, err := models.IsLastAdmin(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if lastAdmin {
		return web.Invalid("password", "Anda adalah admin terakhir. Berikan role admin ke pengguna lain sebelum menghapus akun.")
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteAvatarFile(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
