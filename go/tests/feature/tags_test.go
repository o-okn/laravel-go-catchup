package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMembersCanCreateATagInTheirProject(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner))

	client.ActingAs(&member).From(taskPath(&task)).
		Post(tagsPath(&project), url.Values{"name": {"bug"}}).
		AssertRedirect(taskPath(&task))

	client.AssertDatabaseHas("tags", db.Values{"project_id": project.ID, "name": "bug"})
	client.ActingAs(&member).Get(taskPath(&task)).AssertProp("tags.0.name", "bug")
}

func TestATagNameIsUniqueWithinItsProject(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	other := client.Create(factories.Project.For("owner", user))
	client.Create(factories.Tag.For("project", &project), func(tag *models.Tag) { tag.Name = "bug" })

	client.ActingAs(&user).From(projectPath(&project)).
		Post(tagsPath(&project), url.Values{"name": {"bug"}}).
		AssertRedirectBackWithErrors("name")
	client.ActingAs(&user).From(projectPath(&project)).
		Post(tagsPath(&project), url.Values{"name": {""}}).
		AssertRedirectBackWithErrors("name")
	client.ActingAs(&user).From(projectPath(&other)).
		Post(tagsPath(&other), url.Values{"name": {"bug"}}).
		AssertRedirect(projectPath(&other))

	client.AssertDatabaseCount("tags", 2)
}

func TestMembersCanSetATasksTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	bug := client.Create(tagIn(&project, "bug"))
	docs := client.Create(tagIn(&project, "docs"))
	urgent := client.Create(tagIn(&project, "urgent"))

	client.ActingAs(&user).Put(taskTagsPath(&task), tagIDs(bug, docs)).AssertRedirect(taskPath(&task))
	client.ActingAs(&user).Get(taskPath(&task)).
		AssertProp("task.tags.0.name", "bug").
		AssertProp("task.tags.1.name", "docs").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("task.tags", 2).Etc()
		})

	client.ActingAs(&user).Put(taskTagsPath(&task), tagIDs(docs, urgent)).AssertRedirect(taskPath(&task))
	client.AssertDatabaseMissing("tag_task", db.Values{"task_id": task.ID, "tag_id": bug.ID})
	client.AssertDatabaseHas("tag_task", db.Values{"task_id": task.ID, "tag_id": urgent.ID})
	client.AssertDatabaseCount("tag_task", 2)

	client.ActingAs(&user).Put(taskTagsPath(&task), url.Values{}).AssertRedirect(taskPath(&task))
	client.AssertDatabaseCount("tag_task", 0)
}

func TestATaskOnlyTakesTagsFromItsProject(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	elsewhere := client.Create(factories.Tag)

	client.ActingAs(&user).From(taskPath(&task)).
		Put(taskTagsPath(&task), tagIDs(elsewhere)).
		AssertRedirectBackWithErrors("tag_ids.0")

	client.AssertDatabaseCount("tag_task", 0)
}

func TestOutsidersCannotTagTasks(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	task := client.Create(taskIn(&project, nil))
	tag := client.Create(tagIn(&project, "bug"))
	outsider := client.Create(factories.User)

	client.ActingAs(&outsider).Post(tagsPath(&project), url.Values{"name": {"sneaky"}}).AssertNotFound()
	client.ActingAs(&outsider).Put(taskTagsPath(&task), tagIDs(tag)).AssertNotFound()

	client.AssertDatabaseMissing("tags", db.Values{"name": "sneaky"})
	client.AssertDatabaseCount("tag_task", 0)
}

func TestTheTaskListShowsTagsCommentCountsAndAssignees(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user), func(task *models.Task) { task.AssigneeID = &user.ID })
	attachTags(t, client, &task, client.Create(tagIn(&project, "docs")), client.Create(tagIn(&project, "bug")))
	client.CreateMany(3, commentOn(&task, &user))

	client.ActingAs(&user).Get(tasksPath(&project)).
		AssertProp("tasks.data.0.assignee.name", user.Name).
		AssertProp("tasks.data.0.comments_count", 3).
		AssertProp("tasks.data.0.tags.0.name", "bug").
		AssertProp("tasks.data.0.tags.1.name", "docs")
}

func TestTheTaskListRunsTheSameQueriesHoweverManyTasksItShows(t *testing.T) {
	var queries atomic.Int64
	client := tests.New(t, countingQueries(&queries))
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	addTaskWithEverything := func() {
		t.Helper()
		assignee := client.Create(factories.User)
		addMember(t, client, &project, &assignee)
		task := client.Create(taskIn(&project, &user), func(task *models.Task) { task.AssigneeID = &assignee.ID })
		attachTags(t, client, &task, client.Create(tagIn(&project, fmt.Sprintf("tag-%d", task.ID))))
		client.CreateMany(2, commentOn(&task, &assignee))
	}
	queriesForTheList := func(tasks int) int64 {
		t.Helper()
		queries.Store(0)
		client.ActingAs(&user).Get(tasksPath(&project)).
			AssertOK().
			AssertProp("tasks.total", tasks)

		return queries.Load()
	}

	addTaskWithEverything()
	one := queriesForTheList(1)
	for range 9 {
		addTaskWithEverything()
	}
	ten := queriesForTheList(10)

	if ten != one {
		t.Errorf("the list ran %d queries for 10 tasks but %d for 1; something is loaded per task", ten, one)
	}
}

func TestTheTaskPageRunsTheSameQueriesHoweverManyComments(t *testing.T) {
	var queries atomic.Int64
	client := tests.New(t, countingQueries(&queries))
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))
	queriesForThePage := func() int64 {
		t.Helper()
		queries.Store(0)
		client.ActingAs(&user).Get(taskPath(&task)).AssertOK()

		return queries.Load()
	}

	client.Create(commentOn(&task, &user))
	one := queriesForThePage()
	for range 5 {
		author := client.Create(factories.User)
		addMember(t, client, &project, &author)
		client.Create(commentOn(&task, &author))
	}
	six := queriesForThePage()

	if six != one {
		t.Errorf("the task page ran %d queries for 6 comments but %d for 1", six, one)
	}
}

// countingQueries counts every query the application runs, through the same
// QueryListener option that bootstrap.Options would set...
func countingQueries(n *atomic.Int64) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) {
			n.Add(1)
		}
	})
}

func tagIn(project *models.Project, name string) *factory.Factory[models.Tag] {
	return factories.Tag.For("project", project).Recycle(project).State(func(_ *factory.Faker, tag *models.Tag) { tag.Name = name })
}

func attachTags(t *testing.T, client *laraveltest.Client, task *models.Task, tags ...models.Tag) {
	t.Helper()

	ids := make([]int64, len(tags))
	for i, tag := range tags {
		ids[i] = tag.ID
	}
	if err := model.Attach(client.Context(), task, "tags", ids...); err != nil {
		t.Fatal(err)
	}
}

func tagIDs(tags ...models.Tag) url.Values {
	values := url.Values{}
	for _, tag := range tags {
		values.Add("tag_ids[]", strconv.FormatInt(tag.ID, 10))
	}

	return values
}

func tagsPath(project *models.Project) string {
	return projectPath(project) + "/tags"
}

func taskTagsPath(task *models.Task) string {
	return taskPath(task) + "/tags"
}
