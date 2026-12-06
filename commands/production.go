package commands

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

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

func withDatabase(ctx context.Context, name string) context.Context {
	if name == "" {
		return ctx
	}

	return db.Connection(ctx, name)
}
