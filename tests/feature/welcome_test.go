package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestPagesShareTheApplicationName(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("name", "Laravel")
}
