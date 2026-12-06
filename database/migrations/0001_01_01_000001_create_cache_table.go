package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/schema"
)

func createCacheTable(ctx context.Context) error {
	return cache.CreateTables(ctx)
}

func dropCacheTable(ctx context.Context) error {
	if err := schema.DropIfExists(ctx, "cache_locks"); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "cache")
}
