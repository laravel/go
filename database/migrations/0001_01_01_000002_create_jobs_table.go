package migrations

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/schema"
)

func createJobsTable(ctx context.Context) error {
	return queue.CreateTables(ctx)
}

func dropJobsTable(ctx context.Context) error {
	for _, table := range []string{"job_batch_jobs", "job_batches", "failed_jobs", "jobs"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}

	return nil
}
