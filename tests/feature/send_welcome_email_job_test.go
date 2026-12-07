package feature_test

import (
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/tests"
)

func TestSendWelcomeEmailSendsToUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)

	client.Attempt(jobs.SendWelcomeEmail{User: user}).AssertSucceeded()

	emails.AssertSent(func(m mails.Welcome, email mail.Email) bool {
		return email.HasTo(user.Email) && m.User.ID == user.ID
	})
}

func TestSendWelcomeEmailIncludesUserName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)

	client.Attempt(jobs.SendWelcomeEmail{User: user}).AssertSucceeded()

	emails.AssertSent(func(m mails.Welcome, _ mail.Email) bool {
		return m.User.Name == user.Name
	})
}
