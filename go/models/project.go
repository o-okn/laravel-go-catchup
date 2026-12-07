package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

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

	TasksCount   *int `json:"tasks_count,omitzero" model:"count"`
	MembersCount *int `json:"members_count,omitzero" model:"count"`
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

func ViewProject(project *Project) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		_, err := roleIn(ctx, project, user)
		return err
	}
}

func UpdateProject(project *Project) auth.Ability[User] {
	return ownerOnly(project, "Only the project's owner can edit it.")
}

func DeleteProject(project *Project) auth.Ability[User] {
	return ownerOnly(project, "Only the project's owner can delete it.")
}

func ManageProjectMembers(project *Project) auth.Ability[User] {
	return ownerOnly(project, "Only the project's owner can manage its members.")
}

func RemoveProjectMember(project *Project, member *ProjectMember) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ManageProjectMembers(project)(ctx, user); err != nil {
			return err
		}

		if member.Join.Role == RoleOwner {
			return auth.Deny("The project's owner can't be removed.")
		}

		return nil
	}
}

func ownerOnly(project *Project, message string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := roleIn(ctx, project, user)
		if err != nil {
			return err
		}

		if role != RoleOwner {
			return auth.Deny(message)
		}

		return nil
	}
}

// roleIn denies outsiders as not found, so they can't tell whether the project exists...
func roleIn(ctx context.Context, project *Project, user *User) (ProjectRole, error) {
	member, err := model.Related[ProjectMember](project, "members").Find(ctx, user.ID)
	if db.IsNotFound(err) {
		return "", auth.DenyAsNotFound()
	}
	if err != nil {
		return "", err
	}

	return member.Join.Role, nil
}
