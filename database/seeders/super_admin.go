package seeders

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	permission "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/rbac"
	"app/services"
)

const minProductionPasswordLength = 12

const (
	localAdminName     = "Super Admin"
	localAdminEmail    = "admin@example.com"
	localAdminPassword = "password"
)

func seedSuperAdmin(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "rbac"); err != nil {
		return err
	}

	name, email, password, err := superAdminCredentials(ctx)
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return fmt.Errorf("hash super-admin password: %w", err)
	}

	admin, _, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": email},
		db.Values{
			"name":              name,
			"password":          hashed,
			"email_verified_at": date.Now(ctx),
		},
	)
	if err != nil {
		return fmt.Errorf("seed super-admin user: %w", err)
	}

	if err := permission.AssignRole(ctx, &admin, rbac.RoleSuperAdmin); err != nil {
		return fmt.Errorf("assign super-admin role: %w", err)
	}

	return nil
}

func superAdminCredentials(ctx context.Context) (name, email, password string, err error) {
	seed := services.From(ctx).SuperAdminSeed
	env := config.From(ctx).App.Env

	if env == config.Local || env == config.Testing {
		return cmp.Or(seed.Name, localAdminName), cmp.Or(seed.Email, localAdminEmail), cmp.Or(seed.Password, localAdminPassword), nil
	}

	if seed.Email == "" {
		return "", "", "", errors.New("SEED_SUPERADMIN_EMAIL is required outside local and testing environments")
	}
	if len(seed.Password) < minProductionPasswordLength {
		return "", "", "", fmt.Errorf("SEED_SUPERADMIN_PASSWORD must have at least %d characters outside local and testing environments", minProductionPasswordLength)
	}

	return cmp.Or(seed.Name, localAdminName), seed.Email, seed.Password, nil
}
