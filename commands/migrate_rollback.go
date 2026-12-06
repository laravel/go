package commands

import (
	"context"
	"flag"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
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
	if m.database != "" {
		ctx = db.Connection(ctx, m.database)
	}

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

func confirmInProduction(ctx context.Context, c *console.Console, force bool) error {
	if force || config.From(ctx).App.Env != config.Production {
		return nil
	}

	c.Warn("The application is in production.")
	confirmed, err := c.Confirm(ctx, "Are you sure you want to run this command?", false)
	if err != nil {
		return err
	}
	if !confirmed {
		c.Info("Command cancelled.")

		return console.Exit(1)
	}

	return nil
}
