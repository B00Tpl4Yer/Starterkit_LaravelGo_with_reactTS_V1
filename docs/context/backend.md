# Blueprint Arsitektur Backend, RBAC & Kontrak Inertia (`StarterKitGo_V1`)

Dokumen ini menetapkan cetak biru teknis backend untuk **Starter Kit Laravel for Go (`go.laravel.com v0.5.0`) + Spatie Permission Go (`github.com/spatie/laravel-permission-go@v0.1.6`) + Inertia v3 (`go.laravel.com/inertia`)**. Seluruh import path, signature fungsi, struktur middleware, serta kontrak JSON props diselaraskan langsung dengan kode aktual repositori (`go.mod`, `bootstrap/app.go`, `models/user.go`, `routes/*`, `tests/*`), dokumentasi `go.laravel.com@v0.5.0`, dan definisi tipe `@inertiajs/core@^3.8.0` sehingga siap dikonsumsi langsung oleh layer frontend pada Sesi 3.

---

## 1. Blueprint Arsitektur Backend Laravel Go (`go.laravel.com v0.5.0`)

### 1.1 Inisialisasi Aplikasi di `main.go` & `bootstrap/app.go`

Entry point tunggal aplikasi berada di `main.go` yang memanggil `laravel.Run(bootstrap.Options())`. Seluruh wiring aplikasi (baik untuk HTTP server, worker queue, CLI command `go run . <cmd>`, maupun test suite `tests.New(t)`) terpusat tanpa state global di `bootstrap/app.go`.

Berikut adalah rancangan standar `bootstrap/app.go` Starter Kit saat paket RBAC dan error handler Inertia terpasang penuh pada fase implementasi:

```go
package bootstrap

import (
	"errors"
	"net/http"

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
```

> **Status Implementasi (Fase 2)**: `permission.New(rbac.Configure)`, `EncryptHistory: true`, `Errors: web.Errors{Render: renderError}`, `share()` dengan `AuthUserDTO` dan `AuthSharedDTO`, serta package `app/support/flash` sudah terimplementasi penuh di `bootstrap/app.go` dan sinkron dengan `go.laravel.com@v0.5.0/laravel.go`.

### 1.2 Urutan Middleware Stack

Setiap request HTTP melewati rantai middleware dengan urutan deterministik berikut:

1. **Kernel Layer**: Pembungkusan `*http.Request` menjadi `*web.Request` (sekaligus `context.Context` aplikasi), verifikasi Trusted Proxy, pembuatan `X-Request-Id` (`r.ID()`), normalisasi trailing slash, dan short-circuit endpoint health check `/up`.
2. **Global Middleware (`m.Global`)**:
   - `middleware.SecurityHeaders` -> menyuntikkan header keamanan HTTP standar.
   - `middleware.TrustHosts` -> menolak host di luar `APP_URL` pada produksi.
   - `middleware.HandleCORS` -> menangani preflight dan header CORS pada `/api/*`.
   - `middleware.SpoofMethods` -> menerjemahkan field `_method` (`PUT`, `PATCH`, `DELETE`).
   - `middleware.TrimStrings` -> memangkas spasi berlebih pada input string (kecuali field password).
   - `middleware.ConvertEmptyStrings` -> mengubah `""` menjadi `nil` (bekerja langsung dengan pointer field `*string` pada validasi Go).
3. **Middleware Group per File Route**:
   - **Grup `web` (`routes/web.go`)**:
     1. `middleware.EncryptCookies`
     2. `middleware.StartSession`
     3. `middleware.ValidateCSRFToken`
     4. `auth.Session[models.User]{}` (memuat user aktif dari sesi ke context request)
     5. `inertia.Middleware{Share: share, ErrorPage: "Error", EncryptHistory: true}`
   - **Grup `api` (`routes/api.go`)**: Stateless secara default (tanpa cookie, tanpa session, tanpa CSRF, tanpa Inertia; seluruh error dirender sebagai JSON).
4. **Route-Group & Route-Level Middleware**:
   - Rute tamu (login/register/forgot-password): `auth.RedirectIfAuthenticated{}`.
   - Rute terautentikasi: `auth.Authenticate{}` (mengalihkan guest ke named route `"login"`).
   - Rute terproteksi RBAC: `rbac.Gate().Permissions(...)`, `rbac.Gate().Roles(...)`, atau `rbac.Gate().RolesOrPermissions(...)` yang dipasang **setelah** `auth.Authenticate{}`.

> **Aturan Anti-Collision Nama Package**: Dilarang membuat direktori `middleware/` di root proyek karena akan bentrok dengan import `"go.laravel.com/middleware"`. Seluruh middleware kustom aplikasi diletakkan pada package domain pemiliknya (contoh: `app/rbac` untuk gate RBAC).

### 1.3 Dekomposisi Modular & Pembagian Tanggung Jawab

Starter Kit menerapkan arsitektur modular yang tipis, datar, dan bebas boilerplate spekulatif (selaras dengan `AGENTS.md` dan prinsip YAGNI Ponytail):

| Komponen | Lokasi Package | Tanggung Jawab Tunggal & Kontrak |
| :--- | :--- | :--- |
| **Routes** | `app/routes` (`routes/web.go`, `routes/api.go`, `routes/channels.go`) | Mendeklarasikan pemetaan URI, HTTP method, pengelompokan middleware (`auth.Authenticate{}`, `rbac.Gate()`), serta penamaan rute (`.Name("users.index")`). Tidak boleh berisi query DB atau logika bisnis. |
| **Handlers (Pengganti Controller)** | `app/handlers/<resource>` (1 package datar per resource/sub-resource) | Hanya mengekspos maksimal 7 fungsi CRUD (`Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`). Operasi di luar 7 verb wajib diekstrak menjadi sub-resource package tersendiri (contoh: `app/handlers/userroles` dengan `Update`). |
| **Request Validation & Query Structs** | Di dalam file `handlers/<resource>/<resource>.go` (atau `app/rules` untuk rule kustom lintas fitur) | Struct input body bertag `json` dengan pointer receiver `Rules() validation.Rules` (dan opsional `Authorize(r *web.Request) error`), dieksekusi via `r.Validate[Form]()`. Query filter/sort dibaca terpisah via `r.Query[Filter]()`. |
| **Domain Actions (Pengganti Service Layer Boilerplate)** | `app/actions` (dikelompokkan per domain, mis. `actions/users.go`, `actions/roles.go`) | Fungsi Go murni (`func CreateUser(ctx context.Context, in CreateUserInput) (models.User, error)`) untuk orkestrasi multi-langkah (transaksi DB + hash password + assign role Spatie + dispatch event/job) yang dipakai lintas handler/job/command. |
| **External Services** | `app/services` (`services/services.go`) + package integrasi terkait | Hanya untuk menyimpan dependency/client stateful atau berbasis konfigurasi `.env` (S3/storage kustom, payment gateway, WhatsApp/SMTP SDK) yang dibangun sekali di `services.New(env, app)`, *thread-safe*, dan diakses via `services.From(ctx)`. |
| **Models, Scopes & Policies (Pengganti Repository Spekulatif)** | `app/models` (dan opsional `app/policies` jika dipisah) | Struct tabel dengan `model.Model`, relasi `model:"..."`, query scope reusable (`func(*model.Builder[T]) *model.Builder[T]`), dan fungsi policy kepemilikan record `auth.Ability[models.User]`. Akses data langsung memakai `go.laravel.com/model` tanpa interface Repository perantara. |
| **DTO & Typed Page Props** | Di dalam `handlers/<resource>` (`inertia.Page` struct) atau `app/support/...` | Membentuk struktur JSON eksplisit (whitelist field) yang dikirim ke `inertia.RenderPage(...)` atau `web.JSON(...)` agar skema prop terverifikasi saat kompilasi Go. |

---

## 2. Standar Implementasi RBAC (`github.com/spatie/laravel-permission-go@v0.1.6`)

### 2.1 Package Terpusat `app/rbac` & Registrasi Bootstrap

Seluruh konfigurasi RBAC, konstanta nama role/permission, subject mapper, dan middleware gate dipusatkan di package `app/rbac` (`rbac/rbac.go`) agar bebas duplikasi string di seluruh aplikasi:

```go
package rbac

import (
	"context"
	"strconv"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const GuardWeb = "web"

// Konstanta Role Standar (kebab-case)
var (
	RoleSuperAdmin = permission.Name("super-admin")
	RoleAdmin      = permission.Name("admin")
	RoleUser       = permission.Name("user")
)

// Konstanta Permission Standar (format: <resource>.<action>)
var (
	PermDashboardView   = permission.Name("dashboard.view")
	PermUsersView       = permission.Name("users.view")
	PermUsersCreate     = permission.Name("users.create")
	PermUsersUpdate     = permission.Name("users.update")
	PermUsersDelete     = permission.Name("users.delete")
	PermRolesView       = permission.Name("roles.view")
	PermRolesCreate     = permission.Name("roles.create")
	PermRolesUpdate     = permission.Name("roles.update")
	PermRolesDelete     = permission.Name("roles.delete")
	PermPermissionsView = permission.Name("permissions.view")
)

// Roles, AllPermissions, AdminPermissions, dan UserPermissions menjadi sumber tunggal
// daftar bawaan yang dipakai seeder rbac (database/seeders/rbac.go) dan test.
// Isi AdminPermissions: dashboard.view, users.view/create/update/delete, roles.view, permissions.view.
// Isi UserPermissions: dashboard.view. super-admin tidak diberi grant karena memakai bypass Config.Before.

// SubjectOf memetakan models.User ke permission.Subject secara konsisten dengan model.MorphName.
func SubjectOf(user *models.User) permission.Subject {
	return permission.Subject{
		Type:  model.MorphName[models.User](), // menghasilkan "user"
		ID:    strconv.FormatInt(user.ID, 10),
		Guard: GuardWeb,
	}
}

// Configure menyetel aturan global Spatie Permission Go yang didaftarkan di bootstrap/app.go.
func Configure(c *permission.Config) {
	c.DefaultGuard = GuardWeb

	// Migrasi bawaan paket v0.1.6 menghasilkan nama index 66 karakter pada model_has_permissions,
	// melebihi batas 64 karakter MariaDB/MySQL. migrateTables membuat skema yang sama persis
	// dengan nama index yang lebih pendek (lihat Bagian 3.3 database.md).
	c.Migrate = migrateTables(*c)

	// Super-Admin bypass: dievaluasi otomatis oleh permission.Can() dan middleware Permissions().
	// Subject sudah berupa permission.Subject, sehingga dicek lewat registrar, bukan permission.HasRole.
	c.Before = func(ctx context.Context, subject permission.Subject, _ permission.Ref) (bool, bool, error) {
		u, err := permission.From(ctx).User(subject)
		if err != nil {
			return false, false, err
		}

		isSuper, err := u.HasRole(ctx, RoleSuperAdmin)
		if err != nil {
			return false, false, err
		}
		if isSuper {
			return true, true, nil
		}

		return false, false, nil
	}
}

// migrateTables (di rbac/rbac.go) memanggil schema.Create untuk permissions, roles,
// role_has_permissions, model_has_roles, dan model_has_permissions. Pivot polimorfik
// memakai index (model_type, model_id, guard_name, team_id) bernama
// <tabel>_model_subject_index. Importnya: "go.laravel.com/schema".

// Gate membangun factory middleware otorisasi rute berbasis sesi user aktif.
func Gate() permission.Authorization[permission.Role, permission.Permission] {
	return permission.Authorize(func(r *web.Request) (*permission.Subject, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return nil, nil
		}
		sub := SubjectOf(user)
		return &sub, nil
	})
}
```

### 2.2 Konvensi Penamaan Role & Permission

1. **Format Permission (`<resource>.<action>`)**:
   - Wajib menggunakan kata benda jamak `snake_case` atau kata tunggal domain diikuti titik dan kata kerja standar huruf kecil tanpa spasi:
     - `<resource>.view` (melihat daftar `Index` maupun detail `Show`).
     - `<resource>.create` (membuka halaman `Create` dan menyimpan `Store`).
     - `<resource>.update` (membuka halaman `Edit` dan memperbarui `Update`).
     - `<resource>.delete` (menghapus `Destroy`).
     - Untuk sub-resource khusus, gunakan kata kerja domain spesifik setelah titik, misalnya `users.assign_roles`, `reports.export`, atau `invoices.approve`.
   - **Dilarang memakai spasi** (seperti `"edit articles"`) agar penamaan konsisten dengan penamaan route (`users.index`) dan mudah dipetakan pada tipe union TypeScript di frontend.
2. **Format Role (`kebab-case`)**:
   - Gunakan huruf kecil dengan tanda hubung untuk pemisah kata: `super-admin`, `admin`, `user`, `finance-manager`.

### 2.3 Pola Pengecekan Hak Akses di Route Middleware & Handler

#### A. Proteksi di Level Route (`routes/web.go`)
Selalu pasang `auth.Authenticate{}` pada grup luar terlebih dahulu, lalu pasang `rbac.Gate().Permissions(...)` pada grup resource atau masing-masing rute:

```go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	// Rute Tamu (Login, Registrasi & Reset Password dengan proteksi throttle/lockout)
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

	// Rute Terautentikasi
	app := route.Middleware(auth.Authenticate{})
	app.Post("/logout", sessionauth.Destroy).Name("logout")
	app.Get("/dashboard", dashboard.Show).
		Middleware(rbac.Gate().Permissions(rbac.PermDashboardView)).
		Name("dashboard")

	// Profil & Ganti Password (terbuka untuk seluruh role yang terautentikasi, anti-IDOR via CurrentUser)
	app.Get("/profile", profile.Edit).Name("profile.edit")
	app.Match([]string{http.MethodPut, http.MethodPatch}, "/profile", profile.Update).Name("profile.update")
	app.Match([]string{http.MethodPut, http.MethodPatch}, "/profile/password", profilepassword.Update).Name("profile.password.update")

	// Resource Users dengan proteksi permission granular per aksi
	usersGroup := app.Prefix("/users")
	usersGroup.Get("/", users.Index).Middleware(rbac.Gate().Permissions(rbac.PermUsersView)).Name("users.index")
	usersGroup.Get("/create", users.Create).Middleware(rbac.Gate().Permissions(rbac.PermUsersCreate)).Name("users.create")
	usersGroup.Post("/", users.Store).Middleware(rbac.Gate().Permissions(rbac.PermUsersCreate)).Name("users.store")
	usersGroup.Get("/{user}/edit", users.Edit).Middleware(rbac.Gate().Permissions(rbac.PermUsersUpdate)).Name("users.edit")
	usersGroup.Put("/{user}", users.Update).Middleware(rbac.Gate().Permissions(rbac.PermUsersUpdate)).Name("users.update")
	usersGroup.Delete("/{user}", users.Destroy).Middleware(rbac.Gate().Permissions(rbac.PermUsersDelete)).Name("users.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
```

**Catatan Semantik Middleware Spatie**:
- Jika beberapa referensi dikirim ke satu panggilan `Permissions(a, b)` atau `Roles(a, b)`, Spatie mengevaluasinya sebagai logika **OR** (memiliki salah satu sudah cukup). Jika membutuhkan logika **AND** (wajib memiliki keduanya), rangkai dua middleware berurutan: `.Middleware(gate.Permissions(a), gate.Permissions(b))`.
- Utamakan `.Permissions(...)` di atas `.Roles(...)` pada rute aplikasi! Mengunci rute dengan `.Permissions(...)` melewati `permission.Can` (sehingga `Config.Before` milik `super-admin` tetap aktif dan perubahan hak akses role cukup diubah dari database tanpa mengubah kode Go). Gunakan `.Roles(...)` hanya bila sebuah endpoint memang secara eksklusif terikat identitas role.

#### B. Pengecekan Imperatif di Handler, Action & Policy (`Can`, `HasRole`, `HasPermissionTo`)

Ketika otorisasi bergantung pada kondisi dinamis atau relasi dengan record yang sedang dimanipulasi (misalnya: seorang `admin` memiliki `users.delete`, tetapi **dilarang** menghapus dirinya sendiri atau menghapus akun ber-role `super-admin`), kombinasikan fungsi Spatie dengan `auth.Ability[models.User]`:

| Fungsi Spatie Permission Go | Kapan Digunakan | Perilaku Penting |
| :--- | :--- | :--- |
| `permission.Can(ctx, &user, perm)` | **Pilihan utama** untuk semua pengecekan izin fitur di handler/policy. | Mengevaluasi hook `Config.Before` (`super-admin`) lebih dulu, lalu memeriksa direct permission + inherited role permission. |
| `permission.HasRole(ctx, &user, role)` | Memeriksa apakah subjek memegang role tertentu (misal proteksi eskalasi hak akses terhadap akun `super-admin`). | Mengecek tabel `model_has_roles` secara langsung tanpa memicu `Config.Before`. |
| `permission.CheckPermissionTo(ctx, &user, perm)` | Menginspeksi apakah permission tertentu benar-benar tersimpan pada subjek/role tanpa override `Config.Before`. | Mengembalikan `(false, nil)` jika nama permission belum ada di database; error DB tetap dikembalikan. |
| `permission.HasPermissionTo(ctx, &user, perm)` | Sama seperti `CheckPermissionTo`, dipakai bila permission **wajib** sudah terdaftar di tabel `permissions`. | Mengembalikan error `ErrNotFound` jika record permission belum terdaftar di database. |

> **Signature Aktual v0.1.6**: Fungsi tingkat paket `permission.Can`, `HasRole`, `HasPermissionTo`, `CheckPermissionTo`, `AssignRole`, dan `For` bersifat generik dan menerima **pointer ke model tersimpan** (`*models.User` yang `ID`-nya sudah terisi), bukan `permission.Subject`. Tipe `permission.Subject` hanya dipakai di dalam `Config.Before` dan resolver `rbac.Gate()`; dari `Subject`, ambil pengguna lewat `permission.From(ctx).User(subject)` lalu panggil method `u.HasRole(ctx, ref)`. Pada `*permission.User` hasil `permission.For(ctx, &user)`, gunakan `RoleNames(ctx)` dan `PermissionNames(ctx)` (keduanya `([]string, error)`, permission sudah digabung dari grant langsung dan grant lewat role tanpa duplikat), sedangkan `AllPermissions(ctx)` mengembalikan `[]permission.Permission`. `User.RoleScope(ctx)` dan `User.DirectPermissionScope(ctx)` dipakai bersama `model.LoadWhere` atau `WithWhere` agar relasi `roles` dan `permissions` menghormati guard dan team.

Katalog Policy Record-Level pada `app/policies` (`policies/user.go` & `policies/role.go`):
- `policies.UpdateUser(target *models.User)`: Memerlukan `rbac.PermUsersUpdate` dan melarang aktor non-`super-admin` mengubah akun yang memegang role `super-admin`.
- `policies.DeleteUser(target *models.User)`: Melarang self-delete (`actor.ID == target.ID`, termasuk bagi `super-admin`), memerlukan `rbac.PermUsersDelete`, dan melarang aktor non-`super-admin` menghapus akun `super-admin`.
- `policies.AssignRoles(roleNames ...string)`: Melarang aktor non-`super-admin` menetapkan role `super-admin` saat membuat atau mengubah pengguna (dipakai kembali oleh `actions/users.go` pada Fase 4).
- `policies.UpdateRole(role *permission.Role)`: Memerlukan `rbac.PermRolesUpdate` dan menolak modifikasi terhadap role sistem `super-admin`.
- `policies.DeleteRole(role *permission.Role)`: Memerlukan `rbac.PermRolesDelete`, menolak penghapusan role sistem `super-admin`, dan menolak penghapusan role yang masih memiliki baris aktif di `model_has_roles`.

Contoh Policy Record-Level (`policies/user.go`, `package policies`):

> **Alasan Penempatan Asiklik (Tanpa Import Cycle)**: Karena `app/rbac` mengimpor `app/models` untuk menerima `*models.User`, menaruh policy yang memanggil `app/rbac` di dalam `app/models` akan memicu *compile-time import cycle* di Go. Oleh karena itu, graf dependensi paket dijaga searah: `app/models` -> `app/rbac` -> `app/policies` -> `app/handlers/*`.

```go
package policies

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"

	"app/models"
	"app/rbac"
)

func DeleteUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, actor *models.User) error {
		if actor.ID == target.ID {
			return auth.Deny("Anda tidak dapat menghapus akun Anda sendiri yang sedang aktif.")
		}

		allowed, err := permission.Can(ctx, actor, rbac.PermUsersDelete)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Deny("Anda tidak memiliki izin untuk menghapus pengguna.")
		}

		// Cegah non-super-admin memodifikasi/menghapus akun super-admin
		targetIsSuper, err := permission.HasRole(ctx, target, rbac.RoleSuperAdmin)
		if err != nil {
			return err
		}
		if targetIsSuper {
			actorIsSuper, err := permission.HasRole(ctx, actor, rbac.RoleSuperAdmin)
			if err != nil {
				return err
			}
			if !actorIsSuper {
				return auth.Deny("Hanya Super Admin yang dapat mengelola akun Super Admin lain.")
			}
		}

		return nil
	}
}
```

Pemanggilan di handler `users.Destroy` (mengimpor `"app/policies"` dan `"app/support/flash"`):

```go
func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}

	flash.Success(r, "Data pengguna berhasil dihapus.")

	return web.RedirectRoute("users.index")
}
```

### 2.4 Penanganan Respon `403 Forbidden` (dan `403` CSRF Expired) via Inertia

1. **`403 Forbidden` Akibat Otorisasi RBAC / Policy**:
   - Karena `inertia.Middleware` di `bootstrap/app.go` menyetel `ErrorPage: "Error"`, setiap penolakan `403` dari `rbac.Gate()`, `auth.Authorize`, maupun `web.Abort(http.StatusForbidden)` pada rute `web` secara otomatis dirender sebagai halaman Inertia **`resources/js/pages/Error.tsx`** dengan HTTP status `403`.
   - Komponen `Error.tsx` menerima seluruh shared props (`name`, `auth`) ditambah prop:
     ```json
     {
       "error": {
         "status": 403,
         "message": "Anda tidak dapat menghapus akun Anda sendiri yang sedang aktif."
       }
     }
     ```
   - Khusus status `403`, Laravel for Go meneruskan pesan spesifik dari `auth.Deny("...")` (sedangkan untuk `404` atau `500` saat `APP_DEBUG=false`, pesan disanitasi menjadi teks standar `"Not Found"` / `"Server Error"` agar detail internal tidak bocor).
   - Untuk klien API (`routes/api.go` atau header `Accept: application/json`), respons otomatis berupa JSON `{"message": "..."}` dengan status `403`.
2. **`403` Akibat Sesi / CSRF Token Kedaluwarsa (`middleware.ErrCSRFTokenMismatch`)**:
   - Karena `ValidateCSRFToken` dieksekusi sebelum `inertia.Middleware`, kegagalan CSRF ditangani secara khusus oleh `renderError` pada `Options.Errors` di `bootstrap/app.go`:
     ```go
     func renderError(r *web.Request, err error) *web.Response {
     	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
     		flash.Warning(r, "Sesi halaman telah kedaluwarsa. Silakan ulangi pengiriman formulir.")

     		return web.Back().WithStatus(http.StatusSeeOther)
     	}

     	return nil
     }
     ```
   - Dengan kode ini, kegagalan CSRF pada form Inertia tidak menampilkan modal HTML mentah, melainkan mengalihkan pengguna kembali (`303 See Other`) dan langsung memunculkan toast peringatan SweetAlert2 melalui kanal `flash.warning` yang seragam!

---

## 3. Kontrak Bridge Inertia (`go.laravel.com/inertia`) untuk Sesi 3

Bagian ini merupakan **kontrak antarmuka resmi antara Backend (Sesi 2) dan Frontend React + TypeScript + SweetAlert2 (Sesi 3)**. Nama properti, tipe nilai kosong, dan struktur JSON di bawah ini bersifat mengikat.

### 3.1 Kontrak Shared Props Global (`usePage().props`)

Fungsi `share(r *web.Request) (inertia.Props, error)` di `bootstrap/app.go` menyuplai state global pada setiap halaman Inertia:

```go
// DTO Publik untuk auth.user (Whitelist Eksplisit)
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

func share(r *web.Request) (inertia.Props, error) {
	authPayload := AuthSharedDTO{
		User:        nil,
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
```

**Jaminan Kontrak untuk Frontend (Sesi 3)**:
1. `props.auth` **selalu ada** (tidak pernah `undefined`), baik di halaman publik/guest maupun halaman dashboard.
2. Saat belum login (guest): `props.auth.user` bernilai `null`, `props.auth.roles` bernilai `[]` (array kosong, **bukan `null`**), dan `props.auth.permissions` bernilai `[]` (array kosong, **bukan `null`**).
3. Saat user memiliki role `"super-admin"`: `props.auth.roles` memuat `"super-admin"`. Helper otorisasi UI di Sesi 3 (`can(permission)`) wajib mengecek:
   `auth.roles.includes('super-admin') || auth.permissions.includes(permission)`
   agar selaras 100% dengan perilaku `Config.Before` di backend tanpa perlu mengirim ratusan string permission palsu bila belum tertaut ke tabel pivot.

### 3.2 Kontrak Flash Data Terpadu untuk SweetAlert2 (`usePage().flash`)

Berdasarkan kode sumber `go.laravel.com@v0.5.0/inertia/page.go` dan `@inertiajs/core@^3.8.0` (`types.d.ts`), Inertia v3 memiliki properti **`page.flash` tingkat atas** (diakses di React melalui `usePage().flash` atau event global `router.on('flash', ...)`), terpisah dari `page.props`.

**Mengapa wajib menggunakan `inertia.Flash` (`usePage().flash`) dan BUKAN `props.flash` di `share()`?**
- Data yang dikirim melalui `inertia.Flash(r, key, val)` ditarik satu kali dari session (`s.Forget(flashKey)`) dan **tidak disimpan permanen sebagai shared prop di cache history Inertia**, sehingga ketika pengguna menekan tombol *Back* atau *Forward* di browser, toast SweetAlert2 **tidak muncul berulang kali secara salah**.
- Selain itu, `inertia.Flash` hanya mengakses `r.Session()` sehingga aman dipanggil baik dari dalam handler biasa maupun dari dalam `renderError` (seperti saat menangani expired CSRF `303`).

#### A. Helper Backend Standar (`app/support/flash/flash.go`)
Seluruh handler wajib memanggil helper terpusat berikut sebelum `web.Redirect(...)` / `web.RedirectRoute(...)` / `web.Back()` / `inertia.Render(...)`:

```go
package flash

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Success(r *web.Request, message string) {
	inertia.Flash(r, "success", message)
}

func Error(r *web.Request, message string) {
	inertia.Flash(r, "error", message)
}

func Warning(r *web.Request, message string) {
	inertia.Flash(r, "warning", message)
}

func Info(r *web.Request, message string) {
	inertia.Flash(r, "info", message)
}
```

#### B. Kontrak JSON Payload & Module Augmentation TypeScript (Siap Pakai di Sesi 3)
Payload JSON Inertia v3 yang diterima browser memiliki struktur tingkat atas berikut:

```json
{
  "component": "Users/Index",
  "props": {
    "name": "Laravel",
    "status": null,
    "auth": {
      "user": {
        "id": 1,
        "name": "Super Admin",
        "email": "admin@example.com",
        "email_verified_at": "2026-12-24T00:00:00Z"
      },
      "roles": ["super-admin"],
      "permissions": ["dashboard.view", "users.view"]
    },
    "errors": {}
  },
  "url": "/users",
  "version": "a1b2c3d4",
  "encryptHistory": true,
  "flash": {
    "success": "Data pengguna berhasil disimpan."
  }
}
```

> Catatan Wire Format: Hanya key flash yang dipanggil pada siklus request tersebut (misalnya `"success"`) yang dikirim di dalam objek `"flash"`, sedangkan key lain (`error`, `warning`, `info`) tidak dikirim sehingga terbaca sebagai `undefined` di TypeScript.

Deklarasi tipe TypeScript (`resources/js/types/inertia.d.ts`) yang langsung mengunci kontrak ini pada `@inertiajs/core@^3.8.0` di Sesi 3:

```ts
import '@inertiajs/core';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
}

export interface FlashMessages {
    success?: string;
    error?: string;
    warning?: string;
    info?: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: FlashMessages;
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: {
                user: AuthUser | null;
                roles: string[];
                permissions: string[];
            };
        };
    }
}
```

Dengan kontrak di atas, listener global SweetAlert2 di Sesi 3 cukup membaca `usePage().flash` (atau `router.on('flash', (event) => ...)`), melakukan pengecekan `typeof flash.success === 'string'`, lalu memicu toast/alert SweetAlert2 sesuai level (`success`, `error`, `warning`, `info`).

### 3.3 Aturan Serialisasi Data & Whitelist Anti-Leak

1. **Pertahanan Berlapis Terhadap Kebocoran Field Rahasia**:
   - **Lapis 1 (Model Tagging)**: Setiap field rahasia pada struct `models/*` (`Password`, `RememberToken`, `TwoFactorSecret`, API key internal, kolom `crypt.Encrypted[T]`) **wajib memiliki tag `json:"-"`**.
   - **Lapis 2 (DTO / Typed Page Whitelisting)**: Untuk shared props (`AuthUserDTO`) dan halaman sensitif, petakan model ke struct DTO / struct pengimplementasi `inertia.Page` (`inertia.RenderPage(...)`) yang hanya mendeklarasikan field yang benar-benar dibutuhkan UI. Jangan mengirim objek `models.User` utuh dengan seluruh relasi mentahnya bila halaman hanya butuh `id`, `name`, dan `email`.
   - **Lapis 3 (Relasi `omitzero` & Nil Slice)**: Seluruh field relasi pada model wajib bertag `json:"...,omitzero"` agar relasi yang tidak di-eager-load tidak bocor atau menimpa struktur JSON. Slice koleksi kosong wajib diinisialisasi (`[]T{}`, perilaku default `model.Query[T]().Get(r)`) sehingga terserialisasi sebagai `[]`, bukan `null`.
2. **Pembersihan Riwayat Browser Saat Logout**:
   - Karena `EncryptHistory: true` diaktifkan pada `inertia.Middleware`, handler `sessionauth.Destroy` **wajib memanggil `inertia.ClearHistory(r)`** sebelum memanggil `web.RedirectRoute("login")` sehingga tombol *Back* browser tidak dapat mendekripsi halaman privat dari sesi sebelumnya.
   - **Catatan Teknis `go.laravel.com@v0.5.0` untuk Redirect ke Root `"/"`**: `urls.Route(r, "home")` menghapus *trailing slash* menjadi URL tanpa path (`http://example.com`). Pada pengujian `webtest`, client pengikut redirect (`httptest.NewRequest`) mengirim `URL.Path == ""` sehingga `http.ServeMux` tidak mencocokkan route `"/"` dan jatuh ke `route.Fallback` (`404`). Jika suatu handler sengaja harus mengarahkan pengguna ke root `"/"`, gunakan `web.Redirect("/")` (bukan `web.RedirectRoute("home")`).

### 3.4 Standar Validasi Form & Error Bag Inertia

1. **Form Tunggal pada Satu Halaman**:
   - Definisikan struct input dengan tag `json` yang persis sama dengan atribut `name` input di `<Form>` / key `useForm` React.
   - Definisikan pointer receiver `func (f *StoreUser) Rules() validation.Rules` menggunakan `validation.For(f, rule.Field(&f.Email, ...))` agar kesalahan nama field tertangkap saat kompilasi Go.
   - Panggil `form, err := r.Validate[StoreUser]()`; jika `err != nil`, langsung `return web.Fail(err)`.
   - `go.laravel.com` otomatis me-redirect kembali ke halaman form dan mengisi `props.errors` dengan pesan pertama per field (`Record<string, string>`, contoh: `{"email": "Email sudah terdaftar."}`).
   - Untuk validasi aturan bisnis pasca-`r.Validate` (misal pengecekan saldo atau kuota), kembalikan `web.Invalid("field_name", "Pesan kesalahan spesifik")`.
2. **Halaman dengan Beberapa Form Sekaligus (Named Error Bags)**:
   - Contoh kasus: Halaman Pengaturan Akun yang memiliki Form Ubah Profil, Form Ubah Password, dan Modal Hapus Akun secara bersamaan, di mana ketiganya sama-sama memiliki field `password` atau `email`.
   - **Sisi Frontend**: Berikan prop `errorBag="updatePassword"` pada `<Form action="/user/password" method="put" errorBag="updatePassword">` (atau opsi `{ errorBag: 'updatePassword' }` pada `useForm` / `router.put`). Klien Inertia mengirimkan header `X-Inertia-Error-Bag: updatePassword`.
   - **Sisi Backend**:
     - `inertia.Middleware` secara otomatis membaca header `X-Inertia-Error-Bag` dan membungkus error validasi ke dalam `props.errors.updatePassword`.
     - Agar tetap konsisten meskipun dipanggil tanpa header, handler untuk halaman multi-form juga dapat menamai bag secara eksplisit dengan **`r.ValidateIn[UpdatePassword]("updatePassword")`** (atau `r.ValidateIntoBag("updatePassword", &form)`), serta menggunakan `&web.InputError{Bag: "updatePassword", Fields: ...}` untuk error bisnis kustom.
   - **Form Berulang per Baris Tabel**: Sertakan hidden input `_form` bernilai unik (misal `role-row-7`); `r.Validate` otomatis menjadikannya nama error bag tanpa mengotori *old input*.

---

## 4. Error Handling Idiomatik Go, Logging Terstruktur & Strategi Testing

### 4.1 Standar Error Handling Idiomatik Go

1. **Batas Konversi HTTP Hanya di Handler/Middleware**:
   - Kode di dalam `actions/`, `models/`, `services/`, dan `jobs/` adalah kode Go murni yang mengembalikan `error` (dilarang mengembalikan `*web.Response` dari layer domain).
   - Setiap pembungkusan error di layer bawah wajib memakai `fmt.Errorf("operasi domain spesifik (id=%d): %w", id, err)` agar tipe error asli (`*db.NotFoundError`, sentinel error, atau error ber-method `StatusCode() int`) tetap utuh saat diperiksa dengan `errors.Is` / `errors.AsType` dan status HTTP-nya tidak hilang.
2. **Domain Error Kustom Berstatus HTTP**:
   - Untuk kondisi domain yang berulang, definisikan tipe error atau unexported sentinel struct dengan method `StatusCode() int` (atau `Respond(r *web.Request) *web.Response` jika butuh perilaku redirect/halaman khusus).
   - Di handler, cukup kembalikan `return web.Fail(err)`. Laravel for Go otomatis:
     - Mengubah `*db.NotFoundError` atau `auth.DenyAsNotFound()` menjadi `404` tanpa perlu `if errors.Is(...)` berulang di tiap handler.
     - Mencatat stack dan seluruh rantai konteks `%w` ke log server untuk error `5xx`, sambil menyembunyikan pesan internal menjadi `"Server Error"` kepada pengguna saat `APP_DEBUG=false`.
3. **Kapan Menampilkan Error Bag vs Flash Error SweetAlert2**:
   - Kesalahan yang terkait field input pengguna -> **kembalikan `web.Fail(err)` dari `r.Validate` atau `web.Invalid(field, msg)`** agar muncul inline tepat di bawah field form terkait.
   - Kegagalan aksi operasional tingkat halaman yang tidak terikat satu field (misal: gagal menghapus role karena role tersebut masih dipakai oleh 12 user aktif) -> **`flash.Error(r, "Role tidak dapat dihapus karena masih digunakan oleh pengguna aktif.")` diikuti `return web.Back()`**, sehingga langsung ditampilkan oleh SweetAlert2 di frontend.

### 4.2 Standar Logging Terstruktur (`log/slog`)

1. **Wajib Menggunakan Fungsi `*Context` dari `log/slog`**:
   - Selalu gunakan `slog.InfoContext(r, ...)`, `slog.WarnContext(r, ...)`, `slog.ErrorContext(ctx, ...)`, dan `slog.DebugContext(ctx, ...)`.
   - **Dilarang** memanggil `slog.Info(...)` tanpa context atau `fmt.Println` / `log.Printf`, karena pemanggilan tanpa `ctx` akan kehilangan atribut otomatis `request_id` (yang dikirim ke klien via header `X-Request-Id`), konteks job, command, serta korelasi OpenTelemetry `trace_id` / `span_id`.
2. **Pesan Statis + Key-Value Terstruktur**:
   - Pesan utama harus berupa string statis yang mudah diindeks dan dihitung oleh agregator log, sedangkan data dinamis dikirim sebagai pasangan key-value atau `slog.Group`:
     ```go
     slog.InfoContext(r, "User role updated.",
         slog.Group("actor", "id", actor.ID),
         slog.Group("target_user", "id", target.ID),
         "roles", form.Roles,
     )
     ```
   - **Dilarang keras** mencatat password, token reset, cookie sesi, `Authorization` header, atau nomor identitas sensitif mentah ke dalam log.
3. **Konfigurasi Lingkungan**:
   - Pengembangan lokal (`.env`): `LOG_CHANNEL=stderr`, `LOG_FORMAT=text`, `LOG_LEVEL=info` (gunakan `LOG_LEVEL=debug` sementara saat perlu menginspeksi query SQL untuk berburu N+1).
   - Produksi: `LOG_CHANNEL=stderr,daily`, `LOG_FORMAT=json`, `LOG_LEVEL=info`, `LOG_DAILY_LEVEL=warning`, `LOG_DAILY_DAYS=14`, `APP_DEBUG=false`.

### 4.3 Strategi Testing & Race Detection (`go test -race ./...`)

1. **Isolasi Aplikasi & Database di `tests/tests.go`**:
   - Setiap pengujian dibuat dengan `client := tests.New(t)` (`package feature_test` di `tests/feature/*_test.go`), yang membangun instance aplikasi terisolasi tanpa global state, menyetel driver memori cepat (`CACHE_STORE=memory`, `SESSION_DRIVER=memory`, `QUEUE_CONNECTION=sync`, `BCRYPT_ROUNDS=4`), dan menjalankan transaksi terisolasi melalui `laraveltest.RefreshDatabase`.
   - Tambahkan `laraveltest.SeedOnce("rbac")` di `tests/tests.go` pada fase implementasi agar tabel roles dan permissions inti tersedia otomatis di seluruh test tanpa overhead seeding berulang.
2. **Matriks Wajib Cakupan Endpoint (5-Boundary Rule)**:
   Setiap fitur atau resource handler yang ditambahkan pada Starter Kit wajib memiliki pengujian HTTP nyata untuk kelima batas berikut:
   1. **Unauthenticated (`Guest`)**: Akses ke rute `web` terproteksi me-redirect ke `/login`; akses ke rute `api` mengembalikan `401`.
   2. **Unauthorized (`Forbidden 403` / `NotFound 404`)**: User login tanpa permission Spatie yang disyaratkan ditolak dengan `AssertForbidden()` (`403`) atau `AssertNotFound()` (`404` untuk isolasi kepemilikan/tenant), serta memastikan database tidak berubah.
   3. **Invalid Input**: Mengirimkan payload cacat memicu redirect kembali dengan session error pada field yang tepat (`AssertInvalid(...)` / `422` pada JSON).
   4. **Happy Path & Shared/Flash Contract**: User dengan permission yang tepat berhasil mengeksekusi aksi, state database terverifikasi (`client.AssertDatabaseHas(...)`, tanpa hardcode ID `1`), halaman Inertia merender komponen dan props yang benar (`AssertInertia("Users/Index")`), serta side-effect terverifikasi melalui fake (`queuetest.New`, `mailtest.New`, `eventtest.New`).
   5. **Privilege Escalation Guard**: Pengujian khusus RBAC yang memastikan user ber-role `admin` biasa tidak dapat mengangkat dirinya menjadi `super-admin` atau menghapus akun `super-admin`.
3. **Kewajiban Deteksi Race Condition (`go test -race ./...`)**:
   - Karena `services.Services` (`services.From(ctx)`), konfigurasi middleware gate, dan koneksi pool dipakai bersama secara konkuren oleh ribuan goroutine HTTP dan worker queue, seluruh verifikasi backend sebelum dinyatakan selesai **wajib lolos kedua gerbang berikut**:
     ```sh
     go vet ./...
     go test -race ./...
     ```
   - Setiap penambahan field pada `services.Services` atau cache in-memory kustom wajib terbukti bebas *data race* di bawah flag `-race`.

### 4.4 Catatan Implementasi Terverifikasi (Fase 4, `go.laravel.com@v0.5.0`)

1. **`model.Builder` API**: Gunakan `.First(ctx)` (mengembalikan `*db.NotFoundError` yang otomatis dipetakan ke HTTP `404`), bukan `FirstOrFail`. Untuk pencarian `OR` lintas kolom dengan escaping `%`/`_`, bungkus `WhereContains` di dalam `OrWhereGroup` (tidak ada method `OrWhereContains` pada `*model.Builder`).
2. **Input Form List & Pengujian HTTP**: `client.Post` dan `client.Put` menerima `url.Values`. Field slice (`roles`, `permissions`) wajib dikirim memakai bracket (`roles[]`, `permissions[]`) pada form-encoded request; JSON Inertia (`useForm`) mengirim array langsung.
3. **Pencegahan Orphan Pivot & Guard Domain Role**:
   - `actions.DeleteUser` memanggil `grants.SyncRoles(ctx)` dan `grants.SyncPermissions(ctx)` sebelum `model.Delete(ctx, user)` karena tabel pivot Spatie bersifat polimorfik (tanpa FK ke `users`).
   - Pada `handlers/roles/roles.go` (`Edit`, `Update`, `Destroy`), aktor tanpa permission Spatie tetap menerima HTTP `403`, sedangkan aktor berizin yang mencoba mengubah/menghapus `super-admin` atau menghapus role yang masih memiliki pengguna aktif menerima redirect ke `/roles` disertai `flash.Error` (HTTP `403` tetap dikembalikan untuk request `ExpectsJSON()` dan pemanggilan policy langsung).
4. **Helper Bersama**: `actions.uniqueNameRefs` dipakai ulang oleh `actions/roles.go` dan `actions/users.go`; `authorizeRoleUpdate` dipakai ulang oleh `roles.Edit` dan `roles.Update`.

### 4.5 Kontrak Ekstensi Autentikasi, Lockout & Profil (Fase 6)

1. **Login Lockout Persisten (`actions/login_lockout.go`, `handlers/sessionauth/sessionauth.go`)**:
   - Kunci unik: `SHA-256(lowercase(ascii(trim(email))) + "|" + r.IPNetwork())` disimpan di tabel `login_attempts` (persisten lintas restart, tidak membedakan email terdaftar vs tidak terdaftar).
   - Kegagalan ke-1 hingga ke-5 mengembalikan `web.Invalid("email", "Email atau kata sandi tidak sesuai.")` tanpa memblokir; percobaan ke-6 yang berhasil tetap diterima dan langsung menghapus baris counter (`ClearLoginAttempts`).
   - Pada kegagalan ke-6, `locked_until` diset `date.Now(r) + 60 menit`. Selama `locked_until > now`, permintaan ditolak oleh `CheckLoginLockout` **sebelum** `auth.Attempt` (cegah brute-force & timing attack) dengan pesan sisa menit (`1..60 menit`) melalui `web.Invalid("email", msg)` dan `flash.Error(r, msg)` (untuk non-JSON/Inertia).
   - Setelah 60 menit berakhir atau saat login berhasil, baris `login_attempts` dihapus sehingga counter kembali `0`.
2. **Registrasi Publik Guest (`handlers/registrations/registrations.go`, `actions.RegisterUser`)**:
   - Rute: `GET /register` (`Auth/Register`, route `register`), `POST /register` (`register.store`, throttle `10/menit` bucket `"registrations"`).
   - Input hanya mengizinkan `name`, `email` (`transform:"lowercase"`, unik), `password` (`min:8`, `hash.Password`, `confirmed`). Field `role`/`roles`/`permissions` tidak pernah diterima dari request body.
   - `actions.RegisterUser` membungkus pembuatan user + penetapan role default `rbac.RoleUser` (`user`) dalam `db.TransactionValue` (rollback atomik bila gagal). Setelah sukses, dispatch `auth.Registered[models.User]`, auto-login via `auth.Login`, kirim `flash.Success(r, "Akun berhasil didaftarkan.")`, dan redirect ke `dashboard`.
3. **Update Profil & Ganti Password (`handlers/profile/`, `handlers/profilepassword/`)**:
   - Rute (dibalik `auth.Authenticate{}`, terbuka bagi semua role terautentikasi):
     - `GET /profile` (`profile.edit`): merender komponen Inertia `"Profile/Edit"` dengan prop `"user"` berupa `ProfileDTO` (`id`, `name`, `email`, `email_verified_at`) tanpa `password` atau `remember_token`.
     - `PUT|PATCH /profile` (`profile.update`): mengambil user mutlak dari `models.CurrentUser(r)` (anti-IDOR), memvalidasi pada error bag **`"updateProfile"`** (`model.Unique[models.User]("email").Ignore(user)`), mendukung update penuh (`PUT`) dan parsial (`PATCH` via `validation.Sometimes[string]`). Perubahan email ke alamat baru otomatis mereset `email_verified_at` menjadi `nil`. Sukses mengirim `flash.Success(r, "Profil berhasil diperbarui.")` dan redirect ke `profile.edit`.
     - `PUT|PATCH /profile/password` (`profile.password.update`): memvalidasi `current_password` (`auth.CurrentPassword`) dan `password` (`min:8`, `hash.Password`, `confirmed`) pada error bag **`"updatePassword"`**, lalu memanggil `auth.UpdatePassword(r, form.Password)` yang memperbarui hash, menjaga sesi perangkat saat ini, serta mencabut sesi dan remember cookie di perangkat lain. Sukses mengirim `flash.Success(r, "Kata sandi berhasil diperbarui.")` dan redirect ke `profile.edit`.
