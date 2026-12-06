package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/event"
	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/database/migrations"
	"app/database/seeders"
)

// MigrateRefresh rolls back all migrations and runs them again.
type MigrateRefresh struct {
	force, seed bool
	database    string
}

func (*MigrateRefresh) Name() string        { return "migrate:refresh" }
func (*MigrateRefresh) Description() string { return "Reset and re-run all migrations" }

func (m *MigrateRefresh) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&m.force, "force", false, "Run without asking in production")
	flags.BoolVar(&m.seed, "seed", false, "Run the seeders after refreshing")
	flags.StringVar(&m.database, "database", "", "Refresh the connection with this `name`, instead of the default database")
}

func (m *MigrateRefresh) Run(ctx context.Context, c *console.Console) error {
	if err := confirmInProduction(ctx, c, m.force); err != nil {
		return err
	}
	ctx = withDatabase(ctx, m.database)

	rolled, err := migrations.Reset(ctx, migrations.All, func(name string) {
		c.Step("Rolling back `" + name + "`...")
	})
	if err != nil {
		return err
	}
	if rolled > 0 {
		c.Successf("%d %s rolled back.", rolled, str.Plural("migration", rolled))
	}

	ran, err := migrations.Migrate(ctx, migrations.All, func(name string) {
		c.Step("Migrating `" + name + "`...")
	})
	switch {
	case err != nil:
		return err
	case ran == 0:
		c.Info("No pending migrations found.")
	default:
		c.Successf("%d %s ran.", ran, str.Plural("migration", ran))
	}
	if !m.seed {
		return nil
	}

	return runSeeders(ctx, c)
}

func runSeeders(ctx context.Context, c *console.Console) error {
	ctx = factory.WithFaker(ctx, factory.FakerOf(ctx))
	for _, seeder := range seeders.All {
		c.Step("Seeding `" + seeder.Name + "`...")
		runCtx := ctx
		if seeder.WithoutEvents {
			runCtx = event.Muted(ctx)
		}
		if err := seeder.Run(runCtx); err != nil {
			return fmt.Errorf("seeding `%s`: %w", seeder.Name, err)
		}
		c.Success("Seeded `" + seeder.Name + "`.")
	}

	return nil
}
