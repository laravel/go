package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/str"

	"app/database/migrations"
)

// MigrateRollback reverses the last batch of migrations, or --step migrations.
type MigrateRollback struct {
	force    bool
	step     int
	database string
}

func (*MigrateRollback) Name() string        { return "migrate:rollback" }
func (*MigrateRollback) Description() string { return "Roll back the last database migration batch" }

func (m *MigrateRollback) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&m.force, "force", false, "Run without asking in production")
	flags.IntVar(&m.step, "step", 0, "Roll back this many `migrations` instead of the whole last batch")
	flags.StringVar(&m.database, "database", "", "Roll back on the connection with this `name`, instead of the default database")
}

func (m *MigrateRollback) Run(ctx context.Context, c *console.Console) error {
	if err := confirmInProduction(ctx, c, m.force); err != nil {
		return err
	}
	ctx = withDatabase(ctx, m.database)

	rolled, err := migrations.Rollback(ctx, migrations.All, m.step, func(name string) {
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
