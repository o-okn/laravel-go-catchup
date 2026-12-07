package models

import (
	"time"

	"go.laravel.com/model"
)

type TaskStatus string

const (
	StatusTodo  TaskStatus = "todo"
	StatusDoing TaskStatus = "doing"
	StatusDone  TaskStatus = "done"
)

type Priority int16

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 2
	PriorityHigh   Priority = 3
)

type Task struct {
	ID         int64      `json:"id"`
	ProjectID  int64      `json:"project_id"`
	Title      string     `json:"title"`
	Body       *string    `json:"body"`
	Status     TaskStatus `json:"status" db:",default"`
	Priority   Priority   `json:"priority" db:",default"`
	DueAt      *time.Time `json:"due_at"`
	AssigneeID *int64     `json:"assignee_id"`
	CreatorID  int64      `json:"creator_id"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`

	Project     *Project     `json:"project,omitzero" model:"belongs_to"`
	Assignee    *User        `json:"assignee,omitzero" model:"belongs_to"`
	Creator     *User        `json:"creator,omitzero" model:"belongs_to"`
	Comments    []Comment    `json:"comments,omitzero" model:"has_many"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many"`
	Tags        []Tag        `json:"tags,omitzero" model:"belongs_to_many"`

	CommentsCount *int `json:"comments_count,omitzero" model:"count"`
}

// Untrashed is the scope that relationships name with scope=Untrashed, so
// they skip soft-deleted tasks the way Eloquent's SoftDeletes does...
func (Task) Untrashed(q *model.Builder[Task]) *model.Builder[Task] {
	return UntrashedTasks(q)
}

func UntrashedTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNull("deleted_at")
}

func TrashedTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNotNull("deleted_at")
}

func IncompleteTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNe("status", StatusDone)
}

func OverdueTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.Scope(IncompleteTasks).WherePast("due_at")
}

func (t *Task) IsTrashed() bool {
	return t.DeletedAt != nil
}
