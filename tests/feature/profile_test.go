package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/date"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func TestProfileEndpointsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/profile").AssertRedirectToRoute("login")
	client.WithoutRedirects().Put("/profile", url.Values{"name": {"Guest"}}).AssertRedirectToRoute("login")
	client.WithoutRedirects().Patch("/profile", url.Values{"name": {"Guest"}}).AssertRedirectToRoute("login")
	client.WithoutRedirects().Put("/profile/password", url.Values{}).AssertRedirectToRoute("login")
	client.WithoutRedirects().Patch("/profile/password", url.Values{}).AssertRedirectToRoute("login")

	client.GetJSON("/profile").AssertUnauthorized()
	client.PutJSON("/profile", map[string]string{"name": "Guest"}).AssertUnauthorized()
	client.PutJSON("/profile/password", map[string]string{}).AssertUnauthorized()
}

func TestAuthenticatedUserCanViewAndUpdateOwnProfileWithAntiIDORAndAntiMassAssignment(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "ProfilePass!2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	verifiedAt := date.Now(ctx)
	user := client.Create(factories.User, func(u *models.User) {
		u.Name = "User Awal"
		u.Email = "awal@starterkit.test"
		u.Password = hashed
		u.EmailVerifiedAt = &verifiedAt
	})
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	other := client.Create(factories.User, func(u *models.User) {
		u.Name = "Akun Lain"
		u.Email = "lain@starterkit.test"
	})

	// Even an authenticated user without any RBAC role/permission must be able to access /profile.
	noRoleUser := client.Create(factories.User)
	inertiaClient(t, client.NewBrowser()).ActingAs(&noRoleUser).Get("/profile").
		AssertOK().
		AssertJSONPath("component", "Profile/Edit").
		AssertProp("user.id", noRoleUser.ID)

	ic := inertiaClient(t, client)
	ic.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"ProfilePass!2026"},
	}).AssertRedirectToRoute("dashboard").AssertAuthenticatedAs(&user)

	// Any authenticated role (including basic user) can view whitelisted profile props.
	viewRes := ic.Get("/profile").
		AssertOK().
		AssertJSONPath("component", "Profile/Edit").
		AssertProp("user.id", user.ID).
		AssertProp("user.name", "User Awal").
		AssertProp("user.email", "awal@starterkit.test").
		AssertPropMissing("user.password").
		AssertPropMissing("user.remember_token")

	if strings.Contains(viewRes.Body, user.Password) {
		t.Fatal("profile page leaked password hash")
	}

	// Updating own profile keeping the same email succeeds and preserves email_verified_at,
	// while ignoring forged id, role, permissions, and password fields.
	originalPassword := user.Password
	ic.From("/profile").Put("/profile", url.Values{
		"id":            {strconv.FormatInt(other.ID, 10)},
		"user_id":       {strconv.FormatInt(other.ID, 10)},
		"name":          {"User Diperbarui"},
		"email":         {"  AWAL@StarterKit.test  "},
		"role":          {"super-admin"},
		"roles[]":       {"super-admin"},
		"permissions[]": {"users.delete"},
		"password":      {"HackedPass!2026"},
	}).
		AssertRedirectToRoute("profile.edit").
		AssertOK().
		AssertProp("user.name", "User Diperbarui").
		AssertProp("user.email", "awal@starterkit.test").
		AssertFlash("success", "Profil berhasil diperbarui.")

	client.Refresh(&user)
	client.Refresh(&other)

	if user.Name != "User Diperbarui" || user.Email != "awal@starterkit.test" {
		t.Fatalf("unexpected updated user: %+v", user)
	}
	if user.EmailVerifiedAt == nil {
		t.Fatal("keeping the same email must preserve email_verified_at")
	}
	if user.Password != originalPassword {
		t.Fatal("profile update must never overwrite password")
	}
	if other.Name != "Akun Lain" || other.Email != "lain@starterkit.test" {
		t.Fatalf("IDOR detected: other user was modified: %+v", other)
	}
	if isSuper, err := permission.HasRole(ctx, &user, rbac.RoleSuperAdmin); err != nil || isSuper {
		t.Fatalf("mass assignment detected: user gained super-admin role (isSuper=%v, err=%v)", isSuper, err)
	}

	// Duplicate email belonging to another account must fail in updateProfile error bag.
	ic.From("/profile").Put("/profile", url.Values{
		"name":  {"User Diperbarui"},
		"email": {"LAIN@starterkit.test"},
	}).
		AssertRedirectBack().
		AssertInvalidIn("updateProfile", "email")

	// Partial PATCH updating only name preserves email and email_verified_at.
	ic.From("/profile").Patch("/profile", url.Values{
		"name": {"Nama Parsial"},
	}).
		AssertRedirectToRoute("profile.edit").
		AssertOK().
		AssertProp("user.name", "Nama Parsial").
		AssertProp("user.email", "awal@starterkit.test").
		AssertFlash("success", "Profil berhasil diperbarui.")

	client.Refresh(&user)
	if user.Name != "Nama Parsial" || user.Email != "awal@starterkit.test" || user.EmailVerifiedAt == nil {
		t.Fatalf("partial PATCH did not behave cleanly: %+v", user)
	}

	// Changing email to a new unique address resets email_verified_at to nil.
	ic.From("/profile").Patch("/profile", url.Values{
		"email": {"baru@starterkit.test"},
	}).
		AssertRedirectToRoute("profile.edit").
		AssertOK().
		AssertProp("user.email", "baru@starterkit.test").
		AssertProp("user.email_verified_at", nil).
		AssertFlash("success", "Profil berhasil diperbarui.")

	client.Refresh(&user)
	if user.Email != "baru@starterkit.test" {
		t.Fatalf("expected updated email baru@starterkit.test, got %q", user.Email)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("changing email must clear email_verified_at")
	}
}

func TestAuthenticatedUserCanChangePasswordAndInvalidatesOtherSessions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "OldSecret!2026")
	if err != nil {
		t.Fatalf("hash initial password: %v", err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "changepass@starterkit.test"
		u.Password = hashed
	})
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	// Log in on two separate devices (laptop and phone).
	loginValues := url.Values{
		"email":    {user.Email},
		"password": {"OldSecret!2026"},
	}
	laptop := inertiaClient(t, client)
	laptop.Post("/login", loginValues).AssertRedirectToRoute("dashboard").AssertAuthenticatedAs(&user)

	phone := client.NewBrowser()
	phone.Post("/login", loginValues).AssertRedirectToRoute("dashboard").AssertAuthenticatedAs(&user)

	// Wrong current_password fails in updatePassword error bag and leaves hash unchanged.
	laptop.From("/profile").Put("/profile/password", url.Values{
		"current_password":      {"WrongOldPass!"},
		"password":              {"NewSecret!2026"},
		"password_confirmation": {"NewSecret!2026"},
	}).
		AssertRedirectBack().
		AssertInvalidIn("updatePassword", "current_password")

	// Confirmation mismatch fails in updatePassword error bag.
	laptop.From("/profile").Patch("/profile/password", url.Values{
		"current_password":      {"OldSecret!2026"},
		"password":              {"NewSecret!2026"},
		"password_confirmation": {"Different!2026"},
	}).
		AssertRedirectBack().
		AssertInvalidIn("updatePassword", "password")

	client.Refresh(&user)
	if !hash.Check("OldSecret!2026", user.Password) {
		t.Fatal("failed password change must not alter stored password hash")
	}

	// Valid current_password + confirmation updates hash, keeps current device signed in,
	// and invalidates the other device's session.
	laptop.From("/profile").Put("/profile/password", url.Values{
		"current_password":      {"OldSecret!2026"},
		"password":              {"NewSecret!2026"},
		"password_confirmation": {"NewSecret!2026"},
	}).
		AssertRedirectToRoute("profile.edit").
		AssertOK().
		AssertFlash("success", "Kata sandi berhasil diperbarui.")

	client.Refresh(&user)
	if !hash.Check("NewSecret!2026", user.Password) {
		t.Fatal("expected stored password hash to match new password")
	}

	laptop.Get("/profile").AssertOK().AssertProp("user.id", user.ID)
	phone.WithoutRedirects().Get("/profile").AssertRedirectToRoute("login")

	// PATCH also works for subsequent password updates.
	laptop.From("/profile").Patch("/profile/password", url.Values{
		"current_password":      {"NewSecret!2026"},
		"password":              {"NextSecret!2026"},
		"password_confirmation": {"NextSecret!2026"},
	}).
		AssertRedirectToRoute("profile.edit").
		AssertOK().
		AssertFlash("success", "Kata sandi berhasil diperbarui.")

	client.Refresh(&user)
	if !hash.Check("NextSecret!2026", user.Password) {
		t.Fatal("expected PATCH password update to persist new password hash")
	}
}
