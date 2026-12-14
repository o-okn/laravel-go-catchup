package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// TrashTask soft-deletes a task; model.Delete would remove the row for good...
func TrashTask(ctx context.Context, task *models.Task) error {
	return model.Update(ctx, task, db.Values{"deleted_at": date.Now(ctx)})
}

func RestoreTask(ctx context.Context, task *models.Task) error {
	return model.Update(ctx, task, db.Values{"deleted_at": nil})
}
