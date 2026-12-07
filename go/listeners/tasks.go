package listeners

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/mails"
	"app/models"
)

type SendTaskAssignedEmail struct {
	Task       models.Task `queue:"model"`
	AssigneeID int64
}

func QueueTaskAssignedEmail(e events.TaskAssigned) SendTaskAssignedEmail {
	return SendTaskAssignedEmail{Task: e.Task, AssigneeID: e.AssigneeID}
}

func (SendTaskAssignedEmail) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
	}
}

func (j SendTaskAssignedEmail) Handle(ctx context.Context) error {
	// The worker re-reads the task, so it may have been reassigned or trashed
	// while the job waited; the email would then be about stale news.
	if j.Task.IsTrashed() || j.Task.AssigneeID == nil || *j.Task.AssigneeID != j.AssigneeID {
		return queue.Delete()
	}

	if err := model.Load(ctx, &j.Task, "assignee", "project"); err != nil {
		return err
	}

	return mail.To(j.Task.Assignee).Send(ctx, mails.TaskAssigned{Task: j.Task})
}
