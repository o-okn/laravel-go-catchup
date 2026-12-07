package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/workflow"

	"app/workflows"
)

// SendWeeklyReports starts the weekly report workflow for the seven days that
// end at midnight UTC today. The run's key keeps a second start on the same
// day from sending the reports twice while the first run is still going.
type SendWeeklyReports struct{}

func (*SendWeeklyReports) Name() string { return "reports:weekly" }
func (*SendWeeklyReports) Description() string {
	return "Email each project's owner a report of the past week"
}

func (*SendWeeklyReports) Run(ctx context.Context, c *console.Console) error {
	until := date.Now(ctx).UTC().Truncate(24 * time.Hour)
	report := workflows.WeeklyReport{Since: until.AddDate(0, 0, -7), Until: until}

	started, err := workflow.StartOnce(ctx, "reports.weekly."+until.Format(time.DateOnly), report)
	if err != nil {
		return err
	}
	if started.Outcome == workflow.StartedExisting {
		c.Successf("The weekly report until %s is already running as %s.", until.Format(time.DateOnly), started.ID)
		return nil
	}

	c.Successf("Started the weekly report until %s as %s.", until.Format(time.DateOnly), started.ID)

	return nil
}
