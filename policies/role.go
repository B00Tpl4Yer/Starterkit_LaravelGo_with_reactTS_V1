package policies

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/models"
	"app/rbac"
)

func UpdateRole(role *permission.Role) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		allowed, err := permission.Can(ctx, actor, rbac.PermRolesUpdate)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Deny("Anda tidak memiliki izin untuk mengubah peran.")
		}

		if role.Name == rbac.RoleSuperAdmin.Name() {
			return auth.Deny("Peran sistem Super Admin tidak dapat diubah.")
		}

		return nil
	}
}

func DeleteRole(role *permission.Role) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		allowed, err := permission.Can(ctx, actor, rbac.PermRolesDelete)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Deny("Anda tidak memiliki izin untuk menghapus peran.")
		}

		if role.Name == rbac.RoleSuperAdmin.Name() {
			return auth.Deny("Peran sistem Super Admin tidak dapat dihapus.")
		}

		inUse, err := db.Table("model_has_roles").WhereEq("role_id", role.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if inUse {
			return auth.Deny("Peran tidak dapat dihapus karena masih digunakan oleh pengguna aktif.")
		}

		return nil
	}
}
