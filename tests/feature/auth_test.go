package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func TestGuestIsRedirectedToLoginAndJsonReceives401(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/dashboard").
		AssertRedirectToRoute("login")

	inertiaClient(t, client).Get("/dashboard").
		AssertRedirectToRoute("login").
		AssertOK().
		AssertJSONPath("component", "Auth/Login")

	client.GetJSON("/dashboard").
		AssertUnauthorized()
}

func TestAuthenticatedUserIsRedirectedAwayFromGuestRoutes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	ic := inertiaClient(t, client).ActingAs(&user)

	ic.Get("/login").
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard")

	ic.Get("/forgot-password").
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard")
}

func TestUserCanLoginWithNormalizedEmailAndLogoutClearsEncryptedHistory(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "ValidPass!2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "operator@starterkit.test"
		u.Password = hashed
	})
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	ic := inertiaClient(t, client)

	ic.Post("/login", url.Values{
		"email":    {"  OPERATOR@StarterKit.test  "},
		"password": {"ValidPass!2026"},
		"remember": {"true"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard").
		AssertProp("auth.user.id", user.ID).
		AssertProp("auth.roles", []string{"user"}).
		AssertProp("auth.permissions", []string{"dashboard.view"}).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")

	loggedOut := ic.Post("/logout", nil).
		AssertRedirectToRoute("login").
		AssertOK().
		AssertJSONPath("component", "Auth/Login").
		AssertJSONPath("clearHistory", true).
		AssertProp("auth.user", nil)

	loggedOut.Reload().
		AssertOK().
		AssertJSONMissingPath("clearHistory")

	ic.Get("/dashboard").
		AssertRedirectToRoute("login")
}

func TestLoginValidatesInputRejectsInvalidCredentialsAndThrottlesAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "CorrectPass!2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "throttle@starterkit.test"
		u.Password = hashed
	})
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	ic := inertiaClient(t, client)

	ic.From("/login").Post("/login", url.Values{}).
		AssertRedirectBackWithErrors("email", "password")

	for range 5 {
		ic.From("/login").Post("/login", url.Values{
			"email":    {"throttle@starterkit.test"},
			"password": {"wrong-password"},
		}).AssertRedirectBackWithErrors("email")
	}

	ic.From("/login").Post("/login", url.Values{
		"email":    {"throttle@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).AssertRedirectBackWithErrors("email")

	ic.Travel(61*time.Second).Post("/login", url.Values{
		"email":    {"throttle@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertProp("auth.user.id", user.ID)
}

func TestPasswordResetFlowPreventsEmailEnumerationAndUpdatesPasswordSingleUse(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "reset@starterkit.test"
	})

	ic := inertiaClient(t, client)
	expectedNotice := "Jika email terdaftar, tautan atur ulang kata sandi telah dikirim."

	ic.From("/forgot-password").Post("/forgot-password", url.Values{
		"email": {"unknown@starterkit.test"},
	}).
		AssertRedirectBackWithoutErrors().
		AssertFlash("success", expectedNotice)

	emails.AssertNothingSent()

	ic.From("/forgot-password").Post("/forgot-password", url.Values{
		"email": {"  RESET@starterkit.test  "},
	}).
		AssertRedirectBackWithoutErrors().
		AssertFlash("success", expectedNotice)

	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)

	queued := emails.Queued[auth.ResetPasswordEmail]()
	parsed, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse reset link: %v", err)
	}
	token := strings.TrimPrefix(parsed.Path, "/reset-password/")
	if token == "" || token == parsed.Path {
		t.Fatalf("unexpected reset link path: %s", parsed.Path)
	}

	ic.Get(parsed.RequestURI()).
		AssertOK().
		AssertJSONPath("component", "Auth/ResetPassword").
		AssertProp("token", token).
		AssertProp("email", user.Email)

	ic.From(parsed.RequestURI()).Post("/reset-password", url.Values{
		"token":                 {"invalid-token"},
		"email":                 {user.Email},
		"password":              {"NewValidPass!2026"},
		"password_confirmation": {"NewValidPass!2026"},
	}).AssertRedirectBackWithErrors("email")

	ic.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"NewValidPass!2026"},
		"password_confirmation": {"NewValidPass!2026"},
	}).
		AssertRedirectToRoute("login").
		AssertOK().
		AssertFlash("success", "Kata sandi berhasil diperbarui. Silakan masuk dengan kata sandi baru.")

	ic.From(parsed.RequestURI()).Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"AnotherPass!2026"},
		"password_confirmation": {"AnotherPass!2026"},
	}).AssertRedirectBackWithErrors("email")

	client.Refresh(&user)
	if !hash.Check("NewValidPass!2026", user.Password) {
		t.Fatal("expected user password in database to match new reset password")
	}
}
