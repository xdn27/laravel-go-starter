package browsersessions

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

type sessionRow struct {
	ID           string    `db:"id"`
	IPAddress    *string   `db:"ip_address"`
	UserAgent    *string   `db:"user_agent"`
	LastActivity time.Time `db:"last_activity"`
}

// Device is a session as the user sees it. Key stands in for the session ID, which is a credential
// and never leaves the server.
type Device struct {
	Key        string    `json:"key"`
	Browser    string    `json:"browser"`
	Platform   string    `json:"platform"`
	Mobile     bool      `json:"mobile"`
	IPAddress  string    `json:"ip_address"`
	LastActive time.Time `json:"last_active"`
	Current    bool      `json:"current"`
}

func Index(r *web.Request) *web.Response {
	if !supported(r) {
		return inertia.Render("Settings/Sessions", inertia.Props{
			"supported":   false,
			"sessions":    []Device{},
			"hasPassword": models.CurrentUser(r).HasPassword(),
		})
	}

	user := models.CurrentUser(r)
	rows, err := sessionsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	devices := make([]Device, len(rows))
	for i, row := range rows {
		devices[i] = Device{
			Key:        key(row.ID),
			IPAddress:  deref(row.IPAddress),
			LastActive: row.LastActivity,
			Current:    row.ID == r.Session().ID(),
		}
		devices[i].Browser, devices[i].Platform, devices[i].Mobile = describe(deref(row.UserAgent))
	}

	return inertia.Render("Settings/Sessions", inertia.Props{
		"supported":   true,
		"sessions":    devices,
		"hasPassword": user.HasPassword(),
	})
}

func Destroy(r *web.Request) *web.Response {
	if !supported(r) {
		return web.Abort(404)
	}

	user := models.CurrentUser(r)
	rows, err := sessionsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	for _, row := range rows {
		if key(row.ID) != r.PathValue("session") {
			continue
		}
		if row.ID == r.Session().ID() {
			inertia.Flash(r, "error", "Gunakan tombol Keluar untuk mengakhiri sesi ini.")

			return web.RedirectRoute("sessions.index")
		}

		if _, err := table(r).Where("id", "=", row.ID).Delete(onSessionConnection(r)); err != nil {
			return web.Fail(err)
		}
		// Without a fresh remember token, the device's "remember me" cookie would log it straight back in.
		if err := model.Update(r, user, db.Values{"remember_token": str.Random(60)}); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "success", "Perangkat telah dikeluarkan.")

		return web.RedirectRoute("sessions.index")
	}

	return web.Abort(404)
}

func supported(r *web.Request) bool {
	return config.From(r).Session.Driver == "database"
}

func table(ctx context.Context) *db.Query {
	return db.Table(cmp.Or(config.From(ctx).Session.Table, "sessions"))
}

// onSessionConnection points ctx at SESSION_CONNECTION, where the session store keeps its table.
func onSessionConnection(ctx context.Context) context.Context {
	if name := config.From(ctx).Session.Connection; name != "" {
		return db.Connection(ctx, name)
	}

	return ctx
}

func sessionsOf(ctx context.Context, user *models.User) ([]sessionRow, error) {
	return table(ctx).
		Select("id", "ip_address", "user_agent", "last_activity").
		Where("user_id", "=", user.ID).
		OrderByDesc("last_activity").
		Get[sessionRow](onSessionConnection(ctx))
}

func key(id string) string {
	sum := sha256.Sum256([]byte(id))

	return hex.EncodeToString(sum[:12])
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
