package seeders

import (
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "rbac", Run: seedRBAC, WithoutEvents: true},
	{Name: "super-admin", Run: seedSuperAdmin, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "rbac"); err != nil {
		return err
	}

	return laravel.CallSeeder(ctx, "super-admin")
}
