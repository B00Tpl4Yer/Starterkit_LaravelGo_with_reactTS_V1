package rbac

import (
	"context"
	"strconv"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"app/models"
)

const GuardWeb = "web"

var (
	RoleSuperAdmin = permission.Name("super-admin")
	RoleAdmin      = permission.Name("admin")
	RoleUser       = permission.Name("user")
)

var (
	PermDashboardView   = permission.Name("dashboard.view")
	PermUsersView       = permission.Name("users.view")
	PermUsersCreate     = permission.Name("users.create")
	PermUsersUpdate     = permission.Name("users.update")
	PermUsersDelete     = permission.Name("users.delete")
	PermRolesView       = permission.Name("roles.view")
	PermRolesCreate     = permission.Name("roles.create")
	PermRolesUpdate     = permission.Name("roles.update")
	PermRolesDelete     = permission.Name("roles.delete")
	PermPermissionsView = permission.Name("permissions.view")
)

func Roles() []permission.Ref {
	return []permission.Ref{RoleSuperAdmin, RoleAdmin, RoleUser}
}

func AllPermissions() []permission.Ref {
	return []permission.Ref{
		PermDashboardView,
		PermUsersView, PermUsersCreate, PermUsersUpdate, PermUsersDelete,
		PermRolesView, PermRolesCreate, PermRolesUpdate, PermRolesDelete,
		PermPermissionsView,
	}
}

func AdminPermissions() []permission.Ref {
	return []permission.Ref{
		PermDashboardView,
		PermUsersView, PermUsersCreate, PermUsersUpdate, PermUsersDelete,
		PermRolesView,
		PermPermissionsView,
	}
}

func UserPermissions() []permission.Ref {
	return []permission.Ref{PermDashboardView}
}

func SubjectOf(user *models.User) permission.Subject {
	return permission.Subject{
		Type:  model.MorphName[models.User](),
		ID:    strconv.FormatInt(user.ID, 10),
		Guard: GuardWeb,
	}
}

func Configure(c *permission.Config) {
	c.DefaultGuard = GuardWeb
	// MariaDB/MySQL enforces a 64-char identifier limit; upstream v0.1.6 generates a 66-char index name on model_has_permissions.
	c.Migrate = migrateTables(*c)
	c.Before = func(ctx context.Context, subject permission.Subject, _ permission.Ref) (bool, bool, error) {
		u, err := permission.From(ctx).User(subject)
		if err != nil {
			return false, false, err
		}

		isSuper, err := u.HasRole(ctx, RoleSuperAdmin)
		if err != nil {
			return false, false, err
		}
		if isSuper {
			return true, true, nil
		}

		return false, false, nil
	}
}

func migrateTables(c permission.Config) func(context.Context) error {
	return func(ctx context.Context) error {
		t, n := c.Tables, c.Columns

		if err := schema.Create(ctx, t.Permissions, func(b *schema.Blueprint) {
			b.BigIncrements(n.Key)
			b.String(n.Name).Length(191)
			b.String(n.Guard).Length(64)
			b.Unique(n.Name, n.Guard)
		}); err != nil {
			return err
		}

		if err := schema.Create(ctx, t.Roles, func(b *schema.Blueprint) {
			b.BigIncrements(n.Key)
			b.String(n.Name).Length(191)
			b.String(n.Guard).Length(64)
			b.String(n.Team).Length(64).Default("")
			b.Unique(n.Name, n.Guard, n.Team)
		}); err != nil {
			return err
		}

		if err := schema.Create(ctx, t.RolePermissions, func(b *schema.Blueprint) {
			b.ForeignID(n.RoleID).References(t.Roles, n.Key).CascadeOnDelete()
			b.ForeignID(n.PermissionID).References(t.Permissions, n.Key).CascadeOnDelete()
			b.Primary(n.RoleID, n.PermissionID)
		}); err != nil {
			return err
		}

		pivots := []struct {
			table  string
			key    string
			target string
			index  string
		}{
			{t.ModelRoles, n.RoleID, t.Roles, t.ModelRoles + "_model_subject_index"},
			{t.ModelPermissions, n.PermissionID, t.Permissions, t.ModelPermissions + "_model_subject_index"},
		}
		for _, pivot := range pivots {
			if err := schema.Create(ctx, pivot.table, func(b *schema.Blueprint) {
				b.ForeignID(pivot.key).References(pivot.target, n.Key).CascadeOnDelete()
				b.String("model_type").Length(100)
				b.String(n.ModelID).Length(191)
				b.String(n.Guard).Length(64)
				b.String(n.Team).Length(64).Default("")
				b.Primary(pivot.key, "model_type", n.ModelID, n.Guard, n.Team)
				b.Index("model_type", n.ModelID, n.Guard, n.Team).Name(pivot.index)
			}); err != nil {
				return err
			}
		}

		return nil
	}
}

func Gate() permission.Authorization[permission.Role, permission.Permission] {
	return permission.Authorize(func(r *web.Request) (*permission.Subject, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return nil, nil
		}

		sub := SubjectOf(user)
		return &sub, nil
	})
}
