package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Text("name")
		table.String("path")
		table.String("mime_type")
		table.BigInteger("size")
		table.Timestamps()
	})
}
