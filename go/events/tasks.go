package events

import "app/models"

// TaskAssigned is dispatched when a task gets a new assignee, on create or on
// update. Unassigning a task (AssigneeID becoming nil) dispatches nothing.
type TaskAssigned struct {
	Task       models.Task
	AssigneeID int64
}
