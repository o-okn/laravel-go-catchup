package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// projects gives the test user two projects, each with three more members,
// tags, and tasks in every status, some overdue and some unassigned.
func projects(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "database"); err != nil {
		return err
	}

	owner, err := model.Query[models.User]().WhereEq("email", "test@example.com").First(ctx)
	if err != nil {
		return err
	}

	members, err := factories.User.CreateMany(ctx, 3)
	if err != nil {
		return err
	}
	team := append([]models.User{owner}, members...)

	projects, err := factories.Project.For("owner", owner).CreateMany(ctx, 2)
	if err != nil {
		return err
	}

	for _, project := range projects {
		if err := seedProject(ctx, &project, members, team); err != nil {
			return err
		}
	}

	return nil
}

func seedProject(ctx context.Context, project *models.Project, members, team []models.User) error {
	joins := map[int64]db.Values{}
	for _, member := range members {
		joins[member.ID] = db.Values{"role": models.RoleMember}
	}
	if err := model.AttachWith(ctx, project, "members", joins); err != nil {
		return err
	}

	tags, err := factories.Tag.For("project", *project).CreateMany(ctx, 3)
	if err != nil {
		return err
	}

	statuses := []models.TaskStatus{models.StatusTodo, models.StatusDoing, models.StatusDone}
	tasks, err := factories.Task.For("project", *project).Recycle(team).
		Sequence(func(fake *factory.Faker, task *models.Task, i int) {
			task.Status = statuses[i%len(statuses)]
			if i%4 != 3 {
				task.AssigneeID = &team[i%len(team)].ID
			}
			if i%5 == 0 {
				task.DueAt = new(fake.Past(7 * 24 * time.Hour))
			}
		}).
		CreateMany(ctx, 12)
	if err != nil {
		return err
	}

	for i, task := range tasks {
		if err := model.Attach(ctx, &task, "tags", tags[i%len(tags)]); err != nil {
			return err
		}
		if _, err := factories.Comment.For("task", task).Recycle(team).CreateMany(ctx, i%3); err != nil {
			return err
		}
	}

	return nil
}
