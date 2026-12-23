package feature_test

import (
	"encoding/json"
	"strconv"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/database/factories"
	"app/rbac"
	"app/tests"
)

func TestRBACPackageRegistersSuperAdminBypassAndUserRelationships(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	reg := permission.From(ctx)
	if _, err := reg.FindOrCreateRole(ctx, rbac.RoleSuperAdmin.Name(), rbac.GuardWeb); err != nil {
		t.Fatalf("create super-admin role: %v", err)
	}
	if _, err := reg.FindOrCreateRole(ctx, rbac.RoleUser.Name(), rbac.GuardWeb); err != nil {
		t.Fatalf("create user role: %v", err)
	}
	if _, err := reg.FindOrCreatePermission(ctx, rbac.PermUsersView.Name(), rbac.GuardWeb); err != nil {
		t.Fatalf("create users.view permission: %v", err)
	}

	superAdmin := client.Create(factories.User)
	regularUser := client.Create(factories.User)

	sub := rbac.SubjectOf(&superAdmin)
	if sub.Type != "user" || sub.ID != strconv.FormatInt(superAdmin.ID, 10) || sub.Guard != rbac.GuardWeb {
		t.Fatalf("unexpected SubjectOf: %+v", sub)
	}

	if err := permission.AssignRole(ctx, &superAdmin, rbac.RoleSuperAdmin); err != nil {
		t.Fatalf("assign super-admin: %v", err)
	}
	if err := permission.AssignRole(ctx, &regularUser, rbac.RoleUser); err != nil {
		t.Fatalf("assign user: %v", err)
	}

	allowedSuper, err := permission.Can(ctx, &superAdmin, rbac.PermUsersDelete)
	if err != nil {
		t.Fatalf("super-admin Can check: %v", err)
	}
	if !allowedSuper {
		t.Fatal("expected super-admin to bypass unassigned permission via Config.Before")
	}

	allowedRegular, err := permission.Can(ctx, &regularUser, rbac.PermUsersView)
	if err != nil {
		t.Fatalf("regular user Can check: %v", err)
	}
	if allowedRegular {
		t.Fatal("expected regular user without users.view grant to be denied")
	}

	grants, err := permission.For(ctx, &superAdmin)
	if err != nil {
		t.Fatalf("permission.For: %v", err)
	}
	if err := model.LoadWhere(ctx, &superAdmin, "roles", grants.RoleScope(ctx)); err != nil {
		t.Fatalf("LoadWhere roles: %v", err)
	}
	if !superAdmin.RelationLoaded("roles") || len(superAdmin.Roles) != 1 || superAdmin.Roles[0].Name != "super-admin" {
		t.Fatalf("expected RelationLoaded('roles') with super-admin, got loaded=%v roles=%+v", superAdmin.RelationLoaded("roles"), superAdmin.Roles)
	}

	addr := superAdmin.MailAddress()
	if addr.Email != superAdmin.Email || addr.Name != superAdmin.Name {
		t.Fatalf("unexpected MailAddress: %+v", addr)
	}

	raw, err := json.Marshal(superAdmin)
	if err != nil {
		t.Fatalf("marshal user: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal user: %v", err)
	}
	if _, leaked := payload["password"]; leaked {
		t.Fatal("password leaked in serialized User JSON")
	}
	if _, leaked := payload["remember_token"]; leaked {
		t.Fatal("remember_token leaked in serialized User JSON")
	}
}
