package tasktags

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type TaskTags struct {
	TagIDs []int64 `json:"tag_ids"`
}

func (f *TaskTags) Rules(r *web.Request) (validation.Rules, error) {
	project, err := r.PathInt("project")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.TagIDs, rule.Bail, rule.Max(20), rule.Each(
			rule.Bail,
			rule.Distinct,
			rule.Exists("tags", "id").Where("project_id", project).Message("Pick tags from this project."),
		)),
	), nil
}

func Update(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TaskTags]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Sync(r, &task, "tags", form.TagIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tags saved.")

	return web.RedirectRoute("projects.tasks.show", "project", &project, "task", &task)
}

// viewableTask is the same lookup as the tasks handlers: authorize the project
// first, so an outsider gets a 404 whether or not the task exists...
func viewableTask(r *web.Request) (models.Project, models.Task, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return project, models.Task{}, err
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return project, models.Task{}, err
	}

	task, err := model.Related[models.Task](&project, "tasks").FromRoute(r, "task")

	return project, task, err
}
