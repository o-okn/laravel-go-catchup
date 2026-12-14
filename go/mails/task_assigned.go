package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// TaskAssigned expects Task with its project and assignee loaded.
type TaskAssigned struct {
	Task models.Task
}

func (m TaskAssigned) Build() mail.Message {
	return mail.Message{
		Subject: "You were assigned: " + m.Task.Title,
		View:    "mails.task-assigned",
		Data:    m,
	}
}
