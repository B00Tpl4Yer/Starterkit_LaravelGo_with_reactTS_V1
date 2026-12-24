# Rencana Implementasi & Pelacak Progres (`StarterKitGo_V1`)

> **Untuk Agen & Developer Eksekutor:** Wajib mengikuti disiplin Superpowers (`writing-plans`, `test-driven-development`, `verification-before-completion`). Setiap tugas menggunakan checkbox (`- [ ]`), status pelacakan eksplisit (`[ ] Todo`, `[~] In Progress`, `[x] Done`), dan *Definition of Done* (DoD) yang terukur.

**Goal:** Membangun Starter Kit full-stack standar produksi berbasis Laravel for Go (`go.laravel.com v0.5.0`), RBAC (`github.com/spatie/laravel-permission-go@v0.1.6`), Inertia v3 (`@inertiajs/react ^3.8.0`), React 19 + TypeScript 5.9 + Tailwind CSS v4, dan SweetAlert2 dengan modul Autentikasi, RBAC, User Management, Role Management, serta Permission Listing yang konsisten dan siap dikloning untuk proyek baru.

**Architecture:** Aplikasi monorepo full-stack tunggal dengan alur datar idiomatik Laravel Go (`handlers/` -> `actions/` / `services/` -> `models/`, tanpa repository spekulatif). Otorisasi berjalan dua lapis: middleware RBAC Spatie pada rute (`app/rbac`) dan policy record-level pada `app/policies` (graf dependensi asiklik: `app/models` -> `app/rbac` -> `app/policies` -> `app/handlers/*`). Komunikasi UI melalui Inertia v3 dengan shared props ter-whitelist (`auth.user`, `auth.roles`, `auth.permissions`) dan `usePage().flash` (`success`/`error`/`warning`/`info`) yang dikonsumsi terpusat oleh wrapper SweetAlert2 (`resources/js/lib/swal.ts`).

**Tech Stack:**
- Backend: Go `1.27` (`module app`), `go.laravel.com v0.5.0`, `go.laravel.com/db/mysql` (`github.com/go-sql-driver/mysql v1.10.1`), `github.com/spatie/laravel-permission-go v0.1.6` (terpasang sejak T0.1).
- Frontend: `react ^19.3.0`, `react-dom ^19.3.0`, `@inertiajs/react ^3.8.0`, `@inertiajs/vite ^3.8.0`, `typescript ^5.9.3`, `tailwindcss ^4.3.3`, `@tailwindcss/vite ^4.3.3`, `vite-plus 1.8.0`, `laravel-vite-plugin ^3.2.0`, `sweetalert2 ^11.26.28` (terpasang sejak T0.1).
- Database: MariaDB (10.11+ / 11.x) atau MySQL (8.0+ / 8.4+), engine `InnoDB`, charset `utf8mb4`, collation `utf8mb4_unicode_ci`.

**Spec & Dokumen Acuan (Wajib Dibaca Sebelum Coding):**
- `docs/context/arsitektur.md`
- `docs/context/rules.md`
- `docs/context/database.md`
- `docs/context/backend.md`
- `docs/context/frontend.md`
- `docs/context/design.md`

---

## Aturan Eksekusi Keras Superpowers (Wajib Dipatuhi)

1. **Gate Transisi Fitur (Strict Sequential Gate)**: Agen **dilarang keras berpindah ke tugas atau fase berikutnya** sebelum seluruh checkbox implementasi, pengujian, dan perintah **Definition of Done (DoD)** pada tugas saat ini lulus verifikasi aktual dengan exit code `0` (bukan asumsi atau hasil run lama).
2. **Satu Sumber Status**: Ubah status tugas secara langsung di file ini:
   - `[ ] Todo` : belum mulai dikerjakan.
   - `[~] In Progress` : sedang dikerjakan pada sesi aktif (maksimal 1 tugas utama per eksekusi).
   - `[x] Done` : seluruh checkbox dan DoD telah dijalankan segar dan terbukti lulus.
3. **TDD untuk Perilaku Backend & RBAC**: Tulis feature test yang gagal lebih dulu untuk batas `401`/redirect guest, `403`/`404` unauthorized, input tidak valid, happy path, dan anti-eskalasi hak akses sebelum menulis handler/policy.
4. **Anti-Slop & Anti-Overengineering Gate**: Tugas yang menyentuh UI wajib lolos cek `/antislop-ui`, `/antislop-human` (kontras WCAG AA & fokus keyboard), `/antislop-layoutmobile` (`375px` bebas overflow & tap target >= `44px`), dan `/antislop-copywriting` (Bahasa Indonesia operasional tanpa em dash). Setiap diff wajib lolos `/ponytail-review` (tanpa abstraksi spekulatif atau dead code).
5. **Konfirmasi Bukti Nyata**: Sebelum menandai `[x] Done`, cantumkan ringkasan singkat hasil perintah verifikasi segar (jumlah test lulus, exit code `0`, tidak ada warning) pada log sesi kerja atau commit.

---

## Global Constraints

- Dilarang membuat package `app/middleware/`, `app/helpers/`, `app/utils/`, `app/common/`, atau layer interface `repository/` spekulatif.
- Dilarang menggunakan `any`, `as any`, `@ts-ignore`, atau `@ts-expect-error` liar di TypeScript (`strict: true`, `denyWarnings: true`, `typeAware: true`, `typeCheck: true`).
- Dilarang menggunakan `window.alert()`, `window.confirm()`, atau `window.prompt()`; wajib lewat `resources/js/lib/swal.ts`.
- Dilarang melakukan bypass pengecekan permission Spatie di route middleware maupun policy record-level; `<Can>` / `usePermission()` hanya kontrol tampilan UI.
- Dilarang melakukan hardcode kredensial produksi di kode sumber, migrasi, seeder, test fixture produksi, atau dokumentasi.
- Dilarang menggunakan `time.Now()` pada kode bisnis/handler/model Go (wajib `date.Now(ctx)`), atau `os.Getenv` di luar `bootstrap/` dan `services.New`.
- Dilarang memvalidasi langsung ke struct model (`r.Validate[models.User]()`); wajib struct input khusus dengan `validation.For`.
- Dilarang mengubah migrasi yang sudah dijalankan di environment bersama/produksi (forward-only, 1 tabel aplikasi per file migrasi).
- Dilarang membuat `tailwind.config.js`; seluruh token desain tinggal di `resources/css/app.css` (`@theme` dan `.dark`).

---

## Review Focus (5 Risiko Kegagalan Kritis yang Wajib Diuji)

1. **Privilege Escalation RBAC**: User ber-role `admin` yang memiliki `users.update`/`users.delete` mencoba mengubah/menghapus akun `super-admin`, mengangkat dirinya sendiri menjadi `super-admin`, atau menghapus akunnya sendiri yang sedang aktif (wajib ditolak `403` dan database tidak berubah).
2. **Expired CSRF `403` pada Request `X-Inertia`**: Form dikirim dengan token CSRF kedaluwarsa saat sesi habis (wajib ditangani `renderError` menjadi `303 See Other` + `flash.Warning`, bukan modal HTML error mentah).
3. **Replay History & Toast Duplikat Pasca-Logout / Back Button**: User menekan tombol *Back* setelah logout atau pasca-redirect sukses (wajib dicegah dengan `EncryptHistory: true`, `inertia.ClearHistory(r)` pada logout, dan `inertia.Flash` sekali pakai).
4. **N+1 Query & Signature Pagination Salah**: Daftar `Users/Index` dan `Roles/Index` wajib memakai `.With("roles")`, satu query agregat `GROUP BY role_id` pada `model_has_roles`, serta `Paginate(r, r.Page(15))` tanpa query di dalam loop.
5. **Regresi Responsif, Tap Target & Kontras Light/Dark**: Tampilan pada lebar `375px` mengalami horizontal overflow, tombol ikon berukuran `< 44px`, atau kontras warna input/badge/SweetAlert2 jatuh di bawah WCAG AA saat berpindah antara Light Mode dan Dark Mode.

---

## Ringkasan Progres Keseluruhan

| Fase | ID | Fitur / Tugas | Prioritas | Dependensi | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Fase 0 | `T0.1` | Instal dependensi target (`spatie/laravel-permission-go@v0.1.6`, `sweetalert2`) & selaraskan `.env.example` | `P0` | - | `[x] Done` |
| Fase 0 | `T0.2` | Bersihkan dead code baseline (`artwork.tsx`, helper mati & formatting `Welcome.tsx`) | `P0` | `T0.1` | `[x] Done` |
| Fase 1 | `T1.1` | Buat `rbac/rbac.go`, wiring `permission.New` di `bootstrap/app.go`, perbarui `models/user.go` | `P0` | `T0.1` | `[x] Done` |
| Fase 1 | `T1.2` | Eksekusi & verifikasi migrasi database inti + 5 tabel Spatie | `P0` | `T1.1` | `[x] Done` |
| Fase 1 | `T1.3` | Implementasi seeder idempotent (`rbac`, `super-admin`, `database`) & `SeedOnce("rbac")` di `tests/tests.go` | `P0` | `T1.2` | `[x] Done` |
| Fase 2 | `T2.1` | Buat `support/flash/flash.go`, DTO `share()`, `EncryptHistory`, dan `renderError` CSRF `303` | `P0` | `T1.3` | `[x] Done` |
| Fase 2 | `T2.2` | Implementasi `handlers/sessionauth/`, `handlers/passwords/`, `handlers/dashboard/`, dan `routes/web.go` | `P0` | `T2.1` | `[x] Done` |
| Fase 2 | `T2.3` | Buat `policies/user.go` & `policies/role.go` + feature tests 5-boundary (`auth_test.go`, `rbac_test.go`) | `P0` | `T2.2` | `[x] Done` |
| Fase 3 | `T3.1` | Terapkan design tokens Light/Dark + `.swal-kit-*` di `resources/css/app.css` & kontrak tipe TS | `P0` | `T0.2`, `T2.1` | `[x] Done` |
| Fase 3 | `T3.2` | Buat `lib/swal.ts`, `lib/format.ts`, hooks `usePermission`/`useTheme`, `<Can>`, dan komponen feedback | `P0` | `T3.1` | `[x] Done` |
| Fase 3 | `T3.3` | Buat komponen UI primitif, `AuthLayout`, `AppLayout`, `Error.tsx`, halaman Auth & `Dashboard.tsx` | `P0` | `T3.2`, `T2.2` | `[x] Done` |
| Fase 4 | `T4.1` | Modul CRUD **User Management** (backend + Inertia React + SweetAlert2 + feature test) | `P1` | `T2.3`, `T3.3` | `[x] Done` |
| Fase 4 | `T4.2` | Modul CRUD **Role Management** + permission matrix `useForm` (backend + UI + feature test) | `P1` | `T2.3`, `T3.3` | `[x] Done` |
| Fase 4 | `T4.3` | Modul **Permission Listing** read-only (backend + UI + feature test) | `P1` | `T4.2` | `[x] Done` |
| Fase 5 | `T5.1` | Pembersihan scaffold contoh backend & audit `/ponytail-audit` + `/antislop-code` | `P2` | `T4.1`, `T4.2`, `T4.3` | `[x] Done` |
| Fase 5 | `T5.2` | Hardening keamanan, verifikasi penuh SSR + race test, dan pembaruan `README.md` | `P2` | `T5.1` | `[x] Done` |
| Fase 6 | `T6.1` | Migrasi persisten `login_attempts` & verifikasi seeder idempotent role `user` | `P0` | `T5.2` | `[x] Done` |
| Fase 6 | `T6.2` | Implementasi **Login Lockout** persisten (gagal 6x = blokir 60 menit) + feature tests | `P0` | `T6.1` | `[x] Done` |
| Fase 6 | `T6.3` | Implementasi **Register** publik guest (transaksi atomik + default role `user`) + feature tests | `P0` | `T6.1` | `[x] Done` |
| Fase 6 | `T6.4` | Implementasi **Profile & Password** akun sendiri (anti-IDOR, error bags, session invalidation) + feature tests | `P0` | `T5.2` | `[x] Done` |
| Fase 6 | `T6.5` | Frontend **Login Lockout UX**, **Register**, **Profile & Ganti Password** (`PasswordInput`, dual `useForm` error bags, link `Profil Saya`) | `P0` | `T6.2`, `T6.3`, `T6.4` | `[x] Done` |

---

## Fase 0: Setup Dependensi, Konfigurasi & Baseline Hygiene (`P0`)

### `T0.1`: Instal Dependensi Target & Penyelarasan `.env.example`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** Tidak ada (tugas pertama)
- **Files:**
  - Modify: `go.mod`, `go.sum`
  - Modify: `package.json`, `package-lock.json`
  - Modify: `.env.example`
- **Interfaces:**
  - Consumes: Versi stack terkunci di `docs/context/arsitektur.md` dan `docs/context/database.md`.
  - Produces: Modul Go `github.com/spatie/laravel-permission-go@v0.1.6`, paket npm `sweetalert2`, dan variabel `DATABASE_URL=mariadb://root@127.0.0.1:3306/starterkit_go` + placeholder `SEED_SUPERADMIN_NAME`, `SEED_SUPERADMIN_EMAIL`, `SEED_SUPERADMIN_PASSWORD` pada `.env.example`.
- **Checklist:**
  - [x] Jalankan `go get github.com/spatie/laravel-permission-go@v0.1.6 && go mod tidy`.
  - [x] Jalankan `npm install sweetalert2`.
  - [x] Selaraskan `DATABASE_URL` pada `.env.example` dari `postgres://...` ke `mariadb://root@127.0.0.1:3306/starterkit_go?charset=utf8mb4&collation=utf8mb4_unicode_ci` (tanpa kredensial produksi nyata).
  - [x] Tambahkan key kosong/placeholder `SEED_SUPERADMIN_NAME`, `SEED_SUPERADMIN_EMAIL`, dan `SEED_SUPERADMIN_PASSWORD` pada `.env.example`.
  - [x] Pastikan `.env` lokal tidak masuk tracking git dan memiliki kredensial lokal yang valid.
- **Definition of Done (DoD):**
  - `grep "spatie/laravel-permission-go v0.1.6" go.mod` menampilkan baris dependency yang tepat.
  - `grep '"sweetalert2"' package.json` menampilkan versi `sweetalert2` terpasang.
  - `go vet ./...` exit code `0`.
  - `go build ./...` exit code `0`.
  - `npm run types:check` exit code `0`.

### `T0.2`: Pembersihan Dead Code & Formatting Baseline Frontend
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T0.1`
- **Files:**
  - Delete: `resources/js/welcome/artwork.tsx`
  - Modify: `resources/js/pages/Welcome.tsx`
- **Interfaces:**
  - Consumes: Temuan `ponytail-audit` Sesi 1 di `docs/context/arsitektur.md` Bagian 2.2.
  - Produces: Halaman `Welcome.tsx` bersih tanpa unused import/helper dan lolos formatting `vp check` (baseline `npm run check` saat ini gagal formatting di `Welcome.tsx`).
- **Checklist:**
  - [x] Hapus file mati `resources/js/welcome/artwork.tsx` dan folder kosong `resources/js/welcome/`.
  - [x] Hapus unused import `GoArtwork` serta dead helper (`TimelineDot`, `ArrowIcon`, `LaravelWordmark`) dari `resources/js/pages/Welcome.tsx`.
  - [x] Jalankan `npm run check:fix` hanya untuk merapikan file yang disentuh dan pastikan tidak ada warning linter.
- **Definition of Done (DoD):**
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0` (0 error, 0 warning).
  - `npm run build` exit code `0`.
  - `/ponytail-review` pada diff tidak menyisakan dead code.

---

## Fase 1: Database, Model Dasar, Migrasi RBAC & Idempotent Seeder (`P0`)

### `T1.1`: Konfigurasi Package `app/rbac`, Wiring `bootstrap/app.go` & Upgrade `models/user.go`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T0.1`
- **Files:**
  - Create: `rbac/rbac.go`
  - Modify: `bootstrap/app.go`
  - Modify: `models/user.go`
- **Interfaces:**
  - Consumes: `github.com/spatie/laravel-permission-go@v0.1.6`, `go.laravel.com/model`, `go.laravel.com/mail`.
  - Produces:
    - `rbac.GuardWeb`, `rbac.RoleSuperAdmin`, `rbac.RoleAdmin`, `rbac.RoleUser`, konstanta `rbac.Perm*` (`<resource>.<action>`).
    - `rbac.SubjectOf(user *models.User) permission.Subject` (`Type: model.MorphName[models.User]()` = `"user"`).
    - `rbac.Configure(c *permission.Config)` (hook `c.Before` bypass `super-admin`).
    - `rbac.Gate() permission.Authorization[permission.Role, permission.Permission]`.
    - `models.User` meng-embed `model.Model`, memiliki relasi `Roles` & `Permissions` bertag `json:"...,omitzero"` dan `model:"morph_to_many,..."`, tag `json:"-"` pada `Password` & `RememberToken`, serta `MailAddress() mail.Address`.
- **Checklist:**
  - [x] Verifikasi signature `permission.New`, `permission.Config`, `permission.Authorize`, dan `permission.HasRole` dari modul Go v0.1.6 terpasang (`go doc`).
  - [x] Implementasikan `rbac/rbac.go` sesuai kontrak `docs/context/backend.md` Bagian 2.1.
  - [x] Daftarkan `Packages: []laravel.Package{permission.New(rbac.Configure)}` di `bootstrap/app.go`.
  - [x] Embed `model.Model` pada `models/user.go`, tambahkan relasi `Roles` / `Permissions` dengan `omitzero`, dan method `MailAddress()`.
  - [x] Deviasi terdokumentasi: `rbac.Configure` menimpa `c.Migrate` dengan `migrateTables` karena nama index `model_has_permissions_model_type_model_id_guard_name_team_id_index` bawaan paket v0.1.6 (66 karakter) melebihi batas 64 karakter MariaDB/MySQL (lihat `database.md` Bagian 3.3).
- **Definition of Done (DoD):**
  - `gofmt -l rbac/ bootstrap/ models/` kosong (terformat bersih).
  - `go vet ./...` exit code `0`.
  - `go build ./...` exit code `0` (bukti tidak ada import cycle).
  - `go test -race ./...` exit code `0`.

### `T1.2`: Eksekusi & Verifikasi Migrasi Database Inti + Tabel Spatie
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T1.1`
- **Files:**
  - Verify (tanpa duplikasi manual): `database/migrations/migrations.go` + migrasi bawaan paket `spatie/laravel-permission-go`
- **Interfaces:**
  - Consumes: `bootstrap.Options()` dengan `mysql.Driver` dan `permission.New(rbac.Configure)`.
  - Produces: Tabel database aktif `users`, `sessions`, `cache`, `cache_locks`, `jobs`, `failed_jobs`, `job_batches`, `job_batch_jobs`, `migrations`, `roles`, `permissions`, `role_has_permissions`, `model_has_roles`, `model_has_permissions`.
- **Checklist:**
  - [x] Pastikan database MariaDB lokal menggunakan charset `utf8mb4` dan collation `utf8mb4_unicode_ci`.
  - [x] Jalankan `go run . migrate`.
  - [x] Jalankan `go run . migrate:status` dan pastikan seluruh migrasi (termasuk `create_permission_tables` dari Spatie) berstatus selesai tanpa error.
  - [x] Verifikasi tidak ada migrasi duplikat manual untuk tabel permission di `database/migrations/`.
- **Definition of Done (DoD):**
  - `go run . migrate` exit code `0`.
  - `go run . migrate:status` exit code `0` dan semua migrasi tercatat applied.
  - `go test -race ./...` exit code `0`.

### `T1.3`: Seeder Idempotent (`rbac`, `super-admin`, `database`) & Setup Test DB
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T1.2`
- **Files:**
  - Create: `database/seeders/rbac.go`
  - Create: `database/seeders/super_admin.go`
  - Modify: `database/seeders/seeders.go`
  - Modify: `services/services.go` (field `SuperAdminSeed` dari `SEED_SUPERADMIN_*`)
  - Modify: `rbac/rbac.go` (helper `Roles()`, `AllPermissions()`, `AdminPermissions()`, `UserPermissions()`)
  - Modify: `tests/tests.go`
  - Test: `tests/feature/seeders_test.go`
- **Interfaces:**
  - Consumes: `rbac.Role*`, `rbac.Perm*`, `permission.From(ctx)`, `hash.Make`, `services.From(ctx).SuperAdminSeed`, `config.From(ctx).App.Env`.
  - Produces: Seeder `rbac`, `super-admin` (dengan validasi ketat `APP_ENV=production` menolak kredensial kosong / password `< 12` karakter), dan `database` di `seeders.All`; `tests/tests.go` menyertakan `laraveltest.SeedOnce("rbac")`.
- **Checklist:**
  - [x] Implementasikan `seedRBAC` di `database/seeders/rbac.go` memakai registrar `permission.From(ctx)` (`FindOrCreateRole`, `FindOrCreatePermission`, `GivePermissionToRole`) sesuai matriks role-permission di `docs/context/database.md` Bagian 4.1.
  - [x] Implementasikan `seedSuperAdmin` di `database/seeders/super_admin.go` membaca `SEED_SUPERADMIN_*` lewat `services.From(ctx)` (fallback dev lokal hanya saat `APP_ENV=local` / `testing`; gagal keras di luar itu jika email kosong atau password kurang dari 12 karakter).
  - [x] Daftarkan urutan `rbac`, `super-admin`, `database` di `seeders.All` (`WithoutEvents: true`).
  - [x] Tambahkan `laraveltest.SeedOnce("rbac")` di `tests/tests.go` tanpa menghapus `laraveltest.RefreshDatabase`.
- **Definition of Done (DoD):**
  - Jalankan `go run . db:seed` **dua kali berturut-turut**, keduanya exit code `0` tanpa duplicate error atau duplikasi baris.
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0`.

---

## Fase 2: Autentikasi Sesi, Policies, RBAC Gate & Kontrak Inertia (`P0`)

### `T2.1`: Helper Flash, Global `share()` DTO, `EncryptHistory` & Handler CSRF `303`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T1.3`
- **Files:**
  - Create: `support/flash/flash.go`
  - Modify: `bootstrap/app.go`
  - Test: `tests/feature/inertia_share_test.go`
- **Interfaces:**
  - Consumes: `models.CurrentUser(r)`, `permission.For(r, user)` (user bertipe `*models.User`) dengan `grants.RoleNames(r)` dan `grants.PermissionNames(r)`, `go.laravel.com/inertia`, `go.laravel.com/middleware`.
  - Produces:
    - `flash.Success/Error/Warning/Info(r *web.Request, message string)`.
    - Shared props Inertia persis sesuai `docs/context/backend.md` Bagian 3.1 (`name`, `status`, `auth: { user: AuthUserDTO | null, roles: []string, permissions: []string }`).
    - `EncryptHistory: true` pada `inertia.Middleware`.
    - `Errors: web.Errors{Render: renderError}` yang mengubah `middleware.ErrCSRFTokenMismatch` pada request `X-Inertia` menjadi `303 See Other` + `flash.Warning(...)`.
- **Checklist:**
  - [x] Tulis feature test `tests/feature/inertia_share_test.go` (guest mendapat `auth.user == null`, `auth.roles == []`, `auth.permissions == []`; user login tidak membocorkan `password`/`remember_token`; expired CSRF `X-Inertia` mendapat `303`).
  - [x] Implementasikan `support/flash/flash.go`.
  - [x] Perbarui `share()`, `inertia.Middleware`, dan tambahkan `renderError` di `bootstrap/app.go`.
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./tests/feature -run InertiaShare` exit code `0`.
  - `go build ./...` exit code `0`.

### `T2.2`: Handler Autentikasi (`sessionauth`, `passwords`), `dashboard` & Wiring `routes/web.go`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T2.1`
- **Files:**
  - Create: `handlers/sessionauth/sessionauth.go`
  - Create: `handlers/passwords/passwords.go`
  - Create: `handlers/dashboard/dashboard.go`
  - Modify: `routes/web.go`
- **Interfaces:**
  - Consumes: `auth.AttemptThrottled`, `auth.RedirectIfAuthenticated{}`, `auth.Authenticate{}`, `auth.SendResetLink`, `auth.ResetPassword`, `middleware.ThrottlePerMinute(5).WithBucket("passwords")`, `rbac.Gate()`, `inertia.ClearHistory(r)`, `flash.*`.
  - Produces: Named routes `home`, `login`, `login.store`, `logout`, `password.request`, `password.email`, `password.reset`, `password.update`, `dashboard` (terproteksi `rbac.Gate().Permissions(rbac.PermDashboardView)`).
- **Checklist:**
  - [x] Implementasikan `handlers/sessionauth/sessionauth.go` (`Create`, `Store` dengan `rate.PerMinute(5)` throttling & struct validasi terpisah, `Destroy` memanggil `inertia.ClearHistory(r)` lalu `web.RedirectRoute("login")`).
  - [x] Implementasikan `handlers/passwords/passwords.go` (`Create`, `Store`, `Edit`, `Update` dengan pesan status identik agar tidak membocorkan eksistensi email).
  - [x] Implementasikan `handlers/dashboard/dashboard.go` (`Show` merender `Dashboard`).
  - [x] Wire seluruh rute di `routes/web.go` (termasuk rate-limit bucket `"passwords"` pada `password.email` & `password.update`) dengan fallback `404` tetap di akhir.
- **Definition of Done (DoD):**
  - `go run . route:list --middleware` exit code `0` dan menunjukkan urutan middleware benar (`auth.Authenticate` sebelum `rbac.Gate`).
  - `go vet ./...` exit code `0`.
  - `go build ./...` exit code `0`.

### `T2.3`: Record-Level Policies (`app/policies`) & Feature Tests 5-Boundary Auth/RBAC
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T2.2`
- **Files:**
  - Create: `policies/user.go`
  - Create: `policies/role.go`
  - Test: `tests/feature/auth_test.go`
  - Test: `tests/feature/rbac_test.go`
- **Interfaces:**
  - Consumes: `app/models`, `app/rbac`, `permission.Can`, `permission.HasRole`, `go.laravel.com/auth`.
  - Produces: `policies.UpdateUser`, `policies.DeleteUser`, `policies.AssignRoles` (anti self-delete + anti non-super-admin mengubah/menghapus/menetapkan `super-admin`), `policies.UpdateRole`, `policies.DeleteRole` (melarang ubah/hapus role sistem `super-admin` / hapus role yang masih terpakai user).
- **Checklist:**
  - [x] Buat `policies/user.go` dan `policies/role.go` (pastikan graf paket tetap asiklik: `models` -> `rbac` -> `policies` -> `handlers`).
  - [x] Tulis `tests/feature/auth_test.go` mencakup login valid, login gagal + throttle, guest redirect ke `login`, logout + clear history, serta flow reset password dengan `mailtest.New`.
  - [x] Tulis `tests/feature/rbac_test.go` mencakup `super-admin` bypass `Config.Before`, penolakan `403` untuk user tanpa izin, anti-self-delete, dan anti-eskalasi hak akses terhadap `super-admin`.
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0` (seluruh test auth & rbac hijau).
  - `go build ./...` exit code `0`.
  - `/ponytail-review` memastikan nol abstraksi spekulatif.

---

## Fase 3: Design System Anti-Slop, Layout Inti & Wrapper SweetAlert2 (`P0`)

### `T3.1`: Design Tokens Tailwind v4 (`app.css`) & Kontrak Tipe TypeScript Global
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T0.2`, `T2.1`
- **Files:**
  - Modify: `resources/css/app.css`
  - Create: `resources/js/types/inertia.d.ts`
  - Create: `resources/js/types/index.ts`
  - Create: `resources/js/types/models.ts`
- **Interfaces:**
  - Consumes: Token hex & rasio terverifikasi dari `docs/context/design.md` Bagian 3.1-3.4; kontrak tipe dari `docs/context/frontend.md` Bagian 2.2.
  - Produces: CSS variables Light & `.dark` (`@custom-variant dark`), styling `.swal-kit-*`, module augmentation `@inertiajs/core` (`InertiaConfig`), serta tipe `PageProps<T>`, `Paginated<T>`, `PaginationLink`, `HttpErrorPayload`, `UserRow`, `RoleItem`, `PermissionItem`.
- **Checklist:**
  - [x] Tulis blok `@theme`, `.dark` (termasuk seluruh semantic tokens dark), dan kelas `.swal-kit-*` di `resources/css/app.css` (tanpa membuat `tailwind.config.js`).
  - [x] Buat `resources/js/types/inertia.d.ts`, `index.ts`, dan `models.ts` dengan nol penggunaan `any`.
  - [x] Pastikan `Paginated<T>` dan `PaginationLink` sinkron 1:1 dengan `go.laravel.com@v0.5.0/pagination/pagination.go`.
- **Definition of Done (DoD):**
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0` (0 error, 0 warning).
  - `npm run build` exit code `0`.
  - `grep -rn ": any\|as any" resources/js/types/` tidak menghasilkan temuan.

### `T3.2`: Wrapper Global SweetAlert2, Hooks & Komponen Feedback / RBAC UI
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T3.1`
- **Files:**
  - Create: `resources/js/lib/swal.ts`
  - Create: `resources/js/lib/format.ts`
  - Create: `resources/js/hooks/usePermission.ts`
  - Create: `resources/js/hooks/useTheme.ts`
  - Create: `resources/js/components/auth/Can.tsx`
  - Create: `resources/js/components/feedback/FlashMessage.tsx`
  - Create: `resources/js/components/feedback/EmptyState.tsx`
  - Create: `resources/js/components/feedback/LoadingSkeleton.tsx`
  - Create: `resources/js/components/feedback/ErrorState.tsx`
  - Create: `resources/js/components/feedback/FieldError.tsx`
  - Create: `resources/js/components/icons/ArchitecturalIcons.tsx`
- **Interfaces:**
  - Consumes: `sweetalert2`, `usePage()` (`sharedPageProps` & `flashDataType`), token `.swal-kit-*`.
  - Produces: `swal.{success,error,warning,info,confirm,confirmDelete}`, `usePermission()`, `useTheme()`, `<Can>`, `<FlashMessage>`, serta 3 state wajib (`EmptyState`, `LoadingSkeleton`, `ErrorState`).
- **Checklist:**
  - [x] Implementasikan `lib/swal.ts` (`buttonsStyling: false`, `reverseButtons: true`, `focusCancel: true`, dukungan `Escape`).
  - [x] Implementasikan `hooks/useTheme.ts` SSR-safe menggunakan `useSyncExternalStore` (`getServerSnapshot: () => 'light'`) + `applyStoredTheme()` di klien.
  - [x] Implementasikan `hooks/usePermission.ts` (`isSuperAdmin = roles.includes('super-admin')`) dan `<Can>`.
  - [x] Implementasikan `FlashMessage.tsx` dengan `lastFlashRef` dan type guard string non-kosong.
  - [x] Implementasikan `EmptyState`, `LoadingSkeleton` (`aria-busy="true"`), `ErrorState`, dan `FieldError` (ikon + teks, bukan warna saja).
- **Definition of Done (DoD):**
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0`.
  - `npm run build` exit code `0`.
  - `grep -rnE "window\.(alert|confirm|prompt)|\b(alert|confirm|prompt)\(" resources/js/` kosong.

### `T3.3`: Komponen UI Primitif, Layouts (`AuthLayout`, `AppLayout`), `Error.tsx`, Halaman Auth & Dashboard
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T3.2`, `T2.2`
- **Files:**
  - Create: `resources/js/components/ui/Button.tsx`
  - Create: `resources/js/components/ui/Input.tsx`
  - Create: `resources/js/components/ui/Select.tsx`
  - Create: `resources/js/components/ui/Badge.tsx`
  - Create: `resources/js/components/ui/Card.tsx`
  - Create: `resources/js/components/ui/DataTable.tsx`
  - Create: `resources/js/components/ui/Pagination.tsx`
  - Create: `resources/js/components/ui/ThemeToggle.tsx`
  - Create: `resources/js/layouts/AuthLayout.tsx`
  - Create: `resources/js/layouts/AppLayout.tsx`
  - Modify: `resources/js/pages/Error.tsx`
  - Modify: `resources/js/pages/Welcome.tsx`
  - Create: `resources/js/pages/Auth/Login.tsx`
  - Create: `resources/js/pages/Auth/ForgotPassword.tsx`
  - Create: `resources/js/pages/Auth/ResetPassword.tsx`
  - Create: `resources/js/pages/Dashboard.tsx`
  - Modify: `resources/js/app.tsx` (selaraskan progress color dengan `--color-primary` `#0F5C4D` & listener fallback network error SweetAlert2)
- **Interfaces:**
  - Consumes: `lib/swal.ts`, `hooks/usePermission.ts`, `hooks/useTheme.ts`, komponen `feedback/` & `auth/Can.tsx`, rute Fase 2.
  - Produces: Shell aplikasi lengkap siap dipakai modul CRUD Fase 4.
- **Checklist:**
  - [x] Terapkan tap target minimum `44x44px` (`min-h-11 min-w-11`), jarak antar kontrol >= `8px` (`gap-2`), dan `:focus-visible` outline `2px` di seluruh primitif UI.
  - [x] Pastikan `AppLayout` memakai `min-h-dvh`, `min-w-0` pada konten utama, skip-to-content link, drawer mobile berlabel `"Menu"` dengan tutup via `Escape`/backdrop/navigasi, filter menu sidebar berbasis `can(...)`, dan tombol Keluar memakai konfirmasi SweetAlert2 (`swal.confirm`) lalu `router.post('/logout')`.
  - [x] Bangun `AuthLayout` + halaman Login/Forgot/Reset Password memakai Bahasa Indonesia lugas bebas jargon AI dan bebas em dash (`R-02`).
  - [x] Bangun `Dashboard.tsx` tanpa stat cards fiktif (`R-17`, `R-38`); tampilkan hanya informasi nyata user/role/navigasi modul aktif.
  - [x] Perbarui `Error.tsx` agar menampilkan kode status, pesan spesifik `403` dari server, dan tombol pemulihan nyata (`Kembali ke Dashboard` / `Kembali ke Beranda`).
- **Definition of Done (DoD):**
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0`.
  - `npm run build` exit code `0`.
  - `go test -race ./...` exit code `0`.
  - `/antislop-ui` Delivery Gate lulus: verifikasi klik nyata di browser desktop (`1280px`) & mobile (`375px`), Light & Dark Mode, drawer `Escape`, navigasi `<Link>`, form validasi & toast SweetAlert2, nol horizontal overflow.

---

## Fase 4: Modul CRUD Standar Starter Kit (`P1`)

### `T4.1`: Modul User Management (CRUD + Search/Pagination + Role Assignment)
- **Status:** `[x] Done`
- **Prioritas:** `P1`
- **Dependensi:** `T2.3`, `T3.3`
- **Files:**
  - Create: `actions/users.go`
  - Create: `handlers/users/users.go`
  - Modify: `routes/web.go`
  - Create: `resources/js/components/users/UserForm.tsx`
  - Create: `resources/js/pages/Users/Index.tsx`
  - Create: `resources/js/pages/Users/Create.tsx`
  - Create: `resources/js/pages/Users/Edit.tsx`
  - Test: `tests/feature/users_test.go`
- **Interfaces:**
  - Consumes: `rbac.Gate()`, `rbac.PermUsers*`, `policies.UpdateUser`, `policies.DeleteUser`, `flash.*`, `DataTable`, `Pagination`, `swal.confirmDelete`, `useForm`.
  - Produces: Rute `users.{index,create,store,edit,update,destroy}`, action `actions.CreateUser` / `actions.UpdateUser` / `actions.DeleteUser`, serta halaman Inertia `Users/{Index,Create,Edit}`.
- **Checklist:**
  - [x] Tulis `tests/feature/users_test.go` mencakup 5-boundary: guest redirect, user tanpa izin `403`, validasi email duplikat/field wajib, happy path CRUD + eager load tanpa N+1, serta proteksi anti-self-delete & anti-eskalasi `super-admin`.
  - [x] Implementasikan `actions/users.go` dalam `db.Transaction` (hash password via `hash.Make`, assign/sync role via Spatie, bersihkan pivot sebelum hapus user).
  - [x] Implementasikan `handlers/users/users.go` (query filter + allow-list sort via `r.Query`, `.With("roles")`, `Paginate(r, r.Page(15)).WithQueryString()`, DTO whitelist tanpa `password`/`remember_token`, flash Bahasa Indonesia).
  - [x] Bangun `pages/Users/{Index,Create,Edit}.tsx` dengan search debounce `300ms` (`only`, `preserveState`, `preserveScroll`, `replace`), 3 state wajib (`EmptyState`, `LoadingSkeleton`, `ErrorState`), `<Can>`, dan konfirmasi hapus via `swal.confirmDelete`.
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0`.
  - `go build ./...` exit code `0`.
  - `npm run types:check && npm run check && npm run build` exit code `0`.
  - `/antislop-ui` & `/ponytail-review` lulus tanpa temuan kritis.

### `T4.2`: Modul Role Management (CRUD + Permission Matrix)
- **Status:** `[x] Done`
- **Prioritas:** `P1`
- **Dependensi:** `T2.3`, `T3.3`
- **Files:**
  - Create: `actions/roles.go`
  - Create: `handlers/roles/roles.go`
  - Modify: `routes/web.go`
  - Create: `resources/js/lib/permissions.ts`
  - Create: `resources/js/components/roles/RoleForm.tsx`
  - Create: `resources/js/pages/Roles/Index.tsx`
  - Create: `resources/js/pages/Roles/Create.tsx`
  - Create: `resources/js/pages/Roles/Edit.tsx`
  - Test: `tests/feature/roles_test.go`
- **Interfaces:**
  - Consumes: `rbac.Gate()`, `rbac.PermRoles*`, `policies.UpdateRole`, `policies.DeleteRole`, `permission.From(ctx)`, `db.Table("model_has_roles")` agregat `GROUP BY role_id`, `flash.*`, `useForm`, `swal.confirmDelete`.
  - Produces: Rute `roles.{index,create,store,edit,update,destroy}`, action `actions.CreateRole` / `actions.UpdateRole` / `actions.DeleteRole`, serta halaman Inertia `Roles/{Index,Create,Edit}`.
- **Checklist:**
  - [x] Tulis `tests/feature/roles_test.go` mencakup 5-boundary + larangan mengubah/menghapus role sistem `super-admin` + larangan menghapus role yang masih memiliki user aktif (mengembalikan `flash.Error` dan DB utuh).
  - [x] Implementasikan `actions/roles.go` memakai `permission.From(ctx)` (`CreateRole`, `SyncRolePermissions`) di dalam transaksi.
  - [x] Implementasikan `handlers/roles/roles.go` dengan 1 query agregat jumlah user per role pada `model_has_roles` (tanpa N+1).
  - [x] Bangun `pages/Roles/{Index,Create,Edit}.tsx` memakai `useForm` untuk permission matrix berbasis checkbox berkelompok per `<resource>` (area tap >= `44px`).
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0`.
  - `go build ./...` exit code `0`.
  - `npm run types:check && npm run check && npm run build` exit code `0`.
  - `/antislop-ui` & `/ponytail-review` lulus tanpa temuan kritis.

### `T4.3`: Modul Permission Listing (Read-Only Grouped View)
- **Status:** `[x] Done`
- **Prioritas:** `P1`
- **Dependensi:** `T4.2`
- **Files:**
  - Create: `handlers/permissions/permissions.go`
  - Modify: `routes/web.go`
  - Create: `resources/js/pages/Permissions/Index.tsx`
  - Test: `tests/feature/permissions_test.go`
- **Interfaces:**
  - Consumes: `rbac.Gate().Permissions(rbac.PermPermissionsView)`, tabel `permissions` & pemetaan role yang memakainya.
  - Produces: Rute `permissions.index` (read-only; definisi permission dikelola di kode `rbac/rbac.go` & seeder agar tidak rawan drift antara kode dan DB) dan halaman `Permissions/Index.tsx`.
- **Checklist:**
  - [x] Tulis `tests/feature/permissions_test.go` (guest redirect, unauthorized `403`, happy path menampilkan permission terkelompok beserta guard `"web"`).
  - [x] Implementasikan `handlers/permissions/permissions.go` (`Index` saja, tanpa endpoint mutasi spekulatif sesuai YAGNI).
  - [x] Bangun `pages/Permissions/Index.tsx` dengan pencarian & pengelompokan per domain resource (`dashboard`, `users`, `roles`, `permissions`), lengkap dengan 3 state wajib (`R-27`).
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0`.
  - `go build ./...` exit code `0`.
  - `npm run types:check && npm run check && npm run build` exit code `0`.
  - `/antislop-ui` & `/ponytail-review` lulus tanpa temuan kritis.

---

## Fase 5: Hardening, Full Verification, SSR & Template Cleanup (`P2`)

### `T5.1`: Pembersihan Scaffold Contoh Backend & Audit Kualitas Menyeluruh
- **Status:** `[x] Done`
- **Prioritas:** `P2`
- **Dependensi:** `T4.1`, `T4.2`, `T4.3`
- **Files:**
  - Review/Clean: `events/example.go`, `listeners/example.go`, `listeners/listeners.go`, `commands/inspire.go`, `commands/commands.go`, `commands/schedule.go`, `routes/channels.go`
- **Interfaces:**
  - Consumes: Hasil seluruh fase implementasi 0 hingga 4.
  - Produces: Repositori Starter Kit bebas scaffold contoh yang tidak dipakai, bersih dari komentar AI-slop, dan bebas dead code.
- **Checklist:**
  - [x] Hapus `events/example.go` dan `listeners/example.go` (kosongkan registrasi `listeners.All` jika belum ada event domain aktif).
  - [x] Evaluasi `commands/inspire.go` dan `routes/channels.go` (`example-channel`): hapus atau ganti dengan konfigurasi kosong aman.
  - [x] Jalankan `/ponytail-audit` pada seluruh tree repositori dan selesaikan temuan bernilai tinggi.
  - [x] Jalankan audit komentar (`/antislop-code`) untuk menghapus komentar dekoratif, narasi langkah, dan emoji.
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race ./...` exit code `0`.
  - `go build ./...` exit code `0`.
  - `npm run types:check && npm run check && npm run build` exit code `0`.
  - Laporan `/ponytail-audit` akhir menunjukkan tidak ada dead code / abstraksi berlebih tersisa.

### `T5.2`: Hardening Keamanan, Verifikasi SSR & Dokumentasi Onboarding `README.md`
- **Status:** `[x] Done`
- **Prioritas:** `P2`
- **Dependensi:** `T5.1`
- **Files:**
  - Modify: `README.md`
  - Verify only: seluruh codebase `*.go`, `resources/js/**/*.{ts,tsx}`, `resources/css/app.css`
- **Interfaces:**
  - Consumes: Seluruh 7 dokumen `docs/context/*.md` dan implementasi lengkap Starter Kit.
  - Produces: Starter Kit terverifikasi penuh (client build, SSR build, race test, security grep scan) beserta `README.md` operasional untuk mengkloning Starter Kit ke proyek baru.
- **Checklist:**
  - [x] Jalankan pemindaian statis larangan keras (`rules.md` Bagian 4):
    - Nol `window.alert|confirm|prompt` atau native `alert(|confirm(|prompt(` di `resources/js/` (hanya wrapper `swal.confirm`).
    - Nol `: any`, `as any`, `@ts-ignore` di `resources/js/`.
    - Nol `time.Now()` di `handlers/`, `actions/`, `models/`, `policies/`, `rbac/`.
    - Nol `os.Getenv` di `handlers/`, `actions/`, `models/`, `policies/`.
    - Cek akhir `git status` & `git diff --staged` sebelum commit untuk memastikan `.env` tidak ikut ter-stage.
  - [x] Jalankan verifikasi build & test penuh tanpa cache.
  - [x] Perbarui `README.md` dengan langkah setup proyek baru dari Starter Kit (copy `.env.example`, isi `APP_KEY` & `DATABASE_URL` & `SEED_SUPERADMIN_*`, `go run . migrate`, `go run . db:seed`, `npm run dev`, daftar perintah verifikasi, dan tautan ke `docs/context/`).
- **Definition of Done (DoD):**
  - `go vet ./...` exit code `0`.
  - `go test -race -count=1 ./...` exit code `0`.
  - `go build -o app .` exit code `0`.
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0` (0 error, 0 warning).
  - `npm run build:ssr` exit code `0` (menghasilkan `public/build/manifest.json` dan `bootstrap/ssr/app.js`).
  - `/antislop-ui` Delivery Gate akhir & `/ponytail-review` final lulus seluruhnya.

---

## Fase 6: Ekstensi Keamanan Autentikasi, Registrasi & Profil Mandiri (`P0`)

### `T6.1`: Migrasi Persisten `login_attempts` & Verifikasi Seeder Role `user`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T5.2`
- **Files:**
  - Create: `database/migrations/2026_12_25_000000_create_login_attempts_table.go`
  - Modify: `database/migrations/migrations.go`
  - Verify: `database/seeders/rbac.go` (role `user` + `dashboard.view` idempotent)
- **Checklist:**
  - [x] Buat migrasi forward-only tabel `login_attempts` (`attempt_key` `CHAR(64) PK`, `attempts`, `locked_until`, `last_attempt_at`, InnoDB `utf8mb4_unicode_ci`).
  - [x] Daftarkan migrasi di `migrations.All` (`database/migrations/migrations.go`).
  - [x] Jalankan `go run . migrate` dan verifikasi seeder `go run . db:seed` lulus bersih.
- **Definition of Done (DoD):**
  - `go run . migrate` exit code `0`.
  - `go test -race -count=1 ./...` exit code `0`.

### `T6.2`: Login Lockout Persisten (Gagal 6x = Blokir 1 Jam)
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T6.1`
- **Files:**
  - Create: `actions/login_lockout.go`
  - Modify: `handlers/sessionauth/sessionauth.go`
  - Modify: `tests/feature/auth_test.go`
- **Checklist:**
  - [x] Implementasikan `LoginAttemptKey`, `CheckLoginLockout`, `RecordFailedLoginAttempt` (`InsertOrIgnore` + `LockForUpdate` dalam transaksi), `ClearLoginAttempts`, dan `LockoutMinutes`.
  - [x] Tolak percobaan saat terkunci sebelum verifikasi password dengan `web.Invalid("email", msg)` + `flash.Error(r, msg)` memuat sisa menit tunggu.
  - [x] Tulis feature tests: gagal 5x masih bisa login + reset counter ke 0, gagal ke-6 kunci 60 menit, tolak saat terkunci (termasuk password benar), isolasi IP lain, dan unlock otomatis setelah 60 menit.
- **Definition of Done (DoD):**
  - `go vet ./...`, `go test -race -count=1 ./...`, `go build ./...` exit code `0`.

### `T6.3`: Registrasi Publik Guest dengan Default Role `user`
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T6.1`
- **Files:**
  - Modify: `actions/users.go` (`RegisterUser`)
  - Create: `handlers/registrations/registrations.go`
  - Modify: `routes/web.go`
  - Test: `tests/feature/registrations_test.go`
- **Checklist:**
  - [x] Tambahkan route guest `GET /register` dan `POST /register` (dengan throttle terpisah).
  - [x] Validasi ketat (`name`, `email` lowercase + unik, `password` min 8 + `hash.Password` + `confirmed`) tanpa menerima field `role`/`roles`/`permissions`.
  - [x] Bungkus pembuatan user + penetapan role `user` Spatie dalam DB Transaction atomik (`actions.RegisterUser`), auto-login ke `dashboard` dengan `flash.Success`.
  - [x] Tulis feature tests termasuk bukti rollback atomik jika role `user` tidak tersedia.
- **Definition of Done (DoD):**
  - `go vet ./...`, `go test -race -count=1 ./...`, `go build ./...` exit code `0`.

### `T6.4`: Update Profil & Ganti Password Akun Terautentikasi
- **Status:** `[x] Done`
- **Prioritas:** `P0`
- **Dependensi:** `T5.2`
- **Files:**
  - Modify: `actions/users.go` (`UpdateProfile`)
  - Create: `handlers/profile/profile.go`
  - Create: `handlers/profilepassword/profilepassword.go`
  - Modify: `routes/web.go`
  - Test: `tests/feature/profile_test.go`
- **Checklist:**
  - [x] Tambahkan route terautentikasi `GET /profile`, `PUT|PATCH /profile`, dan `PUT|PATCH /profile/password` yang dapat diakses seluruh role yang login.
  - [x] Terapkan anti-IDOR (`models.CurrentUser(r)`), anti-mass-assignment (whitelist `name`, `email`; reset `email_verified_at` jika email berubah), unik email `Ignore(user)`, dan named error bag `"updateProfile"`.
  - [x] Terapkan ganti password dengan `auth.CurrentPassword` + `auth.UpdatePassword` (mencabut sesi perangkat lain) pada named error bag `"updatePassword"`.
  - [x] Tulis feature tests lengkap (guest, multi-role, anti-IDOR, anti-mass-assignment, duplikat email, `PUT`/`PATCH`, invalidasi sesi perangkat lain).
- **Definition of Done (DoD):**
  - `go vet ./...`, `go test -race -count=1 ./...`, `go build ./...` exit code `0`.

### `T6.5`: Frontend Login Lockout UX, Register, Profile & Ganti Password
- **Status:** `[x] Done` (seluruh DoD CLI terverifikasi exit code `0` oleh user; uji klik browser manual belum dilaporkan)
- **Prioritas:** `P0`
- **Dependensi:** `T6.2`, `T6.3`, `T6.4`
- **Files:**
  - Modify: `resources/js/components/icons/ArchitecturalIcons.tsx` (`ProfileIcon`, `EyeIcon`, `EyeOffIcon`)
  - Create: `resources/js/components/ui/PasswordInput.tsx`
  - Modify: `resources/js/pages/Auth/Login.tsx`
  - Create: `resources/js/pages/Auth/Register.tsx`
  - Modify: `resources/js/pages/Welcome.tsx`
  - Modify: `resources/js/layouts/AppLayout.tsx`
  - Create: `resources/js/pages/Profile/Edit.tsx`
- **Checklist:**
  - [x] Implementasi `PasswordInput` aksesibel (tap target `44x44px`, `aria-label`, `aria-pressed`, `aria-controls`, `focus-visible:-outline-offset-2`).
  - [x] Perbarui `Auth/Login.tsx` dengan parsing lockout `(\d+)\s+menit`, banner inline `role="alert"`, timer `60_000ms`, disable tombol khusus email terkunci, stop di `remainingMinutes: 0` agar banner usang tidak muncul ulang, dan tautan ke `/register`.
  - [x] Implementasi `Auth/Register.tsx` (`AuthLayout`, `useForm`, `PasswordInput`, tanpa field role/permission) + tautan sekunder `Daftar Akun` di `Welcome.tsx`.
  - [x] Tambahkan akses **Profil Saya** tanpa gate `permission` di `AppLayout.tsx` (sidebar/drawer + topbar `sm:`) dan implementasikan `Profile/Edit.tsx` dengan dua `useForm` terpisah (`errorBag: 'updateProfile'` dan `errorBag: 'updatePassword'`), reset input kata sandi saat sukses, serta toast SweetAlert2 tunggal via `<FlashMessage />`.
  - [x] Sinkronisasi `docs/context/frontend.md` dan `docs/context/arsitektur.md`.
  - [x] Verifikasi CLI manual oleh user: `npm run types:check`, `npm run check` (`49` formatted, `45` files 0 error/0 warning), `npm run build` (`622` modules, `247ms`), `go test -race -count=1 ./...` (`4.057s`), dan scan larangan keras frontend lulus exit code `0`.
  - [ ] Cek klik nyata browser (`375px` mobile & `1280px` desktop, Light & Dark Mode) untuk alur lockout, register, dan profile/password (menunggu uji manual user).
- **Definition of Done (DoD):**
  - `npm run types:check` exit code `0`.
  - `npm run check` exit code `0` (0 error, 0 warning).
  - `npm run build` exit code `0`.
  - `go test -race -count=1 ./...` exit code `0`.
  - Scan larangan keras (`alert`/`confirm`/`prompt`, `console.log`, `any`, `@ts-ignore`) di `resources/js/` bersih.
