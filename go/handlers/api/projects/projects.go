package projects

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	projects, err := model.Related[models.Project](models.CurrentUser(r), "projects").
		WithCount("members").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]api.Project, len(projects))
	for i, project := range projects {
		data[i] = api.ProjectFrom(project)
	}

	return web.JSON(api.Data[[]api.Project]{Data: data})
}
