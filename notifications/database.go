// Package notifications holds the notifications users receive, and the in-app channel that stores them.
package notifications

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
)

// Notifiable receives in-app notifications in the inbox of a user ID.
type Notifiable interface {
	InboxUserID() int64
}

// InApp is a message for the in-app inbox. URL is where opening it leads, if anywhere.
type InApp struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url,omitempty"`
}

// Database stores in-app messages in the notifications table, where the bell in the navigation reads them.
var Database = notification.NewChannel("database", Notifiable.InboxUserID, store)

func store(ctx context.Context, userID int64, message InApp) error {
	n := models.Notification{UserID: userID, Title: message.Title, Body: message.Body}
	if message.URL != "" {
		n.URL = &message.URL
	}

	return model.Create(ctx, &n)
}
