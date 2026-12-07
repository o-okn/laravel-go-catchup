package attachments

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewAttachment struct {
	File *web.Upload `json:"file"`
}

func (f *NewAttachment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes("jpg", "png", "gif", "webp", "pdf"), rule.Max(10*1024)),
	)
}

func Store(r *web.Request) *web.Response {
	project, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewAttachment]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AttachFile(r, &task, models.CurrentUser(r), form.File); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "File attached.")

	return web.RedirectRoute("projects.tasks.show", "project", &project, "task", &task)
}

func Show(r *web.Request) *web.Response {
	_, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	attachment, err := model.Related[models.Attachment](&task, "attachments").FromRoute(r, "attachment")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r), attachment.Path, attachment.Name)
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
