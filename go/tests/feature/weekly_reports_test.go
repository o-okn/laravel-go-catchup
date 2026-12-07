package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
	"app/workflows"
)

// The weekly report in these tests covers Monday 2026-12-07 to Monday
// 2026-12-14 (UTC), and runs at 08:00 on the 14th, as the schedule does.
var (
	reportSince = time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	reportUntil = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	reportWeek  = workflows.WeeklyReport{Since: reportSince, Until: reportUntil}
)

func TestTheWeeklyReportCountsEachProjectAndEmailsItsOwner(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8 * time.Hour))
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Olive" })
	member := client.Create(factories.User, func(u *models.User) { u.Name = "Max" })
	project := client.Create(factories.Project.For("owner", owner), func(p *models.Project) { p.Name = "Launch" })
	addMember(t, client, &project, &member)
	other := client.Create(factories.Project.For("owner", member), func(p *models.Project) { p.Name = "Quiet" })
	emails := mailtest.New(client)

	completedOn := func(day time.Time) func(*models.Task) {
		return func(task *models.Task) {
			task.Status = models.StatusDone
			task.CompletedAt = new(day)
		}
	}
	assignedTo := func(user *models.User) func(*models.Task) {
		return func(task *models.Task) { task.AssigneeID = &user.ID }
	}
	dueOn := func(day time.Time) func(*models.Task) {
		return func(task *models.Task) { task.DueAt = new(day) }
	}

	client.Create(taskIn(&project, &owner), completedOn(reportSince))
	client.Create(taskIn(&project, &owner), completedOn(reportUntil.Add(-time.Second)))
	client.Create(taskIn(&project, &owner), completedOn(reportSince.Add(-time.Second)))
	client.Create(taskIn(&project, &owner), completedOn(reportUntil))
	trashed := client.Create(taskIn(&project, &owner), completedOn(reportSince.Add(time.Hour)))
	if err := actions.TrashTask(client.Context(), &trashed); err != nil {
		t.Fatal(err)
	}

	client.Create(taskIn(&project, &owner), assignedTo(&member), dueOn(reportUntil.Add(-24*time.Hour)))
	client.Create(taskIn(&project, &owner), assignedTo(&member), dueOn(reportUntil.Add(7*24*time.Hour)))
	client.Create(taskIn(&project, &owner), assignedTo(&owner), func(task *models.Task) {
		task.Status = models.StatusDoing
		task.DueAt = nil
	})
	client.Create(taskIn(&project, &owner), dueOn(reportUntil.Add(-48*time.Hour)))
	client.Create(taskIn(&project, &owner), assignedTo(&member), completedOn(reportSince.Add(time.Hour)), dueOn(reportSince))
	client.Create(taskIn(&other, &member), assignedTo(&member), dueOn(reportSince))

	workflowtest.Start(client, reportWeek).
		AssertCompletedWith(2).
		AssertStepTries("aggregate", 1)

	emails.AssertSentTimes[mails.WeeklyReport](2)
	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return email.HasTo(owner.Email) && len(email.To) == 1 &&
			m.ProjectID == project.ID &&
			m.Completed == 3 &&
			m.Overdue == 2 &&
			slices.Equal(m.Open, []mails.AssigneeTaskCount{{Name: "Max", Tasks: 2}, {Name: "Olive", Tasks: 1}, {Tasks: 1}}) &&
			m.Since.Equal(reportSince) && m.Until.Equal(reportUntil) &&
			email.Subject == "Weekly report: Launch" &&
			strings.Contains(email.Text, "Completed this week: 3") &&
			strings.Contains(email.Text, "Overdue now: 2") &&
			strings.Contains(email.Text, "Unassigned: 1") &&
			strings.Contains(email.HTML, projectPath(&project))
	})
	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return email.HasTo(member.Email) && len(email.To) == 1 &&
			m.ProjectID == other.ID &&
			m.Completed == 0 &&
			m.Overdue == 1 &&
			slices.Equal(m.Open, []mails.AssigneeTaskCount{{Name: "Max", Tasks: 1}})
	})
}

func TestAProjectWithoutTasksStillGetsAReport(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8 * time.Hour))
	owner := client.Create(factories.User)
	client.Create(factories.Project.For("owner", owner))
	emails := mailtest.New(client)

	workflowtest.Start(client, reportWeek).AssertCompletedWith(1)

	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return email.HasTo(owner.Email) && m.Completed == 0 && m.Overdue == 0 && len(m.Open) == 0 &&
			strings.Contains(email.Text, "No open tasks.")
	})
}

func TestARetriedSendDoesNotSendTheOtherReportsAgain(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8 * time.Hour))
	first, broken := client.Create(factories.User), client.Create(factories.User)
	healthy := client.Create(factories.Project.For("owner", first))
	failing := client.Create(factories.Project.For("owner", broken))
	breakEmail(t, client, &broken)
	emails := mailtest.New(client)

	run := workflowtest.Start(client, reportWeek).
		AssertRetrying(sendStep(&failing)).
		AssertStepRan(sendStep(&healthy))
	emails.AssertSentTimes[mails.WeeklyReport](1)

	fixEmail(t, client, &broken)
	client.Travel(10 * time.Second)
	run.Advance().
		AssertCompletedWith(2).
		AssertStepTries("aggregate", 1).
		AssertStepTries("build reports", 1).
		AssertStepTries(sendStep(&healthy), 1).
		AssertStepTries(sendStep(&failing), 2)

	emails.AssertSentTimes[mails.WeeklyReport](2)
	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return m.ProjectID == healthy.ID && email.HasTo(first.Email)
	})
	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return m.ProjectID == failing.ID && email.HasTo(broken.Email)
	})
}

func TestAFailedRunResumesFromTheFailedStepWithWorkflowRetry(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8 * time.Hour))
	broken, last := client.Create(factories.User), client.Create(factories.User)
	failing := client.Create(factories.Project.For("owner", broken))
	healthy := client.Create(factories.Project.For("owner", last))
	breakEmail(t, client, &broken)
	emails := mailtest.New(client)

	// A step is tried three times, 10 seconds and then a minute apart. The
	// reports after the failing one still go out before the run fails.
	run := workflowtest.Start(client, reportWeek).AssertRetrying(sendStep(&failing))
	client.Travel(10 * time.Second)
	run.Advance().AssertRetrying(sendStep(&failing))
	client.Travel(time.Minute)
	run.Advance().
		AssertFailedWith("isn't a valid email address").
		AssertStepTries(sendStep(&failing), 3).
		AssertStepTries(sendStep(&healthy), 1)
	emails.AssertSentTimes[mails.WeeklyReport](1)
	emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {
		return m.ProjectID == healthy.ID && email.HasTo(last.Email)
	})

	fixEmail(t, client, &broken)
	client.Command("workflow:retry " + string(run.ID())).AssertSuccessful()

	run.Advance().AssertCompletedWith(2).AssertStepTries(sendStep(&healthy), 1)
	emails.AssertSentTimes[mails.WeeklyReport](2)
	emails.AssertSent(func(m mails.WeeklyReport, _ *mail.Email) bool { return m.ProjectID == failing.ID })
}

func TestAReportWhoseOwnerWasDeletedIsSkipped(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8 * time.Hour))
	emails := mailtest.New(client)

	workflowtest.Start(client, reportWeek,
		workflowtest.WithStep("build reports", []mails.WeeklyReport{{ProjectID: 1, OwnerID: 999999}}),
	).AssertCompletedWith(1)

	emails.AssertNothingSent()
}

func TestTheCommandStartsTheReportForThePastSevenDays(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil.Add(8*time.Hour + 30*time.Minute))
	started := workflowtest.New(client)

	client.Command("reports:weekly").
		AssertSuccessful().
		AssertErrorOutputContains("Started the weekly report until 2026-12-14")

	started.AssertStartedTimes[workflows.WeeklyReport](1)
	started.AssertStarted(func(w workflows.WeeklyReport) bool {
		return w.Since.Equal(reportSince) && w.Until.Equal(reportUntil)
	})
}

func TestTheWeeklyReportIsScheduledOnMondayMorningsOnOneRunner(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list --json").
		AssertSuccessful().
		AssertOutputContains(`"expression":"0 8 * * 1","command":"app reports:weekly"`).
		AssertOutputContains(`"command":"app workflow:recover"`).
		AssertOutputContains(`"command":"app workflow:prune"`)
}

func TestCompletingATaskStampsWhenItWasCompleted(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))
	task := client.Create(taskIn(&project, &user))

	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"status": {"done"}}).AssertRedirect(taskPath(&task))
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "completed_at": reportUntil})

	client.Travel(time.Hour)
	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"title": {"Renamed"}}).AssertRedirect(taskPath(&task))
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "completed_at": reportUntil})

	client.ActingAs(&user).Patch(taskPath(&task), url.Values{"status": {"doing"}}).AssertRedirect(taskPath(&task))
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "completed_at": nil})
}

func TestATaskCreatedAsDoneIsStampedToo(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(reportUntil)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("owner", user))

	client.ActingAs(&user).Post(tasksPath(&project), url.Values{
		"title":    {"Already shipped"},
		"status":   {"done"},
		"priority": {"2"},
	})

	client.AssertDatabaseHas("tasks", db.Values{"title": "Already shipped", "completed_at": reportUntil})
}

func sendStep(project *models.Project) string {
	return "send report for project " + strconv.FormatInt(project.ID, 10)
}

// breakEmail stands in for a mail server that rejects the owner's address.
func breakEmail(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()

	if err := model.Update(client.Context(), user, db.Values{"email": "not an address"}); err != nil {
		t.Fatal(err)
	}
}

func fixEmail(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()

	if err := model.Update(client.Context(), user, db.Values{"email": "fixed-" + strconv.FormatInt(user.ID, 10) + "@example.com"}); err != nil {
		t.Fatal(err)
	}
}
