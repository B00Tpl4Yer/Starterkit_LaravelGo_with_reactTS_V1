package feature_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/policies"
	"app/rbac"
	"app/tests"
)

func TestRBACRouteGateRendersClean403InertiaErrorAndAllowsSuperAdminBypass(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_DEBUG": "false",
	}))
	ctx := client.Context()

	unprivileged := client.Create(factories.User)

	regular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &regular, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin role: %v", err)
	}

	deniedHTML := client.ActingAs(&unprivileged).Get("/dashboard").
		AssertForbidden().
		AssertInertia("Error").
		AssertProp("error.status", 403)

	if strings.Contains(deniedHTML.Body, "goroutine ") || strings.Contains(deniedHTML.Body, ".go:") {
		t.Fatal("403 Inertia response leaked internal Go stack trace details")
	}

	inertiaClient(t, client).ActingAs(&unprivileged).Get("/dashboard").
		AssertForbidden().
		AssertInertia("Error").
		AssertProp("error.status", 403)

	client.ActingAs(&unprivileged).GetJSON("/dashboard").
		AssertForbidden()

	inertiaClient(t, client).ActingAs(&regular).Get("/dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard")

	inertiaClient(t, client).ActingAs(&superAdmin).Get("/dashboard").
		AssertOK().
		AssertJSONPath("component", "Dashboard").
		AssertProp("auth.roles", []string{"super-admin"})
}

func TestSpatiePermissionChecksDistinguishStoredGrantsFromSuperAdminBypass(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin: %v", err)
	}

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin: %v", err)
	}

	if ok, err := permission.HasRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil || !ok {
		t.Fatalf("expected HasRole super-admin=true, got ok=%v err=%v", ok, err)
	}
	if ok, err := permission.HasPermissionTo(ctx, &superAdmin, rbac.PermRolesDelete); err != nil || ok {
		t.Fatalf("expected stored HasPermissionTo on super-admin without pivot grant to be false, got ok=%v err=%v", ok, err)
	}
	if ok, err := permission.Can(ctx, &superAdmin, rbac.PermRolesDelete); err != nil || !ok {
		t.Fatalf("expected permission.Can on super-admin to pass via Config.Before, got ok=%v err=%v", ok, err)
	}

	if ok, err := permission.HasPermissionTo(ctx, &admin, rbac.PermUsersDelete); err != nil || !ok {
		t.Fatalf("expected admin HasPermissionTo(users.delete)=true, got ok=%v err=%v", ok, err)
	}
	if ok, err := permission.HasPermissionTo(ctx, &admin, rbac.PermRolesDelete); err != nil || ok {
		t.Fatalf("expected admin HasPermissionTo(roles.delete)=false, got ok=%v err=%v", ok, err)
	}
	if ok, err := permission.Can(ctx, &admin, rbac.PermRolesDelete); err != nil || ok {
		t.Fatalf("expected admin Can(roles.delete)=false, got ok=%v err=%v", ok, err)
	}
}

func TestUserPoliciesBlockSelfDeleteAndPrivilegeEscalationAgainstSuperAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	regular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &regular, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	targetRegular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &targetRegular, rbac.RoleUser); err != nil {
		t.Fatalf("assign target user role: %v", err)
	}

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin role: %v", err)
	}

	otherSuperAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &otherSuperAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign second super-admin role: %v", err)
	}

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &regular, policies.UpdateUser(&targetRegular)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &regular, policies.DeleteUser(&targetRegular)))

	if err := auth.AuthorizeFor(ctx, &admin, policies.UpdateUser(&targetRegular)); err != nil {
		t.Fatalf("expected admin to update regular user, got: %v", err)
	}
	if err := auth.AuthorizeFor(ctx, &admin, policies.DeleteUser(&targetRegular)); err != nil {
		t.Fatalf("expected admin to delete regular user, got: %v", err)
	}
	if err := auth.AuthorizeFor(ctx, &admin, policies.AssignRoles("admin", "user")); err != nil {
		t.Fatalf("expected admin to assign non-super-admin roles, got: %v", err)
	}

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.DeleteUser(&admin)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.UpdateUser(&superAdmin)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.DeleteUser(&superAdmin)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.AssignRoles("user", "super-admin")))

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &superAdmin, policies.DeleteUser(&superAdmin)))
	if err := auth.AuthorizeFor(ctx, &superAdmin, policies.UpdateUser(&otherSuperAdmin)); err != nil {
		t.Fatalf("expected super-admin to update another super-admin, got: %v", err)
	}
	if err := auth.AuthorizeFor(ctx, &superAdmin, policies.DeleteUser(&otherSuperAdmin)); err != nil {
		t.Fatalf("expected super-admin to delete another super-admin, got: %v", err)
	}
	if err := auth.AuthorizeFor(ctx, &superAdmin, policies.AssignRoles("super-admin")); err != nil {
		t.Fatalf("expected super-admin to assign super-admin role, got: %v", err)
	}
}

func TestRolePoliciesProtectSystemSuperAdminRoleAndAssignedRoles(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	reg := permission.From(ctx)

	superRole, err := reg.FindRole(ctx, rbac.RoleSuperAdmin, rbac.GuardWeb)
	if err != nil {
		t.Fatalf("find super-admin role: %v", err)
	}
	customRole, err := reg.CreateRole(ctx, "auditor", rbac.GuardWeb)
	if err != nil {
		t.Fatalf("create auditor role: %v", err)
	}

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	roleManager := client.Create(factories.User)
	grants, err := permission.For(ctx, &roleManager)
	if err != nil {
		t.Fatalf("permission.For roleManager: %v", err)
	}
	if err := grants.GivePermissionTo(ctx, rbac.PermRolesUpdate, rbac.PermRolesDelete); err != nil {
		t.Fatalf("grant role permissions: %v", err)
	}

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin role: %v", err)
	}

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.UpdateRole(&customRole)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &admin, policies.DeleteRole(&customRole)))

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &roleManager, policies.UpdateRole(&superRole)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &roleManager, policies.DeleteRole(&superRole)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &superAdmin, policies.UpdateRole(&superRole)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &superAdmin, policies.DeleteRole(&superRole)))

	if err := auth.AuthorizeFor(ctx, &roleManager, policies.UpdateRole(&customRole)); err != nil {
		t.Fatalf("expected roleManager to update custom role, got: %v", err)
	}
	if err := auth.AuthorizeFor(ctx, &roleManager, policies.DeleteRole(&customRole)); err != nil {
		t.Fatalf("expected roleManager to delete unassigned custom role, got: %v", err)
	}

	holder := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &holder, permission.Name("auditor")); err != nil {
		t.Fatalf("assign auditor role to holder: %v", err)
	}

	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &roleManager, policies.DeleteRole(&customRole)))
	assertForbiddenDenial(t, auth.AuthorizeFor(ctx, &superAdmin, policies.DeleteRole(&customRole)))
}

func assertForbiddenDenial(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected 403 authorization denial, got nil")
	}
	var denial *auth.Denial
	if !errors.As(err, &denial) {
		t.Fatalf("expected *auth.Denial, got %T (%v)", err, err)
	}
	if denial.StatusCode() != http.StatusForbidden {
		t.Fatalf("expected denial status 403, got %d (%s)", denial.StatusCode(), denial.Message)
	}
}
