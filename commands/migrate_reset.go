package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/str"

	"app/database/migrations"
)

// MigrateReset rolls back every migration that has run.
type MigrateReset struct {
	force    bool
	database string
}

func (*MigrateReset) Name() string        { return "migrate:reset" }
func (*MigrateReset) Description() string { return "Roll back all database migrations" }

func (m *MigrateReset) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&m.force, "force", false, "Run without asking in production")
	flags.StringVar(&m.database, "database", "", "Reset the connection with this `name`, instead of the default database")
}

func (m *MigrateReset) Run(ctx context.Context, c *console.Console) error {
	if err := confirmInProduction(ctx, c, m.force); err != nil {
		return err
	}
	ctx = withDatabase(ctx, m.database)

	rolled, err := migrations.Reset(ctx, migrations.All, func(name string) {
		c.Step("Rolling back `" + name + "`...")
	})
	switch {
	case err != nil:
		return err
	case rolled == 0:
		c.Info("Nothing to roll back.")
	default:
		c.Successf("%d %s rolled back.", rolled, str.Plural("migration", rolled))
	}

	return nil
}
