package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.id", user.ID)
}

func TestUsersCanBeRememberedFromTheInertiaForm(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "password", "remember": "1"}).
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")
}

func TestUsersCannotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginAttemptsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoggedInUsersAreRedirectedAwayFromTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Register")
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"Test@Example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Test User", "email": "test@example.com", "email_verified_at": nil})

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	if !sent[0].HasTo("test@example.com") {
		t.Errorf("verification email went to the wrong address")
	}
}

func TestRegistrationRejectsATakenEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {"Someone Else"},
		"email":                 {user.Email},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).
		AssertInvalid("email").
		AssertGuest()
}

func TestRegistrationRequiresAMatchingConfirmation(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"test@example.com"},
		"password":              {"password"},
		"password_confirmation": {"different"},
	}).
		AssertInvalid("password").
		AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"email": "test@example.com"})
}
