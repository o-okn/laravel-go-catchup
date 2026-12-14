package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/attachments"
	"app/handlers/comments"
	"app/handlers/dashboard"
	"app/handlers/projectmembers"
	"app/handlers/projects"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tags"
	"app/handlers/tasks"
	"app/handlers/tasktags"
	"app/handlers/verification"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Resource("projects", routing.Resource{
			Index:   projects.Index,
			Create:  projects.Create,
			Store:   projects.Store,
			Show:    projects.Show,
			Edit:    projects.Edit,
			Update:  projects.Update,
			Destroy: projects.Destroy,
		})
		route.Prefix("/projects/{project}").Name("projects.").Resource("members", routing.Resource{
			Store:   projectmembers.Store,
			Destroy: projectmembers.Destroy,
		})
		route.Prefix("/projects/{project}").Name("projects.").Resource("tasks", routing.Resource{
			Index:   tasks.Index,
			Create:  tasks.Create,
			Store:   tasks.Store,
			Show:    tasks.Show,
			Edit:    tasks.Edit,
			Update:  tasks.Update,
			Destroy: tasks.Destroy,
		})
		route.Prefix("/projects/{project}").Name("projects.").Resource("tags", routing.Resource{
			Store: tags.Store,
		})
		route.Prefix("/projects/{project}/tasks/{task}").Name("projects.tasks.").Resource("comments", routing.Resource{
			Store:   comments.Store,
			Destroy: comments.Destroy,
		})
		route.Prefix("/projects/{project}/tasks/{task}").Name("projects.tasks.").Resource("attachments", routing.Resource{
			Store: attachments.Store,
			Show:  attachments.Show,
		})
		route.Prefix("/projects/{project}/tasks/{task}").Name("projects.tasks.").Singleton("tags", routing.Singleton{
			Update: tasktags.Update,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
