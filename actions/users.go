package actions

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/rbac"
)

func RegisterUser(ctx context.Context, name, email, password string) (models.User, error) {
	return CreateUser(ctx, name, email, password, []string{rbac.RoleUser.Name()})
}

func UpdateProfile(ctx context.Context, user *models.User, name, email validation.Sometimes[string]) error {
	values := db.Values{
		"name":  name,
		"email": email,
	}
	if nextEmail, present := email.Get(); present && nextEmail != user.Email {
		values["email_verified_at"] = nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return model.Update(ctx, user, values)
	})
}

func CreateUser(ctx context.Context, name, email, password string, roleNames []string) (models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return models.User{}, err
		}

		user := models.User{
			Name:     name,
			Email:    email,
			Password: hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		grants, err := permission.For(ctx, &user)
		if err != nil {
			return models.User{}, err
		}
		if err := grants.SyncRoles(ctx, uniqueNameRefs(roleNames)...); err != nil {
			return models.User{}, err
		}

		return user, nil
	})
}

func UpdateUser(ctx context.Context, user *models.User, name, email string, password *string, roleNames []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		user.Name = name
		user.Email = email

		if password != nil && *password != "" {
			hashed, err := hash.Make(ctx, *password)
			if err != nil {
				return err
			}
			user.Password = hashed
		}

		if err := model.Save(ctx, user); err != nil {
			return err
		}

		grants, err := permission.For(ctx, user)
		if err != nil {
			return err
		}
		return grants.SyncRoles(ctx, uniqueNameRefs(roleNames)...)
	})
}

func DeleteUser(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		grants, err := permission.For(ctx, user)
		if err != nil {
			return err
		}
		if err := grants.SyncRoles(ctx); err != nil {
			return err
		}
		if err := grants.SyncPermissions(ctx); err != nil {
			return err
		}
		return model.Delete(ctx, user)
	})
}
