package actions

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/rbac"
)

func CreateRole(ctx context.Context, name string, permissionNames []string) (permission.Role, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (permission.Role, error) {
		registrar := permission.From(ctx)
		role, err := registrar.CreateRole(ctx, name, rbac.GuardWeb)
		if err != nil {
			return permission.Role{}, err
		}

		refs := uniqueNameRefs(permissionNames)
		if err := registrar.SyncRolePermissions(ctx, permission.FromModel(role), rbac.GuardWeb, refs...); err != nil {
			return permission.Role{}, err
		}

		return role, nil
	})
}

func UpdateRole(ctx context.Context, role *permission.Role, name string, permissionNames []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if role.Name != name {
			role.Name = name
			if err := model.Save(ctx, role); err != nil {
				return err
			}
		}

		refs := uniqueNameRefs(permissionNames)
		return permission.From(ctx).SyncRolePermissions(ctx, permission.FromModel(*role), rbac.GuardWeb, refs...)
	})
}

func DeleteRole(ctx context.Context, role *permission.Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return model.Delete(ctx, role)
	})
}

func uniqueNameRefs(names []string) []permission.Ref {
	refs := make([]permission.Ref, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		refs = append(refs, permission.Name(name))
	}
	return refs
}
