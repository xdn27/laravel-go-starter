package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/services"
)

// VerifiedEmail requires a verified email only while EMAIL_VERIFICATION_ENABLED is on.
type VerifiedEmail struct{}

func (VerifiedEmail) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).EmailVerification {
		return next(r)
	}

	return auth.RequireVerifiedEmail{}.Handle(r, next)
}
