package migrations

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
)

const migrationsTable = "migrations"

// Rollback undoes migrations that have already run. With step <= 0 it rolls
// back the latest batch; with step > 0 it rolls back that many migrations,
// newest first — matching Laravel PHP's migrate:rollback --step.
func Rollback(ctx context.Context, all []Migration, step int, starting func(name string)) (int, error) {
	byName := make(map[string]Migration, len(all))
	for _, migration := range all {
		if migration.Name == "" {
			return 0, fmt.Errorf("a migration has no name")
		}
		if migration.Up == nil {
			return 0, fmt.Errorf("migration `%s` has no Up function", migration.Name)
		}
		if _, exists := byName[migration.Name]; exists {
			return 0, fmt.Errorf("two migrations are named `%s`", migration.Name)
		}
		byName[migration.Name] = migration
	}

	conn := db.From(ctx).Writer()
	migrator := db.Migrator{DB: conn, Migrations: DB(all)}
	statuses, err := migrator.Status(ctx)
	if err != nil {
		return 0, err
	}

	pending := ranStatuses(statuses)
	if len(pending) == 0 {
		return 0, nil
	}

	toRollback := selectRollback(pending, step)
	count := 0
	for _, status := range toRollback {
		migration, ok := byName[status.Name]
		if !ok {
			return count, fmt.Errorf("migration `%s` ran but is no longer registered", status.Name)
		}
		if migration.Down == nil {
			return count, fmt.Errorf("migration `%s` has no Down function", status.Name)
		}
		if starting != nil {
			starting(migration.Name)
		}
		if err := runDown(ctx, conn, migration); err != nil {
			return count, fmt.Errorf("rolling back `%s` failed: %w", migration.Name, err)
		}
		count++
	}

	return count, nil
}

func ranStatuses(statuses []db.MigrationStatus) []db.MigrationStatus {
	var ran []db.MigrationStatus
	for _, status := range statuses {
		if status.Batch > 0 {
			ran = append(ran, status)
		}
	}

	return ran
}

func selectRollback(ran []db.MigrationStatus, step int) []db.MigrationStatus {
	slices.SortFunc(ran, func(a, b db.MigrationStatus) int {
		if c := cmp.Compare(b.Batch, a.Batch); c != 0 {
			return c
		}

		return strings.Compare(b.Name, a.Name)
	})

	if step > 0 {
		return ran[:min(step, len(ran))]
	}

	latest := ran[0].Batch
	var batch []db.MigrationStatus
	for _, status := range ran {
		if status.Batch != latest {
			break
		}
		batch = append(batch, status)
	}

	return batch
}

func runDown(ctx context.Context, conn *db.DB, migration Migration) error {
	record := func(ctx context.Context) error {
		_, err := db.Table(migrationsTable).Where("migration", "=", migration.Name).Delete(ctx)

		return err
	}

	if migration.NoTransaction {
		if err := migration.Down(conn.Context(ctx)); err != nil {
			return err
		}

		return record(conn.Context(ctx))
	}

	return db.Transaction(conn.Context(ctx), func(ctx context.Context) error {
		if err := migration.Down(ctx); err != nil {
			return err
		}

		return record(ctx)
	})
}
