package bootstrap

import (
	"errors"
	"net/http"
	"time"

	permission "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/rbac"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/flash"
)

type AuthUserDTO struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

type AuthSharedDTO struct {
	User        *AuthUserDTO `json:"user"`
	Roles       []string     `json:"roles"`
	Permissions []string     `json:"permissions"`
}

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			permission.New(rbac.Configure),
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{
			Render: renderError,
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	authPayload := AuthSharedDTO{
		Roles:       []string{},
		Permissions: []string{},
	}

	if user := models.CurrentUser(r); user != nil {
		authPayload.User = &AuthUserDTO{
			ID:              user.ID,
			Name:            user.Name,
			Email:           user.Email,
			EmailVerifiedAt: user.EmailVerifiedAt,
		}

		grants, err := permission.For(r, user)
		if err != nil {
			return nil, err
		}

		roles, err := grants.RoleNames(r)
		if err != nil {
			return nil, err
		}
		if roles != nil {
			authPayload.Roles = roles
		}

		perms, err := grants.PermissionNames(r)
		if err != nil {
			return nil, err
		}
		if perms != nil {
			authPayload.Permissions = perms
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   authPayload,
	}, nil
}

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		flash.Warning(r, "Sesi halaman telah kedaluwarsa. Silakan ulangi pengiriman formulir.")

		return web.Back().WithStatus(http.StatusSeeOther)
	}

	return nil
}
