package projects

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ProjectInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *ProjectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	projects, err := model.Related[models.Project](models.CurrentUser(r), "projects").
		WithCount("members").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("projects/Index", inertia.Props{"projects": projects})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("projects/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProjectInput]()
	if err != nil {
		return web.Fail(err)
	}

	project := models.Project{Name: form.Name, Description: form.Description}
	if err := actions.CreateProject(r, models.CurrentUser(r), &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Project created.")

	return web.RedirectRoute("projects.show", "project", &project)
}

func Show(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Related[models.ProjectMember](&project, "members").
		OrderBy("project_user.created_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canUpdate, err := auth.Can(r, models.UpdateProject(&project))
	if err != nil {
		return web.Fail(err)
	}

	canDelete, err := auth.Can(r, models.DeleteProject(&project))
	if err != nil {
		return web.Fail(err)
	}

	canManageMembers, err := auth.Can(r, models.ManageProjectMembers(&project))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("projects/Show", inertia.Props{
		"project": project,
		"members": members,
		"can": map[string]bool{
			"update":        canUpdate,
			"delete":        canDelete,
			"manageMembers": canManageMembers,
		},
	})
}

func Edit(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("projects/Edit", inertia.Props{"project": project})
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProjectInput]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &project, db.Values{"name": form.Name, "description": form.Description}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Project updated.")

	return web.RedirectRoute("projects.show", "project", &project)
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteProject(&project)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteProject(r, &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Project deleted.")

	return web.RedirectRoute("projects.index")
}
