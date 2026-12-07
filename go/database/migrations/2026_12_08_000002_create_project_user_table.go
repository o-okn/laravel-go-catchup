package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectUserTable(ctx context.Context) error {
	return schema.Create(ctx, "project_user", func(table *schema.Blueprint) {
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("role", "owner", "member").Default("member")
		table.Timestamps()

		table.Unique("project_id", "user_id")
	})
}
