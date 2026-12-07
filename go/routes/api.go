package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/projects"
	"app/handlers/api/tasks"
	"app/handlers/api/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/tokens", tokens.Store).Name("api.tokens.store").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("api-tokens"))

	route.Middleware(
		auth.Via(tokens.User),
		auth.RequireVerifiedEmail{},
		middleware.ThrottlePerMinute(60).WithBucket("api"),
	).Name("api.").Group(func(route *routing.Router) {
		route.Delete("/tokens/current", tokens.Destroy).Name("tokens.destroy")

		route.Resource("projects", routing.Resource{
			Index: projects.Index,
		})
		route.Prefix("/projects/{project}").Name("projects.").Resource("tasks", routing.Resource{
			Index:  tasks.Index,
			Store:  tasks.Store,
			Update: tasks.Update,
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
