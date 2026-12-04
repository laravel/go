package feature_test

import (
	"testing"

	"app/tests"
)

func TestAMissingPageRendersTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertInertia("Error").AssertProp("error.status", 404)
}
