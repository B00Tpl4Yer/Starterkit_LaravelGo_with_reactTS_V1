package feature_test

import (
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func TestRBACSeederPopulatesDefaultRolesAndPermissionsIdempotently(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.AssertDatabaseCount("roles", 3)
	client.AssertDatabaseCount("permissions", 10)

	adminUser := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &adminUser, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	adminAllowed := []permission.Ref{
		rbac.PermDashboardView,
		rbac.PermUsersView,
		rbac.PermUsersCreate,
		rbac.PermUsersUpdate,
		rbac.PermUsersDelete,
		rbac.PermRolesView,
		rbac.PermPermissionsView,
	}
	for _, perm := range adminAllowed {
		ok, err := permission.Can(ctx, &adminUser, perm)
		if err != nil || !ok {
			t.Fatalf("expected admin to have %s, got ok=%v err=%v", perm.Name(), ok, err)
		}
	}

	adminDenied := []permission.Ref{
		rbac.PermRolesCreate,
		rbac.PermRolesUpdate,
		rbac.PermRolesDelete,
	}
	for _, perm := range adminDenied {
		ok, err := permission.Can(ctx, &adminUser, perm)
		if err != nil || ok {
			t.Fatalf("expected admin to be denied %s, got ok=%v err=%v", perm.Name(), ok, err)
		}
	}

	standardUser := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &standardUser, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}
	if ok, err := permission.Can(ctx, &standardUser, rbac.PermDashboardView); err != nil || !ok {
		t.Fatalf("expected user to have dashboard.view, got ok=%v err=%v", ok, err)
	}
	for _, perm := range []permission.Ref{rbac.PermUsersView, rbac.PermRolesView, rbac.PermPermissionsView} {
		if ok, err := permission.Can(ctx, &standardUser, perm); err != nil || ok {
			t.Fatalf("expected user to be denied %s, got ok=%v err=%v", perm.Name(), ok, err)
		}
	}

	client.Seed("rbac")
	client.AssertDatabaseCount("roles", 3)
	client.AssertDatabaseCount("permissions", 10)
}

func TestSuperAdminSeederCreatesHashedSuperAdminFromEnvIdempotently(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SEED_SUPERADMIN_NAME":     "Starter Owner",
		"SEED_SUPERADMIN_EMAIL":    "owner@starterkit.test",
		"SEED_SUPERADMIN_PASSWORD": "SuperStrongPassword!2026",
	}))
	ctx := client.Context()

	client.Seed("super-admin").Seed("super-admin")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{
		"name":  "Starter Owner",
		"email": "owner@starterkit.test",
	})

	admin, err := model.Query[models.User]().WhereEq("email", "owner@starterkit.test").First(ctx)
	if err != nil {
		t.Fatalf("query seeded super-admin: %v", err)
	}
	if admin.EmailVerifiedAt == nil {
		t.Fatal("expected seeded super-admin EmailVerifiedAt to be non-nil")
	}
	if admin.Password == "SuperStrongPassword!2026" || !hash.Check("SuperStrongPassword!2026", admin.Password) {
		t.Fatal("expected seeded super-admin password to be bcrypt hashed")
	}

	isSuper, err := permission.HasRole(ctx, &admin, rbac.RoleSuperAdmin)
	if err != nil || !isSuper {
		t.Fatalf("expected seeded user to hold super-admin role, got isSuper=%v err=%v", isSuper, err)
	}
}

func TestDatabaseSeederUsesLocalFallbackIdempotently(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SEED_SUPERADMIN_NAME":     "",
		"SEED_SUPERADMIN_EMAIL":    "",
		"SEED_SUPERADMIN_PASSWORD": "",
	}))
	ctx := client.Context()

	client.Seed().Seed()

	client.AssertDatabaseCount("users", 1)
	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(ctx)
	if err != nil {
		t.Fatalf("expected fallback admin@example.com user: %v", err)
	}
	if admin.EmailVerifiedAt == nil {
		t.Fatal("expected fallback super-admin EmailVerifiedAt to be non-nil")
	}
	if isSuper, err := permission.HasRole(ctx, &admin, rbac.RoleSuperAdmin); err != nil || !isSuper {
		t.Fatalf("expected fallback user to hold super-admin role, got isSuper=%v err=%v", isSuper, err)
	}
}

func TestSuperAdminSeederRejectsMissingOrWeakCredentialsInProduction(t *testing.T) {
	t.Run("empty credentials", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"APP_ENV":                  "production",
			"SEED_SUPERADMIN_EMAIL":    "",
			"SEED_SUPERADMIN_PASSWORD": "",
		}))

		client.Command("db:seed super-admin --force").
			AssertFailed().
			AssertErrorOutputContains("SEED_SUPERADMIN_EMAIL")
		client.AssertDatabaseEmpty("users")
	})

	t.Run("password shorter than 12 chars", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"APP_ENV":                  "production",
			"SEED_SUPERADMIN_EMAIL":    "prod@starterkit.test",
			"SEED_SUPERADMIN_PASSWORD": "shortpass11",
		}))

		client.Command("db:seed super-admin --force").
			AssertFailed().
			AssertErrorOutputContains("SEED_SUPERADMIN_PASSWORD")
		client.AssertDatabaseEmpty("users")
	})
}
