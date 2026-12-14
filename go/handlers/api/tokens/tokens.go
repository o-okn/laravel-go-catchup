package tokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewToken struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

// Store trades an email and password for a new API token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "The provided credentials are incorrect.")
	}

	token, err := actions.IssueAPIToken(r, user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"token": token})
}

// Destroy revokes the token the request was sent with.
func Destroy(r *web.Request) *web.Response {
	_, err := model.Query[models.APIToken]().
		WhereEq("token", actions.HashAPIToken(r.BearerToken())).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// User is the request guard for API routes: it finds the user whose token
// the request carries in its Authorization: Bearer header.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		With("user").
		WhereEq("token", actions.HashAPIToken(plain)).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": date.Now(r)}); err != nil {
		return nil, err
	}

	return token.User, nil
}
