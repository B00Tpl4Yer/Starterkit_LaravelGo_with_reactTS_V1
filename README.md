# StarterKitGo_V1

Full-stack Starter Kit berbasis **Laravel for Go (`go.laravel.com v0.5.0`)**, **Spatie Permission Go (`v0.1.6`)**, **Inertia v3 + React 19 TypeScript**, **Tailwind CSS v4**, dan **SweetAlert2**.

## Tech Stack

- **Backend**: Go `1.27`, `go.laravel.com v0.5.0`, driver MariaDB/MySQL (`go.laravel.com/db/mysql`)
- **RBAC**: `github.com/spatie/laravel-permission-go v0.1.6` + policy record-level `auth.Ability[models.User]`
- **Frontend**: Inertia v3 (`@inertiajs/react ^3.8.0`), React `19.3`, TypeScript `5.9` (`strict: true`), Tailwind CSS `4.3` (CSS-first tokens Light/Dark), Vite Plus (`1.8.0`)
- **Notifikasi & Dialog**: `sweetalert2 ^11.26.28` melalui wrapper terpusat `resources/js/lib/swal.ts`

## Modul Bawaan

- Autentikasi sesi (`/login`, `/logout`, `/forgot-password`, `/reset-password/{token}`) dengan CSRF protection, throttling, dan Inertia `EncryptHistory`
- Dashboard ringkasan akun, role, dan permission aktif (`/dashboard`)
- Manajemen Pengguna CRUD + pencarian, filter role, pagination tanpa N+1, proteksi anti-self-delete & anti-eskalasi `super-admin` (`/users`)
- Manajemen Peran CRUD + matriks permission berkelompok per resource + proteksi role sistem `super-admin` & role terpakai (`/roles`)
- Daftar Permission read-only terkelompok per resource + pencarian (`/permissions`)

## Setup Proyek Baru

1. **Salin konfigurasi environment:**
   ```sh
   cp .env.example .env
   ```
2. **Isi variabel wajib di `.env`:**
   - `APP_KEY`: jalankan `go run . key:generate`
   - `DATABASE_URL`: arahkan ke database MariaDB/MySQL dengan charset `utf8mb4` dan collation `utf8mb4_unicode_ci`
   - `SEED_SUPERADMIN_NAME`, `SEED_SUPERADMIN_EMAIL`, `SEED_SUPERADMIN_PASSWORD` (wajib minimal 12 karakter di luar `local`/`testing`)
3. **Jalankan migrasi & seeder awal (idempotent):**
   ```sh
   go run . migrate
   go run . db:seed
   ```
4. **Pasang dependensi frontend & jalankan server pengembangan:**
   ```sh
   npm install
   npm run dev
   ```
   Atau jalankan backend terpisah dengan `go run . serve` setelah `npm run build`.

## Perintah Verifikasi

```sh
gofmt -w .
go vet ./...
go test -race -count=1 ./...
go build -o app .
npm run types:check
npm run check
npm run build
```

## Dokumentasi Konteks

Seluruh arsitektur, aturan keras, kontrak backend/frontend, desain sistem, dan log progres tersimpan terpusat di `docs/context/`:

| Dokumen | Fokus |
| :--- | :--- |
| [docs/context/arsitektur.md](docs/context/arsitektur.md) | Blueprint arsitektur full-stack, peta direktori, dan alur request-response |
| [docs/context/rules.md](docs/context/rules.md) | Hard constraints, konvensi penamaan, plugin workflow, dan daftar larangan |
| [docs/context/database.md](docs/context/database.md) | Standar MariaDB/MySQL, skema inti + Spatie RBAC, migrasi forward-only, dan seeder |
| [docs/context/backend.md](docs/context/backend.md) | Wiring `bootstrap/app.go`, `rbac/`, `policies/`, shared props Inertia, error handling, dan testing |
| [docs/context/frontend.md](docs/context/frontend.md) | Struktur `resources/js/`, tipe `PageProps`, `usePermission`/`<Can>`, dan wrapper SweetAlert2 |
| [docs/context/design.md](docs/context/design.md) | Sistem visual `Architectural Ledger`, token Light/Dark WCAG AA, mobile layout, dan copywriting |
| [docs/context/progress.md](docs/context/progress.md) | Rencana implementasi Fase 0-5 beserta status dan Definition of Done |
