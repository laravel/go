package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestOnlySignedInUsersCanSubscribeToTheExampleChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "app",
		"REVERB_APP_KEY":       "key",
		"REVERB_APP_SECRET":    "secret",
	}))
	user := client.Create(factories.User)
	subscription := url.Values{"socket_id": {"123.456"}, "channel_name": {"private-example-channel"}}

	client.Post("/broadcasting/auth", subscription).AssertForbidden()
	client.ActingAs(&user).Post("/broadcasting/auth", subscription).AssertOK()
}
