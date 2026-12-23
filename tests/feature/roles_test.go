package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/database/factories"
	"app/rbac"
	"app/tests"
)

func TestRolesModuleEnforcesAuthAndRBACGates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/roles").AssertRedirect("/login")
	client.Get("/roles/create").AssertRedirect("/login")
	client.Post("/roles", url.Values{"name": {"editor"}}).AssertRedirect("/login")

	regular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &regular, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	client.ActingAs(&regular).Get("/roles").AssertForbidden()
	client.ActingAs(&regular).Get("/roles/create").AssertForbidden()
	client.ActingAs(&regular).Post("/roles", url.Values{"name": {"editor"}}).AssertForbidden()

	client.ActingAs(&admin).Get("/roles").AssertOK()
	client.ActingAs(&admin).Get("/roles/create").AssertForbidden()
	client.ActingAs(&admin).Post("/roles", url.Values{"name": {"editor"}}).AssertForbidden()
}

func TestRolesCRUDAndValidationWorkEndToEnd(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin: %v", err)
	}

	actor := inertiaClient(t, client).ActingAs(&superAdmin)

	actor.From("/roles/create").Post("/roles", url.Values{
		"name":          {"a"},
		"permissions[]": {"nonexistent.perm"},
	}).AssertRedirectBackWithErrors("name", "permissions.0")

	actor.From("/roles/create").Post("/roles", url.Values{
		"name": {"admin"},
	}).AssertRedirectBackWithErrors("name")

	actor.Post("/roles", url.Values{
		"name":          {"editor"},
		"permissions[]": {"dashboard.view", "users.view"},
	}).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("success", "Peran berhasil ditambahkan.")

	role, err := permission.From(ctx).FindRole(ctx, permission.Name("editor"), rbac.GuardWeb)
	if err != nil {
		t.Fatalf("find created role: %v", err)
	}

	perms, err := permission.From(ctx).RolePermissions(ctx, permission.FromModel(role), rbac.GuardWeb)
	if err != nil {
		t.Fatalf("load role permissions: %v", err)
	}
	if len(perms) != 2 {
		t.Fatalf("expected 2 synced permissions, got %d", len(perms))
	}

	actor.Get("/roles").AssertOK().AssertInertia("Roles/Index")
	actor.Get(fmt.Sprintf("/roles/%d/edit", role.ID)).AssertOK().AssertInertia("Roles/Edit")

	actor.Put(fmt.Sprintf("/roles/%d", role.ID), url.Values{
		"name":          {"senior-editor"},
		"permissions[]": {"dashboard.view"},
	}).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("success", "Peran berhasil diperbarui.")

	updated, err := permission.From(ctx).FindRole(ctx, permission.ID(role.ID), rbac.GuardWeb)
	if err != nil {
		t.Fatalf("find updated role: %v", err)
	}
	if updated.Name != "senior-editor" {
		t.Fatalf("expected role name senior-editor, got %q", updated.Name)
	}

	updatedPerms, err := permission.From(ctx).RolePermissions(ctx, permission.FromModel(updated), rbac.GuardWeb)
	if err != nil {
		t.Fatalf("load updated role permissions: %v", err)
	}
	if len(updatedPerms) != 1 || updatedPerms[0].Name != "dashboard.view" {
		t.Fatalf("expected 1 permission [dashboard.view], got %+v", updatedPerms)
	}

	actor.Delete(fmt.Sprintf("/roles/%d", role.ID)).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("success", "Peran berhasil dihapus.")

	count, err := model.Query[permission.Role]().WhereEq("id", role.ID).Count(ctx)
	if err != nil {
		t.Fatalf("count deleted role: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected deleted role count 0, got %d", count)
	}
}

func TestRolesProtectSuperAdminAndAssignedRolesWithFlashError(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin: %v", err)
	}

	superRole, err := permission.From(ctx).FindRole(ctx, rbac.RoleSuperAdmin, rbac.GuardWeb)
	if err != nil {
		t.Fatalf("find super-admin role: %v", err)
	}

	userRole, err := permission.From(ctx).FindRole(ctx, rbac.RoleUser, rbac.GuardWeb)
	if err != nil {
		t.Fatalf("find user role: %v", err)
	}
	holder := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &holder, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role to holder: %v", err)
	}

	actor := inertiaClient(t, client).ActingAs(&superAdmin)

	actor.Get(fmt.Sprintf("/roles/%d/edit", superRole.ID)).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("error", "Peran sistem Super Admin tidak dapat diubah.")

	actor.Put(fmt.Sprintf("/roles/%d", superRole.ID), url.Values{
		"name": {"renamed-super"},
	}).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("error", "Peran sistem Super Admin tidak dapat diubah.")

	actor.Delete(fmt.Sprintf("/roles/%d", superRole.ID)).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("error", "Peran sistem Super Admin tidak dapat dihapus.")

	actor.Delete(fmt.Sprintf("/roles/%d", userRole.ID)).
		AssertRedirect("/roles").
		AssertOK().
		AssertFlash("error", "Peran tidak dapat dihapus karena masih digunakan oleh pengguna aktif.")

	stillSuper, err := model.Query[permission.Role]().WhereEq("id", superRole.ID).First(ctx)
	if err != nil {
		t.Fatalf("super-admin role should remain intact: %v", err)
	}
	if stillSuper.Name != rbac.RoleSuperAdmin.Name() {
		t.Fatalf("super-admin role name mutated to %q", stillSuper.Name)
	}

	stillAssigned, err := model.Query[permission.Role]().WhereEq("id", userRole.ID).Count(ctx)
	if err != nil {
		t.Fatalf("count assigned role: %v", err)
	}
	if stillAssigned != 1 {
		t.Fatalf("expected assigned role to remain intact, got count=%d", stillAssigned)
	}
}
