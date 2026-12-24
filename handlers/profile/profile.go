package profile

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/flash"
)

const errorBagProfile = "updateProfile"

type ProfileDTO struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

type PutProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *PutProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(191),
			model.Unique[models.User]("email").Ignore(user),
		),
	), nil
}

type PatchProfileForm struct {
	Name  validation.Sometimes[string] `json:"name"`
	Email validation.Sometimes[string] `json:"email" transform:"lowercase"`
}

func (f *PatchProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(191),
			model.Unique[models.User]("email").Ignore(user),
		),
	), nil
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Profile/Edit", inertia.Props{
		"user": ProfileDTO{
			ID:              user.ID,
			Name:            user.Name,
			Email:           user.Email,
			EmailVerifiedAt: user.EmailVerifiedAt,
		},
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var name, email validation.Sometimes[string]
	if r.Method == http.MethodPatch {
		form, err := r.ValidateIn[PatchProfileForm](errorBagProfile)
		if err != nil {
			return web.Fail(err)
		}
		name, email = form.Name, form.Email
	} else {
		form, err := r.ValidateIn[PutProfileForm](errorBagProfile)
		if err != nil {
			return web.Fail(err)
		}
		name = validation.Sometimes[string]{Value: form.Name, Present: true}
		email = validation.Sometimes[string]{Value: form.Email, Present: true}
	}

	if err := actions.UpdateProfile(r, user, name, email); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Alamat email sudah digunakan.")
		}
		return web.Fail(err)
	}

	flash.Success(r, "Profil berhasil diperbarui.")

	return web.RedirectRoute("profile.edit")
}
