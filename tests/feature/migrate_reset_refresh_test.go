package feature_test

import (
	"testing"

	"app/tests"
)

func TestMigrateResetRollsBackEveryMigration(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Command("migrate:reset --force").
		AssertSuccessful().
		AssertErrorOutputContains("3 migrations rolled back.")

	assertTable(t, ctx, "users", false)
	assertTable(t, ctx, "cache", false)
	assertTable(t, ctx, "jobs", false)
}

func TestMigrateRefreshReplaysMigrations(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Command("migrate:refresh --force").
		AssertSuccessful().
		AssertErrorOutputContains("rolled back").
		AssertErrorOutputContains("ran.")

	assertTable(t, ctx, "users", true)
	assertTable(t, ctx, "cache", true)
	assertTable(t, ctx, "jobs", true)
}
