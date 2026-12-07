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

// RemoveProjectMember detaches the member and unassigns their tasks in the
// project, since only members may be assignees...
func RemoveProjectMember(ctx context.Context, project *models.Project, member *models.ProjectMember) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Detach(ctx, project, "members", member.ID); err != nil {
			return err
		}

		_, err := model.Query[models.Task]().
			WhereEq("project_id", project.ID).
			WhereEq("assignee_id", member.ID).
			Update(ctx, db.Values{"assignee_id": nil})

		return err
	})
}
