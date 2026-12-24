# Standar Frontend React TypeScript, Inertia v3 & SweetAlert2 (`StarterKitGo_V1`)

Dokumen ini menetapkan arsitektur frontend, kontrak TypeScript ketat, integrasi Inertia v3 (`@inertiajs/react ^3.8.0`), kontrol tampilan RBAC, serta standar pembungkus **SweetAlert2** untuk Starter Kit. Seluruh struktur dan tipe diselaraskan 1-banding-1 dengan kontrak backend pada `docs/context/backend.md`, konfigurasi aktual (`package.json`, `tsconfig.json`, `vite.config.ts`, `resources/views/app.html`, `resources/css/app.css`, `resources/js/app.tsx`), serta definisi tipe terpasang pada `node_modules/@inertiajs/core` dan `node_modules/@inertiajs/react`.

---

## 1. Arsitektur Folder React TypeScript (`resources/js/`)

### 1.1 Penyelarasan Penamaan Direktori dengan Template & Sistem Berkas

Berdasarkan pemeriksaan aktual pada `resources/views/app.html` (`{{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}`), `.agents/skills/inertia-frontend/SKILL.md`, dan `node_modules/@inertiajs/vite`, seluruh direktori kategori di bawah `resources/js/` menggunakan **huruf kecil (`lowercase`)** agar aman di sistem berkas *case-sensitive* Linux maupun macOS saat produksi dan SSR, sementara file komponen/halaman di dalamnya menggunakan **`PascalCase.tsx`**.

Pemetaan direktori konseptual ke struktur fisik aktual proyek adalah sebagai berikut:

```text
resources/js/
├── app.tsx                          # Entry point createInertiaApp (progress bar, global flash/error hook)
├── types/                           # [Konseptual: Types/] Kontrak TypeScript global & module augmentation
│   ├── inertia.d.ts                 # Deklarasi @inertiajs/core (InertiaConfig: sharedPageProps & flashDataType)
│   ├── index.ts                     # Tipe PageProps<T>, Paginated<T>, PaginationLink, HttpErrorPayload
│   └── models.ts                    # Tipe domain bersama (UserRow, RoleItem, PermissionItem)
├── lib/                             # [Konseptual: Utils/ terfokus] Utilitas klien fokus tunggal (bukan catch-all)
│   ├── swal.ts                      # Pembungkus terpusat SweetAlert2 (toast & dialog konfirmasi)
│   ├── format.ts                    # Formatter tanggal/waktu (Intl.DateTimeFormat) & getInitials
│   └── permissions.ts               # Helper pengelompokan permission per resource (dipakai RoleForm & Permissions/Index)
├── hooks/                           # [Konseptual: Hooks/] Custom React hooks reusable
│   ├── usePermission.ts             # Helper RBAC UI (can, canAny, canAll, hasRole, isSuperAdmin)
│   └── useTheme.ts                  # Manajemen preferensi tema Light/Dark SSR-safe (useSyncExternalStore)
├── components/                      # Komponen UI reusable terbagi menurut tanggung jawab
│   ├── ui/                          # [Konseptual: Components/UI/] Primitif antarmuka (Button, Input, PasswordInput, Select, Badge, Card, DataTable, Pagination, ThemeToggle)
│   ├── feedback/                    # [Konseptual: Components/Feedback/] State & umpan balik (EmptyState, LoadingSkeleton, ErrorState, FieldError, FlashMessage)
│   ├── icons/                       # Ikon SVG geometris 1.5px stroke square/miter (ArchitecturalIcons.tsx)
│   ├── auth/                        # Kontrol tampilan akses (Can.tsx)
│   ├── roles/                       # Form reusable Role + matriks permission (RoleForm.tsx)
│   └── users/                       # Form reusable User + penetapan role (UserForm.tsx)
├── layouts/                         # [Konseptual: Layouts/] Layout persisten halaman
│   ├── AppLayout.tsx                # Shell operasional (Sidebar responsif + Profil Saya, Topbar, FlashMessage, SkipLink, Konfirmasi Logout)
│   └── AuthLayout.tsx               # Shell halaman autentikasi (Login, Register, Forgot/Reset Password) + FlashMessage
└── pages/                           # [Konseptual: Pages/] Komponen halaman 1:1 dengan inertia.Render("...")
    ├── Welcome.tsx                  # Halaman publik awal selaras design system Architectural Ledger (CTA Masuk & Daftar Akun)
    ├── Error.tsx                    # Halaman error HTTP (403, 404, 500)
    ├── Dashboard.tsx                # Halaman ringkasan pasca-login
    ├── Auth/
    │   ├── Login.tsx
    │   ├── Register.tsx
    │   ├── ForgotPassword.tsx
    │   └── ResetPassword.tsx
    ├── Profile/
    │   └── Edit.tsx                 # Update profil & ganti kata sandi mandiri (dua useForm + error bag terpisah)
    ├── Users/
    │   ├── Index.tsx
    │   ├── Create.tsx
    │   └── Edit.tsx
    ├── Roles/
    │   ├── Index.tsx
    │   ├── Create.tsx
    │   └── Edit.tsx
    └── Permissions/
        └── Index.tsx
```

**Catatan Disiplin Folder (Anti-Overengineering & Anti-Dead-Code)**:
1. Tipe TypeScript yang hanya dipakai satu halaman (misalnya `EditUserForm` di `pages/Users/Edit.tsx`) **tetap berada di file halaman tersebut**, bukan dipindah ke `types/`.
2. Utilitas berada di `lib/<domain>.ts` dengan tanggung jawab spesifik. Dilarang membuat file penampung acak bernama `Utils.ts` atau `helpers.ts`.
3. Path alias `@/*` di `tsconfig.json` menunjuk ke `./resources/js/*` (contoh: `import { swal } from '@/lib/swal'`).
4. Pada fase implementasi awal, hapus `resources/js/welcome/artwork.tsx` serta helper mati (`TimelineDot`, `ArrowIcon`, `LaravelWordmark`) di `resources/js/pages/Welcome.tsx` sesuai temuan audit `ponytail-audit` Sesi 1.

---

## 2. Standar TypeScript Ketat & Sinkronisasi Kontrak dengan `backend.md`

### 2.1 Konfigurasi TypeScript & Linter Aktif

1. `tsconfig.json` mengaktifkan `"strict": true`, `"noEmit": true`, `"isolatedModules": true`, dan `"forceConsistentCasingInFileNames": true`.
2. `vite.config.ts` mengaktifkan linter Vite Plus dengan `options: { denyWarnings: true, typeAware: true, typeCheck: true }`.
3. **Konsekuensi Operasional**:
   - Dilarang keras memakai tipe `any`, type assertion `as any`, atau komentar peredam error `@ts-ignore` / `@ts-expect-error`.
   - Setiap *Promise* yang sengaja tidak di-`await` pada level modul (seperti `createInertiaApp(...)` di `resources/js/app.tsx`) wajib diawali operator `void` agar lolos aturan `typeAware` tanpa warning.
   - Setiap properti opsional atau relasi model Go bertag `json:"...,omitzero"` diketik sebagai `field?: Tipe | null` untuk membedakan relasi yang belum di-load (`undefined`) dari relasi kosong hasil query (`null`).

### 2.2 Kontrak Tipe Global (`resources/js/types/inertia.d.ts` & `resources/js/types/index.ts`)

Definisi berikut merupakan terjemahan **1-banding-1** dari `AuthUserDTO`, `AuthSharedDTO`, `inertia.Flash`, serta error validation response pada `docs/context/backend.md` Bagian 3.1 hingga 3.4, dan disesuaikan langsung dengan antarmuka `InertiaConfig` di `node_modules/@inertiajs/core/types/types.d.ts`:

#### A. Module Augmentation `@inertiajs/core` (`resources/js/types/inertia.d.ts`)

```ts
import '@inertiajs/core';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
}

export interface AuthShared {
    user: AuthUser | null;
    roles: string[];
    permissions: string[];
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
            auth: AuthShared;
        };
    }
}
```

#### B. Tipe Halaman & Pagination (`resources/js/types/index.ts`)

```ts
import type { ErrorBag, Errors, SharedPageProps } from '@inertiajs/core';

export type { AuthShared, AuthUser, FlashMessages } from './inertia';

export type PageProps<T extends Record<string, unknown> = Record<string, unknown>> = T &
    SharedPageProps & {
        errors: Errors & ErrorBag;
    };

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number | null;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    first_page_url: string;
    from: number | null;
    last_page: number;
    last_page_url: string;
    links: PaginationLink[];
    next_page_url: string | null;
    path: string;
    per_page: number;
    prev_page_url: string | null;
    to: number | null;
    total: number;
}

export interface HttpErrorPayload {
    status: number;
    message: string;
}
```

#### C. Verifikasi Sinkronisasi Backend <-> Frontend

| Field Payload JSON Server (`backend.md`) | Tipe TypeScript (`frontend.md`) | Jaminan Nilai Aman |
| :--- | :--- | :--- |
| `props.name` (`string`) | `name: string` | Selalu ada dari `config.From(r).App.Name` |
| `props.status` (`r.Session().Get("status")`) | `status: string \| null` | `null` bila tidak ada session flash status |
| `props.auth.user` (`*AuthUserDTO`) | `user: AuthUser \| null` | Whitelist (`id`, `name`, `email`, `email_verified_at`), tanpa `password`/`remember_token` |
| `props.auth.roles` (`[]string`) | `roles: string[]` | Selalu array `[]` saat guest (bukan `null`) |
| `props.auth.permissions` (`[]string`) | `permissions: string[]` | Selalu array `[]` saat guest (bukan `null`) |
| `props.errors` (`Errors & ErrorBag`) | `errors: Errors & ErrorBag` | Mendukung form tunggal (`errors.email`) & named bag (`errors.updatePassword.password`) |
| `flash.success / error / warning / info` | `FlashMessages` (`usePage().flash`) | Key hanya muncul saat di-flash sekali oleh `flash.*` Go |

---

## 3. Standar Helper Otorisasi UI (`usePermission` & `<Can>`)

### 3.1 Prinsip Kontrol Tampilan (*UI Visibility Only*)

Helper otorisasi di sisi React **hanya bertugas menyembunyikan menu, tombol aksi, atau tautan yang tidak relevan bagi peran pengguna**. Penegakan keamanan sebenarnya tetap berjalan di server Go melalui middleware `github.com/spatie/laravel-permission-go@v0.1.6` (`rbac.Gate()`) dan policy `auth.Authorize`.

### 3.2 Implementasi Hook `usePermission` (`resources/js/hooks/usePermission.ts`)

Hook wajib merefleksikan logika `Config.Before` milik backend (`super-admin` lolos semua pengecekan `can`):

```ts
import { usePage } from '@inertiajs/react';

export function usePermission() {
    const { auth } = usePage().props;
    const roles = auth.roles;
    const permissions = auth.permissions;
    const isSuperAdmin = roles.includes('super-admin');

    const can = (permission: string): boolean => isSuperAdmin || permissions.includes(permission);

    const canAny = (required: readonly string[]): boolean =>
        isSuperAdmin || required.some((perm) => permissions.includes(perm));

    const canAll = (required: readonly string[]): boolean =>
        isSuperAdmin || required.every((perm) => permissions.includes(perm));

    const hasRole = (role: string): boolean => roles.includes(role);

    const hasAnyRole = (required: readonly string[]): boolean =>
        required.some((role) => roles.includes(role));

    return {
        user: auth.user,
        roles,
        permissions,
        isSuperAdmin,
        can,
        canAny,
        canAll,
        hasRole,
        hasAnyRole,
    };
}
```

### 3.3 Komponen Deklaratif `<Can>` (`resources/js/components/auth/Can.tsx`)

```tsx
import type { ReactNode } from 'react';
import { usePermission } from '@/hooks/usePermission';

interface CanProps {
    permission?: string;
    anyPermission?: readonly string[];
    allPermissions?: readonly string[];
    role?: string;
    fallback?: ReactNode;
    children: ReactNode;
}

export function Can({ permission, anyPermission, allPermissions, role, fallback = null, children }: CanProps) {
    const { can, canAny, canAll, hasRole } = usePermission();

    if (permission && !can(permission)) return <>{fallback}</>;
    if (anyPermission && !canAny(anyPermission)) return <>{fallback}</>;
    if (allPermissions && !canAll(allPermissions)) return <>{fallback}</>;
    if (role && !hasRole(role)) return <>{fallback}</>;

    return <>{children}</>;
}
```

**Aturan Pemakaian**:
- Menu sidebar wajib difilter menggunakan `can(...)` agar pengguna hanya melihat rute yang benar-benar bisa diakses (mencegah user menabrak halaman `403`, sekaligus mematuhi aturan Anti-Slop `R-24` agar tidak menampilkan menu buntu).
- Pada tabel aksi baris (`Edit`, `Hapus`), bungkus masing-masing tombol dengan `<Can permission="users.update">` dan `<Can permission="users.delete">`. Jika user tidak memiliki aksi apa pun pada tabel, sembunyikan kolom `Aksi` seluruhnya agar tabel tidak memiliki kolom kosong.

---

## 4. Standar Integrasi Inertia v3 (`@inertiajs/react ^3.8.0`)

### 4.1 Navigasi Client-Side (`<Link>`)

1. Seluruh tautan internal wajib menggunakan `<Link>` dari `@inertiajs/react` (dilarang tag `<a>` untuk rute internal).
2. Tautan navigasi primer di sidebar/topbar dianjurkan memakai `prefetch` (atau `prefetch="mount"` khusus menu paling sering diakses) untuk transisi instan; handler Go yang memiliki efek samping baca harus memeriksa `!r.IsPrefetch()`.
3. Aksi mutasi berbentuk tombol tautan (seperti **Verifikasi Ulang**) wajib menggunakan `<Link method="post" as="button">`, sedangkan aksi keluar sesi (**Keluar / Logout**) pada `AppLayout` wajib meminta konfirmasi SweetAlert2 terlebih dahulu agar pengguna mobile tidak ter-logout akibat salah sentuh:
   ```tsx
   const confirmed = await swal.confirm({
       title: 'Keluar dari sesi?',
       text: 'Anda akan keluar dari akun ini dan perlu masuk kembali untuk mengakses aplikasi.',
       confirmText: 'Ya, Keluar',
       cancelText: 'Batal',
       tone: 'primary',
   });
   if (confirmed) {
       router.post('/logout');
   }
   ```
4. Tag `<a>` hanya diperbolehkan untuk URL eksternal penuh (misal OAuth redirect atau unduhan file mentah).

### 4.2 Pengiriman Form: `<Form>` vs `useForm`

Selaras dengan `.agents/skills/inertia-frontend/SKILL.md` dan kebutuhan kontrol terprogram Starter Kit:

1. **Gunakan `<Form>` dari `@inertiajs/react`** untuk form deklaratif standar (Login, Forgot Password, form input sederhana tanpa konfirmasi prasyarat) karena secara otomatis mengelola CSRF, `processing`, `errors`, `resetOnSuccess`, dan `errorBag`:
   ```tsx
   <Form action="/users" method="post" disableWhileProcessing>
       {({ errors, processing }) => (
           <>
               {/* Field input dengan name sesuai json tag Go */}
           </>
       )}
   </Form>
   ```
2. **Gunakan `useForm` dari `@inertiajs/react`** ketika membutuhkan state terkontrol secara terprogram (contoh: checkbox matrix permission pada `Roles/Edit.tsx`, sinkronisasi pilihan role dinamis, konfirmasi SweetAlert2 sebelum submit, atau upload file dengan progres):
   ```tsx
   const form = useForm({
       name: user.name,
       email: user.email,
       role: currentRole,
   });

   const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
       event.preventDefault();
       form.put(`/users/${user.id}`, {
           preserveScroll: true,
           onSuccess: () => {
               // Toast sukses otomatis dikirim oleh backend via flash.success -> FlashMessage
           },
       });
   };
   ```
3. **Standar State Loading & Dirty Form**:
   - Selama `processing === true`, tombol submit wajib diberi `disabled={processing}`, atribut `aria-busy={processing}`, serta label aktif yang jelas (misal `"Menyimpan..."` bukan sekadar spinner tanpa teks).
   - Setiap field dengan error validasi (`errors.email`) wajib menampilkan pesan error persis di bawah input terkait dengan `aria-invalid={Boolean(errors.email)}` dan `aria-describedby`.
   - Untuk halaman dengan lebih dari satu form, berikan `errorBag: 'updatePassword'` pada opsi submit `useForm` (atau `errorBag="updatePassword"` pada `<Form>`) agar cocok dengan `r.ValidateIn[T]("updatePassword")` di backend.

### 4.3 Partial Reload, `preserveScroll` / `preserveState` & `<Deferred>`

1. **Pencarian, Filter & Pagination Tabel**:
   - Gunakan `router.get(routePath, params, { only: ['users', 'filters'], preserveState: true, preserveScroll: true, replace: true })` dengan debounce `300ms` pada input pencarian.
   - `preserveState: true` menjaga input search tidak kehilangan fokus kursor saat mengetik; `replace: true` mencegah riwayat Back browser penuh oleh setiap ketikan filter; `only` membatasi query backend hanya pada props yang berubah.
2. **Deferred Props (`<Deferred>`)**:
   - Ketika handler Go membungkus prop berat dengan `inertia.Defer(...)`, tipe prop pada komponen React wajib opsional (`stats?: DashboardStats`), dan render wajib dibungkus `<Deferred data="stats" fallback={<LoadingSkeleton rows={3} />}>` sehingga kondisi `undefined` awal selalu menampilkan skeleton yang proporsional (memenuhi Anti-Slop `R-27`).
3. **Penanganan Expired CSRF / Session di Klien**:
   - Secara utama, backend `renderError` mengembalikan `303 See Other` dengan `flash.warning` sehingga SweetAlert2 tampil otomatis.
   - Sebagai jaring pengaman tambahan untuk request non-form atau jaringan terputus, daftarkan listener `router.on('httpException', ...)` atau `router.on('networkError', ...)` di `app.tsx` yang menampilkan alert SweetAlert2 yang informatif.

### 4.4 Kontrak UI Autentikasi Fase 6 (Lockout, Register & Profile)

1. **`resources/js/components/ui/PasswordInput.tsx`**:
   - Primitif kata sandi reusable dengan tombol toggle tampilkan/sembunyikan berukuran minimal `44x44px` (`min-h-11 min-w-11`), `aria-label` dinamis, `aria-pressed`, `aria-controls`, `focus-visible:-outline-offset-2`, `hint`, dan `FieldError`.
   - Dipakai konsisten pada `Auth/Login.tsx`, `Auth/Register.tsx`, dan `Profile/Edit.tsx`.
2. **`resources/js/pages/Auth/Login.tsx` (UX Lockout 6x / 60 Menit)**:
   - Membaca pesan blokir dari `errors.email` atau `flash.error` dengan pola prefix `"Terlalu banyak percobaan masuk"` dan regex `(\d+)\s+menit`. Backend tidak mengirim field terpisah (`retry_after` / `locked_until`), sehingga frontend mem-parse sisa menit secara defensif tanpa menebak detik.
   - Menampilkan banner inline `id="login-lockout-alert"` (`role="alert"`, `aria-live="polite"`, `tabular-nums`) dan tetap membiarkan `<FlashMessage />` memicu toast SweetAlert2 dari `flash.error`.
   - Mengurangi sisa menit via interval `60_000ms` (menghindari re-render tiap detik). Tombol submit dinonaktifkan dengan label `Diblokir (<N> menit)` hanya ketika email yang sedang diketik (trimmed, lowercase) cocok dengan email yang terkunci, sehingga pengguna tetap dapat beralih ke akun lain. Saat hitung mundur mencapai `0`, state dipertahankan pada `remainingMinutes: 0` agar pesan blokir usang pada props tidak muncul kembali.
   - Saat error email adalah pesan lockout, error tidak diduplikasi di bawah input `Email`, sementara `aria-invalid` dan `aria-describedby="login-lockout-alert"` tetap terpasang.
   - Menyertakan tautan navigasi `<Link href="/register">Daftar</Link>`.
3. **`resources/js/pages/Auth/Register.tsx` (Registrasi Publik Guest)**:
   - Memakai `AuthLayout`, `useForm` (`name`, `email`, `password`, `password_confirmation`), `PasswordInput`, dan `onFinish: () => reset('password', 'password_confirmation')`. Tidak pernah mengirim field `role`, `roles`, atau `permissions`.
   - Menyertakan tautan kembali `<Link href="/login">Masuk</Link>`.
4. **`resources/js/pages/Profile/Edit.tsx` & Akses `Profil Saya` di `AppLayout.tsx`**:
   - Menu **Profil Saya** (`/profile`) ditempatkan di `navItems` tanpa gate `permission` (tampil untuk seluruh role terautentikasi pada sidebar desktop dan drawer mobile) serta sebagai tautan topbar `hidden sm:inline-flex` di sebelah `ThemeToggle compact` agar topbar mobile `375px` tetap lega.
   - Menerima prop `user: AuthUser` (selaras 1:1 dengan `ProfileDTO` backend).
   - Memisahkan dua instance `useForm` agar error dan reset tidak saling bertabrakan:
     - `profileForm` (`PUT /profile`, `errorBag: 'updateProfile'`, `preserveScroll: true`): menyinkronkan ulang `setData` dan `setDefaults` dari `page.props.auth.user` saat sukses, serta menampilkan status `email_verified_at` dengan `Badge`.
     - `passwordForm` (`PUT /profile/password`, `errorBag: 'updatePassword'`, `preserveScroll: true`): memanggil `passwordForm.reset()` pada `onSuccess` untuk membersihkan ketiga input kata sandi setelah berhasil diperbarui.
   - Seluruh notifikasi sukses/gagal tetap bersumber tunggal dari `flash.success` / `flash.error` backend melalui `<FlashMessage />` (tidak ada `swal.success` ganda di klien).

---

## 5. Standar Utilitas Global SweetAlert2

### 5.1 Status Dependensi & Prinsip Tunggal

`sweetalert2` berstatus **target terkunci** (belum ada di `package.json` Sesi 3 dan akan diinstal saat implementasi). Setelah terpasang, **seluruh** notifikasi toast, alert blokir, dan dialog konfirmasi wajib dipanggil melalui modul terpusat `resources/js/lib/swal.ts`.

### 5.2 Implementasi Pembungkus Terpusat (`resources/js/lib/swal.ts`)

Pembungkus wajib mematikan styling bawaan SweetAlert2 (`buttonsStyling: false`) agar seluruh warna tombol, radius, fokus keyboard, dan mode terang/gelap dikendalikan oleh design tokens Tailwind pada `design.md`:

```ts
import Swal from 'sweetalert2';

const baseCustomClass = {
    popup: 'swal-kit-popup',
    title: 'swal-kit-title',
    htmlContainer: 'swal-kit-html',
    actions: 'swal-kit-actions',
    confirmButton: 'swal-kit-btn-primary',
    cancelButton: 'swal-kit-btn-secondary',
    closeButton: 'swal-kit-close',
};

const toastMixin = Swal.mixin({
    toast: true,
    position: 'top-end',
    showConfirmButton: false,
    showCloseButton: true,
    timer: 4000,
    timerProgressBar: true,
    buttonsStyling: false,
    customClass: {
        popup: 'swal-kit-toast',
        title: 'swal-kit-toast-title',
        closeButton: 'swal-kit-close',
    },
    didOpen: (toast) => {
        toast.addEventListener('mouseenter', Swal.stopTimer);
        toast.addEventListener('mouseleave', Swal.resumeTimer);
    },
});

export const swal = {
    success(message: string) {
        return toastMixin.fire({ icon: 'success', title: message });
    },

    error(message: string) {
        return toastMixin.fire({ icon: 'error', title: message, timer: 6000 });
    },

    warning(message: string) {
        return toastMixin.fire({ icon: 'warning', title: message, timer: 5000 });
    },

    info(message: string) {
        return toastMixin.fire({ icon: 'info', title: message });
    },

    async confirm(options: {
        title: string;
        text: string;
        confirmText?: string;
        cancelText?: string;
    }): Promise<boolean> {
        const result = await Swal.fire({
            icon: 'question',
            title: options.title,
            text: options.text,
            showCancelButton: true,
            confirmButtonText: options.confirmText ?? 'Ya, Lanjutkan',
            cancelButtonText: options.cancelText ?? 'Batal',
            reverseButtons: true,
            focusCancel: true,
            buttonsStyling: false,
            customClass: baseCustomClass,
        });

        return result.isConfirmed;
    },

    async confirmDelete(options: {
        title?: string;
        itemName: string;
        warningText?: string;
        confirmText?: string;
    }): Promise<boolean> {
        const result = await Swal.fire({
            icon: 'warning',
            title: options.title ?? `Hapus ${options.itemName}?`,
            text:
                options.warningText ??
                `Data "${options.itemName}" yang dihapus tidak dapat dikembalikan.`,
            showCancelButton: true,
            confirmButtonText: options.confirmText ?? 'Hapus Data',
            cancelButtonText: 'Batal',
            reverseButtons: true,
            focusCancel: true,
            buttonsStyling: false,
            customClass: {
                ...baseCustomClass,
                confirmButton: 'swal-kit-btn-danger',
            },
        });

        return result.isConfirmed;
    },
};
```

**Detail UX Penting pada `confirm` & `confirmDelete`**:
- `focusCancel: true` mencegah penghapusan tidak sengaja akibat menekan tombol `Enter` secara refleks.
- `reverseButtons: true` menempatkan tombol `Batal` di sebelah kiri dan tombol aksi utama di sebelah kanan mengikuti urutan baca konfirmasi modern.
- Seluruh dialog mendukung tombol `Escape` untuk batal (`allowEscapeKey: true` default SweetAlert2) dan memelihara indikator fokus `:focus-visible`.

### 5.3 Komponen Listener Flash Terpusat (`resources/js/components/feedback/FlashMessage.tsx`)

Komponen ini dipasang sekali di `AppLayout.tsx` dan `AuthLayout.tsx` untuk menerjemahkan `usePage().flash` menjadi toast SweetAlert2 secara otomatis tanpa perlu pemanggilan manual di tiap halaman:

```tsx
import { useEffect, useRef } from 'react';
import { usePage } from '@inertiajs/react';
import { swal } from '@/lib/swal';

export function FlashMessage() {
    const { flash } = usePage();
    const lastKeyRef = useRef<string | null>(null);

    useEffect(() => {
        const payloadKey = JSON.stringify(flash);
        if (!flash || payloadKey === '{}' || lastKeyRef.current === payloadKey) {
            return;
        }
        lastKeyRef.current = payloadKey;

        if (typeof flash.success === 'string' && flash.success.length > 0) {
            void swal.success(flash.success);
            return;
        }
        if (typeof flash.error === 'string' && flash.error.length > 0) {
            void swal.error(flash.error);
            return;
        }
        if (typeof flash.warning === 'string' && flash.warning.length > 0) {
            void swal.warning(flash.warning);
            return;
        }
        if (typeof flash.info === 'string' && flash.info.length > 0) {
            void swal.info(flash.info);
        }
    }, [flash]);

    return null;
}
```

> **Catatan Re-render & History**: Karena `backend.md` mengirimkan flash melalui `inertia.Flash` (`usePage().flash`) dan bukan `sharedPageProps`, navigasi Back/Forward tidak menyertakan ulang objek `flash` dari sesi sebelumnya, dan `lastKeyRef` mencegah duplikasi toast saat komponen layout di-render ulang pada halaman yang sama.

### 5.4 Pola Eksekusi Aksi Destruktif di Halaman

```tsx
const handleDelete = async (user: UserRow) => {
    const confirmed = await swal.confirmDelete({
        itemName: user.name,
        warningText: `Akun ${user.email} akan dihapus secara permanen dan kehilangan akses sistem.`,
    });

    if (!confirmed) return;

    router.delete(`/users/${user.id}`, {
        preserveScroll: true,
    });
};
```

### 5.5 Larangan Mutlak Native Browser Dialog

**DILARANG KERAS** memanggil `window.alert()`, `alert()`, `window.confirm()`, `confirm()`, `window.prompt()`, atau `prompt()` di file `.ts` atau `.tsx` mana pun. Seluruh interaksi notifikasi maupun konfirmasi harus memakai `swal.*` agar konsisten secara visual, aksesibel via keyboard/screen-reader, dan kompatibel penuh dengan desain sistem.

---

## 6. Standar Performa & Verifikasi Frontend

### 6.1 Optimasi Performa Klien

1. **Lazy Page Resolution (Default `@inertiajs/vite`)**: Setiap file di `resources/js/pages/` di-code-split otomatis menjadi chunk terpisah oleh Vite (`public/build/manifest.json`), sehingga kunjungan awal tidak mengunduh kode halaman admin yang tidak dikunjungi.
2. **SSR Safety (`npm run build:ssr`)**: Dilarang membaca `window`, `document`, atau `localStorage` langsung di body komponen saat render awal. Bungkus pembacaan browser-only (seperti `localStorage` preferensi tema atau `SweetAlert2`) di dalam `useEffect` atau event handler.
3. **Pembersihan Event & Debounce**: Setiap `router.on(...)` global yang didaftarkan di dalam efek React wajib mengembalikan fungsi *unsubscribe*-nya, dan filter teks tabel wajib di-debounce minimal `300ms`.

### 6.2 Gerbang Verifikasi Frontend Wajib

Sebelum mengklaim pekerjaan frontend selesai, jalankan berurutan ketiga perintah berikut (sesuai `package.json` dan `vite.config.ts`) dengan target **0 error dan 0 warning**:

```sh
npm run types:check   # Memastikan tsc --noEmit lulus tanpa error TypeScript
npm run check         # Memastikan vp check (lint + formatting, denyWarnings: true, typeAware: true) bersih
npm run build         # Memastikan bundle produksi Vite + Inertia terkompilasi ke public/build/
```

Jika aplikasi mengaktifkan Server-Side Rendering (`INERTIA_SSR=true`), jalankan juga:

```sh
npm run build:ssr     # Memastikan bundle client dan bootstrap/ssr/app.js sukses tanpa error SSR
```
