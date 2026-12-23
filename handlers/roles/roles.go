package roles

import (
	"context"
	"errors"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/rbac"
	"app/support/flash"
)

type RoleRow struct {
	ID          int64                   `json:"id"`
	Name        string                  `json:"name"`
	GuardName   string                  `json:"guard_name"`
	UsersCount  int64                   `json:"users_count"`
	Permissions []permission.Permission `json:"permissions"`
}

type StoreRoleForm struct {
	Name        string   `json:"name" transform:"lowercase"`
	Permissions []string `json:"permissions"`
}

func (f *StoreRoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required,
			rule.Min(2),
			rule.Max(64),
			rule.ASCII,
			rule.AlphaDash,
			model.Unique[permission.Role]("name").Where("guard_name", rbac.GuardWeb),
		),
		rule.Field(&f.Permissions,
			rule.Max(100),
			rule.Each(model.Exists[permission.Permission]("name").Where("guard_name", rbac.GuardWeb)),
		),
	)
}

type UpdateRoleForm struct {
	Name        string   `json:"name" transform:"lowercase"`
	Permissions []string `json:"permissions"`
}

func (f *UpdateRoleForm) Rules(r *web.Request) (validation.Rules, error) {
	roleID, err := r.PathInt("role")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required,
			rule.Min(2),
			rule.Max(64),
			rule.ASCII,
			rule.AlphaDash,
			model.Unique[permission.Role]("name").Where("guard_name", rbac.GuardWeb).Ignore(roleID),
		),
		rule.Field(&f.Permissions,
			rule.Max(100),
			rule.Each(model.Exists[permission.Permission]("name").Where("guard_name", rbac.GuardWeb)),
		),
	), nil
}

func Index(r *web.Request) *web.Response {
	roleList, err := model.Query[permission.Role]().
		WhereEq("guard_name", rbac.GuardWeb).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := roleUserCounts(r)
	if err != nil {
		return web.Fail(err)
	}

	permsByRole, err := permissionsByRole(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]RoleRow, 0, len(roleList))
	for _, role := range roleList {
		perms := permsByRole[role.ID]
		if perms == nil {
			perms = []permission.Permission{}
		}
		rows = append(rows, RoleRow{
			ID:          role.ID,
			Name:        role.Name,
			GuardName:   role.GuardName,
			UsersCount:  counts[role.ID],
			Permissions: perms,
		})
	}

	return inertia.Render("Roles/Index", inertia.Props{
		"roles": rows,
	})
}

func Create(r *web.Request) *web.Response {
	perms, err := allPermissions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Create", inertia.Props{
		"permissions": perms,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRoleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateRole(r, form.Name, form.Permissions); err != nil {
		if errors.Is(err, permission.ErrAlreadyExists) {
			return web.Invalid("name", "Nama peran sudah digunakan.")
		}
		return web.Fail(err)
	}

	flash.Success(r, "Peran berhasil ditambahkan.")
	return web.RedirectRoute("roles.index")
}

func Edit(r *web.Request) *web.Response {
	role, err := findRole(r)
	if err != nil {
		return web.Fail(err)
	}

	if denied := authorizeRoleUpdate(r, &role); denied != nil {
		return denied
	}

	perms, err := allPermissions(r)
	if err != nil {
		return web.Fail(err)
	}

	assigned, err := permission.From(r).RolePermissions(r, permission.FromModel(role), rbac.GuardWeb)
	if err != nil {
		return web.Fail(err)
	}

	assignedNames := make([]string, 0, len(assigned))
	for _, perm := range assigned {
		assignedNames = append(assignedNames, perm.Name)
	}

	return inertia.Render("Roles/Edit", inertia.Props{
		"role":                role,
		"assignedPermissions": assignedNames,
		"permissions":         perms,
	})
}

func Update(r *web.Request) *web.Response {
	role, err := findRole(r)
	if err != nil {
		return web.Fail(err)
	}

	if denied := authorizeRoleUpdate(r, &role); denied != nil {
		return denied
	}

	form, err := r.Validate[UpdateRoleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateRole(r, &role, form.Name, form.Permissions); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Nama peran sudah digunakan.")
		}
		return web.Fail(err)
	}

	flash.Success(r, "Peran berhasil diperbarui.")
	return web.RedirectRoute("roles.index")
}

func Destroy(r *web.Request) *web.Response {
	role, err := findRole(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteRole(&role)); err != nil {
		var denial *auth.Denial
		if errors.As(err, &denial) && !r.ExpectsJSON() {
			canDelete, permErr := permission.Can(r, models.CurrentUser(r), rbac.PermRolesDelete)
			if permErr != nil {
				return web.Fail(permErr)
			}
			if canDelete {
				flash.Error(r, denial.Message)
				return web.RedirectRoute("roles.index")
			}
		}
		return web.Fail(err)
	}

	if err := actions.DeleteRole(r, &role); err != nil {
		return web.Fail(err)
	}

	flash.Success(r, "Peran berhasil dihapus.")
	return web.RedirectRoute("roles.index")
}

func authorizeRoleUpdate(r *web.Request, role *permission.Role) *web.Response {
	if err := auth.Authorize(r, policies.UpdateRole(role)); err != nil {
		var denial *auth.Denial
		if errors.As(err, &denial) && role.Name == rbac.RoleSuperAdmin.Name() && !r.ExpectsJSON() {
			flash.Error(r, denial.Message)
			return web.RedirectRoute("roles.index")
		}
		return web.Fail(err)
	}
	return nil
}

func findRole(r *web.Request) (permission.Role, error) {
	id, err := r.PathInt("role")
	if err != nil {
		return permission.Role{}, err
	}

	return model.Query[permission.Role]().
		WhereEq("id", id).
		WhereEq("guard_name", rbac.GuardWeb).
		First(r)
}

func allPermissions(ctx context.Context) ([]permission.Permission, error) {
	return model.Query[permission.Permission]().
		WhereEq("guard_name", rbac.GuardWeb).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
}

func roleUserCounts(ctx context.Context) (map[int64]int64, error) {
	type countRow struct {
		RoleID     int64 `db:"role_id"`
		UsersCount int64 `db:"users_count"`
	}

	rows, err := db.Table("model_has_roles").
		Select("role_id").
		SelectRaw("count(*) as users_count").
		WhereEq("model_type", model.MorphName[models.User]()).
		WhereEq("guard_name", rbac.GuardWeb).
		GroupBy("role_id").
		Get[countRow](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.RoleID] = row.UsersCount
	}
	return counts, nil
}

func permissionsByRole(ctx context.Context) (map[int64][]permission.Permission, error) {
	type pivotRow struct {
		RoleID       int64  `db:"role_id"`
		PermissionID int64  `db:"permission_id"`
		Name         string `db:"name"`
		GuardName    string `db:"guard_name"`
	}

	rows, err := db.Table("role_has_permissions").
		Select("role_has_permissions.role_id", "permissions.id as permission_id", "permissions.name", "permissions.guard_name").
		Join("permissions", "permissions.id", "=", "role_has_permissions.permission_id").
		WhereEq("permissions.guard_name", rbac.GuardWeb).
		OrderBy("permissions.name").
		Get[pivotRow](ctx)
	if err != nil {
		return nil, err
	}

	grouped := make(map[int64][]permission.Permission)
	for _, row := range rows {
		grouped[row.RoleID] = append(grouped[row.RoleID], permission.Permission{
			ID:        row.PermissionID,
			Name:      row.Name,
			GuardName: row.GuardName,
		})
	}
	return grouped, nil
}
