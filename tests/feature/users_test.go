package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func TestUsersModuleEnforcesAuthAndRBACGates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/users").AssertRedirect("/login")
	client.Get("/users/create").AssertRedirect("/login")
	client.Post("/users", url.Values{"name": {"Baru"}}).AssertRedirect("/login")

	regular := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &regular, rbac.RoleUser); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	client.ActingAs(&regular).Get("/users").AssertForbidden()
	client.ActingAs(&regular).Get("/users/create").AssertForbidden()
	client.ActingAs(&regular).Post("/users", url.Values{"name": {"Baru"}}).AssertForbidden()
}

func TestUsersCRUDValidationAndWhitelistSerialization(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	actor := inertiaClient(t, client).ActingAs(&admin)

	actor.From("/users/create").Post("/users", url.Values{
		"name":                  {""},
		"email":                 {"bukan-email"},
		"password":              {"123"},
		"password_confirmation": {"456"},
		"roles[]":               {"tidak-ada"},
	}).AssertRedirectBackWithErrors("name", "email", "password", "roles.0")

	actor.Post("/users", url.Values{
		"name":                  {"Budi Santoso"},
		"email":                 {"budi@example.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
		"roles[]":               {"user"},
	}).
		AssertRedirect("/users").
		AssertOK().
		AssertFlash("success", "Pengguna berhasil ditambahkan.")

	created, err := model.Query[models.User]().WhereEq("email", "budi@example.com").First(ctx)
	if err != nil {
		t.Fatalf("find created user: %v", err)
	}
	if ok, err := permission.HasRole(ctx, &created, rbac.RoleUser); err != nil || !ok {
		t.Fatalf("expected created user to have role user, got ok=%v err=%v", ok, err)
	}

	actor.From("/users/create").Post("/users", url.Values{
		"name":                  {"Budi Duplikat"},
		"email":                 {"BUDI@example.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
		"roles[]":               {"user"},
	}).AssertRedirectBackWithErrors("email")

	indexRes := actor.Get("/users?search=budi&role=user").
		AssertOK().
		AssertInertia("Users/Index").
		AssertProp("filters.search", "budi").
		AssertProp("filters.role", "user")

	if strings.Contains(indexRes.Body, "remember_token") || strings.Contains(indexRes.Body, created.Password) {
		t.Fatal("users index leaked secret fields (password or remember_token)")
	}

	actor.Get("/users?role=nonexistent-role").AssertOK().AssertInertia("Users/Index")

	actor.Get(fmt.Sprintf("/users/%d/edit", created.ID)).AssertOK().AssertInertia("Users/Edit")

	actor.Put(fmt.Sprintf("/users/%d", created.ID), url.Values{
		"name":                  {"Budi Updated"},
		"email":                 {"budi@example.com"},
		"password":              {""},
		"password_confirmation": {""},
		"roles[]":               {"admin"},
	}).
		AssertRedirect("/users").
		AssertOK().
		AssertFlash("success", "Data pengguna berhasil diperbarui.")

	updated, err := model.Query[models.User]().WhereEq("id", created.ID).First(ctx)
	if err != nil {
		t.Fatalf("reload updated user: %v", err)
	}
	if updated.Name != "Budi Updated" {
		t.Fatalf("expected updated name, got %q", updated.Name)
	}
	if updated.Password != created.Password {
		t.Fatal("empty password update should keep existing password hash")
	}
	if ok, err := permission.HasRole(ctx, &updated, rbac.RoleAdmin); err != nil || !ok {
		t.Fatalf("expected updated user to have role admin, got ok=%v err=%v", ok, err)
	}

	actor.Delete(fmt.Sprintf("/users/%d", created.ID)).
		AssertRedirect("/users").
		AssertOK().
		AssertFlash("success", "Pengguna berhasil dihapus.")

	remaining, err := model.Query[models.User]().WhereEq("id", created.ID).Count(ctx)
	if err != nil {
		t.Fatalf("count deleted user: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected deleted user count 0, got %d", remaining)
	}
}

func TestUsersBlockSelfDeleteAndSuperAdminEscalation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &admin, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}

	superAdmin := client.Create(factories.User)
	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin role: %v", err)
	}

	actor := inertiaClient(t, client).ActingAs(&admin)

	actor.Delete(fmt.Sprintf("/users/%d", admin.ID)).AssertForbidden()
	actor.Get(fmt.Sprintf("/users/%d/edit", superAdmin.ID)).AssertForbidden()
	actor.Put(fmt.Sprintf("/users/%d", superAdmin.ID), url.Values{
		"name":    {"Hacked"},
		"email":   {superAdmin.Email},
		"roles[]": {"user"},
	}).AssertForbidden()
	actor.Delete(fmt.Sprintf("/users/%d", superAdmin.ID)).AssertForbidden()
	actor.Post("/users", url.Values{
		"name":                  {"Escalated"},
		"email":                 {"escalated@example.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
		"roles[]":               {"super-admin"},
	}).AssertForbidden()
}
