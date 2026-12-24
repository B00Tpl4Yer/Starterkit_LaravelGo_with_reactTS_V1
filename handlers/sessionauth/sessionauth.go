package sessionauth

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/flash"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	key := actions.LoginAttemptKey(form.Email, r.IPNetwork())
	if remaining, err := actions.CheckLoginLockout(r, key); err != nil {
		return web.Fail(err)
	} else if remaining > 0 {
		return respondLockedOut(r, remaining)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if _, invalid := errors.AsType[*web.InputError](err); !invalid {
			return web.Fail(err)
		}

		state, recordErr := actions.RecordFailedLoginAttempt(r, key)
		if recordErr != nil {
			return web.Fail(recordErr)
		}
		if state.Remaining > 0 {
			return respondLockedOut(r, state.Remaining)
		}

		return web.Invalid("email", "Email atau kata sandi tidak sesuai.")
	}

	if err := actions.ClearLoginAttempts(r, key); err != nil {
		return web.Fail(err)
	}

	flash.Success(r, "Berhasil masuk ke akun.")

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

func respondLockedOut(r *web.Request, remaining time.Duration) *web.Response {
	minutes := actions.LockoutMinutes(remaining)
	slog.WarnContext(r, "Login attempt blocked by lockout.",
		"ip_network", r.IPNetwork(),
		"remaining_minutes", minutes,
	)

	msg := fmt.Sprintf("Terlalu banyak percobaan masuk yang gagal. Silakan coba lagi dalam %d menit.", minutes)
	if !r.ExpectsJSON() {
		flash.Error(r, msg)
	}

	return web.Invalid("email", msg)
}
