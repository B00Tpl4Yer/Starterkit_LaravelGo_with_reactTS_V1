package users

import (
	"context"
	"errors"
	"strings"
	"time"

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

type UserRowDTO struct {
	ID              int64             `json:"id"`
	Name            string            `json:"name"`
	Email           string            `json:"email"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	Roles           []permission.Role `json:"roles"`
}

type IndexFilters struct {
	Search string `json:"search"`
	Role   string `json:"role"`
	Sort   string `json:"sort"`
	Dir    string `json:"dir"`
}

type StoreUserForm struct {
	Name     string   `json:"name"`
	Email    string   `json:"email" transform:"lowercase"`
	Password string   `json:"password"`
	Roles    []string `json:"roles"`
}

func (f *StoreUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(191), model.Unique[models.User]("email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Confirmed),
		rule.Field(&f.Roles,
			rule.Max(20),
			rule.Each(model.Exists[permission.Role]("name").Where("guard_name", rbac.GuardWeb)),
		),
	)
}

type UpdateUserForm struct {
	Name     string   `json:"name"`
	Email    string   `json:"email" transform:"lowercase"`
	Password *string  `json:"password"`
	Roles    []string `json:"roles"`
}

func (f *UpdateUserForm) Rules(r *web.Request) (validation.Rules, error) {
	userID, err := r.PathInt("user")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(191),
			model.Unique[models.User]("email").Ignore(userID),
		),
		rule.Field(&f.Password, rule.Min(8), rule.Confirmed),
		rule.Field(&f.Roles,
			rule.Max(20),
			rule.Each(model.Exists[permission.Role]("name").Where("guard_name", rbac.GuardWeb)),
		),
	), nil
}

func Index(r *web.Request) *web.Response {
	var filters IndexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Search = strings.TrimSpace(filters.Search)
	filters.Role = strings.TrimSpace(filters.Role)

	sortCol, sortDir := resolveSort(filters.Sort, filters.Dir)
	filters.Sort = sortCol
	filters.Dir = sortDir

	query := model.Query[models.User]().With("roles")

	if filters.Search != "" {
		term := filters.Search
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereContains("name", term).OrWhereGroup(func(or *model.Builder[models.User]) *model.Builder[models.User] {
				return or.WhereContains("email", term)
			})
		})
	}

	if filters.Role != "" {
		scoped, err := permission.From(r).ScopeRole(
			r,
			query,
			model.MorphName[models.User](),
			"users.id",
			rbac.GuardWeb,
			false,
			permission.Name(filters.Role),
		)
		if err != nil {
			if errors.Is(err, permission.ErrNotFound) {
				query = query.WhereRaw("1 = 0")
			} else {
				return web.Fail(err)
			}
		} else {
			query = scoped
		}
	}

	if sortDir == "asc" {
		query = query.OrderBy(sortCol).OrderBy("id")
	} else {
		query = query.OrderByDesc(sortCol).OrderByDesc("id")
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	dtoPage := page.WithQueryString().Map(toUserRowDTO)

	roleList, err := assignableRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users":   dtoPage,
		"roles":   roleList,
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	roleList, err := assignableRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{
		"roles": roleList,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUserForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AssignRoles(form.Roles...)); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateUser(r, form.Name, form.Email, form.Password, form.Roles); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Alamat email sudah digunakan.")
		}
		return web.Fail(err)
	}

	flash.Success(r, "Pengguna berhasil ditambahkan.")
	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	target, err := findUser(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateUser(&target)); err != nil {
		return web.Fail(err)
	}

	grants, err := permission.For(r, &target)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.LoadWhere(r, &target, "roles", grants.RoleScope(r)); err != nil {
		return web.Fail(err)
	}

	assigned := make([]string, 0, len(target.Roles))
	for _, role := range target.Roles {
		assigned = append(assigned, role.Name)
	}

	roleList, err := assignableRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{
		"user":          toUserRowDTO(target),
		"assignedRoles": assigned,
		"roles":         roleList,
	})
}

func Update(r *web.Request) *web.Response {
	target, err := findUser(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateUser(&target)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateUserForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AssignRoles(form.Roles...)); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateUser(r, &target, form.Name, form.Email, form.Password, form.Roles); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Alamat email sudah digunakan.")
		}
		return web.Fail(err)
	}

	flash.Success(r, "Data pengguna berhasil diperbarui.")
	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	target, err := findUser(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteUser(r, &target); err != nil {
		return web.Fail(err)
	}

	flash.Success(r, "Pengguna berhasil dihapus.")
	return web.RedirectRoute("users.index")
}

func findUser(r *web.Request) (models.User, error) {
	id, err := r.PathInt("user")
	if err != nil {
		return models.User{}, err
	}

	return model.Query[models.User]().WhereEq("id", id).First(r)
}

func assignableRoles(ctx context.Context) ([]permission.Role, error) {
	return model.Query[permission.Role]().
		WhereEq("guard_name", rbac.GuardWeb).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
}

func resolveSort(sortCol, sortDir string) (string, string) {
	switch sortCol {
	case "name", "email", "created_at":
	default:
		sortCol = "created_at"
	}

	if sortDir != "asc" && sortDir != "desc" {
		if sortCol == "created_at" {
			sortDir = "desc"
		} else {
			sortDir = "asc"
		}
	}

	return sortCol, sortDir
}

func toUserRowDTO(user models.User) UserRowDTO {
	roles := make([]permission.Role, 0, len(user.Roles))
	for _, role := range user.Roles {
		if role.GuardName == rbac.GuardWeb {
			roles = append(roles, role)
		}
	}

	return UserRowDTO{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
		Roles:           roles,
	}
}
