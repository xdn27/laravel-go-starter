package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// tokenPrefix makes tokens recognizable to secret scanners and to people reading logs.
const tokenPrefix = "pat_"

// CreateAPIToken returns the plain token, which is shown to the user once and never stored.
func CreateAPIToken(ctx context.Context, user *models.User, name string, expiresAt *time.Time) (string, error) {
	plain := tokenPrefix + strings.ToLower(rand.Text())

	token := models.PersonalAccessToken{UserID: user.ID, Name: name, TokenHash: hashToken(plain), ExpiresAt: expiresAt}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

// APITokenUser is the request guard for API routes: it finds the user behind an
// "Authorization: Bearer pat_..." header.
func APITokenUser(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if !strings.HasPrefix(plain, tokenPrefix) {
		return nil, nil
	}

	now := date.Now(r)
	token, err := model.Query[models.PersonalAccessToken]().
		WhereEq("token_hash", hashToken(plain)).
		WhereGroup(func(q *model.Builder[models.PersonalAccessToken]) *model.Builder[models.PersonalAccessToken] {
			return q.WhereNull("expires_at").OrWhere("expires_at", ">", now)
		}).
		First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user, err := model.Query[models.User]().WhereNull("suspended_at").Find(r, token.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Writing on every request would turn each API call into a database write; a minute is precise enough.
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) > time.Minute {
		if err := model.Update(r, &token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	return auth.Found(&user, nil)
}

func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
