package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestTheDatabaseSeederCreatesTheTestUser(t *testing.T) {
	client := tests.New(t)

	client.Seed("database").AssertDatabaseHas("users", db.Values{"email": "test@example.com"})
}
