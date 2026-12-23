package seeders

import (
	"context"
	"fmt"

	permission "github.com/spatie/laravel-permission-go"

	"app/rbac"
)

func seedRBAC(ctx context.Context) error {
	registrar := permission.From(ctx)

	for _, role := range rbac.Roles() {
		if _, err := registrar.FindOrCreateRole(ctx, role.Name(), rbac.GuardWeb); err != nil {
			return fmt.Errorf("seed role %q: %w", role.Name(), err)
		}
	}

	for _, perm := range rbac.AllPermissions() {
		if _, err := registrar.FindOrCreatePermission(ctx, perm.Name(), rbac.GuardWeb); err != nil {
			return fmt.Errorf("seed permission %q: %w", perm.Name(), err)
		}
	}

	grants := map[permission.Ref][]permission.Ref{
		rbac.RoleAdmin: rbac.AdminPermissions(),
		rbac.RoleUser:  rbac.UserPermissions(),
	}
	for role, perms := range grants {
		if err := registrar.GivePermissionToRole(ctx, role, rbac.GuardWeb, perms...); err != nil {
			return fmt.Errorf("grant permissions to role %q: %w", role.Name(), err)
		}
	}

	return nil
}
