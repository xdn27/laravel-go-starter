package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/services"
)

func SendResetLink(r *web.Request, email string) error {
	return auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.ResetPassword{Name: user.Name, URL: link})
	})
}

func SendInvitation(r *web.Request, email string) error {
	return auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.Invitation{Name: user.Name, URL: link})
	})
}

func SendVerificationLink(r *web.Request, user *models.User) error {
	if !services.From(r).EmailVerification {
		return nil
	}

	return auth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.VerifyEmail{Name: user.Name, URL: link})
	})
}
