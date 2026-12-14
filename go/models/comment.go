package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Comment struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func DeleteComment(comment *Comment) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if comment.UserID != user.ID {
			return auth.Deny("You can only delete your own comments.")
		}

		return nil
	}
}
