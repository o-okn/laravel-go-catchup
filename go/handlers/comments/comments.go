package comments

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewComment struct {
	Body string `json:"body"`
}

func (f *NewComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewComment]()
	if err != nil {
		return web.Fail(err)
	}

	comment := models.Comment{
		TaskID: task.ID,
		UserID: models.CurrentUser(r).ID,
		Body:   form.Body,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Comment posted.")

	return web.RedirectRoute("projects.tasks.show", "project", &project, "task", &task)
}

func Destroy(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	comment, err := model.Related[models.Comment](&task, "comments").FromRoute(r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteComment(&comment)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Comment deleted.")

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
