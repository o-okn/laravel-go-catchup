package events

import (
	"fmt"

	"go.laravel.com/broadcast"

	"app/models"
)

// TaskAssigned is dispatched when a task gets a new assignee, on create or on
// update. Unassigning a task (AssigneeID becoming nil) dispatches nothing.
type TaskAssigned struct {
	Task       models.Task
	AssigneeID int64
}

// TaskStatusChanged is broadcast to the members who have the task's project
// open, so their pages reload the task without a refresh.
type TaskStatusChanged struct {
	ProjectID int64             `json:"project_id"`
	TaskID    int64             `json:"task_id"`
	Status    models.TaskStatus `json:"status"`
}

func (e TaskStatusChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("projects.%d", e.ProjectID))}
}
