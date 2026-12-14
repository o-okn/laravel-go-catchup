package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagTaskTable(ctx context.Context) error {
	return schema.Create(ctx, "tag_task", func(table *schema.Blueprint) {
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.ForeignID("task_id").Constrained().CascadeOnDelete()

		table.Unique("tag_id", "task_id")
	})
}
