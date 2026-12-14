package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestCreatingAnAssignedTaskQueuesAnEmailToTheAssignee(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	queued := queuetest.New(client)

	res := client.ActingAs(&owner).Post(tasksPath(&project), url.Values{
		"title":       {"Write the release notes"},
		"priority":    {"2"},
		"assignee_id": {strconv.FormatInt(member.ID, 10)},
	})

	task, err := model.Query[models.Task]().WhereEq("title", "Write the release notes").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(taskPath(&task))

	queued.AssertPushedTimes[listeners.SendTaskAssignedEmail](1)
	queued.AssertPushed(func(job queuetest.Job[listeners.SendTaskAssignedEmail]) bool {
		return job.Job.Task.ID == task.ID && job.Job.AssigneeID == member.ID
	})
}

func TestCreatingAnUnassignedTaskQueuesNothing(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	queued := queuetest.New(client)

	client.ActingAs(&owner).Post(tasksPath(&project), url.Values{
		"title":    {"Nobody's yet"},
		"priority": {"2"},
	}).AssertInertia("tasks/Show")

	queued.AssertNothingPushed()
}

func TestChangingTheAssigneeQueuesAnEmailToTheNewAssignee(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	task := client.Create(taskIn(&project, &owner), func(task *models.Task) { task.AssigneeID = &owner.ID })
	queued := queuetest.New(client)

	client.ActingAs(&owner).Patch(taskPath(&task), url.Values{
		"assignee_id": {strconv.FormatInt(member.ID, 10)},
	}).AssertRedirect(taskPath(&task))

	queued.AssertPushedTimes[listeners.SendTaskAssignedEmail](1)
	queued.AssertPushed(func(job queuetest.Job[listeners.SendTaskAssignedEmail]) bool {
		return job.Job.Task.ID == task.ID && job.Job.AssigneeID == member.ID
	})
}

func TestUpdatesThatKeepOrClearTheAssigneeQueueNothing(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	task := client.Create(taskIn(&project, &owner), func(task *models.Task) { task.AssigneeID = &owner.ID })
	queued := queuetest.New(client)
	// The status change broadcasts through the queue; the fake keeps it off.
	broadcasttest.New(client)

	for _, form := range []url.Values{
		{"status": {"doing"}},
		{"title": {"Renamed"}, "priority": {"3"}, "assignee_id": {strconv.FormatInt(owner.ID, 10)}},
		{"assignee_id": {""}},
	} {
		client.ActingAs(&owner).Patch(taskPath(&task), form).AssertRedirect(taskPath(&task))
	}

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "title": "Renamed", "assignee_id": nil})
	queued.AssertNothingPushed()
}

func TestTheQueuedJobEmailsTheAssignee(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner), func(p *models.Project) { p.Name = "Launch" })
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	emails := mailtest.New(client)

	// Without the queue fake, tests run jobs on the sync connection, so the
	// request goes all the way to the email.
	res := client.ActingAs(&owner).Post(tasksPath(&project), url.Values{
		"title":       {"Ship it"},
		"priority":    {"2"},
		"due_at":      {"2026-12-24"},
		"assignee_id": {strconv.FormatInt(member.ID, 10)},
	})

	task, err := model.Query[models.Task]().WhereEq("title", "Ship it").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(taskPath(&task))

	emails.AssertSentTimes[mails.TaskAssigned](1)
	emails.AssertSent(func(m mails.TaskAssigned, email *mail.Email) bool {
		return m.Task.ID == task.ID &&
			email.HasTo(member.Email) &&
			email.Subject == "You were assigned: Ship it" &&
			strings.Contains(email.Text, "Launch") &&
			strings.Contains(email.Text, "Due 2026-12-24") &&
			strings.Contains(email.HTML, taskPath(&task))
	})
}

func TestTheJobSkipsATaskThatWasReassignedOrTrashed(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	reassigned := client.Create(taskIn(&project, &owner), func(task *models.Task) { task.AssigneeID = &owner.ID })
	trashed := client.Create(taskIn(&project, &owner), func(task *models.Task) { task.AssigneeID = &member.ID })
	if err := actions.TrashTask(client.Context(), &trashed); err != nil {
		t.Fatal(err)
	}
	emails := mailtest.New(client)

	client.Attempt(listeners.SendTaskAssignedEmail{Task: reassigned, AssigneeID: member.ID}).AssertDeleted()
	client.Attempt(listeners.SendTaskAssignedEmail{Task: trashed, AssigneeID: member.ID}).AssertDeleted()

	emails.AssertNothingSent()
}
