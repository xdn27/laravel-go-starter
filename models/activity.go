package models

import (
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Activity struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// ActivityFilters narrows the activity log by who acted, what they did, and when (dates as 2006-01-02).
type ActivityFilters struct {
	UserID int64  `json:"user_id"`
	Action string `json:"action"`
	From   string `json:"from"`
	To     string `json:"to"`
}

func (f *ActivityFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.To, rule.DateFormat(time.DateOnly)),
	)
}

func (f ActivityFilters) Query() *model.Builder[Activity] {
	return model.Query[Activity]().
		When(f.UserID != 0, func(q *model.Builder[Activity]) *model.Builder[Activity] {
			return q.WhereEq("user_id", f.UserID)
		}).
		When(f.Action != "", func(q *model.Builder[Activity]) *model.Builder[Activity] {
			return q.WhereEq("action", f.Action)
		}).
		When(f.From != "", func(q *model.Builder[Activity]) *model.Builder[Activity] {
			return q.WhereDate("created_at", ">=", f.From)
		}).
		When(f.To != "", func(q *model.Builder[Activity]) *model.Builder[Activity] {
			return q.WhereDate("created_at", "<=", f.To)
		})
}

func (f ActivityFilters) Values() url.Values {
	values := url.Values{"action": {f.Action}, "from": {f.From}, "to": {f.To}}
	if f.UserID != 0 {
		values.Set("user_id", strconv.FormatInt(f.UserID, 10))
	}

	return values
}
