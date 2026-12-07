package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPITokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("name")
		table.String("token").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
