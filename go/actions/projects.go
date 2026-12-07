package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateProject stores the project and makes its creator the owner in one transaction.
func CreateProject(ctx context.Context, owner *models.User, project *models.Project) error {
	project.OwnerID = owner.ID

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, project); err != nil {
			return err
		}

		return model.AttachWith(ctx, project, "members", map[int64]db.Values{
			owner.ID: {"role": models.RoleOwner},
		})
	})
}
