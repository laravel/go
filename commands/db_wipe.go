package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/schema"
)

// DBWipe drops every table and view in the database.
type DBWipe struct {
	force    bool
	database string
}

func (*DBWipe) Name() string        { return "db:wipe" }
func (*DBWipe) Description() string { return "Drop all tables, views, and types" }

func (d *DBWipe) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&d.force, "force", false, "Run without asking in production")
	flags.StringVar(&d.database, "database", "", "Wipe the connection with this `name`, instead of the default database")
}

func (d *DBWipe) Run(ctx context.Context, c *console.Console) error {
	if err := confirmInProduction(ctx, c, d.force); err != nil {
		return err
	}
	ctx = withDatabase(ctx, d.database)

	c.Step("Dropping all tables...")
	if err := schema.DropAllTables(ctx); err != nil {
		return err
	}
	c.Success("Dropped all tables successfully.")

	return nil
}
