package apitokens

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type TokenForm struct {
	Name string `json:"name"`
	// Days until the token expires; 0 means never.
	Days int `json:"days"`
}

func (f *TokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.Max(100)),
		rule.Field(&f.Days, rule.In(0, 30, 90, 365).Message("Pilih masa berlaku yang tersedia.")),
	)
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/ApiTokens", inertia.Props{"tokens": tokens})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TokenForm]()
	if err != nil {
		return web.Fail(err)
	}

	var expiresAt *time.Time
	if form.Days > 0 {
		at := date.Now(r).AddDate(0, 0, form.Days)
		expiresAt = &at
	}

	plain, err := actions.CreateAPIToken(r, models.CurrentUser(r), form.Name, expiresAt)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", plain)

	return web.RedirectRoute("api-tokens.index")
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Find(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Token "+token.Name+" dicabut. Aplikasi yang memakainya tidak bisa mengakses API lagi.")

	return web.RedirectRoute("api-tokens.index")
}
