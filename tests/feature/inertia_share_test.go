package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func inertiaClient(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	version, err := vite.From(client.Context()).ManifestHash()
	if err != nil {
		t.Fatalf("read vite manifest hash: %v", err)
	}

	return client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
}

func TestInertiaShareProvidesGuestContractAndEncryptHistory(t *testing.T) {
	client := tests.New(t)

	inertiaClient(t, client).Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertJSONPath("encryptHistory", true).
		AssertProp("auth.user", nil).
		AssertProp("auth.roles", []string{}).
		AssertProp("auth.permissions", []string{})
}

func TestInertiaShareWhitelistsAuthenticatedUserAndResolvesRolesAndPermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	remember := "secret-remember-token-must-not-leak"
	user := client.Create(factories.User, func(u *models.User) {
		u.RememberToken = &remember
	})

	if err := permission.AssignRole(ctx, &user, rbac.RoleAdmin); err != nil {
		t.Fatalf("assign admin role: %v", err)
	}
	grants, err := permission.For(ctx, &user)
	if err != nil {
		t.Fatalf("permission.For: %v", err)
	}
	if err := grants.GivePermissionTo(ctx, rbac.PermRolesCreate); err != nil {
		t.Fatalf("grant direct permission: %v", err)
	}

	res := inertiaClient(t, client).ActingAs(&user).Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("auth.user.id", user.ID).
		AssertProp("auth.user.name", user.Name).
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token").
		AssertPropMissing("auth.user.created_at").
		AssertPropMissing("auth.user.updated_at").
		AssertProp("auth.roles", []string{"admin"})

	gotPerms := res.Prop[[]string]("auth.permissions")
	if len(gotPerms) != 8 {
		t.Fatalf("expected 8 deduplicated permissions (7 role + 1 direct), got %d: %v", len(gotPerms), gotPerms)
	}
	for _, want := range []string{"dashboard.view", "users.view", "users.delete", "roles.view", "roles.create", "permissions.view"} {
		if !slices.Contains(gotPerms, want) {
			t.Fatalf("expected auth.permissions to contain %q, got %v", want, gotPerms)
		}
	}
	if slices.Contains(gotPerms, "roles.delete") {
		t.Fatalf("did not expect auth.permissions to contain unassigned roles.delete: %v", gotPerms)
	}
}

func TestExpiredCSRFOnInertiaRequestRedirects303WithWarningFlash(t *testing.T) {
	client := tests.New(t)
	ic := inertiaClient(t, client)

	ic.WithoutRedirects().
		WithHeader("Sec-Fetch-Site", "").
		From("/").
		Post("/login", url.Values{"_token": {"expired-csrf-token"}}).
		AssertStatus(http.StatusSeeOther).
		AssertHeader("Location", "/")

	followed := ic.
		WithHeader("Sec-Fetch-Site", "").
		From("/").
		Post("/login", url.Values{"_token": {"expired-csrf-token"}}).
		AssertOK().
		AssertInertia("Welcome").
		AssertFlash("warning", "Sesi halaman telah kedaluwarsa. Silakan ulangi pengiriman formulir.")

	followed.Reload().
		AssertOK().
		AssertFlashMissing("warning")

	client.WithHeader("Sec-Fetch-Site", "").
		PostJSON("/login", map[string]string{
			"email":    "user@example.com",
			"password": "secret",
		}).
		AssertForbidden()
}
