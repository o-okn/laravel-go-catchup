package models

import "time"

type Tag struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	Tasks   []Task   `json:"tasks,omitzero" model:"belongs_to_many,scope=Untrashed"`
}
