package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// RemindDueTasks emails each assignee one list of their open tasks that are
// due within the next 24 hours.
type RemindDueTasks struct{}

func (*RemindDueTasks) Name() string { return "tasks:remind-due" }
func (*RemindDueTasks) Description() string {
	return "Email each assignee their tasks due within 24 hours"
}

func (*RemindDueTasks) Run(ctx context.Context, c *console.Console) error {
	now := date.Now(ctx)

	tasks, err := model.Query[models.Task]().
		Scope(models.UntrashedTasks).
		Scope(models.IncompleteTasks).
		WhereNotNull("assignee_id").
		WhereGt("due_at", now).
		WhereLe("due_at", now.Add(24*time.Hour)).
		With("assignee", "project").
		OrderBy("due_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	var assignees []*models.User
	byAssignee := map[int64][]models.Task{}
	for _, task := range tasks {
		if _, seen := byAssignee[task.Assignee.ID]; !seen {
			assignees = append(assignees, task.Assignee)
		}
		byAssignee[task.Assignee.ID] = append(byAssignee[task.Assignee.ID], task)
	}

	for _, assignee := range assignees {
		reminder := mails.DueTasksReminder{Assignee: *assignee, Tasks: byAssignee[assignee.ID]}
		if err := mail.To(assignee).Queue(ctx, reminder); err != nil {
			return err
		}
	}

	c.Successf("Queued reminders to %d assignees about %d tasks.", len(assignees), len(tasks))

	return nil
}
