package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/permissions"
	"app/handlers/profile"
	"app/handlers/profilepassword"
	"app/handlers/registrations"
	"app/handlers/roles"
	"app/handlers/sessionauth"
	"app/handlers/users"
	"app/handlers/welcome"
	"app/rbac"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	passwordThrottle := middleware.ThrottlePerMinute(5).WithBucket("passwords")
	registerThrottle := middleware.ThrottlePerMinute(10).WithBucket("registrations")

	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	guest.Get("/login", sessionauth.Create).Name("login")
	guest.Post("/login", sessionauth.Store).Name("login.store")
	guest.Get("/register", registrations.Create).Name("register")
	guest.Post("/register", registrations.Store).Middleware(registerThrottle).Name("register.store")
	guest.Get("/forgot-password", passwords.Create).Name("password.request")
	guest.Post("/forgot-password", passwords.Store).Middleware(passwordThrottle).Name("password.email")
	guest.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
	guest.Post("/reset-password", passwords.Update).Middleware(passwordThrottle).Name("password.update")

	app := route.Middleware(auth.Authenticate{})
	app.Post("/logout", sessionauth.Destroy).Name("logout")
	app.Get("/dashboard", dashboard.Show).
		Middleware(rbac.Gate().Permissions(rbac.PermDashboardView)).
		Name("dashboard")

	app.Get("/profile", profile.Edit).Name("profile.edit")
	app.Match([]string{http.MethodPut, http.MethodPatch}, "/profile", profile.Update).Name("profile.update")
	app.Match([]string{http.MethodPut, http.MethodPatch}, "/profile/password", profilepassword.Update).Name("profile.password.update")

	app.Get("/users", users.Index).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersView)).
		Name("users.index")
	app.Get("/users/create", users.Create).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersCreate)).
		Name("users.create")
	app.Post("/users", users.Store).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersCreate)).
		Name("users.store")
	app.Get("/users/{user}/edit", users.Edit).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersUpdate)).
		Name("users.edit")
	app.Put("/users/{user}", users.Update).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersUpdate)).
		Name("users.update")
	app.Delete("/users/{user}", users.Destroy).
		Middleware(rbac.Gate().Permissions(rbac.PermUsersDelete)).
		Name("users.destroy")

	app.Get("/roles", roles.Index).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesView)).
		Name("roles.index")
	app.Get("/roles/create", roles.Create).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesCreate)).
		Name("roles.create")
	app.Post("/roles", roles.Store).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesCreate)).
		Name("roles.store")
	app.Get("/roles/{role}/edit", roles.Edit).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesUpdate)).
		Name("roles.edit")
	app.Put("/roles/{role}", roles.Update).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesUpdate)).
		Name("roles.update")
	app.Delete("/roles/{role}", roles.Destroy).
		Middleware(rbac.Gate().Permissions(rbac.PermRolesDelete)).
		Name("roles.destroy")

	app.Get("/permissions", permissions.Index).
		Middleware(rbac.Gate().Permissions(rbac.PermPermissionsView)).
		Name("permissions.index")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
