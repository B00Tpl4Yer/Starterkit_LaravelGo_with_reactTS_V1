# Aturan Pengembangan Starter Kit (`StarterKitGo_V1`)

Dokumen ini menetapkan aturan keras (*hard constraints*), konvensi penamaan, orkestrasi plugin kerja, serta daftar larangan mutlak bagi seluruh pengembangan Starter Kit dan setiap proyek turunan yang lahir darinya. Seluruh aturan disusun berdasarkan verifikasi langsung terhadap `AGENTS.md`, seluruh file di `.agents/skills/`, `go.mod`, `package.json`, `tsconfig.json`, dan `vite.config.ts`.

---

## 1. Aturan Keras (*Hard Constraints*) Pengembangan

### 1.1 Aturan Keras Backend (Go `1.27` & `go.laravel.com v0.5.0`)

1. **Wajib Merujuk Dokumentasi Versi Terpasang**:
   - Dilarang keras menebak API Laravel for Go dari ingatan Laravel PHP, Gin, Echo, atau Fiber.
   - Sebelum menulis atau mengubah pemanggilan API kerangka kerja, jalankan `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` (saat ini mengarah ke `/Users/shabir/go/pkg/mod/go.laravel.com@v0.5.0/docs`) dan baca file dokumentasi topiknya.
2. **Registrasi Eksplisit di `bootstrap/app.go` & Registry Paket**:
   - Laravel for Go **tidak melakukan auto-discovery file**.
   - Setiap paket Go eksternal berbasis `laravel.Package` (seperti `permission.New()`) wajib didaftarkan di `Options.Packages` pada `bootstrap/app.go`.
   - Setiap migrasi baru wajib masuk ke `migrations.All` (`database/migrations/migrations.go`).
   - Setiap seeder wajib masuk ke `seeders.All` (`database/seeders/seeders.go`).
   - Setiap job, listener, workflow, dan command wajib masuk ke `jobs.All`, `listeners.All`, `workflows.All`, dan `commands.All`.
3. **Arsitektur Datar & Anti-Overengineering**:
   - Handler hanya menangani alur HTTP (validasi input, otorisasi, orkestrasi domain, respons HTTP/Inertia).
   - Logika bisnis yang dipakai ulang atau multi-langkah diletakkan di fungsi biasa pada `package actions` (menerima `context.Context` sebagai parameter pertama).
   - Dependency client eksternal yang bersifat stateful/konfiguratif diinisialisasi sekali di `services.New` (`services/services.go`), harus *goroutine-safe*, dan diakses via `services.From(ctx)`.
   - Dilarang membuat interface `Repository` atau wrapper abstrak jika operasi bisa diselesaikan langsung dengan `go.laravel.com/model` (`model.Query[T]()`, `model.Find`, `model.Create`, `model.Save`, `model.Delete`).
4. **Validasi Input & Pencegahan Mass Assignment**:
   - Seluruh body request wajib dibaca melalui struct bertag `json` dengan `r.Validate[T]()` atau `r.Bind[T]()`, dan query string melalui `r.Query[T]()` atau `r.QueryInto(&filters)`.
   - Dilarang memvalidasi langsung ke struct model (`r.Validate[models.User]()`). Gunakan struct input khusus (misal `StoreUser`, `UpdateUser`) dan salin field yang diizinkan secara eksplisit ke model.
   - Aturan validasi didefinisikan dengan pointer receiver `func (f *Form) Rules() validation.Rules` memakai `validation.For(f, rule.Field(&f.Field, ...))`.
   - Update parsial (`PATCH`) wajib menggunakan `validation.Sometimes[T]` (atau `validation.Sometimes[*T]` jika `null` diperbolehkan untuk mengosongkan nilai).
   - Nilai moneter/uang dan angka presisi desimal wajib memakai `numeric.Decimal`, bukan `float64`.
5. **Database, Model & Migrasi**:
   - Seluruh model meng-embed `model.Model`, menggunakan pointer untuk kolom nullable (`*string`, `*time.Time`), tag `db:",default"` untuk default database, serta `json:"...,omitzero"` dan tag `model:"belongs_to|has_many|has_one|belongs_to_many"` untuk relasi.
   - Relasi tidak pernah lazy-load: gunakan `.With(...)`, `.WithCount(...)`, atau `model.Related`. Pagination wajib disertai `OrderBy` deterministik (tambahkan tie-breaker unik seperti `id`).
   - Migrasi bersifat **forward-only** (tidak ada `down` / rollback). Dilarang mengubah atau mengganti nama file migrasi yang sudah dijalankan di environment bersama/produksi; buat migrasi maju baru. Gunakan satu perubahan tabel per file migrasi (karena DDL MySQL/MariaDB melakukan commit implisit).
   - Gunakan helper kerangka kerja untuk tabel infrastruktur (`session.CreateTable`, `cache.CreateTables`, `queue.CreateTables`, `feature.CreateTable`, `workflow.CreateTables`).
   - Seluruh panggilan waktu saat ini harus memakai `date.Now(ctx)` (bukan `time.Now()`) agar dapat diuji deterministik dengan `client.Travel(...)`.
6. **Keamanan & Error Handling**:
   - Field sensitif pada model (seperti `Password`, `RememberToken`, token rahasia) wajib bertag `json:"-"`.
   - Fungsi di bawah handler mengembalikan error yang dibungkus konteks dengan `fmt.Errorf("konteks: %w", err)`. Handler mengembalikan `web.Fail(err)`, `web.Invalid(field, msg)`, atau `web.Abort(status)`.
   - Dilarang melakukan interpolasi string input pengguna ke query SQL mentah; wajib gunakan parameter binding dan allow-list untuk kolom sorting dari query parameter.

### 1.2 Aturan Keras RBAC (`github.com/spatie/laravel-permission-go@v0.1.6`) & Otorisasi

1. **Dual-Layer Authorization (Route RBAC + Record Policy)**:
   - Autentikasi bukan otorisasi, dan validasi bukan otorisasi.
   - **Layer 1 (Route/Action Permission)**: Setiap rute atau grup rute terproteksi wajib dilindungi `auth.Authenticate{}` bersama middleware dari `github.com/spatie/laravel-permission-go@v0.1.6` (`permission.Authorize(resolver)` dengan `.Permissions(...)`, `.Roles(...)`, atau `.RolesOrPermissions(...)`).
   - **Layer 2 (Record-Level / Tenant Isolation)**: Apabila akses bergantung pada kepemilikan record atau batas tenant, handler atau struct `Authorize` wajib memanggil `auth.Authorize(r, policies.<Ability>(&record))`. Policy yang mengimpor `app/rbac` wajib ditempatkan di `policies/<model>.go` (`app/policies`) agar bebas *import cycle* antara `app/models` dan `app/rbac`; policy sederhana yang tidak bergantung pada `app/rbac` boleh diletakkan di `models/<model>.go` atau `policies/<model>.go`. Kembalikan `auth.DenyAsNotFound()` (HTTP `404`) jika keberadaan record dari tenant/pengguna lain harus disembunyikan.
2. **Satu Sumber Kebenaran Subject & Guard**:
   - Resolver `permission.Authorize` wajib mengambil user dari sesi terautentikasi (`models.CurrentUser(r)`) secara konsisten dengan guard `"web"` dan tipe subject `"user"` (atau sesuai registrasi model di paket permission).
   - Jika memakai multi-team / scoped context pada proyek turunan, middleware penentuan team wajib berjalan **sebelum** middleware otorisasi Spatie dan menyisipkan context team via `permission.WithTeam(...)`.
3. **Frontend RBAC Hanya Bersifat UX**:
   - Mengirimkan prop `auth.permissions`, `auth.roles`, atau `can.*` melalui `inertia.Middleware` (`Share`) atau handler hanya bertujuan menyembunyikan/menonaktifkan elemen UI yang tidak relevan.
   - Kontrol UI tersebut **bukan** mekanisme keamanan dan tidak pernah menggantikan middleware/policy di sisi Go.

### 1.3 Aturan Keras Frontend (Inertia v3 + React 19 + TypeScript 5.9 + Tailwind CSS v4 + SweetAlert2)

1. **TypeScript Ketat (`tsconfig.json` & `vite.config.ts`)**:
   - `tsconfig.json` mewajibkan `"strict": true` dan `"noEmit": true`.
   - `vite.config.ts` mengaktifkan `lint.options: { denyWarnings: true, typeAware: true, typeCheck: true }`.
   - Setiap komponen halaman di `resources/js/pages/` wajib mengetikkan props-nya secara eksplisit selaras dengan payload `inertia.Props` / `inertia.Page` dari Go. Relasi `omitzero` nullable diketikkan sebagai `relasi?: Tipe | null`.
2. **Kontrak Navigasi, Form & Props Inertia**:
   - Navigasi internal wajib memakai `<Link>` dari `@inertiajs/react` (untuk mutasi tautan langsung gunakan `<Link href="..." method="post" as="button">`, sedangkan tombol Keluar/Logout pada `AppLayout` wajib meminta konfirmasi SweetAlert2 melalui `swal.confirm` lalu `router.post('/logout')`).
   - Pengiriman form wajib memakai komponen `<Form>` dari `@inertiajs/react`, atau `useForm` jika membutuhkan kontrol state terprogram.
   - Props `inertia.Defer` wajib dibungkus `<Deferred data="..." fallback={...}>` agar state awal `undefined` ditangani dengan loading skeleton yang jelas.
   - Nilai `usePage().flash` diketik aman (lakukan type guard, misal memeriksa bentuk string/objek toast sebelum diproses).
   - Jika SSR diaktifkan (`INERTIA_SSR=true`), render awal server dan klien harus deterministik (hindari `Date.now()` / `Math.random()` langsung saat render awal).
3. **Tailwind CSS v4 Only**:
   - Konfigurasi tema/token hanya melalui `resources/css/app.css` dengan `@import 'tailwindcss';` dan `@theme { ... }`.
   - Gunakan utilitas v4 modern (`bg-blue-500/50`, `shrink-*`, `grow-*`, `gap-*`) dan hindari utilitas v3 yang deprecated.
4. **SweetAlert2 sebagai Standar Tunggal Feedback & Konfirmasi**:
   - Seluruh notifikasi alert, toast sukses/gagal/peringatan (termasuk pembaca flash Inertia via `<FlashMessage>`), serta dialog konfirmasi aksi sensitif/destruktif (hapus data, logout, ubah status kritis) wajib melalui modul pembungkus terpusat `resources/js/lib/swal.ts` berbasis `sweetalert2`.
   - Konfirmasi aksi destruktif harus menunggu hasil `isConfirmed` sebelum memicu `router.delete` / `router.post` / `useForm`.

### 1.4 Aturan Keras Environment, Database & Build

1. **Konsistensi Driver & `.env`**:
   - Seluruh pembacaan environment variable dipusatkan di `bootstrap/app.go` atau `services.New(env, app)`. Dilarang memanggil `os.Getenv` langsung di dalam handler, action, atau model.
   - Pastikan skema `DATABASE_URL` di `.env` dan `.env.example` selalu selaras dengan driver yang didaftarkan pada `bootstrap/app.go` (`mysql.Driver` mendukung `mysql://` dan `mariadb://`).
2. **Database Testing Terisolasi**:
   - `tests/tests.go` wajib mempertahankan `laraveltest.RefreshDatabase` dan `laraveltest.Env(...)` terisolasi. Pengujian harus menguji perilaku HTTP, DB aktual (test DB), side effects (fakes), dan boundary otorisasi (`401`, `403`, `404`, validation `422`/redirect error, happy path).

---

## 2. Konvensi Penamaan (*Naming Conventions*)

| Kategori | Konvensi Standar | Contoh Benar | Contoh Salah |
| :--- | :--- | :--- | :--- |
| **Package Go** | Huruf kecil semua, tanpa underscore (`_`), tanpa camelCase, singkat sesuai domain | `handlers/posts`, `handlers/publishedposts`, `handlers/userroles` | `handlers/published_posts`, `handlers/PostHandler`, `utils` |
| **File Go (Handler/Model/Action)** | `snake_case.go` sesuai nama domain/resource; folder flat di bawah parent-nya | `handlers/posts/posts.go`, `models/post.go`, `actions/posts.go` | `handlers/posts/PostController.go`, `models/PostModel.go` |
| **Action Handler** | Maksimal 7 aksi CRUD standar: `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy` | `posts.Index`, `posts.Store`, `userroles.Update` | `posts.PublishPost`, `posts.DoExport` (buat sub-resource baru!) |
| **Tipe, Fungsi & Variabel Go** | Type = kata benda domain (`PascalCase`); Operasi = kata kerja (`PublishPost`); Predikat = `Is`/`Has`/`Can`/`Should` | `StorePost`, `SendWelcomeEmail`, `IsActive`, `HasRole` | `ProcessData`, `PostMgr`, `HandleStuff` |
| **Policy (`auth.Ability`)** | `<Action><Model>` di `policies/<model>.go` (wajib bila memakai `app/rbac`, mencegah import cycle); policy sederhana tanpa `app/rbac` boleh di `models/<model>.go` | `ViewAnyPost`, `CreatePost`, `UpdateUser`, `DeleteUser` | `CheckPost`, `CanUserEdit` |
| **Route URI & Name** | URI jamak kebab-case `/resource/{param}`; Nama route dot-case `<resource>.<action>` | `GET /users/{user}` -> `.Name("users.show")`; `POST /users` -> `.Name("users.store")` | `/getUsers`, `.Name("show_user")` |
| **File Migrasi** | `YYYY_MM_DD_HHMMSS_<aksi>_<tabel>_table.go` dan fungsi unexported `camelCase` didaftarkan ke `migrations.All` | `2026_12_24_100000_create_posts_table.go` (`createPostsTable`) | `migration1.go`, lupa menambah ke `migrations.All` |
| **Komponen & Halaman React** | `PascalCase.tsx`; path halaman di `resources/js/pages/` cocok 1:1 dengan argumen `inertia.Render` | `inertia.Render("Users/Index", ...)` -> `resources/js/pages/Users/Index.tsx` | `pages/users/index.tsx`, `pages/UsersPage.tsx` |
| **Helper, Hooks & Types TS** | Hooks `useXxx.ts`, utilitas/lib `camelCase.ts` atau `kebab-case.ts`, tipe bersama di `resources/js/types/` | `resources/js/lib/swal.ts`, `resources/js/types/inertia.d.ts`, `resources/js/types/index.ts`, `resources/js/hooks/usePermission.ts` | `resources/js/Utils.ts`, tipe halaman tunggal ditaruh di `types/global.ts` |
| **Variabel & Prop JSON** | Go struct tag `json:"snake_case"` pada model DB atau `camelCase` konsisten pada DTO/Inertia props (sesuai kontrak `inertia.md`) | `email_verified_at` (dari `models.User`) atau `canUpdate` (prop Inertia) | Campur aduk tidak konsisten tanpa tag `json` |
| **Git Commit** | Format Conventional Commits ringkas dalam imperative mood: `<type>(<scope>): <ringkasan>` | `feat(rbac): wire spatie permission middleware`, `docs(context): add arsitektur and rules` | `update files`, `fix bug`, `wip 123` |

---

## 3. Aturan Integrasi Plugin & Workflow Kerja

Starter Kit ini bekerja di dalam ekosistem multi-plugin AI coding agent. Agar plugin tidak saling bertabrakan, prioritas eksekusi dan batasan masing-masing plugin diatur secara eksplisit sebagai berikut:

### 3.1 Prioritas Proses: Superpowers (`brainstorming`, `writing-plans`, `test-driven-development`, `systematic-debugging`, `verification-before-completion`)

1. **Skill Proses Berjalan Lebih Dulu**:
   - Pekerjaan fitur/desain baru wajib melewati `brainstorming` -> persetujuan rancangan -> `writing-plans` sebelum menyentuh kode implementasi.
   - Bug atau kegagalan test wajib diinvestigasi dengan `systematic-debugging` sebelum membuat patch.
2. **TDD & Iron Law Penyelesaian**:
   - Implementasi fitur/perbaikan perilaku mengikuti siklus Red-Green-Refactor (`test-driven-development`).
   - Dilarang keras menyatakan pekerjaan selesai, lulus test, atau bersih tanpa menjalankan perintah verifikasi lengkap secara segar (`verification-before-completion`) dan membaca output riilnya.

### 3.2 Disiplin Minimalisme: Ponytail (`ponytail-audit`, `ponytail-review`, `ponytail`)

1. **Prinsip Ponytail yang Berlaku**:
   - Terapkan YAGNI (*You Aren't Gonna Need It*), utamakan standard library Go / API bawaan `go.laravel.com` / React / Inertia sebelum menambah dependensi baru, hapus *dead code*, dan cegah abstraksi spekulatif.
   - Jalankan `ponytail-audit` untuk memindai pemborosan di level repositori dan `ponytail-review` untuk mengaudit diff sebelum merge.
2. **Pencegahan Konflik Aturan Legacy PHP pada Global `ponytail/SKILL.md`**:
   - File global `~/.gemini/config/plugins/ponytail/skills/ponytail/SKILL.md` memuat instruksi tambahan dari proyek PHP sebelumnya (misalnya `declare(strict_types=1);`, Laravel 13 PHP Attributes `#[Fillable]`, tema paksa *Dark Glassmorphism*, serta field domain `nomor_wa`/`Google Socialite`).
   - **ATURAN KERAS**: Untuk repositori `StarterKitGo_V1` dan turunannya, **abaikan seluruh aturan PHP 8.3/Laravel 13 dan tema estetika hardcoded dari file global tersebut**. Yang diadopsi dari Ponytail hanyalah disiplin anti-overengineering (YAGNI, stdlib, native, shrink, delete) agar selaras 100% dengan `AGENTS.md` dan `antislop`.

### 3.3 Kualitas UI/UX & Kode: Anti-Slop (`antislop`, `antislop-ui`, `antislop-human`, `antislop-layoutmobile`, `antislop-copywriting`, `antislop-code`)

1. **Arah Desain Wajib Sebelum Membangun UI (`R-37`)**:
   - `docs/context/design.md` bertindak sebagai sumber arah visual resmi (`DESIGN.md`) untuk Starter Kit ini dengan arah **"Architectural Ledger"** dan dial **`ENERGY 1 / RHYTHM 2 / MOTION 1`**.
   - Sebelum membuat halaman UI nyata di luar cakupan `design.md` atau proyek turunan baru, tanyakan mode penggunaan (`DURING` vs `AFTER`) dan pastikan arahan brand/visual (termasuk dial `ENERGY / RHYTHM / MOTION`) tersedia. Jika tidak ada arahan dan tidak bisa bertanya, UI hanya boleh berstatus *"draft without direction"* (`ENERGY 1 / RHYTHM 1 / MOTION 1`), bukan rilis final.
2. **Hard Gate UI & Aksesibilitas**:
   - Kontras teks WCAG AA minimal `4.5:1` teks normal dan `3:1` teks besar (`R-25`), indikator fokus keyboard terlihat di semua elemen interaktif (`R-32`, dilarang `outline: none` tanpa pengganti), target sentuh minimal `44x44px` dengan layout responsif bebas horizontal overflow di mobile (`R-03`).
   - Setiap tampilan data wajib memiliki minimal **3 state nyata**: Empty State (dengan sebab & aksi berikutnya), Loading State, dan Error State (`R-27`).
   - Seluruh elemen interaktif wajib benar-benar berfungsi (`R-26`), bebas tautan mati (`R-24`), bebas statistik/testimoni/klaim palsu (`R-17`, `R-18`, `R-36`, `R-38`), dan bebas karakter em dash (`—`) dalam copy UI (`R-02`).
3. **Anti-Slop Komentar Kode (`antislop-code`)**:
   - Selaras dengan `AGENTS.md`: dilarang menulis komentar dekoratif (`// === SECTION ===`), narasi langkah (`// Step 1...`), komentar yang mengulang kode, atau emoji pada komentar. Komentar hanya ditulis 1 baris (maksimal 2 baris jika memuat fakta baru) untuk menjelaskan **alasan non-obvious (*why*)**.
4. **Delivery Gate Wajib**:
   - Setiap pekerjaan UI ditutup dengan laporan Delivery Gate PASS/FAIL berbasis bukti nyata (build bersih + verifikasi klik/interaksi per elemen pada desktop dan mobile, `R-35`).

### 3.4 Efisiensi Konteks & Komunikasi: Caveman (`caveman`, `caveman-explore`, `caveman-review`, `caveman-commit`)

1. **Efisiensi Eksplorasi & Chat**:
   - Gunakan pola `caveman-explore` (`path:START-END`) saat melokalisasi kode di repositori besar agar token konteks tetap hemat.
   - Jika pengguna mengaktifkan mode `/caveman` untuk chat, jawab ringkas tanpa basa-basi namun **tanpa menghilangkan satu pun fakta teknis, nama simbol, path file, atau hasil verifikasi**.
2. **Pengecualian untuk Artefak & Dokumentasi Teknis**:
   - File dokumentasi proyek (seperti `docs/context/*.md` atau spec desain) tetap ditulis dalam bahasa teknis yang lengkap, presisi, dan terstruktur jika diminta oleh pengguna.

---

## 4. Daftar Larangan Tegas (*Strictly Forbidden*)

Pelanggaran terhadap daftar berikut harus langsung ditolak saat code review atau verifikasi:

1. **DILARANG `any` liar di TypeScript**:
   - Dilarang memakai `any`, `as any`, atau `@ts-ignore` / `@ts-expect-error` tanpa alasan teknis terdokumentasi. Gunakan tipe eksplisit, generics, `unknown` dengan type narrowing, dan pertahankan `npm run types:check` + `npm run check` bebas error dan warning.
2. **DILARANG `alert()`, `confirm()`, dan `prompt()` browser native**:
   - Seluruh notifikasi alert, toast, dan dialog konfirmasi di React wajib menggunakan wrapper terpusat **SweetAlert2**.
3. **DILARANG bypass pengecekan permission Spatie & Policy**:
   - Dilarang mengakses resource/aksi terproteksi tanpa middleware `auth.Authenticate{}` + middleware `github.com/spatie/laravel-permission-go@v0.1.6` yang relevan, maupun melewatkan `auth.Authorize` pada level kepemilikan record. Dilarang mengandalkan penyembunyian tombol di UI React sebagai pengganti proteksi server.
4. **DILARANG hardcode kredensial, secret, atau key sensitif**:
   - Dilarang menaruh password database, API key, `APP_KEY`, secret OAuth, token bot, atau string koneksi kredensial produksi di file Go, TS, HTML, test fixture produksi, maupun dokumen konteks. Gunakan `.env` (yang terdaftar di `.gitignore`) dan baca melalui `config.Env` di `services.New` / `bootstrap/app.go`.
5. **DILARANG mengklaim selesai tanpa verifikasi aktual**:
   - Dilarang menyatakan "sudah berjalan", "semua test lolos", "build aman", atau "sudah diverifikasi" tanpa menjalankan langsung perintah terkait pasca-perubahan terakhir (`go vet ./...`, `go test -race ./...`, `npm run types:check`, `npm run check`, `npm run build`) dan memeriksa output riilnya.
6. **DILARANG validasi langsung ke struct Model (`r.Validate[models.User]()`)**:
   - Wajib melalui struct input terpisah untuk mencegah *mass assignment*.
7. **DILARANG interpolasi raw SQL dan lazy-load relasi**:
   - Selalu gunakan query builder / parameter binding, allow-list kolom sort, dan eager loading `.With(...)`.
8. **DILARANG memakai `time.Now()` pada logika bisnis/model/handler Go**:
   - Wajib memakai `date.Now(ctx)` agar konsisten dengan kontrol waktu saat pengujian.
9. **DILARANG membuat file `tailwind.config.js` atau memakai utilitas Tailwind v3 yang usang**:
   - Seluruh konfigurasi Tailwind v4 tinggal di `resources/css/app.css`.
10. **DILARANG memakai tag `<a>` untuk navigasi internal atau `<form>` HTML mentah**:
    - Gunakan `<Link>` dan `<Form>` / `useForm` dari `@inertiajs/react`. Tag `<a>` hanya boleh dipakai untuk tautan eksternal penuh (misal OAuth redirect keluar domain atau unduhan non-Inertia).
11. **DILARANG membuat package `app/middleware/`, `app/helpers/`, `app/utils/`, `app/common/`, atau layer `repository/` spekulatif**:
    - Memicu tabrakan import dengan `go.laravel.com/middleware` dan melanggar desain idiomatik Laravel for Go.
12. **DILARANG mengedit file migrasi yang sudah dijalankan atau menambahkan `down` migration**:
    - Seluruh perubahan skema lanjutan wajib memakai file migrasi maju baru yang terdaftar di `database/migrations/migrations.go`.

---

## 5. Matriks Keselarasan dengan `AGENTS.md` dan `.agents/`

Tabel berikut memastikan 100% keselarasan tanpa konflik antara aturan pada Starter Kit (`rules.md`) dan aturan bawaan repositori:

| Aturan di `rules.md` | Sumber di `AGENTS.md` & `.agents/` | Status Keselarasan |
| :--- | :--- | :--- |
| Larangan layer `repository/` & wrapper spekulatif; pakai `handlers/` -> `actions/` / `services/` -> `models/` | `AGENTS.md` ("Conventions") & `writing-laravel-go-apps` ("Code Philosophy") | **Selaras Penuh** |
| Larangan package `middleware/` & `helpers/`/`utils/`/`common/` | `writing-laravel-go-apps` ("Where Things Live") | **Selaras Penuh** |
| 7 aksi CRUD standar + sub-resource handler untuk aksi non-CRUD | `AGENTS.md` & `writing-laravel-go-apps` ("Resource-Oriented, Lean Handlers") | **Selaras Penuh** |
| Dual-layer auth (`spatie/laravel-permission-go` di rute + `auth.Ability` di model/policy) | `auth-and-authorization` + Requirement RBAC Starter Kit | **Selaras & Saling Melengkapi** |
| Larangan `r.Validate[models.X]()`, wajib `numeric.Decimal`, `Sometimes[T]`, `r.Query[T]()` | `validation-and-input` ("Core Rules & Footguns") | **Selaras Penuh** |
| Migrasi forward-only + wajib registrasi manual di `migrations.All` / `jobs.All` / `listeners.All` / `commands.All` | `database-and-models` & `queues-and-workflows` | **Selaras Penuh** |
| `<Link>`, `<Form>`/`useForm`, `<Deferred>`, Tailwind v4 `@theme` tanpa `tailwind.config.js` | `inertia-frontend` ("React, Inertia v3 & Tailwind v4 Conventions") | **Selaras Penuh** |
| Pembungkus SweetAlert2 untuk toast/konfirmasi (membaca `usePage().flash`) | `inertia-frontend` ("Flash data") + Requirement SweetAlert2 Starter Kit | **Selaras & Memperluas Pola Flash** |
| Feature test HTTP `tests.New(t)` dengan `RefreshDatabase` + subsystem fakes + boundary 401/403/404/validation | `AGENTS.md` & `testing-laravel-go-apps` | **Selaras Penuh** |
| Verifikasi aktual wajib sebelum klaim selesai (`go vet`, `go test -race`, `npm run types:check`, `npm run check`, `npm run build`) | `AGENTS.md` ("Commands") + `verification-before-completion` + `antislop` (`R-35`) | **Selaras Penuh** |
| Pengecualian eksplisit terhadap aturan PHP/Dark Glassmorphism dari global `ponytail/SKILL.md` | `AGENTS.md` & `antislop` (`R-37` & `R-21`) | **Konflik Dicegah Secara Eksplisit** |
