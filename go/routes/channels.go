package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("projects.{project}", projectChannel)
}

// projectChannel lets the project's members listen; anyone else is refused,
// the same as they get a 404 for the project's pages.
func projectChannel(r *web.Request, _ *models.User) (bool, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return false, err
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return false, err
	}

	return true, nil
}
