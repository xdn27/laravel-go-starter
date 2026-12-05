package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Loggable events are recorded in the activity log, with the logged-in user as the actor.
type Loggable interface {
	Activity() (action, description string)
}

func RecordActivity(ctx context.Context, e Loggable) error {
	action, description := e.Activity()
	activity := models.Activity{Action: action, Description: description}

	if user := models.CurrentUser(ctx); user != nil {
		activity.UserID = &user.ID
	}

	return model.Create(ctx, &activity)
}
