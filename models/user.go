package models

import (
	"context"
	"strconv"
	"time"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Roles       []permission.Role       `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
	Permissions []permission.Permission `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions,related_column=permission_id"`
}

var _ auth.Authenticatable = User{}

func (User) PermissionGuard() string {
	return "web"
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
