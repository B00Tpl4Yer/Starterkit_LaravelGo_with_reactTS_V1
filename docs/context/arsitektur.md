# Arsitektur Starter Kit (`StarterKitGo_V1`)

Dokumen ini merupakan fondasi arsitektur resmi untuk **Starter Kit Laravel for Go + Inertia + React TypeScript + Tailwind CSS + Spatie Permission Go + SweetAlert2**. Seluruh rancangan di dalam dokumen ini diturunkan dari hasil pemindaian aktual terhadap kode sumber repositori `StarterKitGo_V1`, `AGENTS.md`, `.agents/skills/`, serta dokumentasi resmi `go.laravel.com@v0.5.0` yang terpasang di modul Go.

---

## 1. Lokasi Penyimpanan Dokumentasi Konteks

Berdasarkan hasil pemeriksaan penuh terhadap `AGENTS.md` (48 baris) dan `CLAUDE.md` (`@AGENTS.md`), repositori dasar Laravel for Go belum menetapkan direktori khusus untuk dokumentasi konteks proyek, sementara konvensi pada `AGENTS.md` dan `.agents/skills/writing-laravel-go-apps/SKILL.md` melarang pembuatan file dokumentasi liar di root proyek.

Oleh karena itu, seluruh dokumen konteks dan arsitektur Starter Kit ditempatkan secara terpusat di:

- `docs/context/arsitektur.md` (dokumen arsitektur sistem dan blueprint struktur proyek)
- `docs/context/rules.md` (aturan keras pengembangan, konvensi penamaan, integrasi plugin, dan daftar larangan)
- `docs/context/database.md` (standar database, skema inti, RBAC Spatie, seeder idempotent, dan keamanan data)
- `docs/context/backend.md` (blueprint backend Laravel Go, `app/rbac`, kebijakan record, kontrak Inertia, error handling, dan testing)
- `docs/context/frontend.md` (arsitektur React TypeScript, kontrak props Inertia v3, `usePermission`/`<Can>`, dan wrapper SweetAlert2)
- `docs/context/design.md` (arah visual `Architectural Ledger`, token Tailwind v4 Light/Dark terverifikasi WCAG AA, aturan Anti-Slop)
- `docs/context/progress.md` (rencana implementasi bertahap Fase 0 hingga Fase 5, prioritas, dependensi, dan Definition of Done)

Direktori `docs/context/` menjaga root proyek tetap bersih sesuai struktur standar kerangka kerja Laravel for Go.

---

## 2. Gambaran Besar Arsitektur Full-Stack & Status Stack Aktual

Starter Kit ini menggunakan pendekatan **monorepo full-stack dalam satu unit aplikasi Go + aset frontend terintegrasi (Vite)** tanpa memisahkan backend dan frontend menjadi dua repositori atau dua server API REST yang terfragmentasi. Jembatan komunikasi utama halaman web dijalankan melalui **Inertia.js** (`go.laravel.com/inertia` di sisi server dan `@inertiajs/react` di sisi klien).

### 2.1 Inventarisasi Tech Stack Aktual Terpasang

Tabel berikut mencatat seluruh paket inti yang terpasang dan aktif pada `go.mod`, `package.json`, dan `bootstrap/app.go`:

| Lapisan | Teknologi / Paket | Versi di `go.mod` / `package.json` Aktual | Status Aktual |
| :--- | :--- | :--- | :--- |
| Bahasa Backend | Go (`go` directive di `go.mod`, module `app`) | `go 1.27` | Terpasang & aktif |
| Framework Backend | Laravel for Go (`go.laravel.com`) | `v0.5.0` | Terpasang & aktif |
| Bridge Server-Client | Inertia bawaan `go.laravel.com/inertia` | Bagian dari `go.laravel.com v0.5.0` | Terpasang & aktif di `bootstrap/app.go` |
| Driver Database | `go.laravel.com/db/mysql` (`github.com/go-sql-driver/mysql v1.10.1`) | `v0.5.0` / `v1.10.1` (indirect) | Terpasang di `bootstrap/app.go`; `.env.example` memakai `mariadb://` `utf8mb4_unicode_ci` |
| RBAC / Permission | `github.com/spatie/laravel-permission-go` | `v0.1.6` | Terpasang di `go.mod` dan terdaftar di `Options.Packages` (`permission.New(rbac.Configure)`) |
| Bridge Client | `@inertiajs/react` & `@inertiajs/vite` | `^3.8.0` | Terpasang & aktif |
| UI Runtime & Types | `react`, `react-dom`, `@types/react`, `@types/react-dom` | `^19.3.0` | Terpasang & aktif |
| TypeScript | `typescript` (`tsconfig.json` mode `strict: true`) | `^5.9.3` | Terpasang & aktif |
| Styling | `tailwindcss` & `@tailwindcss/vite` (Tailwind CSS v4) | `^4.3.3` | Terpasang di `package.json` & `resources/css/app.css` (Light/Dark tokens) |
| Build Tool & Linter | `vite-plus` (`1.8.0`), `vite` (`npm:@voidzero-dev/vite-plus-core@8.3.8001`), `@vitejs/plugin-react` (`^6.1.1`), `laravel-vite-plugin` (`^3.2.0`) | Sesuai `package.json` | Terpasang & terkonfigurasi di `vite.config.ts` |
| Notifikasi & Dialog UI | `sweetalert2` | `^11.26.28` | Terpasang di `package.json` + wrapper `resources/js/lib/swal.ts` & `<FlashMessage>` aktif |
| Dev Runner & Hot Reload | `concurrently` (`^10.0.6`), `github.com/air-verse/air@v1.67.4`, `@types/node` (`^22.13.5`) | Sesuai `package.json` | Terpasang (server, queue worker, Vite) |

### 2.2 Rekonsiliasi Baseline & Pembersihan Scaffold (Selesai di Fase 0-5)

1. **Keselarasan Database & `.env.example`**:
   - `bootstrap/app.go` mendaftarkan `Drivers: []db.Driver{mysql.Driver}` (`go.laravel.com/db/mysql`).
   - `.env.example` telah diselaraskan ke `DATABASE_URL=mariadb://root@127.0.0.1:3306/starterkit_go?charset=utf8mb4&collation=utf8mb4_unicode_ci` beserta placeholder `SEED_SUPERADMIN_*`.
2. **Pembersihan Dead Code Frontend**:
   - File sisa template `resources/js/welcome/artwork.tsx` telah dihapus dan `resources/js/pages/Welcome.tsx` telah direfaktor mengikuti sistem desain `Architectural Ledger`.
3. **Pembersihan Scaffold Contoh Backend**:
   - Registrasi contoh (`HandleExample`, `Inspire`, `example-channel`) telah dikosongkan pada `listeners/listeners.go`, `commands/commands.go`, `commands/schedule.go`, dan `routes/channels.go`, serta file contoh (`events/example.go`, `listeners/example.go`, `commands/inspire.go`) dibersihkan pada Fase 5.
4. **Embed Asset & Single Binary Deployment**:
   - `resources/resources.go` menggunakan `//go:embed views` sehingga template `resources/views/app.html` tertanam langsung di dalam binary Go (`./app` yang sudah ter-gitignore di `.gitignore`).
   - `vite.config.ts` mengonfigurasi entry point `['resources/css/app.css', 'resources/js/app.tsx']`, `ssr: isSsrBuild ? { noExternal: true } : undefined`, serta lint ketat (`denyWarnings: true, typeAware: true, typeCheck: true`).

### 2.3 Integrasi Tiga Pilar Arsitektur

1. **Pilar Backend (`go.laravel.com v0.5.0` + `github.com/spatie/laravel-permission-go@v0.1.6`)**:
   - Mengelola routing HTTP (`web` berbasis session/cookie/CSRF dan `api` stateless), autentikasi sesi (`auth.Session[models.User]{}`), otorisasi RBAC (role & permission via Spatie + policy per record via `auth.Ability[models.User]`), validasi typed struct (`r.Validate[T]()`), akses database melalui `go.laravel.com/model` & `go.laravel.com/schema`, serta background jobs/events/scheduling.
   - Tidak menggunakan arsitektur berlapis spekulatif (seperti interface Repository generik atau Wrapper Manager tanpa kebutuhan konkret). Sebagai gantinya, logika tetap datar dan ekspresif: `Handler` -> `Action` / `Service` -> `Model Query`.
2. **Pilar Bridge (`go.laravel.com/inertia` <-> `@inertiajs/react ^3.8.0`)**:
   - Menjalankan `inertia.Middleware` pada grup `web` di `bootstrap/app.go`.
   - Kunjungan awal (full reload) merender `resources/views/app.html` (`inertia.Root`) dengan tag `{{viteReactRefresh}}`, `{{vite ...}}`, `{{.Head}}`, dan `{{.Body}}`.
   - Kunjungan navigasi berikutnya dilakukan via XHR Inertia yang mengembalikan JSON `{component, props, url, version, flash}`, sehingga browser tidak memuat ulang halaman penuh namun tetap bebas dari boilerplate REST API terpisah untuk halaman web internal.
   - Mendukung `share` global (nama aplikasi, `auth.user`, daftar `auth.permissions` / `auth.roles`, serta session `status`), `inertia.Flash` untuk notifikasi satu kali, `inertia.Defer` / `inertia.Lazy` untuk optimasi payload, dan redirect otomatis `302 -> 303` untuk mutasi `PUT`/`PATCH`/`DELETE`.
3. **Pilar Frontend (`React 19.3` + `TypeScript 5.9` + `Tailwind CSS v4` + `SweetAlert2`)**:
   - Seluruh halaman berada di `resources/js/pages/` dengan penamaan yang dipetakan 1:1 dari pemanggilan `inertia.Render("NamaFolder/NamaHalaman", ...)` di Go.
   - Konfigurasi CSS menggunakan Tailwind CSS v4 CSS-first di `resources/css/app.css` (`@import 'tailwindcss';` dan `@theme`) tanpa `tailwind.config.js`.
   - Seluruh interaksi alert, toast notifikasi (termasuk pembacaan `usePage().flash`), dan dialog konfirmasi (seperti konfirmasi hapus data) diwajibkan melewati modul pembungkus terpusat **SweetAlert2** (menggantikan dialog browser native).

---

## 3. Peta Struktur Direktori Standar (Blueprint Starter Kit)

Blueprint berikut menyatukan struktur aktual `StarterKitGo_V1` dengan struktur standar resmi `AGENTS.md` dan `go.laravel.com@v0.5.0/docs/structure.md` sehingga konsisten untuk seluruh proyek turunan:

```text
StarterKitGo_V1/
├── main.go                          # Entry point tunggal: memanggil laravel.Run(bootstrap.Options())
├── go.mod                           # Module "app", Go 1.27, go.laravel.com v0.5.0 + spatie/laravel-permission-go v0.1.6
├── go.sum                           # Checksum dependensi Go
├── package.json                     # Skrip dev/build/lint/typecheck dan dependensi frontend (+ target sweetalert2)
├── tsconfig.json                    # TypeScript strict mode, path alias "@/*" -> "./resources/js/*"
├── vite.config.ts                   # Konfigurasi Vite Plus (laravel-vite-plugin, @inertiajs/vite, react, tailwindcss, oxlint/fmt)
├── .air.toml                        # Konfigurasi hot reload air untuk server dan queue worker
├── .env / .env.example              # Konfigurasi runtime (APP_*, DATABASE_URL, SESSION_*, CACHE_*, QUEUE_*)
├── AGENTS.md                        # Peta konvensi utama untuk AI agent dan developer
├── CLAUDE.md                        # Pointer ke @AGENTS.md
│
├── .agents/                         # Katalog skill proyek lokal untuk Laravel for Go
│   └── skills/                      # 8 skill domain Laravel Go + script docs-path.sh
│
├── docs/
│   └── context/                     # Dokumentasi konteks & arsitektur Starter Kit (arsitektur.md, rules.md, dll.)
│
├── bootstrap/
│   └── app.go                       # Pusat wiring: Options(), Packages (Spatie), Routes, Middleware, Drivers, Migrations, Seeders, Services
│
├── routes/
│   ├── web.go                       # Rute web stateful (session, CSRF, auth, permission, Inertia)
│   ├── api.go                       # Rute API stateless (/api/*, JSON)
│   └── channels.go                  # Otorisasi channel broadcasting (private/presence)
│
├── handlers/                        # Satu package Go datar per resource atau sub-resource (CRUD standar)
│   ├── welcome/welcome.go           # Handler halaman awal
│   ├── sessionauth/sessionauth.go   # Login (lockout 6x/60m) & Logout (Create, Store, Destroy)
│   ├── registrations/registrations.go # Registrasi publik guest + default role user (Create, Store)
│   ├── passwords/passwords.go       # Forgot & Reset Password
│   ├── profile/profile.go           # Profil akun sendiri (Edit, Update PUT/PATCH)
│   ├── profilepassword/profilepassword.go # Ganti password akun sendiri (Update PUT/PATCH)
│   ├── dashboard/dashboard.go       # Halaman utama pasca-login
│   ├── users/users.go               # Manajemen user (CRUD + search/filter/pagination)
│   ├── roles/roles.go               # Manajemen role & sinkronisasi permission Spatie
│   └── permissions/permissions.go   # Daftar permission read-only terkelompok
│
├── rbac/                            # Konstanta role/permission, SubjectOf, Configure (Config.Before + migrasi tabel), Gate()
│
├── actions/                         # Fungsi mutasi transaksional stateless (users.go, roles.go, login_lockout.go)
│
├── models/                          # Model database + embed model.Model + auth.Authenticatable
│   └── user.go                      # Struct User, auth methods, CurrentUser(ctx)
│
├── policies/                        # Policy record-level auth.Ability[models.User] (policies/user.go, policies/role.go)
│                                    # Menjaga graf dependensi Go bebas import cycle: models -> rbac -> policies -> handlers
│
├── services/
│   └── services.go                  # Wiring dependency eksternal thread-safe (Services, New, From)
│
├── support/
│   └── flash/flash.go               # Helper inertia.Flash (Success, Error, Warning, Info)
│
├── commands/
│   ├── commands.go                  # Registrasi eksplisit commands.All (kosong siap diisi command domain)
│   └── schedule.go                  # Penjadwalan tugas periodik (kosong siap diisi tugas domain)
│
├── jobs/                            # Antrean job asinkron (registrasi eksplisit di jobs.All)
│   └── jobs.go
│
├── listeners/                       # Listener event (registrasi eksplisit di listeners.All)
│   └── listeners.go
│
├── database/
│   ├── migrations/                  # Migrasi forward-only + registrasi eksplisit di migrations.All
│   │   ├── migrations.go
│   │   ├── 0001_01_01_000000..000003_*.go
│   │   └── 2026_12_25_000000_create_login_attempts_table.go
│   ├── schema/schema.go             # Embed schema dump SQL (//go:embed *)
│   ├── seeders/                     # Seeder idempotent (seeders.go, rbac.go, super_admin.go)
│   └── factories/user.go            # Factory model untuk testing dan seeding
│
├── resources/
│   ├── resources.go                 # Embed views/ ke binary Go
│   ├── views/app.html               # Root view HTML Inertia
│   ├── css/app.css                  # Entry Tailwind CSS v4 (@import 'tailwindcss', @theme, .dark, .swal-kit-*)
│   └── js/
│       ├── app.tsx                  # Entry point createInertiaApp (client, theme boot, error listener SweetAlert2)
│       ├── types/                   # Kontrak TypeScript terpusat (inertia.d.ts, index.ts, models.ts)
│       ├── lib/                     # Helper klien fokus tunggal: swal.ts, format.ts, permissions.ts
│       ├── hooks/                   # Custom hooks reusable (usePermission.ts, useTheme.ts)
│       ├── layouts/                 # Layout halaman (AppLayout.tsx, AuthLayout.tsx) + FlashMessage SweetAlert2
│       ├── components/              # Komponen UI terstruktur:
│       │   ├── ui/                  # Button, Input, PasswordInput, Select, Badge, Card, DataTable, Pagination, ThemeToggle
│       │   ├── feedback/            # FlashMessage, EmptyState, LoadingSkeleton, ErrorState, FieldError
│       │   ├── icons/               # ArchitecturalIcons.tsx (1.5px stroke square/miter)
│       │   ├── auth/                # Kontrol tampilan RBAC (Can.tsx)
│       │   ├── roles/               # RoleForm.tsx
│       │   └── users/               # UserForm.tsx
│       └── pages/                   # Komponen halaman Inertia (1:1 dengan nama komponen di inertia.Render)
│           ├── Welcome.tsx
│           ├── Error.tsx
│           ├── Dashboard.tsx
│           ├── Auth/{Login,Register,ForgotPassword,ResetPassword}.tsx
│           ├── Profile/Edit.tsx
│           ├── Users/{Index,Create,Edit}.tsx
│           ├── Roles/{Index,Create,Edit}.tsx
│           └── Permissions/Index.tsx
│
├── public/                          # Aset publik statis & hasil build Vite (public/build/manifest.json)
├── storage/                         # File aplikasi lokal, session file, log harian, cache air (gitignored)
└── tests/
    ├── tests.go                     # Helper tests.New(t) dengan env testing & laraveltest.RefreshDatabase
    └── feature/                     # HTTP feature test & direct test job/listener/action
        ├── api_test.go
        └── welcome_test.go
```

### Catatan Desain Struktur Penting (Anti-Collision & Anti-Overengineering)

1. **Dilarang membuat package `app/middleware/`**: Sesuai `.agents/skills/writing-laravel-go-apps/SKILL.md`, nama package `middleware` bentrok langsung dengan `go.laravel.com/middleware`. Middleware spesifik fitur (termasuk wrapper resolver Spatie RBAC atau guard khusus) ditempatkan di package domain pemiliknya (misalnya `auth/` atau `rbac/`), lalu dipasang melalui `.Middleware(...)`.
2. **Dilarang membuat package `helpers/`, `common/`, atau `utils/`**: Fungsi atau tipe pendukung harus berada pada domain pemiliknya atau pada `support/` bila benar-benar bersifat value object lintas domain.
3. **Dilarang membuat package/interface `repository/` spekulatif**: Laravel for Go menggunakan `go.laravel.com/model` (`model.Query[T]()`, `model.Find`, `model.Create`, `model.Save`, `model.Delete`) yang sudah menerima `context.Context` pembawa transaksi dan koneksi database. Menambah layer Repository generik di atas `model` melanggar `AGENTS.md` dan prinsip YAGNI Ponytail.

---

## 4. Alur Request-Response End-to-End

Alur di bawah ini memetakan eksekusi riil HTTP di `go.laravel.com@v0.5.0` (berdasarkan `docs/lifecycle.md`, `docs/middleware.md`, `docs/inertia.md`, dan `docs/authorization.md`) ketika dipadukan dengan `github.com/spatie/laravel-permission-go@v0.1.6` serta frontend React + SweetAlert2.

### 4.1 Diagram Alur Arsitektur

```mermaid
flowchart TD
    A["Browser / Inertia Client<br/>(Navigasi Link / Form / useForm)"] --> B["Go HTTP Kernel (main.go -> laravel.Run)<br/>Wrap web.Request, Request ID, Trusted Proxy, /up Health"]
    B --> C["Global Middleware<br/>SecurityHeaders -> TrustHosts -> HandleCORS -> SpoofMethods -> TrimStrings -> ConvertEmptyStrings"]
    C --> D{"Router Match<br/>(routes/web.go | api.go)"}
    D -- "Tidak Cocok + File ada di public/" --> E["Serve Static Asset /public"]
    D -- "Tidak Cocok + Tidak ada file" --> F["route.Fallback -> 404 (Error.tsx / JSON)"]
    D -- "Match Web Route" --> G["Web Middleware Group (bootstrap/app.go)<br/>EncryptCookies -> StartSession -> ValidateCSRFToken -> auth.Session[User] -> inertia.Middleware"]
    G --> H["Route Auth & RBAC Middleware<br/>auth.Authenticate{} -> Spatie permission.Authorize resolver<br/>(.Permissions / .Roles / .RolesOrPermissions)"]
    H -- "Guest (Belum Login)" --> I["Redirect ke named route 'login' (Web) / 401 (RBAC/API)"]
    H -- "Tidak Punya Role/Permission" --> J["403 Forbidden (Error.tsx / JSON)"]
    H -- "Lolos Middleware" --> K["Resource Handler (handlers/<resource>)<br/>1. r.Validate / r.Query / model.FromRoute / CurrentUser<br/>2. auth.Authorize (Policy record-level jika perlu)<br/>3. Direct Model Query / actions.* / services.From(r)"]
    K -- "Validation / Domain Error" --> L["web.Fail(err) / web.Invalid(field, msg)<br/>Redirect Back + errors prop (422 JSON untuk API)"]
    K -- "Mutasi Sukses (POST/PUT/PATCH/DELETE)" --> M["flash.Success/Error/Warning/Info<br/>(inertia.Flash key: success|error|warning|info)<br/>web.RedirectRoute(...) (PUT/PATCH/DELETE otomatis 302 -> 303)"]
    K -- "Tampilkan Halaman (GET)" --> N["inertia.Render('Resource/Page', props)<br/>Gabung Global Share (name, auth.user, auth.permissions, flash)"]
    N --> O{"Request Type?"}
    O -- "Initial Full Load" --> P["Render views/app.html (inertia.Root + Vite bundle)"]
    O -- "Inertia XHR Visit" --> Q["JSON Payload {component, props, url, version, flash}"]
    P --> R["React Page + Layout + SweetAlert2<br/>Render UI, cek auth/can props UX, tampilkan toast/confirm"]
    Q --> R
```

### 4.2 Penjelasan Tahap demi Tahap

1. **Inisialisasi Startup (`main.go` -> `bootstrap/app.go`)**:
   - `main.go` memanggil `laravel.Run(bootstrap.Options())`.
   - Saat aplikasi dibangun, `bootstrap.Options()` memuat konfigurasi `.env`, mendaftarkan paket pada `Packages` (tempat `permission.New()` dari `github.com/spatie/laravel-permission-go@v0.1.6` mendaftarkan migrasi dan utilitasnya), mendaftarkan `Drivers` (`mysql.Driver`), `Migrations`, `Seeders`, `Commands`, `Schedule`, `Listeners`, `Jobs`, `Routes`, `Middleware`, dan membangun `services.New` sekali untuk dibagikan aman secara konkuren ke seluruh request.
2. **Kernel & Global Middleware**:
   - Request masuk ke kernel HTTP Laravel Go, dibungkus menjadi `*web.Request` (yang sekaligus mengimplementasikan `context.Context`), diberikan `Request ID`, divalidasi `X-Forwarded-*` jika berasal dari trusted proxy, dan diproses melalui `/up` jika health check.
   - Global middleware menjalankan `SecurityHeaders`, `TrustHosts`, `HandleCORS`, `SpoofMethods` (mendukung spoofing `_method` form HTML), `TrimStrings` (kecuali password), dan `ConvertEmptyStrings` (string kosong diubah menjadi `nil` untuk input pointer nullable).
3. **Web Middleware Group & Inertia Share (`bootstrap/app.go`)**:
   - Untuk rute dalam `routes/web.go`, grup `web` menjalankan `EncryptCookies` -> `StartSession` -> `ValidateCSRFToken` -> `auth.Session[models.User]{}` -> `inertia.Middleware{Share: share, ErrorPage: "Error"}`.
   - Fungsi `share(r *web.Request)` menginjeksi prop global ke setiap respons Inertia, misalnya `name`, `status`, `auth.user` (dari `models.CurrentUser(r)`), dan daftar hak akses/peran ringkas pengguna agar UI React dapat menyembunyikan tombol yang tidak berhak diakses.
   - Rute dalam `routes/api.go` berawalan `/api`, bersifat stateless tanpa session/CSRF/Inertia, dan selalu mengembalikan respons error JSON.
4. **Otorisasi Lapis Ganda: Spatie Permission Middleware + Policy Record-Level**:
   - **Lapis 1 (Route/Feature-level RBAC via Spatie)**: Rute terproteksi memasang `auth.Authenticate{}` diikuti middleware dari `permission.Authorize(resolver)` (yang memetakan `models.CurrentUser(r)` ke `*permission.Subject{Type: "user", ID: ..., Guard: "web"}`), lalu memeriksa `.Permissions(...)`, `.Roles(...)`, atau `.RolesOrPermissions(...)`. Pengunjung tanpa sesi ditolak (`401` atau redirect login tergantung guard/Urutan `auth.Authenticate{}`), sedangkan user tanpa izin ditolak dengan `403`.
   - **Lapis 2 (Record-level Policy via `go.laravel.com/auth`)**: Ketika hak akses bergantung pada kepemilikan atau isolasi tenant atas record tertentu (misal hanya pemilik post atau admin yang boleh mengubah post), handler memanggil `auth.Authorize(r, policies.UpdatePost(&post))` atau method `Authorize` pada form struct sebelum `r.Validate` memvalidasi field. Untuk menyembunyikan keberadaan data lintas-tenant, policy mengembalikan `auth.DenyAsNotFound()` (HTTP `404`) alih-alih `403`.
5. **Handler, Action, Service, dan Query Model (Tanpa Repository Spekulatif)**:
   - Handler berada di `handlers/<resource>/<resource>.go` dan hanya berisi aksi CRUD standar (`Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`). Aksi non-CRUD dipecah menjadi sub-resource handler tersendiri (misalnya `handlers/userroles` atau `handlers/publishedposts`).
   - Handler melakukan 4 langkah ringkas: baca/validasi input (`r.Validate[Form]()` atau `r.Query[Filter]()`), cek otorisasi record jika ada, eksekusi operasi via query model langsung (`model.Query[T]()`, `model.Create`, `model.Save`) atau fungsi domain `actions.<Verb>(r, ...)` / `services.From(r)`, lalu kembalikan `*web.Response`.
   - Catatan penyelarasan penting: Istilah "Service/Repository" pada arsitektur klasik diterjemahkan di ekosistem `go.laravel.com` menjadi **`actions/`** (fungsi bisnis domain murni) + **`services/`** (klien eksternal stateless seperti mailer/payment/storage SDK) + **query langsung `go.laravel.com/model`**. Pola ini menghindari abstraksi berlebih sesuai instruksi eksplisit `AGENTS.md` dan `/ponytail-audit`.
6. **Respons Inertia, Flash, dan Redirect**:
   - Untuk request `GET`, handler memanggil `inertia.Render("Resource/Page", inertia.Props{...})` atau `inertia.RenderPage(PageStruct{...})` agar prop tervalidasi pada waktu kompilasi Go. Data berat dapat dibungkus dengan `inertia.Defer(...)`.
   - Untuk mutasi (`POST`, `PUT`, `PATCH`, `DELETE`), kegagalan validasi dikembalikan lewat `web.Fail(err)` atau `web.Invalid(field, msg)`, yang otomatis mengalihkan kembali ke halaman sebelumnya beserta objek `errors`. Jika sukses, handler memanggil helper `flash.Success(r, ...)` (atau `flash.Error`/`flash.Warning`/`flash.Info` yang membungkus `inertia.Flash(r, "success" | "error" | "warning" | "info", ...)`) dan mengembalikan `web.RedirectRoute(...)`. Middleware Inertia otomatis mengubah status `302` menjadi `303` untuk `PUT`/`PATCH`/`DELETE`.
7. **Render React Page & Interaksi SweetAlert2**:
   - `resources/js/app.tsx` (`createInertiaApp`) me-resolve halaman di `resources/js/pages/**/*.tsx`.
   - Layout global membaca `usePage().flash` untuk memicu toast SweetAlert2 secara otomatis pasca-redirect, serta memvalidasi tipe payload flash sebelum dirender.
   - Seluruh aksi destruktif atau butuh konfirmasi di React wajib memanggil helper dialog konfirmasi SweetAlert2 sebelum mengirimkan request `router.delete(...)` / `useForm().delete(...)` ke backend.

---

## 5. Pemetaan Integrasi dengan Ekosistem `AGENTS.md` dan `.agents/`

Seluruh file di `AGENTS.md` dan `.agents/` telah dipindai dan dipetakan agar tidak terjadi benturan aturan antar layer maupun antar plugin kerja:

| Sumber Aturan / Skill | Cakupan File & Direktori | Peran dalam Arsitektur Starter Kit |
| :--- | :--- | :--- |
| `AGENTS.md` & `CLAUDE.md` | Seluruh repositori | Kontrak utama proyek: struktur package, daftar perintah verifikasi (`go test ./...`, `go vet ./...`, `gofmt -w .`, `npm run types:check`, `npm run check`, `npm run build`), larangan repository spekulatif, kewajiban baca docs terpasang. |
| `.agents/skills/writing-laravel-go-apps/SKILL.md` + `scripts/docs-path.sh` | `bootstrap/`, `routes/`, `handlers/`, `actions/`, `services/`, `support/` | Menentukan cara menemukan docs versi eksak (`go list -m -f '{{.Dir}}/docs' go.laravel.com`), konvensi handler CRUD + sub-resource, larangan package `middleware/` dan `helpers/`/`utils/`, serta penggunaan `date.Now(ctx)` dan `fmt.Errorf("...: %w", err)`. |
| `.agents/skills/database-and-models/SKILL.md` | `models/`, `database/migrations/`, `database/factories/`, `database/seeders/` | Konvensi `model.Model`, `json:"...,omitzero"`, `db:",default"`, pointer untuk kolom nullable, eager loading `.With(...)` / `WithCount(...)` (tanpa lazy load), migrasi forward-only terdaftar di `migrations.All`, dan helper bawaan (`session.CreateTable`, `cache.CreateTables`, `queue.CreateTables`). |
| `.agents/skills/validation-and-input/SKILL.md` | `handlers/`, `rules/` | Pemisahan ketat `r.Validate[T]()` / `r.Bind[T]()` (body) vs `r.Query[T]()` (query string), pointer receiver `Rules()` dengan `validation.For`, `validation.Sometimes[T]` untuk `PATCH`, `numeric.Decimal` untuk uang, larangan validasi langsung ke struct model. |
| `.agents/skills/auth-and-authorization/SKILL.md` | `models/user.go`, `policies/`, `bootstrap/app.go`, `routes/` | Implementasi `auth.Authenticatable` dengan `json:"-"` pada rahasia, `auth.Session[models.User]{}`, `models.CurrentUser(r)`, throttling login `auth.AttemptThrottled`, serta integrasi policy `auth.Ability[models.User]` berdampingan dengan middleware RBAC Spatie. |
| `.agents/skills/inertia-frontend/SKILL.md` | `resources/js/`, `resources/css/`, `resources/views/`, `bootstrap/app.go` | Standar Inertia v3 (`<Link>`, `<Form>`, `useForm`, `<Deferred>`, `usePage().flash`), Tailwind v4 `@theme` tanpa `tailwind.config.js`, pemisahan `pages/`, `layouts/`, `components/`, `types/`, serta kompatibilitas SSR. |
| `.agents/skills/queues-and-workflows/SKILL.md` | `jobs/`, `workflows/`, `events/`, `listeners/`, `commands/` | Registrasi eksplisit `jobs.All`, `workflows.All`, `listeners.All`, `commands.All`; tag `queue:"model"` pada job; workflow deterministik via `run.Do`/`run.Step`; schedule tipis memanggil job/action. |
| `.agents/skills/testing-laravel-go-apps/SKILL.md` | `tests/tests.go`, `tests/feature/` | Feature test HTTP via `tests.New(t)` (`laraveltest.RefreshDatabase`), faking subsistem (`queuetest`, `mailtest`, `eventtest`, dll.), direct test untuk job (`client.Attempt`) & schedule logic, cakupan batas 401/403/404/validation/happy-path. |
| `.agents/skills/upgrading-laravel-go/SKILL.md` | `go.mod`, seluruh codebase, `.agents/skills/` | Prosedur resmi saat menaikkan versi `go.laravel.com`: catat versi awal, update `go.mod`, baca `<docs>/upgrade.md`, migrasi berurutan per versi, sinkronkan contoh di `.agents/skills/`. |

---

## 6. Status Baseline Dokumentasi Konteks

Fondasi konteks Starter Kit (7 dokumen di `docs/context/`: `arsitektur.md`, `rules.md`, `database.md`, `backend.md`, `frontend.md`, `design.md`, dan `progress.md`) telah dikunci tanpa memodifikasi kode aplikasi apa pun selama sesi dokumentasi. Instalasi `github.com/spatie/laravel-permission-go@v0.1.6`, instalasi `sweetalert2`, pembersihan dead code `Welcome.tsx` / `artwork.tsx`, penyelarasan `.env.example`, serta implementasi fitur RBAC dan UI baru dieksekusi bertahap mengikuti urutan dependensi dan *Definition of Done* pada `docs/context/progress.md`.
