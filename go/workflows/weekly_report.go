package workflows

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/workflow"

	"app/mails"
	"app/models"
)

// WeeklyReport emails each project's owner a summary of the week that ends at
// Until: tasks completed in [Since, Until), and the open and overdue tasks as
// they stand when the report is aggregated.
type WeeklyReport struct {
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
}

// ProjectStats is what the "aggregate" step counts for one project.
type ProjectStats struct {
	ProjectID int64           `json:"project_id"`
	Completed int             `json:"completed"`
	Overdue   int             `json:"overdue"`
	Open      []AssigneeCount `json:"open"`
}

// AssigneeCount is one assignee's open tasks. AssigneeID is nil for the tasks
// that nobody is assigned to.
type AssigneeCount struct {
	AssigneeID *int64 `json:"assignee_id"`
	Tasks      int    `json:"tasks"`
}

// aggregateConcurrency caps how many projects are counted at once. Each one
// runs three queries at once, so 3 projects use at most 9 of the pool's 10
// connections.
const aggregateConcurrency = 3

func (WeeklyReport) WorkflowName() string {
	return "reports.weekly"
}

func (w WeeklyReport) Handle(run *workflow.Run) (int, error) {
	stats, err := run.Step("aggregate", w.aggregate)
	if err != nil {
		return 0, err
	}

	reports, err := run.Step("build reports", w.buildReports(stats))
	if err != nil {
		return 0, err
	}

	// A report that can't be sent fails the run only after the others are
	// sent, so one owner's bad address doesn't hold back everyone else's.
	var failed []error
	for _, report := range reports {
		name := fmt.Sprintf("send report for project %d", report.ProjectID)
		err := run.Do(name, sendReport(report))
		if _, ok := errors.AsType[*workflow.StepFailedError](err); ok {
			failed = append(failed, err)
			continue
		}
		if err != nil {
			return 0, err
		}
	}

	return len(reports) - len(failed), errors.Join(failed...)
}

// aggregate counts every project at once, a few at a time. It's one step, so
// a failure in any project runs the whole step again on its next try.
func (w WeeklyReport) aggregate(ctx context.Context) ([]ProjectStats, error) {
	projectIDs, err := model.Query[models.Project]().OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}

	return task.Map(ctx, projectIDs, aggregateConcurrency, w.statsFor)
}

func (w WeeklyReport) statsFor(ctx context.Context, projectID int64) (ProjectStats, error) {
	tasks := model.Query[models.Task]().Scope(models.UntrashedTasks).WhereEq("project_id", projectID)
	stats := ProjectStats{ProjectID: projectID}

	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			stats.Completed, err = tasks.
				WhereEq("status", models.StatusDone).
				WhereGe("completed_at", w.Since).
				WhereLt("completed_at", w.Until).
				Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			stats.Overdue, err = tasks.Scope(models.OverdueTasks).Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			stats.Open, err = tasks.Scope(models.IncompleteTasks).
				Select("assignee_id").
				SelectRaw("count(*) as tasks").
				GroupBy("assignee_id").
				Get[AssigneeCount](ctx)
			return err
		},
	)

	return stats, err
}

// buildReports turns the counts into one report per project, with the names
// the email shows.
func (w WeeklyReport) buildReports(stats []ProjectStats) func(context.Context) ([]mails.WeeklyReport, error) {
	return func(ctx context.Context) ([]mails.WeeklyReport, error) {
		var projectIDs, assigneeIDs []int64
		for _, s := range stats {
			projectIDs = append(projectIDs, s.ProjectID)
			for _, open := range s.Open {
				if open.AssigneeID != nil {
					assigneeIDs = append(assigneeIDs, *open.AssigneeID)
				}
			}
		}

		projects, err := model.Query[models.Project]().WhereIn("id", projectIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		users, err := model.Query[models.User]().WhereIn("id", assigneeIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		names := map[int64]string{}
		for _, user := range users {
			names[user.ID] = user.Name
		}

		var reports []mails.WeeklyReport
		for _, s := range stats {
			i := slices.IndexFunc(projects, func(p models.Project) bool { return p.ID == s.ProjectID })
			if i < 0 {
				continue // deleted since it was counted
			}

			report := mails.WeeklyReport{
				ProjectID:   s.ProjectID,
				ProjectName: projects[i].Name,
				OwnerID:     projects[i].OwnerID,
				Since:       w.Since,
				Until:       w.Until,
				Completed:   s.Completed,
				Overdue:     s.Overdue,
			}
			var unassigned []mails.AssigneeTaskCount
			for _, open := range s.Open {
				if open.AssigneeID == nil {
					unassigned = append(unassigned, mails.AssigneeTaskCount{Tasks: open.Tasks})
					continue
				}
				report.Open = append(report.Open, mails.AssigneeTaskCount{Name: names[*open.AssigneeID], Tasks: open.Tasks})
			}
			slices.SortFunc(report.Open, busiestFirst)
			report.Open = append(report.Open, unassigned...)
			reports = append(reports, report)
		}

		return reports, nil
	}
}

func busiestFirst(a, b mails.AssigneeTaskCount) int {
	return cmp.Or(cmp.Compare(b.Tasks, a.Tasks), cmp.Compare(a.Name, b.Name))
}

// sendReport sends one project's report to its owner. Each project is a step
// of its own, so a run that fails here and is retried doesn't send the reports
// that already went out again.
func sendReport(report mails.WeeklyReport) func(context.Context) error {
	return func(ctx context.Context) error {
		owner, err := model.Find[models.User](ctx, report.OwnerID)
		if db.IsNotFound(err) {
			return nil // the owner, and so the project, was deleted after the reports were built
		}
		if err != nil {
			return err
		}

		return mail.To(&owner).Send(ctx, report)
	}
}
