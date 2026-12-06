package feature_test

import (
	"testing"

	"app/tests"
)

func TestDBWipeDropsAllTables(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Command("db:wipe --force").
		AssertSuccessful().
		AssertErrorOutputContains("Dropped all tables successfully.")

	assertTable(t, ctx, "users", false)
	assertTable(t, ctx, "migrations", false)
}
