package models

import "time"

// APIToken is a personal access token. Token holds the SHA-256 hash of the
// plain-text token, which only the client keeps.
type APIToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Token      string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}
