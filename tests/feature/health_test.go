package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHealthCheckResponds(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}
