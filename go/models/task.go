package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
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
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`
	Status      TaskStatus `json:"status" db:",default"`
	Priority    Priority   `json:"priority" db:",default"`
	DueAt       *time.Time `json:"due_at"`
	AssigneeID  *int64     `json:"assignee_id"`
	CreatorID   int64      `json:"creator_id"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`

	Project     *Project     `json:"project,omitzero" model:"belongs_to"`
	Assignee    *User        `json:"assignee,omitzero" model:"belongs_to"`
	Creator     *User        `json:"creator,omitzero" model:"belongs_to"`
	Comments    []Comment    `json:"comments,omitzero" model:"has_many"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many"`
	Tags        []Tag        `json:"tags,omitzero" model:"belongs_to_many"`

	CommentsCount *int `json:"comments_count,omitzero" model:"count"`
}

// Creating and Updating keep completed_at in step with the status, whichever
// handler or action writes it, so the weekly report can count the week's
// completions. A completed_at the write sets itself (a factory) is kept.
func (t *Task) Creating(ctx context.Context) error {
	if t.Status == StatusDone && t.CompletedAt == nil {
		t.CompletedAt = new(date.Now(ctx))
	}

	return nil
}

func (t *Task) Updating(ctx context.Context, values db.Values) error {
	status, changed := values["status"]
	if _, set := values["completed_at"]; !changed || set {
		return nil
	}

	switch {
	case fmt.Sprint(status) == string(StatusDone):
		values["completed_at"] = date.Now(ctx)
	case t.Status == StatusDone:
		values["completed_at"] = nil
	}

	return nil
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
