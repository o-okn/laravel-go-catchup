package models

import "time"

type ProjectRole string

const (
	RoleOwner  ProjectRole = "owner"
	RoleMember ProjectRole = "member"
)

type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	OwnerID     int64     `json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Owner   *User           `json:"owner,omitzero" model:"belongs_to"`
	Members []ProjectMember `json:"members,omitzero" model:"belongs_to_many"`
	Tasks   []Task          `json:"tasks,omitzero" model:"has_many,scope=Untrashed"`
	Tags    []Tag           `json:"tags,omitzero" model:"has_many"`

	TasksCount *int `json:"tasks_count,omitzero" model:"count"`
}

// Membership is a row of project_user: a user's role in a project.
type Membership struct {
	Role      ProjectRole `json:"role"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// ProjectMember is one of a project's members, with its row of project_user.
type ProjectMember struct {
	User
	Join Membership `json:"join" model:"join"`
}
