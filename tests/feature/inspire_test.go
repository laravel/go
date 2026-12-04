package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/inspiring"

	"app/tests"
)

func TestTheInspireCommandPrintsAQuote(t *testing.T) {
	client := tests.New(t)

	result := client.Command("inspire").AssertSuccessful()

	if quote := strings.TrimSpace(result.Stdout); !slices.Contains(inspiring.Quotes(), quote) {
		t.Errorf("inspire printed %q, want one of the inspiring quotes", quote)
	}
}
