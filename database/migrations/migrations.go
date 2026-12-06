package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Migration is a schema change with an optional Down used by migrate:rollback.
// Register each migration in All; bootstrap converts them with DB for laravel migrate.
type Migration struct {
	Name string
	Up   func(ctx context.Context) error
	Down func(ctx context.Context) error
	// NoTransaction matches db.Migration.NoTransaction for the forward path.
	NoTransaction bool
}

// All are the application's migrations, which migrate runs in name order.
var All = []Migration{
	{Name: "0001_01_01_000000_create_users_table", Up: createUsersTable, Down: dropUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Up: createCacheTable, Down: dropCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Up: createJobsTable, Down: dropJobsTable},
}

// DB converts app migrations into the []db.Migration form laravel.Options.Migrations expects.
func DB(all []Migration) []db.Migration {
	out := make([]db.Migration, len(all))
	for i, migration := range all {
		out[i] = db.Migration{
			Name:          migration.Name,
			Run:           migration.Up,
			NoTransaction: migration.NoTransaction,
		}
	}

	return out
}
