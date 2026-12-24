package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"

	"app/actions"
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

func TestLoginAllowsFiveFailuresAndResetsCounterOnSuccess(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "CorrectPass!2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "fivefails@starterkit.test"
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
			"email":    {"fivefails@starterkit.test"},
			"password": {"wrong-password"},
		}).
			AssertRedirectBackWithErrors("email").
			AssertInvalidMessage("email", "Email atau kata sandi tidak sesuai.").
			AssertFlashMissing("error")
	}

	// Sixth attempt with valid credentials succeeds because lockout only triggers on the 6th failure.
	ic.From("/login").Post("/login", url.Values{
		"email":    {"  FIVEFAILS@StarterKit.test  "},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertProp("auth.user.id", user.ID).
		AssertFlash("success", "Berhasil masuk ke akun.")

	key := actions.LoginAttemptKey("fivefails@starterkit.test", "192.0.2.1")
	remainingRows, err := db.Table("login_attempts").WhereEq("attempt_key", key).Count(ctx)
	if err != nil {
		t.Fatalf("count login_attempts after success: %v", err)
	}
	if remainingRows != 0 {
		t.Fatalf("expected login_attempts counter reset after login success, got %d rows", remainingRows)
	}

	// Logging out and failing 5 more times must still allow a valid login, proving counter reset to 0.
	ic.Post("/logout", nil).AssertRedirectToRoute("login")

	for range 5 {
		ic.From("/login").Post("/login", url.Values{
			"email":    {"fivefails@starterkit.test"},
			"password": {"wrong-again"},
		}).
			AssertRedirectBackWithErrors("email").
			AssertFlashMissing("error")
	}

	ic.From("/login").Post("/login", url.Values{
		"email":    {"fivefails@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertProp("auth.user.id", user.ID)
}

func TestLoginLocksForOneHourOnSixthFailureAndUnlocksAfterExpiry(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "CorrectPass!2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "lockout@starterkit.test"
		u.Password = hashed
	})
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	ic := inertiaClient(t, client)

	for range 5 {
		ic.From("/login").Post("/login", url.Values{
			"email":    {"lockout@starterkit.test"},
			"password": {"wrong-password"},
		}).
			AssertRedirectBackWithErrors("email").
			AssertFlashMissing("error")
	}

	// 6th failed attempt activates a 60-minute lockout and notifies via error bag and flash.error.
	ic.From("/login").Post("/login", url.Values{
		"email":    {"LOCKOUT@StarterKit.test"},
		"password": {"wrong-password"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertInvalidMessage("email", "60 menit").
		AssertFlash("error", "Terlalu banyak percobaan masuk yang gagal. Silakan coba lagi dalam 60 menit.")

	// Even valid credentials must be rejected while locked out, reporting remaining minutes (+25m => 35m left).
	ic.Travel(25*time.Minute).From("/login").Post("/login", url.Values{
		"email":    {"lockout@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertInvalidMessage("email", "35 menit").
		AssertFlash("error", "Terlalu banyak percobaan masuk yang gagal. Silakan coba lagi dalam 35 menit.").
		AssertGuest()

	// Still blocked at +59m (+34m more => 1m left).
	ic.Travel(34*time.Minute).From("/login").Post("/login", url.Values{
		"email":    {"lockout@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertInvalidMessage("email", "1 menit").
		AssertGuest()

	// Different IP is isolated and not locked out.
	client.NewBrowser().WithIP("203.0.113.9").Post("/login", url.Values{
		"email":    {"lockout@starterkit.test"},
		"password": {"CorrectPass!2026"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticatedAs(&user)

	// After 60 minutes (+1m1s more => 60m1s total), lockout expires and counter resets to 0.
	ic.Travel(time.Minute+time.Second).From("/login").Post("/login", url.Values{
		"email":    {"lockout@starterkit.test"},
		"password": {"wrong-after-expiry"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertInvalidMessage("email", "Email atau kata sandi tidak sesuai.").
		AssertFlashMissing("error")

	ic.Travel(time.Second).Post("/login", url.Values{
		"email":    {"lockout@starterkit.test"},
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
