package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestMigrateRollbackReversesTheLastStep(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Command("migrate:rollback --step=1 --force").
		AssertSuccessful().
		AssertErrorOutputContains("Rolling back `0001_01_01_000002_create_jobs_table`").
		AssertErrorOutputContains("1 migration rolled back.")

	assertTable(t, ctx, "jobs", false)
	assertTable(t, ctx, "users", true)
	assertTable(t, ctx, "cache", true)
}

func TestMigrateRollbackReversesTheLastBatch(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Command("migrate:rollback --force").
		AssertSuccessful().
		AssertErrorOutputContains("3 migrations rolled back.")

	assertTable(t, ctx, "users", false)
	assertTable(t, ctx, "sessions", false)
	assertTable(t, ctx, "cache", false)
	assertTable(t, ctx, "jobs", false)
}

func TestMigrateRollbackReportsWhenNothingRan(t *testing.T) {
	client := tests.New(t)

	client.Command("migrate:rollback --force").AssertSuccessful()
	client.Command("migrate:rollback --force").
		AssertSuccessful().
		AssertErrorOutputContains("Nothing to roll back.")
}

func assertTable(t *testing.T, ctx context.Context, table string, want bool) {
	t.Helper()

	has, err := db.From(ctx).Schema().HasTable(ctx, table)
	if err != nil {
		t.Fatalf("checking table %q: %v", table, err)
	}
	if has != want {
		t.Fatalf("table %q exists = %v, want %v", table, has, want)
	}
}
