package models

import "time"

type Attachment struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    *int64    `json:"user_id"`
	Name      string    `json:"name"`
	Path      string    `json:"-"`
	MimeType  string    `json:"mime_type"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}
