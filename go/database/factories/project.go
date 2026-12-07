package factories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

// Project makes a project whose owner is also its first member, as owner.
var Project = factory.New(func(fake *factory.Faker) models.Project {
	return models.Project{
		Name:        fake.Company(),
		Description: new(fake.Sentence()),
	}
}).For("owner", User).AfterCreating(func(ctx context.Context, project *models.Project) error {
	return model.AttachWith(ctx, project, "members", map[int64]db.Values{
		project.OwnerID: {"role": models.RoleOwner},
	})
})
