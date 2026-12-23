package permissions

import (
	"context"
	"strings"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/rbac"
)

type PermissionRow struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	GuardName string   `json:"guard_name"`
	Roles     []string `json:"roles"`
}

type IndexFilters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	var filters IndexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Search = strings.TrimSpace(filters.Search)

	query := model.Query[permission.Permission]().
		WhereEq("guard_name", rbac.GuardWeb).
		OrderBy("name").
		OrderBy("id")

	if filters.Search != "" {
		query = query.WhereContains("name", filters.Search)
	}

	perms, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rolesByPerm, err := roleNamesByPermission(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]PermissionRow, 0, len(perms))
	for _, perm := range perms {
		roleNames := rolesByPerm[perm.ID]
		if roleNames == nil {
			roleNames = []string{}
		}
		rows = append(rows, PermissionRow{
			ID:        perm.ID,
			Name:      perm.Name,
			GuardName: perm.GuardName,
			Roles:     roleNames,
		})
	}

	return inertia.Render("Permissions/Index", inertia.Props{
		"permissions": rows,
		"filters":     filters,
	})
}

func roleNamesByPermission(ctx context.Context) (map[int64][]string, error) {
	type pivotRow struct {
		PermissionID int64  `db:"permission_id"`
		RoleName     string `db:"role_name"`
	}

	rows, err := db.Table("role_has_permissions").
		Select("role_has_permissions.permission_id", "roles.name as role_name").
		Join("roles", "roles.id", "=", "role_has_permissions.role_id").
		WhereEq("roles.guard_name", rbac.GuardWeb).
		OrderBy("roles.name").
		Get[pivotRow](ctx)
	if err != nil {
		return nil, err
	}

	grouped := make(map[int64][]string)
	for _, row := range rows {
		grouped[row.PermissionID] = append(grouped[row.PermissionID], row.RoleName)
	}
	return grouped, nil
}
