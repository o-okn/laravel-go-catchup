// Package api holds the shapes of the JSON API's responses. Handlers convert
// models to these types instead of returning the models, so a column added to
// a model (or a user's email address) never reaches API clients by accident.
package api

import (
	"time"

	"app/models"
)

// Data wraps a response body in a data key, as the PHP API resources do.
type Data[T any] struct {
	Data T `json:"data"`
}

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Project struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description"`
	MembersCount int       `json:"members_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Task struct {
	ID        int64             `json:"id"`
	ProjectID int64             `json:"project_id"`
	Title     string            `json:"title"`
	Body      *string           `json:"body"`
	Status    models.TaskStatus `json:"status"`
	Priority  models.Priority   `json:"priority"`
	DueAt     *time.Time        `json:"due_at"`
	Assignee  *User             `json:"assignee"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func UserFrom(user *models.User) *User {
	if user == nil {
		return nil
	}

	return &User{ID: user.ID, Name: user.Name}
}

// ProjectFrom expects the project loaded with WithCount("members").
func ProjectFrom(project models.Project) Project {
	var members int
	if project.MembersCount != nil {
		members = *project.MembersCount
	}

	return Project{
		ID:           project.ID,
		Name:         project.Name,
		Description:  project.Description,
		MembersCount: members,
		CreatedAt:    project.CreatedAt,
		UpdatedAt:    project.UpdatedAt,
	}
}

// TaskFrom expects the task loaded with its assignee.
func TaskFrom(task models.Task) Task {
	return Task{
		ID:        task.ID,
		ProjectID: task.ProjectID,
		Title:     task.Title,
		Body:      task.Body,
		Status:    task.Status,
		Priority:  task.Priority,
		DueAt:     task.DueAt,
		Assignee:  UserFrom(task.Assignee),
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}
}
