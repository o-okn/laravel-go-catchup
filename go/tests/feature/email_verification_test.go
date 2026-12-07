package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheVerificationNoticeRendersForUnverifiedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertProp("email", user.Email)
}

func TestVerifiedUsersSkipTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/email/verify").AssertRedirect("/dashboard")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil).
		AssertRedirect("/").
		AssertFlash("status", "We've sent you a new verification link.")

	link := verificationLink(t, emails)

	client.ActingAs(&user).Get(link).AssertRedirect("/dashboard")

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Error("expected email_verified_at to be set")
	}
}

func TestAnExpiredVerificationLinkGoesBackToTheNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationLink(t, emails)

	client.Travel(61 * time.Minute)

	client.ActingAs(&user).Get(link).AssertRedirect("/email/verify")

	unverified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unverified.EmailVerifiedAt != nil {
		t.Error("expected email_verified_at to stay empty")
	}
}

func TestAnotherUsersVerificationLinkIsRejected(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationLink(t, emails)

	client.ActingAs(&other).Get(link).AssertRedirect("/email/verify")
}

func verificationLink(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return link.RequestURI()
}

func TestAVerifiedUserOpeningAnExpiredLinkGoesToTheDashboardWithoutAnError(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationLink(t, emails)
	client.ActingAs(&user).Get(link).AssertRedirect("/dashboard")

	client.Travel(61 * time.Minute)

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&verified).Get(link).AssertRedirect("/dashboard").AssertFlashMissing("status")
}
