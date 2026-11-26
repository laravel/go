package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCacheTable(ctx context.Context) error {
	err := schema.Create(ctx, "cache", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.MediumText("value")
		table.Timestamp("expiration").Index()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "cache_locks", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.String("owner")
		table.Timestamp("expiration").Index()
	})
}
