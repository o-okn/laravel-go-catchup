package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// IssueAPIToken stores a new token for the user and returns its plain text,
// which is shown to the client once and never stored.
func IssueAPIToken(ctx context.Context, user *models.User, name string) (string, error) {
	plain := str.Random(40)

	token := models.APIToken{UserID: user.ID, Name: name, Token: HashAPIToken(plain)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

// HashAPIToken is what the api_tokens table stores for a plain-text token. A
// long random token needs no bcrypt, and SHA-256 lets the database look it up.
func HashAPIToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
