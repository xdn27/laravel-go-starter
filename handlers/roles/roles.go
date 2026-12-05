package roles

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/rules"
)

type RoleForm struct {
	Name          string  `json:"name" transform:"lowercase"`
	PermissionIDs []int64 `json:"permission_ids"`

	role *models.Role
}

func (f *RoleForm) Rules() validation.Rules {
	unique := rules.Unique[models.Role]()
	if f.role != nil {
		unique = unique.Ignore(f.role)
	}

	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.Max(255), rules.NotIn(models.AdminRole), unique),
		rule.Field(&f.PermissionIDs, rules.MaxItems(len(models.Permissions)), rule.Each(rules.Exists[models.Permission]())),
	)
}

func Index(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().WithCount("users", "permissions").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	can := map[string]bool{}
	for action, permission := range map[string]string{
		"create": models.PermissionCreateRoles,
		"update": models.PermissionUpdateRoles,
		"delete": models.PermissionDeleteRoles,
	} {
		if can[action], err = auth.Can(r, models.HasPermission(permission)); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Roles/Index", inertia.Props{"roles": roles, "can": can})
}

func Create(r *web.Request) *web.Response {
	permissions, err := allPermissions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Create", inertia.Props{"permissions": permissions})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &role, "permissions", form.PermissionIDs); err != nil {
			return err
		}

		names, err := permissionNames(ctx, form.PermissionIDs)
		if err != nil {
			return err
		}

		return event.Dispatch(ctx, events.RoleCreated{Role: role.Name, Permissions: names})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Role "+role.Name+" berhasil dibuat.")

	return web.RedirectRoute("roles.index")
}

func Edit(r *web.Request) *web.Response {
	role, err := model.Query[models.Role]().With("permissions").Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateRole(&role)); err != nil {
		return web.Fail(err)
	}

	permissions, err := allPermissions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Edit", inertia.Props{"role": role, "permissions": permissions})
}

func Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateRole(&role)); err != nil {
		return web.Fail(err)
	}

	form := RoleForm{role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role.Name = form.Name
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &role); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &role, "permissions", form.PermissionIDs); err != nil {
			return err
		}

		names, err := permissionNames(ctx, form.PermissionIDs)
		if err != nil {
			return err
		}

		return event.Dispatch(ctx, events.RoleUpdated{Role: role.Name, Permissions: names})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Role "+role.Name+" berhasil diperbarui.")

	return web.RedirectRoute("roles.index")
}

func Destroy(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteRole(&role)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &role); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.RoleDeleted{Role: role.Name})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Role "+role.Name+" berhasil dihapus.")

	return web.RedirectRoute("roles.index")
}

func permissionNames(ctx context.Context, ids []int64) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return model.Query[models.Permission]().WhereIn("id", ids).OrderBy("name").Pluck[string](ctx, "name")
}

func allPermissions(r *web.Request) ([]models.Permission, error) {
	return model.Query[models.Permission]().OrderBy("name").Get(r)
}
