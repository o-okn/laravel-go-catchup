package mails

import (
	"time"

	"go.laravel.com/mail"
)

// WeeklyReport is one project's summary for its owner. It holds plain values
// rather than models, because the weekly report workflow saves it as a step's
// output and reads it back as JSON.
type WeeklyReport struct {
	ProjectID   int64               `json:"project_id"`
	ProjectName string              `json:"project_name"`
	OwnerID     int64               `json:"owner_id"`
	Since       time.Time           `json:"since"`
	Until       time.Time           `json:"until"`
	Completed   int                 `json:"completed"`
	Overdue     int                 `json:"overdue"`
	Open        []AssigneeTaskCount `json:"open"`
}

// AssigneeTaskCount is how many open tasks one assignee has. Name is empty
// for the tasks that nobody is assigned to.
type AssigneeTaskCount struct {
	Name  string `json:"name"`
	Tasks int    `json:"tasks"`
}

func (m WeeklyReport) Build() mail.Message {
	return mail.Message{
		Subject: "Weekly report: " + m.ProjectName,
		View:    "mails.weekly-report",
		Data:    m,
	}
}
