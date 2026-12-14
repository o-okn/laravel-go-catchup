package feature_test

import (
	"fmt"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/listeners"
	"app/models"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestAPITokensAreIssuedForAValidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token := client.PostJSON("/api/tokens", map[string]any{
		"email":       user.Email,
		"password":    "password",
		"device_name": "cli",
	}).AssertCreated().JSON[struct {
		Token string `json:"token"`
	}]().Token

	if len(token) != 40 {
		t.Fatalf("token has %d characters, want 40", len(token))
	}
	client.AssertDatabaseHas("api_tokens", db.Values{
		"user_id": user.ID,
		"name":    "cli",
		"token":   actions.HashAPIToken(token),
	})
	client.AssertDatabaseMissing("api_tokens", db.Values{"token": token})

	client.WithToken(token).GetJSON("/api/projects").AssertOK()
}

func TestAPITokensNeedTheRightPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/tokens", map[string]any{
		"email":       user.Email,
		"password":    "wrong-password",
		"device_name": "cli",
	}).AssertUnprocessable().AssertJSONPath("errors.email.0", "The provided credentials are incorrect.")

	client.PostJSON("/api/tokens", map[string]any{}).
		AssertUnprocessable().
		AssertJSONStructure(map[string]any{"errors": []string{"email", "password", "device_name"}})

	client.AssertDatabaseCount("api_tokens", 0)
}

func TestTheAPIRejectsRequestsWithoutAValidToken(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	task := client.Create(taskIn(&project, nil))

	client.GetJSON("/api/projects").AssertUnauthorized().AssertJSON(map[string]any{"message": "Unauthenticated."})
	client.WithToken("not-a-token").GetJSON("/api/projects").AssertUnauthorized()
	client.GetJSON(apiTasksPath(&project)).AssertUnauthorized()
	client.PostJSON(apiTasksPath(&project), map[string]any{"title": "x", "priority": 1}).AssertUnauthorized()
	client.PatchJSON(apiTaskPath(&task), map[string]any{"status": "done"}).AssertUnauthorized()
}

func TestARevokedTokenStopsWorking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := apiToken(t, client, &user)
	other := apiToken(t, client, &user)

	client.WithToken(token).DeleteJSON("/api/tokens/current").AssertNoContent()

	client.WithToken(token).GetJSON("/api/projects").AssertUnauthorized()
	client.WithToken(other).GetJSON("/api/projects").AssertOK()
}

func TestTheAPIRecordsWhenATokenWasLastUsed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := apiToken(t, client, &user)

	client.WithToken(token).GetJSON("/api/projects").AssertOK()

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.LastUsedAt == nil {
		t.Error("last_used_at is null after a request")
	}
}

func TestUnverifiedUsersCannotUseTheAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.WithToken(apiToken(t, client, &user)).GetJSON("/api/projects").AssertForbidden()
}

func TestTheAPIListsOnlyTheUsersProjects(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	client.Create(factories.Project)

	client.WithToken(apiToken(t, client, &user)).GetJSON("/api/projects").
		AssertOK().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Count("data", 1).First("data", func(p *webtest.JSON) {
				p.Equals("id", project.ID).
					Equals("name", project.Name).
					Equals("description", *project.Description).
					Equals("members_count", 2).
					Has("created_at").
					Has("updated_at")
			})
		})
}

func TestTheAPIListsAProjectsTasksAPageAtATime(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	client.CreateMany(16, taskIn(&project, &user))
	assigned := client.Create(taskIn(&project, &user), func(task *models.Task) { task.AssigneeID = &user.ID })
	client.Create(taskIn(&project, &user).State(factories.Trashed))
	client.Create(factories.Task)

	token := apiToken(t, client, &user)

	client.WithToken(token).GetJSON(apiTasksPath(&project)).
		AssertOK().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Count("data", 15).
				Equals("current_page", 1).
				Equals("per_page", 15).
				Equals("total", 17).
				Equals("last_page", 2).
				First("data", func(task *webtest.JSON) {
					task.Equals("id", assigned.ID).
						Equals("project_id", project.ID).
						Equals("title", assigned.Title).
						Has("body").
						Equals("status", string(assigned.Status)).
						Equals("priority", int(assigned.Priority)).
						Has("due_at").
						Scope("assignee", func(a *webtest.JSON) {
							a.Equals("id", user.ID).Equals("name", user.Name).Missing("email")
						}).
						Has("created_at").
						Has("updated_at")
				}).
				Etc()
		})

	client.WithToken(token).GetJSON(apiTasksPath(&project)+"?page=2").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.1.assignee", nil)
}

func TestNonMembersGetA403FromTheAPI(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	task := client.Create(taskIn(&project, nil))
	outsider := client.Create(factories.User)
	token := apiToken(t, client, &outsider)

	client.WithToken(token).GetJSON(apiTasksPath(&project)).AssertForbidden()
	client.WithToken(token).PostJSON(apiTasksPath(&project), map[string]any{"title": "Sneaky", "priority": 1}).AssertForbidden()
	client.WithToken(token).PatchJSON(apiTaskPath(&task), map[string]any{"title": "Sneaky"}).AssertForbidden()

	client.AssertDatabaseMissing("tasks", db.Values{"title": "Sneaky"})
}

func TestMembersCanCreateATaskThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	queued := queuetest.New(client)

	res := client.WithToken(apiToken(t, client, &member)).PostJSON(apiTasksPath(&project), map[string]any{
		"title":       "Write the release notes",
		"priority":    3,
		"due_at":      "2026-12-24",
		"assignee_id": owner.ID,
	}).AssertCreated()

	task, err := model.Query[models.Task]().WhereEq("title", "Write the release notes").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertJSONMatches(func(j *webtest.JSON) {
		j.Scope("data", func(d *webtest.JSON) {
			d.Equals("id", task.ID).
				Equals("status", "todo").
				Equals("priority", 3).
				Equals("due_at", "2026-12-24T23:59:59Z").
				Scope("assignee", func(a *webtest.JSON) { a.Equals("id", owner.ID).Equals("name", owner.Name) }).
				Etc()
		})
	})
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "project_id": project.ID, "creator_id": member.ID})
	queued.AssertPushed(func(job queuetest.Job[listeners.SendTaskAssignedEmail]) bool {
		return job.Job.Task.ID == task.ID && job.Job.AssigneeID == owner.ID
	})
}

func TestTheAPIRejectsAnInvalidTaskWithA422(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	outsider := client.Create(factories.User)

	client.WithToken(apiToken(t, client, &user)).PostJSON(apiTasksPath(&project), map[string]any{
		"title":       "",
		"priority":    9,
		"assignee_id": outsider.ID,
	}).
		AssertUnprocessable().
		AssertJSONStructure(map[string]any{"message": nil, "errors": []string{"title", "priority", "assignee_id"}}).
		AssertJSONPath("errors.assignee_id.0", "The assignee must be a member of this project.")

	client.AssertDatabaseCount("tasks", 0)
}

func TestMembersCanUpdateATaskThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	token := apiToken(t, client, &user)

	client.WithToken(token).PatchJSON(apiTaskPath(&task), map[string]any{"status": "done"}).
		AssertOK().
		AssertJSONPath("data.status", "done").
		AssertJSONPath("data.title", task.Title)

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "status": models.StatusDone, "title": task.Title})

	client.WithToken(token).PatchJSON(apiTaskPath(&task), map[string]any{"status": "blocked"}).
		AssertUnprocessable().
		AssertJSONStructure(map[string]any{"errors": []string{"status"}})
}

func TestTheAPICannotReachATaskThroughAnotherProject(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	elsewhere := client.Create(factories.Task)

	client.WithToken(apiToken(t, client, &user)).
		PatchJSON(fmt.Sprintf("%s/%d", apiTasksPath(&project), elsewhere.ID), map[string]any{"title": "Moved"}).
		AssertNotFound()
}

func apiToken(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	token, err := actions.IssueAPIToken(client.Context(), user, "test")
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func apiTasksPath(project *models.Project) string {
	return "/api" + tasksPath(project)
}

func apiTaskPath(task *models.Task) string {
	return "/api" + taskPath(task)
}
