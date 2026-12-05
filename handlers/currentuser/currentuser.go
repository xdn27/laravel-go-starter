package currentuser

import (
	"go.laravel.com/web"

	"app/models"
)

// Show returns the user behind the API token, with their permissions, so clients can adapt their UI.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	permissions, err := models.PermissionsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"user": user, "permissions": permissions})
}
