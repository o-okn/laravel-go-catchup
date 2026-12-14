package feature_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheReminderListsOnlyOpenTasksDueWithin24Hours(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC))
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner), func(p *models.Project) { p.Name = "Launch" })
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	emails := mailtest.New(client)

	soon := dueTask(t, client, &project, &member, 2*time.Hour, "Due in two hours")
	doing := dueTask(t, client, &project, &member, 24*time.Hour, "Due in exactly a day", func(task *models.Task) { task.Status = models.StatusDoing })
	dueTask(t, client, &project, &member, 25*time.Hour, "Due in 25 hours")
	dueTask(t, client, &project, &member, -time.Hour, "Already overdue")
	dueTask(t, client, &project, &member, time.Hour, "Already done", func(task *models.Task) { task.Status = models.StatusDone })
	dueTask(t, client, &project, nil, time.Hour, "Nobody's task")
	dueTask(t, client, &project, &member, time.Hour, "Without a due date", func(task *models.Task) { task.DueAt = nil })
	trashed := dueTask(t, client, &project, &member, time.Hour, "In the trash")
	if err := actions.TrashTask(client.Context(), &trashed); err != nil {
		t.Fatal(err)
	}

	client.Command("tasks:remind-due").
		AssertSuccessful().
		AssertErrorOutputContains("Queued reminders to 1 assignees about 2 tasks.")

	emails.AssertQueuedTimes[mails.DueTasksReminder](1)
	emails.AssertQueued(func(m mails.DueTasksReminder, email mail.QueuedEmail) bool {
		return email.HasTo(member.Email) &&
			slices.Equal(taskIDs(m.Tasks), []int64{soon.ID, doing.ID}) &&
			email.Subject == "Tasks due within 24 hours" &&
			strings.Contains(email.Text, "Due in two hours") &&
			strings.Contains(email.Text, "Launch") &&
			strings.Contains(email.HTML, taskPath(&soon)) &&
			!strings.Contains(email.Text, "Due in 25 hours")
	})
}

func TestEachAssigneeGetsOneReminderWithAllTheirTasks(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC))
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	other := client.Create(factories.Project.For("owner", owner))
	member := client.Create(factories.User)
	addMember(t, client, &project, &member)
	emails := mailtest.New(client)

	ownerFirst := dueTask(t, client, &project, &owner, time.Hour, "Owner's first")
	ownerElsewhere := dueTask(t, client, &other, &owner, 3*time.Hour, "Owner's in another project")
	ownerLast := dueTask(t, client, &project, &owner, 5*time.Hour, "Owner's last")
	memberOnly := dueTask(t, client, &project, &member, 2*time.Hour, "Member's only")

	client.Command("tasks:remind-due").AssertSuccessful()

	emails.AssertQueuedTimes[mails.DueTasksReminder](2)
	emails.AssertQueued(func(m mails.DueTasksReminder, email mail.QueuedEmail) bool {
		return email.HasTo(owner.Email) && len(email.To) == 1 &&
			slices.Equal(taskIDs(m.Tasks), []int64{ownerFirst.ID, ownerElsewhere.ID, ownerLast.ID})
	})
	emails.AssertQueued(func(m mails.DueTasksReminder, email mail.QueuedEmail) bool {
		return email.HasTo(member.Email) && len(email.To) == 1 &&
			slices.Equal(taskIDs(m.Tasks), []int64{memberOnly.ID})
	})
}

func TestATaskIsRemindedOnTheMorningBeforeItIsDue(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 23, 8, 0, 0, 0, time.UTC))
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", owner))
	// Due dates from the form are stored as the end of the day (UTC).
	task := client.Create(taskIn(&project, &owner), func(task *models.Task) {
		task.AssigneeID = &owner.ID
		task.DueAt = new(time.Date(2026, 12, 24, 23, 59, 59, 0, time.UTC))
	})
	emails := mailtest.New(client)

	client.Command("tasks:remind-due").AssertSuccessful()
	emails.AssertNothingSent()

	client.Travel(24 * time.Hour)
	client.Command("tasks:remind-due").AssertSuccessful()
	emails.AssertQueued(func(m mails.DueTasksReminder, _ mail.QueuedEmail) bool {
		return slices.Equal(taskIDs(m.Tasks), []int64{task.ID})
	})

	client.Travel(24 * time.Hour)
	client.Command("tasks:remind-due").AssertSuccessful()
	emails.AssertQueuedTimes[mails.DueTasksReminder](1)
}

// dueTask creates a task in project, assigned to assignee (nil for nobody),
// due the given duration from the client's current time. more runs after
// that, so it may override any of it.
func dueTask(t *testing.T, client *laraveltest.Client, project *models.Project, assignee *models.User, in time.Duration, title string, more ...func(*models.Task)) models.Task {
	t.Helper()

	return client.Create(taskIn(project, assignee), append([]func(*models.Task){func(task *models.Task) {
		task.Title = title
		task.DueAt = new(client.Now().Add(in))
		if assignee != nil {
			task.AssigneeID = &assignee.ID
		}
	}}, more...)...)
}

func TestTheReminderIsScheduledEveryMorningOnOneRunner(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list --json").
		AssertSuccessful().
		AssertOutputContains(`"expression":"0 8 * * *","command":"app tasks:remind-due"`).
		AssertOutputContains(`"on_one_server":true`)
}
