package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromTasksToLogin(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)

	client.Get(tasksPath(&project)).AssertRedirect("/login")
}

func TestMembersCanCreateATask(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)

	client.ActingAs(&member).Get(tasksPath(&project) + "/create").
		AssertOK().
		AssertInertia("tasks/Create").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("members", 2).Etc()
		})

	res := client.ActingAs(&member).Post(tasksPath(&project), url.Values{
		"title":       {"Write the release notes"},
		"body":        {"Cover the new filters."},
		"priority":    {"3"},
		"due_at":      {"2026-12-24"},
		"assignee_id": {strconv.FormatInt(member.ID, 10)},
	})

	task, err := model.Query[models.Task]().WhereEq("title", "Write the release notes").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(taskPath(&task))

	client.AssertDatabaseHas("tasks", db.Values{
		"id":          task.ID,
		"project_id":  project.ID,
		"status":      models.StatusTodo,
		"priority":    models.PriorityHigh,
		"assignee_id": member.ID,
		"creator_id":  member.ID,
	})
	if want := time.Date(2026, 12, 24, 23, 59, 59, 0, time.UTC); !task.DueAt.Equal(want) {
		t.Errorf("due_at = %v, want %v", task.DueAt, want)
	}
}

func TestATaskNeedsATitleAndAValidPriority(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	path := tasksPath(&project)

	client.ActingAs(&user).From(path+"/create").
		Post(path, url.Values{"title": {""}, "priority": {"9"}, "status": {"blocked"}, "due_at": {"someday"}}).
		AssertRedirectBackWithErrors("title", "priority", "status", "due_at")

	client.AssertDatabaseCount("tasks", 0)
}

func TestOnlyMembersCanBeAssigned(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	outsider := client.Create(factories.User)
	task := client.Create(taskIn(&project, &user))
	path := tasksPath(&project)

	client.ActingAs(&user).From(path+"/create").
		Post(path, url.Values{"title": {"Mine"}, "priority": {"2"}, "assignee_id": {strconv.FormatInt(outsider.ID, 10)}}).
		AssertRedirectBackWithErrors("assignee_id")

	client.ActingAs(&user).From(taskPath(&task)+"/edit").
		Patch(taskPath(&task), url.Values{"assignee_id": {strconv.FormatInt(outsider.ID, 10)}}).
		AssertRedirectBackWithErrors("assignee_id")

	client.AssertDatabaseCount("tasks", 1)
	client.AssertDatabaseMissing("tasks", db.Values{"assignee_id": outsider.ID})
}

func TestMembersCanEditATask(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &member))

	client.ActingAs(&member).Get(taskPath(&task)).AssertOK().AssertInertia("tasks/Show").AssertProp("task.id", task.ID)
	client.ActingAs(&member).Get(taskPath(&task) + "/edit").AssertOK().AssertInertia("tasks/Edit")

	client.ActingAs(&member).Put(taskPath(&task), url.Values{
		"title":       {"Renamed"},
		"body":        {""},
		"status":      {"doing"},
		"priority":    {"1"},
		"due_at":      {""},
		"assignee_id": {strconv.FormatInt(member.ID, 10)},
	}).AssertRedirect(taskPath(&task))

	client.AssertDatabaseHas("tasks", db.Values{
		"id":          task.ID,
		"title":       "Renamed",
		"body":        nil,
		"status":      models.StatusDoing,
		"priority":    models.PriorityLow,
		"due_at":      nil,
		"assignee_id": member.ID,
	})
}

func TestChangingTheStatusLeavesTheOtherFieldsAlone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user), func(task *models.Task) {
		task.Title = "Keep me"
		task.AssigneeID = &user.ID
	})

	for _, status := range []models.TaskStatus{models.StatusDoing, models.StatusDone, models.StatusTodo} {
		client.ActingAs(&user).Patch(taskPath(&task), url.Values{"status": {string(status)}}).
			AssertRedirect(taskPath(&task))

		client.AssertDatabaseHas("tasks", db.Values{
			"id":          task.ID,
			"title":       "Keep me",
			"status":      status,
			"assignee_id": user.ID,
			"due_at":      task.DueAt,
		})
	}

	client.ActingAs(&user).From(taskPath(&task)).
		Patch(taskPath(&task), url.Values{"status": {""}}).
		AssertRedirectBackWithErrors("status")
}

func TestMembersCanTrashATask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).Delete(taskPath(&task)).AssertRedirect(tasksPath(&project))

	client.AssertModelExists(&task)
	client.AssertDatabaseMissing("tasks", db.Values{"id": task.ID, "deleted_at": nil})
	client.ActingAs(&user).Get(taskPath(&task)).AssertNotFound()
	client.ActingAs(&user).Get(tasksPath(&project)).AssertProp("tasks.total", 0)
}

func TestOutsidersCannotTouchTasks(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	task := client.Create(taskIn(&project, nil))
	outsider := client.Create(factories.User)

	client.ActingAs(&outsider).Get(tasksPath(&project)).AssertNotFound()
	client.ActingAs(&outsider).Get(tasksPath(&project) + "/create").AssertNotFound()
	client.ActingAs(&outsider).Post(tasksPath(&project), url.Values{"title": {"Sneaky"}, "priority": {"2"}}).AssertNotFound()
	client.ActingAs(&outsider).Get(taskPath(&task)).AssertNotFound()
	client.ActingAs(&outsider).Get(taskPath(&task) + "/edit").AssertNotFound()
	client.ActingAs(&outsider).Patch(taskPath(&task), url.Values{"status": {"done"}}).AssertNotFound()
	client.ActingAs(&outsider).Delete(taskPath(&task)).AssertNotFound()

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "status": models.StatusTodo, "deleted_at": nil})
	client.AssertDatabaseMissing("tasks", db.Values{"title": "Sneaky"})
}

func TestATaskCannotBeReachedThroughAnotherProject(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Project.For("owner", user))
	theirs := client.Create(factories.Project)
	task := client.Create(taskIn(&theirs, nil))
	path := fmt.Sprintf("%s/%d", tasksPath(&mine), task.ID)

	client.ActingAs(&user).Get(path).AssertNotFound()
	client.ActingAs(&user).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&user).Patch(path, url.Values{"status": {"done"}}).AssertNotFound()
	client.ActingAs(&user).Delete(path).AssertNotFound()

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "status": models.StatusTodo, "deleted_at": nil})
}

func TestTheTaskListFiltersByStatusAssigneeAndOverdue(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	other := client.Create(factories.User)
	addMember(t, client, &project, &other)

	doing := client.Create(taskIn(&project, &user).State(factories.Doing))
	mine := client.Create(taskIn(&project, &user), func(task *models.Task) { task.AssigneeID = &user.ID })
	overdue := client.Create(taskIn(&project, &user).State(factories.Overdue))
	client.Create(taskIn(&project, &user).State(factories.Done, factories.Overdue))
	client.Create(taskIn(&project, &user).State(factories.Trashed))
	client.Create(factories.Task)

	path := tasksPath(&project)
	client.ActingAs(&user).Get(path).AssertOK().AssertInertia("tasks/Index").AssertProp("tasks.total", 4)
	client.ActingAs(&user).Get(path+"?status=doing").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.id", doing.ID)
	client.ActingAs(&user).Get(fmt.Sprintf("%s?assignee=%d", path, user.ID)).
		AssertProp("tasks.total", 1).
		AssertProp("tasks.data.0.id", mine.ID).
		AssertProp("tasks.data.0.assignee.id", user.ID)
	client.ActingAs(&user).Get(path+"?overdue=1").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.id", overdue.ID)
	client.ActingAs(&user).Get(path+"?status=bogus&sort=evil").
		AssertOK().
		AssertProp("tasks.total", 4).
		AssertProp("filters.status", "").
		AssertProp("filters.sort", "")
}

func TestTheTaskListSortsByDueDateAndPriority(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	now := time.Now().UTC()

	later := client.Create(taskIn(&project, &user), func(task *models.Task) {
		task.DueAt, task.Priority = new(now.Add(72*time.Hour)), models.PriorityHigh
	})
	sooner := client.Create(taskIn(&project, &user), func(task *models.Task) {
		task.DueAt, task.Priority = new(now.Add(24*time.Hour)), models.PriorityLow
	})
	undated := client.Create(taskIn(&project, &user).State(factories.WithoutDueDate), func(task *models.Task) {
		task.Priority = models.PriorityMedium
	})

	path := tasksPath(&project)
	assertOrder := func(query string, want ...models.Task) {
		t.Helper()
		res := client.ActingAs(&user).Get(path + query)
		for i, task := range want {
			res.AssertProp(fmt.Sprintf("tasks.data.%d.id", i), task.ID)
		}
	}

	assertOrder("", undated, sooner, later)
	assertOrder("?sort=due_at", sooner, later, undated)
	assertOrder("?sort=priority", later, undated, sooner)
}

func TestTheTaskListPaginatesAndKeepsTheFilters(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	client.CreateMany(17, taskIn(&project, &user).State(factories.Doing))
	client.CreateMany(3, taskIn(&project, &user))

	path := tasksPath(&project)
	next := client.ActingAs(&user).Get(path+"?status=doing").
		AssertProp("tasks.total", 17).
		AssertProp("tasks.last_page", 2).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks.data", 15).Etc()
		}).
		Prop[string]("tasks.next_page_url")
	if !strings.HasSuffix(next, path+"?status=doing&page=2") {
		t.Errorf("next_page_url = %q, want the status filter kept", next)
	}

	client.ActingAs(&user).Get(path+"?status=doing&page=2").
		AssertProp("tasks.current_page", 2).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks.data", 2).Etc()
		})
}

func TestRemovingAMemberUnassignsTheirTasks(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner), func(task *models.Task) { task.AssigneeID = &member.ID })
	elsewhere := client.Create(factories.Task, func(task *models.Task) { task.AssigneeID = &member.ID })

	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/members/%d", projectPath(&project), member.ID)).
		AssertRedirect(projectPath(&project))

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "assignee_id": nil})
	client.AssertDatabaseHas("tasks", db.Values{"id": elsewhere.ID, "assignee_id": member.ID})
}

// taskIn makes tasks in the project created by creator, or by a new user when creator is nil.
func taskIn(project *models.Project, creator *models.User) *factory.Factory[models.Task] {
	f := factories.Task.For("project", project).Recycle(project)
	if creator != nil {
		f = f.For("creator", creator)
	}

	return f
}

func tasksPath(project *models.Project) string {
	return fmt.Sprintf("%s/tasks", projectPath(project))
}

func taskPath(task *models.Task) string {
	return fmt.Sprintf("/projects/%d/tasks/%d", task.ProjectID, task.ID)
}
