package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	SuperAdminSeed SuperAdminSeed
}

type SuperAdminSeed struct {
	Name     string
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		SuperAdminSeed: SuperAdminSeed{
			Name:     env.String("SEED_SUPERADMIN_NAME"),
			Email:    env.String("SEED_SUPERADMIN_EMAIL"),
			Password: env.String("SEED_SUPERADMIN_PASSWORD"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
