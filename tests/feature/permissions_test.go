package feature_test

import (
	"testing"

	permission "github.com/spatie/laravel-permission-go"

	"app/database/factories"
	"app/rbac"
	"app/tests"
)

func TestPermissionsIndexEnforcesGatesAndFiltersBySearch(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/permissions").AssertRedirect("/login")

	regular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &regular, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}
	client.ActingAs(&regular).Get("/permissions").AssertForbidden()

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	actor := inertiaClient(t, client).ActingAs(&admin)

	actor.Get("/permissions").
		AssertOK().
		AssertInertia("Permissions/Index").
		AssertProp("filters.search", "")

	actor.Get("/permissions?search=roles.").
		AssertOK().
		AssertInertia("Permissions/Index").
		AssertProp("filters.search", "roles.")
}
