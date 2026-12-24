package feature_test

import (
	"net/url"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func TestGuestCanViewRegisterAndAuthenticatedUserIsRedirected(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	inertiaClient(t, client).Get("/register").
		AssertOK().
		AssertJSONPath("component", "Auth/Register")

	user := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &user, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	inertiaClient(t, client).ActingAs(&user).Get("/register").
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard")
}

func TestRegistrationCreatesUserWithDefaultUserRoleAndIgnoresPrivilegeEscalation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	ic := inertiaClient(t, client)

	ic.From("/register").Post("/register", url.Values{
		"name":                  {""},
		"email":                 {"bukan-email"},
		"password":              {"short"},
		"password_confirmation": {"mismatch"},
	}).AssertRedirectBackWithErrors("name", "email", "password")

	// Attempt to inject role/roles/permissions in registration payload must be ignored.
	ic.Post("/register", url.Values{
		"name":                  {"Siti Rahma"},
		"email":                 {"  SITI.RAHMA@StarterKit.test  "},
		"password":              {"StrongPass!2026"},
		"password_confirmation": {"StrongPass!2026"},
		"role":                  {"super-admin"},
		"roles[]":               {"super-admin", "admin"},
		"permissions[]":         {"users.delete", "roles.delete"},
	}).
		AssertRedirectToRoute("dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard").
		AssertFlash("success", "Akun berhasil didaftarkan.").
		AssertProp("auth.user.name", "Siti Rahma").
		AssertProp("auth.user.email", "siti.rahma@starterkit.test").
		AssertProp("auth.roles", []string{"user"}).
		AssertProp("auth.permissions", []string{"dashboard.view"}).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")

	created, err := model.Query[models.User]().WhereEq("email", "siti.rahma@starterkit.test").First(ctx)
	if err != nil {
		t.Fatalf("find registered user: %v", err)
	}
	if !hash.Check("StrongPass!2026", created.Password) {
		t.Fatal("expected registered user password to be bcrypt-hashed")
	}

	grants, err := permission.For(ctx, &created)
	if err != nil {
		t.Fatalf("permission.For registered user: %v", err)
	}
	roles, err := grants.RoleNames(ctx)
	if err != nil {
		t.Fatalf("RoleNames registered user: %v", err)
	}
	if len(roles) != 1 || roles[0] != rbac.RoleUser.Name() {
		t.Fatalf("expected registered user to have exactly [user], got %v", roles)
	}
	directPerms, err := grants.DirectPermissions(ctx)
	if err != nil {
		t.Fatalf("DirectPermissions registered user: %v", err)
	}
	if len(directPerms) != 0 {
		t.Fatalf("expected 0 direct permissions on registered user, got %v", directPerms)
	}

	// Duplicate email (case-insensitive) must be rejected by another guest browser.
	secondGuest := inertiaClient(t, client.NewBrowser())
	secondGuest.From("/register").Post("/register", url.Values{
		"name":                  {"Duplikat"},
		"email":                 {"SITI.RAHMA@starterkit.test"},
		"password":              {"StrongPass!2026"},
		"password_confirmation": {"StrongPass!2026"},
	}).AssertRedirectBackWithErrors("email")
}

func TestRegisterUserRollsBackUserCreationWhenDefaultRoleIsMissing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Remove default user role to force role assignment failure inside RegisterUser transaction.
	if _, err := model.Query[permission.Role]().
		WhereEq("name", rbac.RoleUser.Name()).
		WhereEq("guard_name", rbac.GuardWeb).
		Delete(ctx); err != nil {
		t.Fatalf("delete user role: %v", err)
	}

	_, err := actions.RegisterUser(ctx, "Rollback User", "rollback@starterkit.test", "StrongPass!2026")
	if err == nil {
		t.Fatal("expected RegisterUser to fail when default role user is missing")
	}

	count, err := model.Query[models.User]().WhereEq("email", "rollback@starterkit.test").Count(ctx)
	if err != nil {
		t.Fatalf("count rollback user: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected atomic rollback leaving 0 orphan users, got %d", count)
	}
}
