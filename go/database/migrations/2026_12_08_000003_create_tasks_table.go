package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("body").Nullable()
		table.Enum("status", "todo", "doing", "done").Default("todo")
		table.SmallInteger("priority").Default(2)
		table.Timestamp("due_at").Nullable()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("creator_id").References("users").CascadeOnDelete()
		table.Timestamps()
		table.SoftDeletes()

		table.Index("project_id", "status")
		table.Index("assignee_id", "status")
	})
}
