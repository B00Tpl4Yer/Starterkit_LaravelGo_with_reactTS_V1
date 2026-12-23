# Sistem Desain & Standar Anti-Slop UI/UX (`StarterKitGo_V1`)

Dokumen ini mendefinisikan identitas visual, token desain terukur, spesifikasi layout, standar responsivitas mobile (`/antislop-layoutmobile`), aksesibilitas manusia (`/antislop-human`), serta pedoman copywriting (`/antislop-copywriting`) untuk Starter Kit. Seluruh aturan di dalamnya mematuhi kerangka kerja **Anti-Slop (`R-01` s/d `R-38` dan `C-1` s/d `C-5`)** dan dipetakan langsung ke Tailwind CSS v4 (`resources/css/app.css`).

---

## 1. Deklarasi Arah Desain & Dial Liveliness (`R-37` & Part 3)

Sesuai `antislop` R-37, setiap desain harus memiliki arah yang jelas, bukan jatuh ke template steril tanpa jiwa ataupun estetika AI generik.

- **Design Read**:
  > Reading this as: *Application Shell & Admin Workspace* untuk operator dan administrator aplikasi bisnis internal, dengan bahasa visual **"Architectural Ledger"**, dial **`ENERGY 1 / RHYTHM 2 / MOTION 1`**.
- **Justifikasi Dials**:
  - **ENERGY 1 (Tenang & Tegas)**: Aplikasi kerja operasional harian membutuhkan keterbacaan tinggi dan nol distraksi visual, sejajar dengan ketenangan instrumen profesional (bukan landing page promosi).
  - **RHYTHM 2 (Terstruktur dengan Variasi Kontekstual)**: Setiap halaman mengikuti komposisi sesuai keputusan utamanya (Auth terfokus di tengah, Index mengutamakan filter + tabel data, Form memisahkan grup field logis dari panel aksi), bukan mengulang kotak kartu seragam di semua halaman.
  - **MOTION 1 (Fungsional Terukur)**: Tidak ada animasi dekoratif berulang (*pulse*, *float*, *bounce*). Transisi hanya dipakai pada perubahan state nyata (`hover`, pembukaan drawer mobile, fokus, dan SweetAlert2 modal dalam durasi `150ms`).
- **Identity Motif (Ciri Khas Starter Kit)**:
  - Kanvas kertas hangat (`#F7F7F5`) yang memisahkan bidang kerja dari kartu konten putih bersih (`#FFFFFF`) dengan garis batas *hairline* tipis 1px (`#E4E4E0`).
  - Tipografi `Instrument Sans` yang sudah terpasang di `resources/views/app.html` dengan angka **`tabular-nums`** untuk seluruh ID, jumlah baris, dan tanggal di tabel.
  - **Satu aksen tunggal yang disengaja**: **Deep Spruce (`#0F5C4D`)**, mudah diganti lewat satu token CSS di `resources/css/app.css` ketika proyek turunan membutuhkan warna brand sendiri.

---

## 2. Daftar Larangan Visual Anti-Slop (Mutlak)

Berdasarkan `antislop` dan `antislop-ui`, pola berikut **dilarang keras** muncul pada komponen maupun halaman Starter Kit:

1. **DILARANG Gradasi Ungu-Biru Neon & Ornamen AI (`R-01`, `R-07`, `R-13`)**:
   - Dilarang memakai gradasi `blue-to-purple`, `purple-to-pink`, `cyan-to-blue`, radial blur orb di belakang form login, background dot/grid blueprint dekoratif, maupun efek *glow* pada kartu/tombol.
2. **DILARANG Glassmorphism Berlebihan (`R-10`)**:
   - Dilarang memasang `backdrop-blur` dan kartu semi-transparan di sidebar, topbar, kartu dashboard, dan modal secara bersamaan. Gunakan permukaan solid dengan batas 1px yang tegas.
3. **DILARANG Kartu Seragam, Bento Mosaic & Stat Cards Fiktif (`R-05`, `R-14`, `R-17`, `R-38`)**:
   - Dilarang memaksakan baris 4 kartu metrik (`12,483`, `+12% this week`) jika datanya fiktif atau tidak dibutuhkan keputusan pengguna di layar tersebut.
   - Dilarang menampilkan aktivitas palsu (`"Sarah Chen updated a document"`) atau data placeholder realistis (`John Doe`, `johndoe@example.com`).
4. **DILARANG Pill-Shape Massal & Shadow Mengambang (`R-11`, `R-12`)**:
   - Tidak semua elemen berbentuk `rounded-full`; pertahankan hirarki radius (`6px` kontrol input/tombol, `8px` kontainer, `9999px` khusus badge status singkat/avatar).
   - Kartu data standar duduk datar dengan border 1px (`shadow-none`); elevasi shadow hanya untuk overlay (dropdown, modal, SweetAlert2).
5. **DILARANG Ikon, Emoji, Badge & Indikator Dekoratif (`R-04`, `R-08`, `R-09`, `R-19`)**:
   - Dilarang menaruh ikon Sparkle/Magic/Robot/Star, emoji dekoratif pada tombol/judul/toast (`🚀`, `✅`), eyebrow pill badge di atas `<h1>`, panah `→` di setiap tombol CTA, garis warna tipis di sisi kiri setiap kartu tanpa makna state, atau status dot berkedip (`animate-pulse`) yang tidak menandai proses live nyata.
6. **DILARANG Tautan Mati, Kontrol Kosong & Tema Terkunci Sepihak (`R-21`, `R-24`, `R-26`, `R-34`)**:
   - Setiap item navigasi wajib mengarah ke rute valid yang boleh diakses user (`<Can>`).
   - Jika menyediakan toggle Light/Dark Mode, **kedua mode wajib berfungsi sempurna dan lolos kontras WCAG AA**.

---

## 3. Sistem Design Tokens & Verifikasi Kontras WCAG AA

### 3.1 Palet Warna Fungsional (`R-29`: 1 Warna Brand + Netral + Semantik Status)

Seluruh pasangan warna di bawah ini **telah dihitung dan diverifikasi** menggunakan script `contrast-check.py` milik plugin `antislop-human` terhadap standar **WCAG 2.x AA** (`>= 4.5:1` teks normal, `>= 3.0:1` teks besar 18px+ dan batas komponen non-teks WCAG 1.4.11).

#### A. Mode Terang (Default Starter Kit)

| Peran Token | CSS Variable | Hex | Pasangan Latar | Rasio Terukur & Status |
| :--- | :--- | :--- | :--- | :--- |
| Canvas Utama | `--color-canvas` | `#F7F7F5` | - | Dasar halaman |
| Permukaan Kartu / Sidebar | `--color-surface` | `#FFFFFF` | - | Kontainer & form |
| Permukaan Sekunder (Header Tabel) | `--color-surface-subtle` | `#F0EFEA` | - | Hover baris & thead |
| Teks Utama (*Ink*) | `--color-ink` | `#18181B` | `#FFFFFF` / `#F7F7F5` | **17.72:1** / **16.52:1** (PASS AA) |
| Teks Sekunder (*Muted*) | `--color-ink-muted` | `#52525B` | `#FFFFFF` / `#F7F7F5` | **7.73:1** / **7.21:1** (PASS AA) |
| Garis Batas Dekoratif (*Hairline*) | `--color-border` | `#E4E4E0` | - | Pembatas kartu & baris tabel |
| Garis Batas Kontrol Input/Tombol | `--color-border-strong` | `#75756D` | `#FFFFFF` / `#F7F7F5` | **4.64:1** / **4.33:1** (PASS Non-Teks >= 3.0:1) |
| Aksen Brand Primer | `--color-primary` | `#0F5C4D` | `#FFFFFF` (teks putih di atasnya) | **7.90:1** (PASS AA) |
| Aksen Brand Hover | `--color-primary-hover` | `#0B463B` | `#FFFFFF` (teks putih di atasnya) | **10.75:1** (PASS AA) |
| Aksen Tint (Active Nav BG) | `--color-primary-soft` | `#ECF5F2` | `#0B463B` (teks di atas tint) | **9.68:1** (PASS AA) |
| Teks / Ikon Link Aksen | `--color-primary` | `#0F5C4D` | `#FFFFFF` / `#F0EFEA` | **7.90:1** / **6.86:1** (PASS AA) |
| Semantik Success | `--color-success-ink / soft / border` | `#14532D` / `#F0FDF4` / `#15803D` | `#14532D` di `#F0FDF4`; `#15803D` di `#FFFFFF` | **8.70:1** / **5.02:1** (PASS AA) |
| Semantik Warning | `--color-warning-ink / soft / border` | `#78350F` / `#FFFBEB` / `#B45309` | `#78350F` di `#FFFBEB`; `#B45309` di `#FFFFFF` | **8.75:1** / **5.02:1** (PASS AA) |
| Semantik Danger (Teks & Tombol) | `--color-danger-ink / soft / danger` | `#7F1D1D` / `#FEF2F2` / `#B91C1C` | `#7F1D1D` di `#FEF2F2`; `#FFFFFF` di `#B91C1C` | **9.16:1** / **6.47:1** (PASS AA) |
| Semantik Info | `--color-info-ink / soft / border` | `#1E3A8A` / `#EFF6FF` / `#1D4ED8` | `#1E3A8A` di `#EFF6FF`; `#1D4ED8` di `#FFFFFF` | **9.52:1** / **6.70:1** (PASS AA) |

#### B. Mode Gelap (`.dark` / `[data-theme="dark"]`)

| Peran Token | CSS Variable | Hex | Pasangan Latar | Rasio Terukur & Status |
| :--- | :--- | :--- | :--- | :--- |
| Canvas Gelap | `--color-canvas` | `#111210` | - | Dasar halaman |
| Permukaan Kartu / Sidebar Gelap | `--color-surface` | `#1A1B18` | - | Kontainer & modal |
| Permukaan Sekunder Gelap | `--color-surface-subtle` | `#232520` | - | Hover & header tabel |
| Teks Utama Gelap | `--color-ink` | `#F4F4F2` | `#111210` / `#1A1B18` | **17.06:1** / **15.71:1** (PASS AA) |
| Teks Sekunder Gelap | `--color-ink-muted` | `#A8A8A2` | `#1A1B18` / `#111210` | **7.24:1** / **7.86:1** (PASS AA) |
| Garis Batas Hairline Gelap | `--color-border` | `#2E302A` | - | Pembatas struktur |
| Garis Batas Kontrol Input Gelap | `--color-border-strong` | `#6E6F68` | `#1A1B18` | **3.41:1** (PASS Non-Teks >= 3.0:1) |
| Aksen Primer Gelap | `--color-primary` | `#2DD4BF` | `#0D2E27` (teks gelap di tombol); `#2DD4BF` di `#1A1B18` | **7.85:1** / **9.29:1** (PASS AA) |
| Aksen Hover Gelap | `--color-primary-hover` | `#14B8A6` | `#0D2E27` (teks gelap di tombol) | **5.87:1** (PASS AA) |
| Aksen Tint Gelap (Active Nav) | `--color-primary-soft` | `#14332C` | `#5EEAD4` (teks di atas tint) | **9.22:1** (PASS AA) |
| Semantik Success Gelap | `--color-success-ink / soft / border` | `#86EFAC` / `#132A1C` / `#4ADE80` | `#86EFAC` di `#132A1C`; `#4ADE80` di `#1A1B18` | **10.87:1** / **9.93:1** (PASS AA) |
| Semantik Warning Gelap | `--color-warning-ink / soft / border` | `#FCD34D` / `#2B210B` / `#FBBF24` | `#FCD34D` di `#2B210B`; `#FBBF24` di `#1A1B18` | **10.99:1** / **10.36:1** (PASS AA) |
| Semantik Danger Gelap | `--color-danger-ink / soft / danger` | `#FCA5A5` / `#2A1515` / `#DC2626` | `#FCA5A5` di `#2A1515`; `#FFFFFF` di `#DC2626` | **9.10:1** / **4.83:1** (PASS AA) |
| Semantik Info Gelap | `--color-info-ink / soft / border` | `#93C5FD` / `#132038` / `#60A5FA` | `#93C5FD` di `#132038`; `#60A5FA` di `#1A1B18` | **9.02:1** / **6.80:1** (PASS AA) |

### 3.2 Implementasi Token pada Tailwind CSS v4 (`resources/css/app.css`)

Dilarang membuat `tailwind.config.js`. Seluruh token ditanam ke blok `@theme` dan override `.dark` pada `resources/css/app.css`, sehingga proyek turunan cukup mengganti nilai hex di file ini untuk re-branding menyeluruh (termasuk SweetAlert2):

```css
@import 'tailwindcss';

@source '../js';
@source not '../../storage';

@custom-variant dark (&:where(.dark, .dark *));

@theme {
    --font-sans: 'Instrument Sans', ui-sans-serif, system-ui, sans-serif;
    --font-serif: 'Instrument Serif', ui-serif, Georgia, serif;

    --color-canvas: #f7f7f5;
    --color-surface: #ffffff;
    --color-surface-subtle: #f0efea;
    --color-ink: #18181b;
    --color-ink-muted: #52525b;
    --color-border: #e4e4e0;
    --color-border-strong: #75756d;

    --color-primary: #0f5c4d;
    --color-primary-hover: #0b463b;
    --color-primary-soft: #ecf5f2;
    --color-primary-tint-ink: #0b463b;
    --color-primary-contrast: #ffffff;

    --color-danger: #b91c1c;
    --color-danger-hover: #991b1b;
    --color-danger-soft: #fef2f2;
    --color-danger-ink: #7f1d1d;

    --color-success-soft: #f0fdf4;
    --color-success-ink: #14532d;
    --color-success-border: #15803d;

    --color-warning-soft: #fffbeb;
    --color-warning-ink: #78350f;
    --color-warning-border: #b45309;

    --color-info-soft: #eff6ff;
    --color-info-ink: #1e3a8a;
    --color-info-border: #1d4ed8;
}

.dark {
    --color-canvas: #111210;
    --color-surface: #1a1b18;
    --color-surface-subtle: #232520;
    --color-ink: #f4f4f2;
    --color-ink-muted: #a8a8a2;
    --color-border: #2e302a;
    --color-border-strong: #6e6f68;

    --color-primary: #2dd4bf;
    --color-primary-hover: #14b8a6;
    --color-primary-soft: #14332c;
    --color-primary-tint-ink: #5eead4;
    --color-primary-contrast: #0d2e27;

    --color-danger: #dc2626;
    --color-danger-hover: #b91c1c;
    --color-danger-soft: #2a1515;
    --color-danger-ink: #fca5a5;

    --color-success-soft: #132a1c;
    --color-success-ink: #86efac;
    --color-success-border: #4ade80;

    --color-warning-soft: #2b210b;
    --color-warning-ink: #fcd34d;
    --color-warning-border: #fbbf24;

    --color-info-soft: #132038;
    --color-info-ink: #93c5fd;
    --color-info-border: #60a5fa;
}
```

### 3.3 Skala Tipografi, Spacing, Radius & Elevasi

1. **Tipografi (Fluid & Terbaca pada Zoom 200%, `antislop-human`)**:
   - Gunakan unit relatif (`rem` / utilitas Tailwind), dilarang menyematkan `px` kaku pada elemen teks di dalam container `overflow-hidden`.
   - **Page Title (`H1`)**: `text-xl md:text-2xl font-semibold tracking-[-0.02em] text-ink` (`1.25rem` -> `1.5rem`, line-height `1.25`).
   - **Section Heading (`H2`)**: `text-base md:text-lg font-semibold tracking-[-0.01em] text-ink` (`1rem` -> `1.125rem`).
   - **Body & Table Cell**: `text-sm leading-6 text-ink` (`0.875rem` / `14px` pada tabel padat, `1rem` / `16px` pada paragraf & artikel, line-height `1.5`).
   - **Label Form & Metadata**: `text-xs font-medium text-ink-muted` (`0.75rem` / `12px`, tanpa uppercase + wide-tracking berlebihan).
   - **Angka & ID**: `tabular-nums` wajib pada kolom ID, nomor halaman, dan angka statistik nyata.
2. **Skala Spacing (Kelipatan 4px)**:
   - Jarak antar kontrol satu grup (label ke input, ikon ke teks tombol): `6px–8px` (`gap-1.5` / `gap-2`).
   - Jarak antar field dalam form atau antar baris aksi: `16px–20px` (`space-y-4` / `gap-5`).
   - Padding internal kartu: `16px` di mobile, `24px` di desktop (`p-4 sm:p-6`).
   - Padding kontainer halaman utama: `16px` di mobile (`p-4`), `24px` di tablet (`md:p-6`), `32px` di desktop (`lg:p-8`).
3. **Skala Border Radius (`R-11`)**:
   - Input, select, button: `rounded-md` (`6px`).
   - Kartu, tabel, container alert, popover: `rounded-lg` (`8px`).
   - Dialog Modal & SweetAlert2 Popup: `rounded-xl` (`12px`).
   - `rounded-full` **hanya** untuk avatar inisial pengguna dan badge status pendek (1-2 kata).
4. **Skala Elevasi / Shadow (`R-12`)**:
   - **Level 0 (`shadow-none` + `border border-border`)**: Kartu konten, tabel, panel filter, sidebar.
   - **Level 1 (`shadow-sm`)**: Topbar sticky atau tombol primer saat hover.
   - **Level 2 (`shadow-lg`)**: Dropdown menu, drawer mobile, modal dialog, dan popup/toast SweetAlert2.

### 3.4 Integrasi Gaya SweetAlert2 dengan Token CSS (`resources/css/app.css`)

Kelas `swal-kit-*` yang dipakai oleh `resources/js/lib/swal.ts` wajib memetakan warna langsung ke variabel tema di atas agar popup di mode terang maupun gelap tetap konsisten dan memenuhi kontras AA:

- `.swal-kit-popup`: `background: var(--color-surface); color: var(--color-ink); border: 1px solid var(--color-border); border-radius: 0.75rem; padding: 1.5rem;`
- `.swal-kit-toast`: `background: var(--color-surface); color: var(--color-ink); border: 1px solid var(--color-border); border-radius: 0.5rem;`
- `.swal-kit-title`: `color: var(--color-ink); font-size: 1.125rem; font-weight: 600;`
- `.swal-kit-html`: `color: var(--color-ink-muted); font-size: 0.875rem; line-height: 1.5;`
- `.swal-kit-btn-primary` / `.swal-kit-btn-danger` / `.swal-kit-btn-secondary`: `min-height: 44px; padding: 0.5rem 1rem; border-radius: 0.375rem; font-weight: 500;` dengan fokus `:focus-visible { outline: 2px solid var(--color-primary); outline-offset: 2px; }`.

---

## 4. Standar Layout & Komponen Starter Kit

### 4.1 Auth Layout (`resources/js/layouts/AuthLayout.tsx`)

1. **Komposisi**: Kanvas penuh (`min-h-dvh bg-canvas`, **bukan** `100vh` agar aman di browser mobile saat keyboard muncul), kartu konten terpusat (`max-w-[420px] w-full bg-surface border border-border rounded-lg p-6 sm:p-8`).
2. **Identitas Brand (`R-23`)**: Tampilkan nama aplikasi dari `usePage().props.name` dalam tipografi bersih (atau `[LOGO]` resmi bila pemilik produk telah memberikannya; dilarang mengarang logo SVG generik tanpa arahan).
3. **Kontrol Wajib**:
   - Judul halaman (`H1`) + 1 kalimat instruksi singkat (misal: *"Masuk untuk mengelola akun dan hak akses."*).
   - Tanpa teks onboarding pemasaran panjang atau testimoni palsu.
   - Menyertakan `<FlashMessage />` untuk menampilkan pemberitahuan pasca-reset password atau session expired.

### 4.2 App / Dashboard Layout (`resources/js/layouts/AppLayout.tsx`)

1. **Struktur Desktop (`>= 1024px` / `lg`)**:
   - Sidebar kiri tetap lebar `256px` (`w-64 shrink-0 bg-surface border-r border-border`) berisi identitas aplikasi di bagian atas, daftar tautan utama (hanya rute nyata yang lolos `<Can>` / `can()`), serta ringkasan user aktif + tombol Keluar di bagian bawah.
   - Area kanan (`flex-1 min-w-0`): Topbar kompak setinggi `56px` (`h-14 border-b border-border bg-surface px-4 lg:px-8`) berisi judul halaman/breadcrumb di kiri serta **Theme Toggle** (Light/Dark) di kanan, diikuti area `<main id="main-content" className="mx-auto max-w-7xl p-4 md:p-6 lg:p-8">`.
   - **Penting (`min-w-0`)**: Kontainer flex utama wajib memiliki `min-w-0` agar tabel lebar di dalamnya tidak mendorong keseluruhan halaman menjadi overflow horizontal!
2. **Struktur Tablet & Mobile (`< 1024px`)**:
   - Sidebar berubah menjadi *slide-over drawer* yang tertutup secara default dan dipicu oleh tombol burger berlabel jelas (`"Menu"`, bukan ikon telanjang tanpa label sesuai `antislop-layoutmobile`).
   - Drawer menutup otomatis saat: user menekan tombol `Escape`, mengklik backdrop, atau melakukan navigasi Inertia ke halaman baru.
   - Sertakan tautan aksesibilitas *"Lewati ke konten utama"* (`sr-only focus:not-sr-only`) tepat di awal DOM sebelum sidebar.

### 4.3 Standar Tabel Data, Form & Tiga State Wajib (`R-27`)

1. **Tabel Data (`components/ui/DataTable.tsx`)**:
   - **Kolom Berdasarkan Keputusan Pengguna**: Tampilkan hanya kolom yang membantu keputusan operasional (misal di Manajemen Pengguna: Nama & Email, Role Aktif, Status Verifikasi, Aksi yang diizinkan `<Can>`). Hindari baris ikon 3-titik kosong bila aksi langsung (Edit / Hapus) lebih jelas dan muat.
   - **Header & Baris**: `thead` memakai `bg-surface-subtle text-xs font-medium text-ink-muted`; setiap baris memiliki tinggi nyaman (`min-h-[48px]`) dengan border pemisah `border-b border-border`.
   - **Reflow Mobile (`< 640px`)**: Pada layar sempit, tabel menyediakan opsi dua pola standar: (a) pembungkus terisolasi `overflow-x-auto` berindikator scroll yang tidak melebarkan halaman utama, atau (b) tata letak kartu tumpuk (`stack card`) untuk tabel berkolom banyak agar tidak terpotong.
2. **Form (`<Form>` / `useForm`)**:
   - Setiap input memiliki `<label htmlFor={id}>`, tinggi minimal `44px` (`min-h-11`), border tegas `border-border-strong`, dan radius `6px`.
   - Pesan validasi server (`errors[field]`) muncul di bawah input dengan warna `--color-danger-ink` disertai ikon peringatan kecil agar **tidak bergantung pada warna saja** (`antislop-human`).
3. **Tiga State Wajib pada Setiap Tampilan Data (`R-27`)**:
   - **Empty State (`components/feedback/EmptyState.tsx`)**: Menjelaskan secara spesifik penyebab kosong (*"Belum ada pengguna terdaftar"* vs *"Tidak ada hasil untuk kata kunci 'xyz'"*) dan menyediakan **1 tombol tindakan pemulihan** (misal *"Tambah Pengguna"* jika `can('users.create')`, atau *"Reset Filter"*).
   - **Loading State (`components/feedback/LoadingSkeleton.tsx`)**: Skeleton abu-abu netral statis dengan tinggi/baris setara konten asli + `aria-busy="true"` dan teks aksesibilitas (`sr-only` atau caption *"Memuat data pengguna..."*). Dilarang memakai skeleton sebagai ilustrasi hero/marketing.
   - **Error State (`components/feedback/ErrorState.tsx` & `pages/Error.tsx`)**: Menampilkan status HTTP/kode kegagalan, alasan yang dapat dimengerti manusia (termasuk pesan spesifik `403` dari Go), serta tombol navigasi pemulihan (*"Kembali ke Dashboard"* atau *"Coba Lagi"*).

---

## 5. Standar `/antislop-layoutmobile` & `/antislop-human`

### 5.1 Aturan Responsif Mobile-First (`/antislop-layoutmobile`)

1. **Tiga Tahap Reflow Nyata (Bukan 2-State Patah)**:
   - **Mobile (`< 640px` / default)**: 1 kolom penuh, drawer menu, tombol aksi form full-width (`w-full sm:w-auto`), padding halaman `16px`.
   - **Tablet (`640px – 1023px` / `sm:` & `md:`)**: Grid 2 kolom di mana relevan (misal form 2 kolom field pendek, daftar role 2 kolom), drawer masih dipakai agar area konten tidak tercekik.
   - **Desktop (`>= 1024px` / `lg:`)**: Sidebar 256px permanen, grid 2-3 kolom sesuai kebutuhan hierarki data.
2. **Nol Horizontal Overflow (`R-03`)**:
   - Diperiksa pada lebar sempit `375px` maupun pada pembesaran teks browser `200%`: tidak boleh ada teks keluar kotak, tombol terpotong, atau scroll horizontal tingkat `<body>`.
   - Anak flex/grid wajib diberi `min-w-0` dan string panjang (seperti email panjang atau UUID) diberi `break-words` / `truncate` terukur.
3. **Tap Target Minimum `44 x 44 px` (`R-03`)**:
   - Seluruh tombol, tautan menu sidebar, pagination page item, tombol tutup drawer/modal, checkbox label area, dan tombol aksi baris wajib memiliki area sentuh minimal **`44 x 44 px`** (`min-h-11 min-w-11` di Tailwind).
   - Jarak antar dua target sentuh yang berdekatan minimal **`8px`** (`gap-2`) untuk mencegah salah tekan ibu jari.
   - Tidak ada interaksi yang hanya bekerja pada `:hover` tanpa padanan klik/tap di layar sentuh.

### 5.2 Aturan Manusia & Aksesibilitas (`/antislop-human`)

1. **Fokus Keyboard Jelas (`R-32`)**:
   - **DILARANG** menulis `outline-none` atau `outline-0` tanpa menggantinya dengan indikator fokus kontras tinggi.
   - Standar global elemen interaktif Starter Kit:
     `focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary`
   - Urutan `Tab` mengikuti urutan DOM visual dari atas ke bawah, kiri ke kanan.
2. **Operasional Keyboard Penuh**:
   - Setiap modal, drawer mobile, dan dialog SweetAlert2 wajib dapat ditutup dengan tombol **`Escape`** dan mengembalikan fokus ke tombol pemicu saat ditutup.
   - Elemen interaktif wajib memakai semantik asli (`<button type="button">`, `<Link>`, `<input>`), **bukan `<div onClick>`**.
3. **Signal Multi-Indera & Zoom 200%**:
   - Status sukses/error/warning tidak pernah disampaikan lewat warna merah/hijau saja: selalu gabungkan **teks eksplisit + ikon** (contoh badge `"Terverifikasi"` vs `"Belum Verifikasi"`).
   - Input form di bagian bawah halaman harus dapat di-scroll ke area pandang saat keyboard virtual ponsel terbuka (`min-h-dvh`, bukan `h-screen overflow-hidden`).

---

## 6. Standar `/antislop-copywriting` untuk Antarmuka Bahasa Indonesia

Seluruh teks antarmuka, tombol, pesan validasi, dan notifikasi SweetAlert2 mengikuti prinsip **tegas, menyebut aksi spesifik, bebas jargon AI, dan bebas em dash (`—`)**:

| Jenis Teks | Pola Slop (Dilarang) | Standar Copy Starter Kit (Wajib) |
| :--- | :--- | :--- |
| **Judul & CTA Tombol (`R-15`)** | `"Get Started"`, `"Submit"`, `"Kirim Data"`, `"Explore Dashboard"` | `"Masuk ke Akun"`, `"Simpan Pengguna"`, `"Perbarui Role"`, `"Hapus Pengguna"`, `"Buat Role Baru"` |
| **Label Status Proses (`R-27`)** | `"Loading..."` (tanpa konteks) | `"Menyimpan perubahan..."`, `"Memuat daftar pengguna..."`, `"Menghapus data..."` |
| **Error Validasi Form** | `"Invalid input"` | `"Alamat email sudah terdaftar."`, `"Kata sandi minimal 8 karakter."` |
| **SweetAlert2 Sukses (`flash.success`)** | `"Berhasil! Aksi luar biasa telah selesai 🚀"` | `"Pengguna baru berhasil ditambahkan."`, `"Perubahan role berhasil disimpan."` |
| **SweetAlert2 Error (`flash.error`)** | `"Oops! Something went wrong — please try again."` | `"Role tidak dapat dihapus karena masih digunakan oleh 4 pengguna aktif."` |
| **SweetAlert2 Konfirmasi Hapus** | `"Apakah Anda yakin?"` / `"Confirm?"` | Judul: `"Hapus pengguna [Nama Pengguna]?"` / Teks: `"Akun [email@domain] akan dihapus secara permanen dan tidak lagi memiliki akses ke sistem."` / Tombol: `"Hapus Pengguna"` & `"Batal"` |
| **Empty State (`R-27`, `R-38`)** | `"No data available"` atau angka/nama dummy | `"Belum ada role kustom. Buat role pertama untuk mengatur izin akses tim."` |
| **Placeholder Input (`R-23`, `R-38`)** | `"John Doe"`, `"johndoe@example.com"` | `"Nama lengkap"`, `"nama@perusahaan.com"`, `"Cari nama atau email pengguna..."` |

---

## 7. Checklist Delivery Gate UI (Wajib Saat Sesi Implementasi)

Setiap implementasi halaman atau komponen baru di fase berikutnya **tidak boleh dinyatakan selesai** sebelum memenuhi seluruh gerbang verifikasi berikut (sesuai `antislop` + `verification-before-completion`):

1. `npm run types:check`, `npm run check`, dan `npm run build` keluar dengan exit code `0` dan nol warning.
2. Seluruh pasangan warna baru yang ditambahkan terverifikasi dengan `contrast-check.py` (minimal `4.5:1` teks normal, `3:1` non-teks/teks besar) di **Mode Terang dan Mode Gelap**.
3. Pengujian interaksi nyata dilakukan per elemen pada lebar `375px` (mobile) dan `1280px+` (desktop): navigasi `<Link>`, pembukaan/penutupan drawer dengan tombol `Menu` dan `Escape`, fokus `Tab`, submission form sukses & error validasi, SweetAlert2 toast dari `flash`, serta dialog `confirmDelete` yang membatalkan aksi pada `Batal`/`Escape` dan mengeksekusi `DELETE` hanya saat `isConfirmed`.
4. Nol pemanggilan `window.alert`, `window.confirm`, atau `window.prompt`, nol karakter em dash (`—`) di teks UI, dan nol data fiktif.
