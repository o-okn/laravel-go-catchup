package tasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	webtasks "app/handlers/tasks"
	"app/models"
)

const perPage = 15

func Index(r *web.Request) *web.Response {
	project, err := memberProject(r)
	if err != nil {
		return web.Fail(err)
	}

	tasks, err := model.Related[models.Task](&project, "tasks").
		With("assignee").
		OrderByDesc("id").
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tasks.Map(api.TaskFrom))
}

func Store(r *web.Request) *web.Response {
	project, err := memberProject(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[webtasks.NewTask]()
	if err != nil {
		return web.Fail(err)
	}

	task := form.Task(project.ID, models.CurrentUser(r).ID)
	if err := actions.CreateTask(r, &task); err != nil {
		return web.Fail(err)
	}

	return taskResponse(r, &task, web.Created)
}

func Update(r *web.Request) *web.Response {
	project, err := memberProject(r)
	if err != nil {
		return web.Fail(err)
	}

	task, err := model.Related[models.Task](&project, "tasks").FromRoute(r, "task")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[webtasks.TaskChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateTask(r, &task, form.Values()); err != nil {
		return web.Fail(err)
	}

	return taskResponse(r, &task, web.JSON)
}

// memberProject finds the route's project. Unlike the web pages, which hide
// other people's projects behind a 404, the API answers 403 to a non-member.
func memberProject(r *web.Request) (models.Project, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return project, err
	}

	member, err := auth.Can(r, models.ViewProject(&project))
	if err != nil {
		return project, err
	}
	if !member {
		return project, auth.Deny("You are not a member of this project.")
	}

	return project, nil
}

func taskResponse(r *web.Request, task *models.Task, respond func(any) *web.Response) *web.Response {
	if err := model.Load(r, task, "assignee"); err != nil {
		return web.Fail(err)
	}

	return respond(api.Data[api.Task]{Data: api.TaskFrom(*task)})
}
