package jobs

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/mail"

	"app/mails"
	"app/models"
)

type SendWelcomeEmail struct {
	User models.User `queue:"model"`
}

func (j SendWelcomeEmail) Handle(ctx context.Context) error {
	cfg := config.From(ctx)

	return mail.To(j.User.Email).Send(ctx, mails.Welcome{
		User:    j.User,
		AppName: cfg.App.Name,
	})
}
