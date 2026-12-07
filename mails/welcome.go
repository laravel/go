package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

type Welcome struct {
	User    models.User
	AppName string
}

func (m Welcome) Envelope() mail.Envelope {
	return mail.Envelope{
		Subject: "Welcome to " + m.AppName + "!",
	}
}

func (m Welcome) Content() mail.Content {
	return mail.Content{
		Markdown: "mails/welcome",
		With: map[string]any{
			"user":    m.User,
			"appName": m.AppName,
		},
	}
}
