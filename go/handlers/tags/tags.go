package tags

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewTag struct {
	Name string `json:"name"`
}

func (f *NewTag) Rules(r *web.Request) (validation.Rules, error) {
	project, err := r.PathInt("project")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(50),
			rule.Unique("tags", "name").Where("project_id", project),
		),
	), nil
}

// Store creates a tag in the project. The tag form sits on the task page, so
// this goes back there rather than to a tag list...
func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewTag]()
	if err != nil {
		return web.Fail(err)
	}

	tag := models.Tag{ProjectID: project.ID, Name: form.Name}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tag created.")

	return web.Back()
}
