package users

import (
	"context"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/notifications"
	"app/rules"
)

type UserForm struct {
	Name    string  `json:"name"`
	Email   string  `json:"email" transform:"lowercase"`
	RoleIDs []int64 `json:"role_ids"`

	user *models.User
}

func (f *UserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.Max(255)),
		rule.Field(&f.Email, rules.Required, rules.Email, rules.Max(255), rules.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.RoleIDs, rules.MaxItems(50), rule.Each(rules.Exists[models.Role]())),
	)
}

type NewUser struct {
	Name    string  `json:"name"`
	Email   string  `json:"email" transform:"lowercase"`
	RoleIDs []int64 `json:"role_ids"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.Max(255)),
		rule.Field(&f.Email, rules.Required, rules.Email, rules.Max(255), rules.Unique[models.User]()),
		rule.Field(&f.RoleIDs, rules.MaxItems(50), rule.Each(rules.Exists[models.Role]())),
	)
}

// NoRole filters the list to users without any role...
const NoRole = "none"

type UserFilters struct {
	Search string `json:"search"`
	Role   string `json:"role"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[UserFilters]()
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().
		With("roles").
		When(filters.Search != "", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).OrWhereLike("email", "%"+filters.Search+"%", false)
			})
		}).
		When(filters.Role == NoRole, func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.DoesntHave("roles")
		}).
		When(filters.Role != "" && filters.Role != NoRole, func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereRelationEq("roles", "name", filters.Role)
		}).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("name").Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	can := map[string]bool{}
	for action, permission := range map[string]string{
		"create":      models.PermissionCreateUsers,
		"update":      models.PermissionUpdateUsers,
		"suspend":     models.PermissionSuspendUsers,
		"delete":      models.PermissionDeleteUsers,
		"impersonate": models.PermissionImpersonateUsers,
	} {
		if can[action], err = auth.Can(r, models.HasPermission(permission)); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users":   users.Appends(url.Values{"search": {filters.Search}, "role": {filters.Role}}),
		"filters": filters,
		"roles":   roles,
		"can":     can,
	})
}

func Create(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{"roles": roles})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, str.Random(40))
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &user, "roles", form.RoleIDs); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UserInvited{User: user.Name, Email: user.Email})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SendInvitation(r, user.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Undangan telah dikirim ke "+user.Email+".")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().With("roles").Find(r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateUser(&user)); err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{"user": user, "roles": roles})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateUser(&user)); err != nil {
		return web.Fail(err)
	}

	form := UserForm{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name}
	emailChanged := form.Email != user.Email
	if emailChanged {
		values["email"] = form.Email
		values["email_verified_at"] = nil
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}

		changes, err := model.Sync(ctx, &user, "roles", form.RoleIDs)
		if err != nil {
			return err
		}

		roles, err := model.Query[models.Role]().WhereIn("id", form.RoleIDs).OrderBy("name").Pluck[string](ctx, "name")
		if err != nil {
			return err
		}

		if len(changes.Attached) > 0 || len(changes.Detached) > 0 {
			changed := notifications.RolesChanged{Roles: roles, DashboardURL: urls.To(ctx, "/dashboard")}
			if err := notification.Queue(ctx, changed, &user); err != nil {
				return err
			}
		}

		return event.Dispatch(ctx, events.UserUpdated{User: user.Name, Email: user.Email, Roles: roles})
	})
	if err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		if err := actions.SendVerificationLink(r, &user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Data "+user.Name+" berhasil diperbarui.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteUser(&user)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &user); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UserDeleted{User: user.Name, Email: user.Email})
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteAvatarFile(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", user.Name+" berhasil dihapus.")

	return web.RedirectRoute("users.index")
}
