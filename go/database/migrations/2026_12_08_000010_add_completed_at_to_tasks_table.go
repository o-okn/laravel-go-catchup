package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCompletedAtToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.Timestamp("completed_at").Nullable()

		table.Index("project_id", "completed_at")
	})
}
