# Standar Database, Skema Inti & Migrasi (`StarterKitGo_V1`)

Dokumen ini menetapkan spesifikasi teknis database untuk **Starter Kit Laravel for Go (`go.laravel.com v0.5.0`) + Spatie Permission Go (`github.com/spatie/laravel-permission-go@v0.1.6`)**. Seluruh ketentuan disusun dari verifikasi aktual terhadap `go.mod`, `bootstrap/app.go`, `database/migrations/`, `.env`, `.env.example`, serta kode sumber resmi `go.laravel.com@v0.5.0` (`db/mysql`, `schema`, `session`, `cache`, `queue`, `model`).

---

## 1. Konvensi Mesin Database, Koneksi, Charset & Strategi Migrasi

### 1.1 Mesin Database & Registrasi Driver

1. **Mesin Utama Starter Kit**: **MariaDB (10.11+ / 11.x) atau MySQL (8.0+ / 8.4+)** dengan storage engine **InnoDB**.
2. **Driver Terdaftar di `bootstrap/app.go`**:
   - Menggunakan driver resmi `go.laravel.com/db/mysql` (`mysql.Driver`) yang dibangun di atas `github.com/go-sql-driver/mysql v1.10.1`.
   - Terdaftar secara eksplisit pada `Options()` di `bootstrap/app.go`:
     ```go
     Drivers: []db.Driver{mysql.Driver},
     ```
   - Berdasarkan implementasi `mysql.Driver` (`Schemes() []string{"mysql", "mariadb"}`), satu driver ini melayani dua skema koneksi sekaligus (`mysql://` dan `mariadb://`), namun membedakan `db.Dialect` (`db.MySQL` vs `db.MariaDB`) agar query builder dan schema builder menghasilkan sintaks SQL yang presisi untuk masing-masing mesin.
3. **Portabilitas Proyek Turunan**:
   - Seluruh definisi tabel wajib menggunakan `go.laravel.com/schema` (bukan DDL mentah spesifik vendor), sehingga apabila sebuah proyek turunan beralih ke PostgreSQL (`go.laravel.com/db/postgres`) atau SQLite (`go.laravel.com/db/sqlite`), migrasi tetap berjalan tanpa penulisan ulang. Jika sebuah migrasi terpaksa memakai `db.Exec`, wajib melakukan percabangan eksplisit berbasis `db.From(ctx).Dialect()`.

### 1.2 Konfigurasi Koneksi (`DATABASE_URL` & Environment)

1. **Format `DATABASE_URL` Standar**:
   - Untuk server **MariaDB** (termasuk XAMPP lokal), wajib menggunakan skema `mariadb://`:
     ```ini
     DATABASE_URL=mariadb://username:password@127.0.0.1:3306/StarterKitGo?charset=utf8mb4&collation=utf8mb4_unicode_ci
     ```
   - Untuk server **MySQL** murni, gunakan skema `mysql://`:
     ```ini
     DATABASE_URL=mysql://username:password@127.0.0.1:3306/StarterKitGo?charset=utf8mb4&collation=utf8mb4_unicode_ci
     ```
   - **Status Rekonsiliasi (Fase 0 selesai)**: `.env.example` sudah diselaraskan ke `DATABASE_URL=mariadb://root@127.0.0.1:3306/starterkit_go?charset=utf8mb4&collation=utf8mb4_unicode_ci` (tanpa kredensial nyata) dan memuat placeholder `SEED_SUPERADMIN_NAME`, `SEED_SUPERADMIN_EMAIL`, `SEED_SUPERADMIN_PASSWORD`. `.env` lokal pengembang tetap memakai nama database miliknya sendiri (contoh `StarterKitGo`).
   - **Catatan Nama Database di macOS/XAMPP**: MariaDB pada filesystem case-insensitive menyimpan nama schema dalam huruf kecil (`StarterKitGo` tercatat sebagai `starterkitgo` di `information_schema`). Jalankan `ALTER DATABASE <nama> CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;` pada database lokal yang dibuat otomatis oleh `migrate` karena server XAMPP default memakai `utf8mb4_general_ci`, lalu bangun ulang tabel dengan `go run . migrate:fresh` (hanya `APP_ENV=local`) agar seluruh tabel mewarisi `utf8mb4_unicode_ci`.
2. **Parameter Otomatis `mysql.Driver`**:
   - Saat membuka koneksi, `go.laravel.com/db/mysql` secara otomatis menginjeksi parameter DSN berikut:
     - `parseTime=true` (memetakan kolom `DATETIME` / `TIMESTAMP` langsung ke `time.Time` Go).
     - `loc=UTC` dan `time_zone='+00:00'` (seluruh sesi koneksi dan penyimpanan timestamp berjalan dalam zona waktu UTC).
     - `clientFoundRows=true` (operasi `UPDATE` menghitung baris yang cocok, konsisten dengan perilaku PostgreSQL dan SQLite).
     - Default dial `timeout=10s` apabila tidak ditentukan di query URL.
3. **Read Replica & Sticky Sessions (Produksi Berskala Besar)**:
   - Mendukung pemisahan baca/tulis melalui `.env` tanpa mengubah kode query:
     ```ini
     DB_READ_HOSTS=10.0.1.11:3306,10.0.1.12:3306
     DB_STICKY=true
     ```
   - Dengan `DB_STICKY=true`, request yang baru saja melakukan operasi tulis dalam siklus yang sama otomatis membaca dari koneksi utama (*primary*) untuk mencegah *stale read* akibat jeda replikasi.

### 1.3 Standar Charset & Collation

1. **Level Database**:
   - Setiap database proyek wajib dibuat dengan:
     ```sql
     CREATE DATABASE StarterKitGo CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
     ```
2. **Level Tabel & Blueprint**:
   - Engine wajib `InnoDB` (mendukung transaksi ACID, row-level locking, dan foreign key constraints).
   - Charset wajib `utf8mb4` (mendukung penuh karakter Unicode 4-byte) dengan collation standar `utf8mb4_unicode_ci` (atau `utf8mb4_0900_ai_ci` khusus proyek yang dikunci pada MySQL 8.0+ murni tanpa MariaDB; untuk kompatibilitas lintas MariaDB + MySQL, **gunakan `utf8mb4_unicode_ci`**).
   - Pada `schema.Create`, opsi tabel eksplisit dapat ditetapkan bila server database belum disetel default ke `utf8mb4`:
     ```go
     table.Engine("InnoDB")
     table.Charset("utf8mb4")
     table.Collation("utf8mb4_unicode_ci")
     ```

### 1.4 Strategi Migrasi (`go run . migrate`)

1. **Perintah Eksekusi Standar**:
   - Menjalankan migrasi tertunda: `go run . migrate` (atau `laravel migrate` bila CLI terpasang).
   - Mengecek status migrasi: `go run . migrate:status`.
   - Membuat file migrasi baru: `go run . make:migration <nama_snake_case>` (otomatis membuat file bertanggal UTC di `database/migrations/` sekaligus mendaftarkannya ke slice `migrations.All` di `database/migrations/migrations.go`).
   - Memadatkan (*squash*) migrasi lama ke `database/schema/`: `go run . schema:dump`.
2. **Aturan Forward-Only (Tanpa `down` / Rollback)**:
   - Laravel for Go **hanya mendukung migrasi maju (*forward-only*)**. Tidak ada fungsi `down` maupun perintah `migrate:rollback`.
   - Begitu sebuah migrasi sudah dijalankan di branch bersama, staging, atau produksi, file dan atribut `Name` pada `migrations.All` **dilarang keras diedit atau diganti namanya**. Pembatalan atau perubahan kolom wajib ditulis sebagai migrasi maju baru (`schema.Alter`).
   - Selama pengembangan fitur di mesin lokal *sebelum* kode di-push/deploy, developer boleh menyempurnakan file migrasi baru dan membangun ulang database lokal dengan `go run . migrate:fresh` (hanya di `APP_ENV=local`).
3. **Aturan Satu Tabel per File Migrasi (Mitigasi Implicit Commit MySQL/MariaDB)**:
   - Meskipun Laravel for Go membungkus setiap migrasi dalam transaksi pada `ctx`, MySQL dan MariaDB melakukan *implicit commit* setiap kali mengeksekusi DDL (`CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`).
   - Oleh karena itu, **satu file migrasi hanya boleh memodifikasi satu tabel aplikasi** (kecuali helper internal framework seperti `cache.CreateTables` / `queue.CreateTables`). Jika terjadi kegagalan, status tabel tidak tertinggal setengah jadi tanpa tercatat di tabel `migrations`.
4. **Migrasi Tabel Besar Tanpa Downtime**:
   - Pada tabel produksi berkapasitas besar di MySQL/MariaDB, gunakan modifier `.Instant()` untuk penambahan/penghapusan kolom metadata dan `.Lock(schema.LockNone)` pada pembuatan index agar tidak memblokir trafik baca/tulis:
     ```go
     return schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
         table.String("trace_id").Length(64).Nullable().Instant()
         table.Index("trace_id").Lock(schema.LockNone)
     })
     ```

---

## 2. Standar Desain Tabel Starter Kit

### 2.1 Primary Key

1. **Default Standar (`BIGINT UNSIGNED AUTO_INCREMENT`)**:
   - Gunakan `table.ID()` pada migrasi dan `ID int64` (`json:"id"`) pada struct model Go.
   - Tipe integer 64-bit terurut memberikan lokalitas B-Tree InnoDB terbaik (clustered index sequential insert), ukuran foreign key ringkas (8 byte), dan kompatibilitas penuh dengan `model.FromRoute[T](r)`.
   - Catatan presisi JavaScript: Selama ID berada di bawah `9007199254740991` (`Number.MAX_SAFE_INTEGER`), angka aman sebagai `number` di TypeScript. Apabila proyek turunan memakai Snowflake 64-bit ID eksternal yang melebihi batas tersebut, aktifkan `PreserveBigIntegers: true` pada `inertia.Middleware`.
2. **Alternatif UUID v7 / ULID (Hanya Berdasarkan Kebutuhan Domain)**:
   - Sesuai prinsip YAGNI Ponytail, jangan memakai UUID di seluruh tabel secara default.
   - Jika entitas publik membutuhkan identifier non-sekuensial (misal invoice publik atau dokumen eksternal), gunakan **UUID v7** (`table.UUID("id").Primary()` dengan field `ID uuid.UUID` di Go, atau `table.ULID("id").Primary()` dengan `ID string` bertag `db:",ulid"`). UUID v7 tetap berurutan berdasarkan waktu sehingga tidak merusak performa index B-Tree InnoDB seperti UUID v4 acak.

### 2.2 Timestamps & Tipe Waktu

1. **Kolom Audit Waktu Wajib**:
   - Setiap tabel entitas domain wajib memanggil `table.Timestamps()` yang menghasilkan kolom `created_at` dan `updated_at` (disimpan dalam UTC).
   - Pada struct model Go, petakan sebagai nilai `time.Time` (`CreatedAt time.Time`, `UpdatedAt time.Time`), sedangkan kolom timestamp opsional seperti `email_verified_at` atau `published_at` wajib memakai `.Nullable()` di skema dan pointer `*time.Time` di Go.
2. **Sumber Waktu Tunggal**:
   - Seluruh pengisian timestamp dari kode Go wajib menggunakan `date.Now(ctx)` dari `go.laravel.com/date` (dilarang `time.Now()`), sehingga fitur *time travel* pengujian (`client.Travel`, `client.Freeze`) bekerja akurat.

### 2.3 Kebijakan Soft Delete (Kontrak Eksplisit `go.laravel.com v0.5.0`)

1. **Selektivitas YAGNI**:
   - Soft delete (`table.SoftDeletes()`, menghasilkan kolom `deleted_at` nullable) **hanya dipasang pada tabel yang memiliki kewajiban audit historis atau fitur pemulihan (*restore*)**, seperti data transaksi finansial atau dokumen legal. Tabel pivot, sesi, log, dan master sederhana menggunakan *hard delete*.
2. **Perbedaan Penting dari Laravel PHP (Tanpa Magic Global Scope)**:
   - Di `go.laravel.com v0.5.0`, `go.laravel.com/model` **tidak menyembunyikan baris `deleted_at IS NOT NULL` secara diam-diam**. Pemanggilan `model.Delete(ctx, &record)` melakukan *hard delete* `DELETE FROM ...`.
   - Untuk model yang mengadopsi soft delete, standar Starter Kit mewajibkan pola eksplisit berikut pada file modelnya:
     ```go
     // Field pada struct model
     DeletedAt *time.Time `json:"deleted_at,omitzero"`

     // Query Scope eksplisit
     func Active[T any](q *model.Builder[T]) *model.Builder[T] {
         return q.WhereNull("deleted_at")
     }

     func OnlyTrashed[T any](q *model.Builder[T]) *model.Builder[T] {
         return q.WhereNotNull("deleted_at")
     }
     ```
   - Operasi soft delete dijalankan melalui `model.Update(ctx, &record, db.Values{"deleted_at": date.Now(ctx)})`, dan operasi *restore* melalui `model.Update(ctx, &record, db.Values{"deleted_at": nil})`.
   - **Perhatian Unique Constraint**: Jika tabel ber-soft-delete memiliki kolom unik (misal `code` atau `slug`), pertimbangkan apakah penghapusan lunak mengizinkan pembuatan ulang nilai yang sama sebelum memilih `table.Unique(...)`.

### 2.4 Foreign Key & Integritas Referensial

1. **Deklarasi Standar**:
   - Gunakan `table.ForeignID("<singular>_id").Constrained()` untuk relasi ke `id` tabel referensi.
   - Modifier kolom seperti `.Nullable()` **wajib ditulis sebelum** `.Constrained()` atau `.References(...)`, karena method constraint mengembalikan objek foreign key, bukan objek kolom:
     ```go
     table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
     ```
2. **Pemilihan Aksi `ON DELETE` Eksplisit (Dilarang Tanpa Pertimbangan)**:
   - `CascadeOnDelete()`: Untuk data anak atau tabel pivot yang siklus hidupnya sepenuhnya dimiliki induk (contoh: `role_has_permissions`, `model_has_roles`, item detail keranjang).
   - `RestrictOnDelete()`: Untuk entitas transaksi/keuangan yang melarang penghapusan induk selama masih memiliki riwayat anak (contoh: melarang hapus kategori/akun yang memiliki jurnal transaksi).
   - `NullOnDelete()` (bersama `.Nullable()`): Untuk referensi opsional seperti `approved_by` atau `updated_by` yang mengarah ke `users.id`.
3. **Konvensi Nama Constraint**:
   - Mengikuti standar otomatis `{table}_{columns}_foreign` (contoh: `posts_user_id_foreign`).

### 2.5 Strategi Indexing

1. **Aturan Penamaan**:
   - Mengikuti format otomatis `{table}_{columns}_{kind}` (`users_email_unique`, `sessions_user_id_index`). Jika gabungan nama kolom membuat nama index melampaui batas 64 karakter di MySQL/MariaDB, berikan nama ringkas eksplisit dengan `.Name("...")`.
2. **Kewajiban Pemasangan Index**:
   - Semua kolom yang dipakai pada klausa `WHERE` berfrekuensi tinggi (misal `status`, `email`, `slug`, `last_activity`, `expiration`).
   - Semua kolom foreign key (`table.ForeignID(...).Constrained()` di MySQL/MariaDB otomatis menyiapkan index pendukung FK; bila memakai `ForeignID` tanpa constraint seperti `sessions.user_id`, wajib tambahkan `.Index()` secara eksplisit).
   - Semua kombinasi filter + urutan halaman (*composite index* mengikuti aturan *leftmost prefix*: kolom kesetaraan `=` di depan, diikuti kolom rentang / `ORDER BY`, dan diakhiri tie-breaker `id` bila diperlukan).
   - Kolom relasi polimorfik wajib dibuat dengan `table.Morphs("nama")` (atau index komposit `(model_id, model_type)` seperti pada tabel pivot Spatie) agar pencarian polimorfik tidak pernah melakukan *full table scan*.

---

## 3. Dokumentasi Skema Inti Starter Kit

### 3.1 Diagram Relasi Entitas Inti (ERD)

```mermaid
erDiagram
    users {
        bigint id PK
        varchar name
        varchar email UK
        datetime email_verified_at
        varchar password
        varchar remember_token
        datetime created_at
        datetime updated_at
    }

    sessions {
        varchar id PK
        bigint user_id "Nullable, Indexed"
        varchar ip_address "Length 45, Nullable"
        text user_agent "Nullable"
        longtext payload
        datetime last_activity "Indexed"
    }

    login_attempts {
        char attempt_key PK "Length 64, SHA-256(email|ip_network)"
        int attempts "Unsigned, Default 0"
        datetime locked_until "Nullable, Indexed"
        datetime last_attempt_at "Indexed"
    }

    roles {
        bigint id PK
        varchar name "191"
        varchar guard_name "64, default web"
        varchar team_id "64, default empty string"
    }

    permissions {
        bigint id PK
        varchar name "191"
        varchar guard_name "64, default web"
    }

    model_has_roles {
        bigint role_id PK,FK
        varchar model_type PK "100, morph alias: user"
        varchar model_id PK "191, string user.ID"
        varchar guard_name PK
        varchar team_id PK "Default empty string"
    }

    model_has_permissions {
        bigint permission_id PK,FK
        varchar model_type PK "100, morph alias: user"
        varchar model_id PK "191, string user.ID"
        varchar guard_name PK
        varchar team_id PK "Default empty string"
    }

    role_has_permissions {
        bigint permission_id PK,FK
        bigint role_id PK,FK
    }

    users ||--o{ sessions : "memiliki sesi aktif (logical user_id)"
    users ||--o{ model_has_roles : "polymorphic (model_type='user', model_id)"
    users ||--o{ model_has_permissions : "polymorphic (model_type='user', model_id)"
    roles ||--o{ model_has_roles : "role_id (CASCADE)"
    permissions ||--o{ model_has_permissions : "permission_id (CASCADE)"
    roles ||--o{ role_has_permissions : "role_id (CASCADE)"
    permissions ||--o{ role_has_permissions : "permission_id (CASCADE)"
```

### 3.2 Tabel Autentikasi & Infrastruktur Bawaan (`database/migrations/`)

Kelima migrasi berikut terdaftar di `database/migrations/migrations.go`:

#### A. Tabel `users` (`0001_01_01_000000_create_users_table.go`)
Menyimpan identitas kredensial utama pengguna aplikasi.

| Kolom | Tipe Blueprint / SQL MariaDB | Nullable | Index / Constraint | Pemetaan Field `models.User` |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `table.ID()` (`BIGINT UNSIGNED AUTO_INCREMENT`) | Tidak | `PRIMARY KEY` | `ID int64` (`json:"id"`) |
| `name` | `table.String("name")` (`VARCHAR(255)`) | Tidak | - | `Name string` (`json:"name"`) |
| `email` | `table.String("email").Unique()` (`VARCHAR(255)`) | Tidak | `UNIQUE (users_email_unique)` | `Email string` (`json:"email"`) |
| `email_verified_at` | `table.Timestamp("email_verified_at").Nullable()` (`DATETIME`) | Ya | - | `EmailVerifiedAt *time.Time` (`json:"email_verified_at"`) |
| `password` | `table.String("password")` (`VARCHAR(255)`) | Tidak | - (Hash Bcrypt 12 rounds) | `Password string` (**`json:"-"`**) |
| `remember_token` | `table.RememberToken()` (`VARCHAR(100)`) | Ya | - | `RememberToken *string` (**`json:"-"`**) |
| `created_at` | `table.Timestamps()` (`DATETIME`) | Ya | - | `CreatedAt time.Time` (`json:"created_at"`) |
| `updated_at` | `table.Timestamps()` (`DATETIME`) | Ya | - | `UpdatedAt time.Time` (`json:"updated_at"`) |

> **Status `models/user.go` (Fase 1 selesai)**: `models.User` sudah meng-embed `model.Model`, memiliki relasi `Roles []permission.Role` dan `Permissions []permission.Permission` (`json:"...,omitzero"` dan `model:"morph_to_many,name=model,table=model_has_roles|model_has_permissions,related_column=role_id|permission_id"`), method `PermissionGuard() string` yang mengembalikan `"web"`, dan `MailAddress() mail.Address` untuk reset password.

#### B. Tabel `sessions` (`0001_01_01_000001_create_sessions_table.go` -> `session.CreateTable`)
Digunakan oleh `SESSION_DRIVER=database` dan middleware `auth.Session[models.User]{}`.

| Kolom | Tipe Blueprint (`go.laravel.com/session`) | Nullable | Index / Constraint | Keterangan Teknis |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `String("id").Primary()` (`VARCHAR(255)`) | Tidak | `PRIMARY KEY` | ID sesi acak kriptografis |
| `user_id` | `ForeignID("user_id").Nullable().Index()` (`BIGINT UNSIGNED`) | Ya | `INDEX` (tanpa FK keras) | Terisi ID user saat login; `NULL` untuk sesi tamu |
| `ip_address` | `String("ip_address").Length(45).Nullable()` | Ya | - | Mendukung penuh IPv4 & IPv6 |
| `user_agent` | `Text("user_agent").Nullable()` | Ya | - | Identitas browser perangkat aktif |
| `payload` | `LongText("payload")` | Tidak | - | Data sesi JSON (termasuk flash & CSRF token) |
| `last_activity` | `Timestamp("last_activity").Index()` (`DATETIME`) | Tidak | `INDEX` | Waktu aktivitas terakhir UTC (dibersihkan otomatis oleh session lottery 2/100 request) |

#### C. Penyimpanan Token Reset Password & Tabel `cache` (`0001_01_01_000002_create_cache_table.go` -> `cache.CreateTables`)
Berbeda dari Laravel PHP yang memakai tabel `password_reset_tokens`, **`go.laravel.com/auth` menyimpan token reset password langsung di default Cache Store** (`CACHE_STORE=database` di `.env`):
- **`cache`**: `key` (`VARCHAR(255) PK`), `value` (`MEDIUMTEXT`), `expiration` (`DATETIME INDEX`).
- **`cache_locks`**: `key` (`VARCHAR(255) PK`), `owner` (`VARCHAR(255)`), `expiration` (`DATETIME INDEX`), digunakan juga untuk atomic lock & rate-limiter (`auth.AttemptThrottled`).

#### D. Tabel Antrean Pekerjaan (`0001_01_01_000003_create_jobs_table.go` -> `queue.CreateTables`)
Digunakan oleh `QUEUE_CONNECTION=database` (termasuk pengiriman email reset password & verifikasi):
- **`jobs`**: `id` (`BIGINT PK`), `queue` (`VARCHAR`), `payload` (`LONGTEXT`), `attempts` (`INT DEFAULT 0`), `reserved_at` (`DATETIME NULL`), `available_at` (`DATETIME`), `created_at` (`DATETIME`), index `(queue, id)`.
- **`failed_jobs`**: `id` (`BIGINT PK`), `job_id` (`VARCHAR(36) UNIQUE`), `connection`, `queue`, `payload`, `error`, `failed_at`, index `(connection, queue, failed_at)`.
- **`job_batches`** & **`job_batch_jobs`**: Pelacakan eksekusi batch job paralel.

#### E. Tabel Pelacak Percobaan Login & Lockout (`2026_12_25_000000_create_login_attempts_table.go`)
Menyimpan counter percobaan login gagal dan masa blokir persisten (tahan restart server) untuk aturan **gagal 6x = blokir 60 menit** (`actions/login_lockout.go`):

| Kolom | Tipe Blueprint / SQL MariaDB | Nullable | Index / Constraint | Keterangan Teknis |
| :--- | :--- | :--- | :--- | :--- |
| `attempt_key` | `Char("attempt_key").Length(64).Primary()` (`CHAR(64)`) | Tidak | `PRIMARY KEY` | SHA-256 hex dari `lowercase(ascii(trim(email))) + "\|" + r.IPNetwork()` (tanpa menyimpan PII email mentah) |
| `attempts` | `Integer("attempts").Unsigned().Default(0)` (`INT UNSIGNED`) | Tidak | - | Jumlah percobaan login gagal beruntun (`0..6`) |
| `locked_until` | `Timestamp("locked_until").Nullable().Index()` (`DATETIME`) | Ya | `INDEX` | Batas waktu blokir UTC (`now + 60 menit` saat kegagalan ke-6); `NULL` jika tidak terkunci |
| `last_attempt_at` | `Timestamp("last_attempt_at").Index()` (`DATETIME`) | Tidak | `INDEX` | Waktu percobaan gagal terakhir (UTC via `date.Now(ctx)`) |

- **Integritas Konkurensi**: Pembaruan counter menggunakan `db.TransactionValueWithAttempts(ctx, 3, ...)` + `InsertOrIgnore` + `LockForUpdate()` pada primary key `attempt_key` (InnoDB row-level lock) agar aman terhadap *race condition*.
- **Reset Otomatis**: Baris dihapus (counter kembali `0`) segera saat login berhasil atau ketika masa blokir 60 menit berakhir.

#### F. Tabel Pelacak Migrasi Internal (`migrations`)
Dibuat otomatis oleh `go run . migrate` pada eksekusi pertama untuk mencatat `Name` setiap migrasi yang sudah diterapkan secara berurutan.

### 3.3 Skema RBAC Bawaan `github.com/spatie/laravel-permission-go@v0.1.6`

Ketika `permission.New(...)` didaftarkan pada `Options.Packages` di `bootstrap/app.go`, paket secara otomatis menyuntikkan migrasi bawaannya (`2026_12_02_000000_create_permission_tables`) ke siklus `go run . migrate`. **Dilarang menulis ulang migrasi kelima tabel ini secara manual di `database/migrations/`** agar tidak terjadi duplikasi skema.

Starter Kit ini menggunakan **Skema Native Go** bawaan `laravel-permission-go` (bukan mode kompatibilitas warisan `PHPTables`, kecuali proyek turunan secara khusus berbagi database dengan aplikasi Laravel PHP lama):

Skema di bawah ini diverifikasi langsung terhadap `schema.go` dan `models.go` pada `v0.1.6` serta hasil `go run . migrate` di MariaDB. **Mode native Go tidak membuat kolom `created_at` maupun `updated_at`** pada `roles` dan `permissions` (struct `permission.Role` hanya memiliki `ID`, `Name`, `GuardName`, `TeamID`; `permission.Permission` hanya `ID`, `Name`, `GuardName`).

1. **Tabel `roles`**:
   - `id`: `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`.
   - `name`: `VARCHAR(191) NOT NULL` (contoh: `super-admin`, `admin`, `user`).
   - `guard_name`: `VARCHAR(64) NOT NULL` (standar Starter Kit: `"web"`).
   - `team_id`: `VARCHAR(64) NOT NULL DEFAULT ''` (string kosong untuk role global; menyiapkan dukungan multi-team tanpa migrasi tambahan).
   - **Constraint**: `UNIQUE (name, guard_name, team_id)`.
2. **Tabel `permissions`**:
   - `id`: `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`.
   - `name`: `VARCHAR(191) NOT NULL` (format `<resource>.<action>`, contoh: `users.view`, `roles.update`).
   - `guard_name`: `VARCHAR(64) NOT NULL` (standar Starter Kit: `"web"`).
   - **Constraint**: `UNIQUE (name, guard_name)`.
3. **Tabel Pivot `role_has_permissions`**:
   - `role_id`: `BIGINT UNSIGNED NOT NULL` -> Foreign Key ke `roles.id` (`ON DELETE CASCADE`).
   - `permission_id`: `BIGINT UNSIGNED NOT NULL` -> Foreign Key ke `permissions.id` (`ON DELETE CASCADE`).
   - **Constraint**: `PRIMARY KEY (role_id, permission_id)`.
4. **Tabel Pivot Polimorfik `model_has_roles`**:
   - `role_id`: `BIGINT UNSIGNED NOT NULL` -> Foreign Key ke `roles.id` (`ON DELETE CASCADE`).
   - `model_type`: `VARCHAR(100) NOT NULL`, wajib berisi morph alias kanonis `"user"` (hasil `model.MorphName[models.User]()`).
   - `model_id`: `VARCHAR(191) NOT NULL`, disimpan sebagai string (`strconv.FormatInt(user.ID, 10)`), sehingga skema kompatibel untuk `int64` maupun `UUID`/`ULID`.
   - `guard_name`: `VARCHAR(64) NOT NULL` (`"web"`).
   - `team_id`: `VARCHAR(64) NOT NULL DEFAULT ''`.
   - **Constraint & Index**: `PRIMARY KEY (role_id, model_type, model_id, guard_name, team_id)` dan index lookup `model_has_roles_model_subject_index (model_type, model_id, guard_name, team_id)`.
5. **Tabel Pivot Polimorfik `model_has_permissions`**:
   - `permission_id`: `BIGINT UNSIGNED NOT NULL` -> Foreign Key ke `permissions.id` (`ON DELETE CASCADE`).
   - `model_type`, `model_id`, `guard_name`, `team_id`: tipe dan makna identik dengan `model_has_roles`.
   - **Constraint & Index**: `PRIMARY KEY (permission_id, model_type, model_id, guard_name, team_id)` dan index lookup `model_has_permissions_model_subject_index (model_type, model_id, guard_name, team_id)`.

> **Deviasi Terdokumentasi dari Migrasi Bawaan Paket**: Migrasi bawaan `v0.1.6` menamai index lookup pivot `{table}_model_type_model_id_guard_name_team_id_index`. Untuk `model_has_permissions` nama itu 66 karakter dan ditolak MariaDB/MySQL (`Error 1059: Identifier name ... is too long`, batas 64 karakter), sehingga `go run . migrate` dan `laraveltest.RefreshDatabase` gagal. `rbac.Configure` karena itu mengisi `c.Migrate = migrateTables(*c)` yang membuat lima tabel dengan kolom, tipe, primary key, dan foreign key identik, hanya nama index lookup yang diperpendek menjadi `{table}_model_subject_index`. Nama migrasi tetap `2026_12_02_000000_create_permission_tables`. Jika versi paket berikutnya memperbaiki nama index ini, hapus `migrateTables` dan `c.Migrate` dari `rbac/rbac.go` pada database baru.

> **Catatan Interoperabilitas PHP (Opsional Khusus Migrasi Legacy)**: Jika proyek turunan harus menumpang pada tabel database yang sudah telanjur dibuat oleh aplikasi Laravel PHP (`spatie/laravel-permission`), barulah konfigurasi `permission.WithModels(permission.PHPModels(), permission.PHPTables, ...)` dengan `c.Migrate = func(context.Context) error { return nil }` digunakan. Untuk seluruh proyek baru dari Starter Kit ini, gunakan skema native `permission.New(...)` di atas.

---

## 4. Standar Seeder Awal & Aturan Keamanan Data

### 4.1 Standar Seeder Awal Idempotent (`database/seeders/`)

Seluruh seeder didaftarkan secara berurutan di `database/seeders/seeders.go` (`var All = []laravel.Seeder{...}`) dengan `WithoutEvents: true` dan dijalankan via `go run . db:seed`.

#### A. Matriks Default Roles & Permissions Starter Kit (Guard `"web"`)

| Role | Peruntukan | Grant Permission di Database |
| :--- | :--- | :--- |
| `super-admin` | Pemilik sistem tertinggi | Bypass seluruh pengecekan `permission.Can` melalui `Config.Before` + opsional disinkronkan seluruh permission |
| `admin` | Administrator operasional | `dashboard.view`, `users.view`, `users.create`, `users.update`, `users.delete`, `roles.view`, `permissions.view` |
| `user` | Pengguna standar terdaftar | `dashboard.view` |

Daftar lengkap permission inti Starter Kit:
- `dashboard.view`
- `users.view`, `users.create`, `users.update`, `users.delete`
- `roles.view`, `roles.create`, `roles.update`, `roles.delete`
- `permissions.view`

#### B. Aturan Idempotensi Seeder (Aman Dijalankan Berulang Kali)
Setiap fungsi seeder **wajib idempotent** (menjalankan `go run . db:seed` berkali-kali tidak boleh melempar duplicate key error atau menggandakan data):

1. **Seeding Roles & Permissions (`rbac` seeder, `database/seeders/rbac.go`)**:
   - Gunakan registrar `reg := permission.From(ctx)` dengan `reg.FindOrCreateRole(ctx, name, rbac.GuardWeb)` dan `reg.FindOrCreatePermission(ctx, name, rbac.GuardWeb)` agar pembuatan bersifat idempotent sekaligus membersihkan cache permission paket.
   - Daftar bawaan diambil dari `rbac.Roles()`, `rbac.AllPermissions()`, `rbac.AdminPermissions()`, dan `rbac.UserPermissions()` sehingga nama tidak diduplikasi sebagai string di seeder.
   - Pemetaan role ke permission memakai `reg.GivePermissionToRole(ctx, role, rbac.GuardWeb, perms...)` (hanya menambah grant yang belum ada). Seeder sengaja **tidak** memakai `SyncRolePermissions` agar grant tambahan hasil kustomisasi lewat Role Management tidak terhapus setiap kali `db:seed` dijalankan ulang.
   - Hasil yang diverifikasi pada MariaDB setelah `go run . db:seed` dijalankan dua kali: `roles` = 3, `permissions` = 10, `role_has_permissions` = 8 (admin 7 + user 1), tanpa error duplikasi.
2. **Seeding Akun Super-Admin (`super-admin` seeder, `database/seeders/super_admin.go`)**:
   - Dilarang menulis kredensial produksi hardcoded di file `.go`.
   - Variabel `SEED_SUPERADMIN_NAME`, `SEED_SUPERADMIN_EMAIL`, dan `SEED_SUPERADMIN_PASSWORD` dibaca **sekali** di `services.New` (`services.Services.SuperAdminSeed`) dan diakses seeder lewat `services.From(ctx).SuperAdminSeed`. Seeder tidak memanggil `os.Getenv`. `laraveltest.Env(...)` ikut menimpa nilai ini pada test.
   - Pada `APP_ENV=local` atau `APP_ENV=testing`, nilai kosong memakai fallback pengembangan: nama `Super Admin`, email `admin@example.com`, password `password`.
   - Pada `APP_ENV` selain itu (`staging`, `production`, atau tidak diset), seeder **mengembalikan error** jika `SEED_SUPERADMIN_EMAIL` kosong atau `SEED_SUPERADMIN_PASSWORD` kurang dari 12 karakter. Pesan error menyebut nama variabelnya, `db:seed` berhenti dengan exit code non-nol, dan tidak ada user yang dibuat.
   - Seeder memanggil `laravel.CallSeeder(ctx, "rbac")` lebih dulu, mengubah password menjadi bcrypt lewat `hash.Make(ctx, password)`, lalu `model.FirstOrCreate[models.User](ctx, db.Values{"email": email}, db.Values{"name": ..., "password": hashed, "email_verified_at": date.Now(ctx)})`, dan `permission.AssignRole(ctx, &admin, rbac.RoleSuperAdmin)`. Eksekusi berulang tidak mengubah user yang sudah ada dan tidak menggandakan baris `model_has_roles`.
3. **Urutan Eksekusi di `seeders.All`**:
   ```go
   var All = []laravel.Seeder{
       {Name: "rbac", Run: seedRBAC, WithoutEvents: true},
       {Name: "super-admin", Run: seedSuperAdmin, WithoutEvents: true},
       {Name: "database", Run: seedDatabase, WithoutEvents: true},
   }
   ```
   Seeder `database` memanggil `laravel.CallSeeder(ctx, "rbac")` dan `laravel.CallSeeder(ctx, "super-admin")`. Di dalam pengujian (`tests/tests.go`), `laraveltest.SeedOnce("rbac")` sudah ditambahkan berdampingan dengan `laraveltest.RefreshDatabase` sehingga baseline 3 role dan 10 permission tersedia di seluruh test tanpa seeding berulang. Test yang membutuhkan super-admin memanggil `client.Seed("super-admin")`.

### 4.2 Pencegahan N+1 Query & Optimasi Akses Data

1. **Desain Bebas Lazy-Loading**:
   - `go.laravel.com/model` tidak pernah menjalankan query tersembunyi saat field struct relasi diakses. Field relasi yang belum dimuat akan bernilai `nil` / slice kosong (`record.RelationLoaded("roles") == false`).
2. **Kewajiban Eager Loading & Agregasi SQL**:
   - Saat menampilkan daftar data beserta relasinya (misalnya daftar user dengan daftar role-nya pada halaman `Users/Index`), wajib memuat relasi di awal dalam 1 batch menggunakan `.With("roles")`:
     ```go
     users, err := model.Query[models.User]().
         With("roles").
         OrderByDesc("created_at").
         OrderByDesc("id").
         Paginate(r, r.Page(15))
     ```
   - Jika halaman hanya membutuhkan jumlah item terkait, gunakan `.WithCount("<relasi>")` pada model yang mendeklarasikan relasi tersebut (bukan memuat seluruh slice model). Khusus untuk menghitung jumlah user per role pada halaman `Roles/Index`, karena struct bawaan `permission.Role` tidak mendeklarasikan tag relasi `users` secara default, jalankan satu query agregat `GROUP BY role_id` pada `db.Table("model_has_roles")` di luar loop (dilarang menghitung per baris di dalam perulangan).
   - Jika model sudah telanjur berada di memori dan relasi belum termuat, gunakan `model.LoadManyMissing(ctx, users, "roles")` di luar loop, **dilarang keras** memanggil query database atau `permission.For(ctx, u)` satu per satu di dalam perulangan `for _, u := range users`.
   - Saat memuat relasi `roles` atau `permissions` milik satu user, gunakan relasi ber-scope agar guard dan team ikut difilter: `grants, err := permission.For(ctx, &user)` lalu `model.LoadWhere(ctx, &user, "roles", grants.RoleScope(ctx))`. Untuk daftar user, gunakan `.With("roles")` bila seluruh role sudah dalam guard `"web"` tanpa team, atau `WithWhere("roles", scope)` bila perlu menyaring. `grants.DirectPermissionScope(ctx)` berlaku sama untuk relasi `permissions`.
3. **Pagination Deterministik & Batas Memori**:
   - Setiap endpoint daftar data wajib dibatasi dengan `.Paginate(...)` atau `.CursorPaginate(...)` dan disertai `.OrderBy(...)` yang menyertakan kolom unik (`id`) sebagai *tie-breaker*.
   - Pemrosesan data ribuan baris di job/command wajib memakai `.Chunk(ctx, 500, ...)` agar penggunaan RAM tetap datar.

### 4.3 Pencegahan Migrasi Destruktif & Aturan Keamanan Data

1. **Larangan Mutlak Perintah Destruktif di Produksi**:
   - Dilarang menjalankan `migrate:fresh` atau menghapus database di luar `APP_ENV=local` / `testing`. Jangan pernah melewati pengaman produksi dengan flag `--force` untuk perintah destruktif.
2. **Prosedur Wajib Sebelum Migrasi Perubahan/Penghapusan Skema Produksi**:
   - **Langkah 1 (Backup Terverifikasi)**: Wajib mengambil backup snapshot atau `mariadb-dump --single-transaction --routines --triggers` dan memverifikasi ukuran/integritas file dump sebelum mengeksekusi `go run . migrate --force` di produksi.
   - **Langkah 2 (Pola Expand-Migrate-Contract)**: Untuk menghapus atau mengganti nama kolom/tabel yang sedang dipakai aplikasi live, pisahkan dalam minimal 2 rilis:
     - *Rilis A (Expand)*: Tambahkan kolom baru nullable/default, sesuaikan kode Go agar tidak lagi bergantung pada kolom lama.
     - *Rilis B (Contract)*: Setelah Rilis A stabil dan terbackup, barulah jalankan migrasi baru yang memanggil `table.DropColumn(...)`.
3. **Perlindungan SQL Injection, Mass Assignment & Data Sensitif**:
   - Dilarang menyambung input user ke `db.Raw(...)` atau `db.Query(...)` dengan `fmt.Sprintf` / `+`; gunakan placeholder `?` terikat parameter.
   - Kolom `OrderBy` yang dipilih dari query string frontend wajib melewati *allow-list* map/switch di Go sebelum diteruskan ke query builder.
   - Kolom rahasia bisnis di database (misal API token pihak ketiga milik user) wajib dienkripsi transparan memakai `crypt.Encrypted[string]` (`go.laravel.com/crypt`) dengan tag `json:"-"`, sedangkan password user wajib di-hash satu arah memakai `hash.Make` (`BCRYPT_ROUNDS=12` di produksi, `4` di `tests/tests.go`).
