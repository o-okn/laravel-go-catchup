package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// DueTasksReminder expects Tasks with their projects loaded.
type DueTasksReminder struct {
	Assignee models.User
	Tasks    []models.Task
}

func (m DueTasksReminder) Build() mail.Message {
	return mail.Message{
		Subject: "Tasks due within 24 hours",
		View:    "mails.due-tasks-reminder",
		Data:    m,
	}
}
