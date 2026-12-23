package policies

import (
	"context"
	"slices"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"

	"app/models"
	"app/rbac"
)

func UpdateUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		allowed, err := permission.Can(ctx, actor, rbac.PermUsersUpdate)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Deny("Anda tidak memiliki izin untuk mengubah data pengguna.")
		}

		return guardSuperAdminTarget(ctx, actor, target, "Hanya Super Admin yang dapat mengubah akun Super Admin.")
	}
}

func DeleteUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		if actor.ID == target.ID {
			return auth.Deny("Anda tidak dapat menghapus akun Anda sendiri yang sedang aktif.")
		}

		allowed, err := permission.Can(ctx, actor, rbac.PermUsersDelete)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Deny("Anda tidak memiliki izin untuk menghapus pengguna.")
		}

		return guardSuperAdminTarget(ctx, actor, target, "Hanya Super Admin yang dapat menghapus akun Super Admin.")
	}
}

func AssignRoles(roleNames ...string) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		if !slices.Contains(roleNames, rbac.RoleSuperAdmin.Name()) {
			return nil
		}

		isSuper, err := permission.HasRole(ctx, actor, rbac.RoleSuperAdmin)
		if err != nil {
			return err
		}
		if !isSuper {
			return auth.Deny("Hanya Super Admin yang dapat menetapkan peran Super Admin.")
		}

		return nil
	}
}

func guardSuperAdminTarget(ctx context.Context, actor, target *models.User, denyMessage string) error {
	targetIsSuper, err := permission.HasRole(ctx, target, rbac.RoleSuperAdmin)
	if err != nil {
		return err
	}
	if !targetIsSuper {
		return nil
	}

	actorIsSuper, err := permission.HasRole(ctx, actor, rbac.RoleSuperAdmin)
	if err != nil {
		return err
	}
	if !actorIsSuper {
		return auth.Deny(denyMessage)
	}

	return nil
}
