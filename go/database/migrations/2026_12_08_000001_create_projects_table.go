package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.Timestamps()
	})
}
