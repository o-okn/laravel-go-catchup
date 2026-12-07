package actions

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// CreateTask stores the task and tells its assignee, if it has one.
func CreateTask(ctx context.Context, task *models.Task) error {
	if err := model.Create(ctx, task); err != nil {
		return err
	}

	announceAssignee(ctx, task, 0)

	return nil
}

// UpdateTask saves the changes, tells the assignee when it's someone new, and
// broadcasts a status change to the project's other open pages.
func UpdateTask(ctx context.Context, task *models.Task, values db.Values) error {
	assignee, status := assigneeOf(task), task.Status
	if err := model.Update(ctx, task, values); err != nil {
		return err
	}

	announceAssignee(ctx, task, assignee)
	announceStatus(ctx, task, status)

	return nil
}

// TrashTask soft-deletes a task; model.Delete would remove the row for good...
func TrashTask(ctx context.Context, task *models.Task) error {
	return model.Update(ctx, task, db.Values{"deleted_at": date.Now(ctx)})
}

func RestoreTask(ctx context.Context, task *models.Task) error {
	return model.Update(ctx, task, db.Values{"deleted_at": nil})
}

// announceAssignee dispatches TaskAssigned when the task's assignee is someone
// other than before. The task is already saved, so a failed dispatch is
// reported instead of failing the request.
func announceAssignee(ctx context.Context, task *models.Task, before int64) {
	assignee := assigneeOf(task)
	if assignee == 0 || assignee == before {
		return
	}

	if err := event.Dispatch(ctx, events.TaskAssigned{Task: *task, AssigneeID: assignee}); err != nil {
		laravel.Report(ctx, err)
	}
}

// announceStatus broadcasts TaskStatusChanged when the status moved. ToOthers
// skips the browser tab that made the change, which already has the new page.
func announceStatus(ctx context.Context, task *models.Task, before models.TaskStatus) {
	if task.Status == before {
		return
	}

	err := event.Dispatch(broadcast.ToOthers(ctx), events.TaskStatusChanged{
		ProjectID: task.ProjectID,
		TaskID:    task.ID,
		Status:    task.Status,
	})
	if err != nil {
		laravel.Report(ctx, err)
	}
}

// assigneeOf returns the assignee's ID, or 0 when the task is unassigned.
func assigneeOf(task *models.Task) int64 {
	if task.AssigneeID == nil {
		return 0
	}

	return *task.AssigneeID
}
