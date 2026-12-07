package projectmembers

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

type NewMember struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *NewMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Bail,
			rule.Required,
			rule.Email,
			model.Exists[models.User]("email").Message("No user has that email address."),
		),
	)
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProjectMembers(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewMember]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return web.Fail(err)
	}

	joined, err := model.Related[models.User](&project, "members").WhereEq("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if joined {
		return web.Invalid("email", "That user is already a member of this project.")
	}

	if err := model.AttachWith(r, &project, "members", map[int64]db.Values{
		user.ID: {"role": models.RoleMember},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", user.Name+" was added to the project.")

	return web.RedirectRoute("projects.show", "project", &project)
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Related[models.ProjectMember](&project, "members").FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RemoveProjectMember(&project, &member)); err != nil {
		return web.Fail(err)
	}

	if err := actions.RemoveProjectMember(r, &project, &member); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", member.Name+" was removed from the project.")

	return web.RedirectRoute("projects.show", "project", &project)
}
