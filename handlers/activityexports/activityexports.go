package activityexports

import (
	"encoding/csv"
	"io"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

// Index streams the filtered activity log as CSV, oldest first, without holding it all in memory.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[models.ActivityFilters]()
	if err != nil {
		return web.Fail(err)
	}

	activities := filters.Query().With("user").LazyByID(r, 500)
	name := "aktivitas-" + date.Now(r).Format("2006-01-02") + ".csv"

	return web.StreamDownload(name, func(w io.Writer) error {
		// The byte order mark makes Excel read the file as UTF-8.
		if _, err := io.WriteString(w, "\xEF\xBB\xBF"); err != nil {
			return err
		}

		rows := csv.NewWriter(w)
		if err := rows.Write([]string{"Waktu", "Pelaku", "Email pelaku", "Aksi", "Keterangan"}); err != nil {
			return err
		}

		for activity, err := range activities {
			if err != nil {
				return err
			}

			actor, email := "Pengguna terhapus", ""
			if activity.User != nil {
				actor, email = activity.User.Name, activity.User.Email
			}

			if err := rows.Write([]string{
				activity.CreatedAt.Format(time.RFC3339),
				safe(actor),
				safe(email),
				activity.Action,
				safe(activity.Description),
			}); err != nil {
				return err
			}
		}

		rows.Flush()

		return rows.Error()
	})
}

// safe keeps spreadsheet apps from running a cell as a formula, since names and descriptions come
// from users (CSV injection).
func safe(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}

	return value
}
