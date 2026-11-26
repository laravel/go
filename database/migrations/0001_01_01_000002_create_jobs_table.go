package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createJobsTable(ctx context.Context) error {
	err := schema.Create(ctx, "jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("queue").Index()
		table.LongText("payload")
		table.Integer("attempts").Default(0)
		table.Timestamp("reserved_at").Nullable()
		table.Timestamp("available_at")
		table.Timestamp("created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "failed_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("job_id").Length(36).Unique()
		table.String("connection")
		table.String("queue")
		table.LongText("payload")
		table.LongText("error")
		table.Timestamp("failed_at")

		table.Index("connection", "queue", "failed_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "job_batches", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.String("name").Nullable()
		table.Integer("total_jobs")
		table.Integer("pending_jobs")
		table.Integer("failed_jobs")
		table.LongText("options")
		table.Timestamp("created_at")
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamp("finished_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "job_batch_jobs", func(table *schema.Blueprint) {
		table.String("batch_id").Length(36)
		table.String("job_id").Length(36)
		table.String("status").Length(16)
		table.Primary("batch_id", "job_id")
	})
}
