package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedFromTheDashboardToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUnverifiedUsersAreRedirectedFromTheDashboardToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")
}

func TestVerifiedUsersCanVisitTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.name", user.Name).
		AssertPropMissing("auth.user.password")
}
