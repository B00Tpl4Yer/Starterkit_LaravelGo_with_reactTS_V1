import { Head, Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { FlashMessage } from '@/components/feedback/FlashMessage';
import {
    CloseIcon,
    DashboardGridIcon,
    KeyIcon,
    LogoutIcon,
    MenuIcon,
    ProfileIcon,
    ShieldCheckIcon,
    UsersIcon,
} from '@/components/icons/ArchitecturalIcons';
import { ThemeToggle } from '@/components/ui/ThemeToggle';
import { usePermission } from '@/hooks/usePermission';
import { getInitials } from '@/lib/format';
import { swal } from '@/lib/swal';

interface NavItem {
    label: string;
    href: string;
    permission?: string;
    matchPrefix: string;
    icon: ReactNode;
}

interface AppLayoutProps {
    title: string;
    subtitle?: string;
    actions?: ReactNode;
    children: ReactNode;
}

export function AppLayout({ title, subtitle, actions, children }: AppLayoutProps) {
    const { url, props } = usePage();
    const { user, roles, can } = usePermission();
    const [drawerOpen, setDrawerOpen] = useState(false);

    const menuButtonRef = useRef<HTMLButtonElement>(null);
    const closeButtonRef = useRef<HTMLButtonElement>(null);
    const wasOpenRef = useRef(false);

    useEffect(() => {
        if (drawerOpen) {
            wasOpenRef.current = true;
            closeButtonRef.current?.focus();

            const handleKeyDown = (event: KeyboardEvent) => {
                if (event.key === 'Escape') {
                    setDrawerOpen(false);
                }
            };

            window.addEventListener('keydown', handleKeyDown);
            return () => {
                window.removeEventListener('keydown', handleKeyDown);
            };
        }

        if (wasOpenRef.current) {
            wasOpenRef.current = false;
            menuButtonRef.current?.focus();
        }
        return undefined;
    }, [drawerOpen]);

    const navItems = useMemo<NavItem[]>(() => {
        const candidates: NavItem[] = [
            {
                label: 'Dashboard',
                href: '/dashboard',
                permission: 'dashboard.view',
                matchPrefix: '/dashboard',
                icon: <DashboardGridIcon className="h-4 w-4 shrink-0" />,
            },
            {
                label: 'Pengguna',
                href: '/users',
                permission: 'users.view',
                matchPrefix: '/users',
                icon: <UsersIcon className="h-4 w-4 shrink-0" />,
            },
            {
                label: 'Peran',
                href: '/roles',
                permission: 'roles.view',
                matchPrefix: '/roles',
                icon: <ShieldCheckIcon className="h-4 w-4 shrink-0" />,
            },
            {
                label: 'Permission',
                href: '/permissions',
                permission: 'permissions.view',
                matchPrefix: '/permissions',
                icon: <KeyIcon className="h-4 w-4 shrink-0" />,
            },
            {
                label: 'Profil Saya',
                href: '/profile',
                matchPrefix: '/profile',
                icon: <ProfileIcon className="h-4 w-4 shrink-0" />,
            },
        ];

        return candidates.filter((item) => !item.permission || can(item.permission));
    }, [can]);

    const isActiveRoute = (prefix: string): boolean => {
        const pathOnly = url.split('?')[0];
        return pathOnly === prefix || pathOnly.startsWith(`${prefix}/`);
    };

    const handleLogout = async () => {
        setDrawerOpen(false);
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
    };

    const homeHref = can('dashboard.view') ? '/dashboard' : '/';
    const userInitials = getInitials(user?.name);
    const primaryRole = roles[0] ?? 'Pengguna';

    const renderSidebarNav = (onNavigate?: () => void) => (
        <nav aria-label="Navigasi utama" className="flex-1 space-y-1 p-3">
            {navItems.map((item) => {
                const active = isActiveRoute(item.matchPrefix);
                return (
                    <Link
                        key={item.href}
                        href={item.href}
                        onClick={onNavigate}
                        aria-current={active ? 'page' : undefined}
                        className={[
                            'flex min-h-11 items-center gap-3 rounded-md border-l-2 px-3 py-2 text-sm font-medium',
                            'transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2',
                            'focus-visible:outline-primary',
                            active
                                ? 'border-l-primary bg-primary-soft text-primary-tint-ink'
                                : 'border-l-transparent text-ink hover:bg-surface-subtle',
                        ].join(' ')}
                    >
                        {item.icon}
                        <span className="truncate">{item.label}</span>
                    </Link>
                );
            })}
        </nav>
    );

    const renderAccountFooter = () => (
        <div className="space-y-3 border-t border-border p-3">
            {user ? (
                <div className="flex items-center gap-3 px-2 py-1">
                    <span
                        aria-hidden="true"
                        className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-border-strong bg-surface-subtle text-xs font-semibold text-ink"
                    >
                        {userInitials}
                    </span>
                    <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-medium text-ink">{user.name}</p>
                        <p className="truncate text-xs text-ink-muted">{primaryRole}</p>
                    </div>
                </div>
            ) : null}

            <button
                type="button"
                onClick={() => void handleLogout()}
                className="flex min-h-11 w-full items-center gap-3 rounded-md border border-border-strong bg-surface px-3 py-2 text-sm font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary active:opacity-90"
            >
                <LogoutIcon className="h-4 w-4 shrink-0" />
                <span>Keluar</span>
            </button>
        </div>
    );

    return (
        <>
            <Head title={title} />
            <FlashMessage />

            <div className="flex min-h-dvh bg-canvas text-ink">
                <a
                    href="#main-content"
                    className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:inline-flex focus:min-h-11 focus:items-center focus:rounded-md focus:bg-primary focus:px-4 focus:text-sm focus:font-medium focus:text-primary-contrast focus:outline-2 focus:outline-offset-2 focus:outline-primary"
                >
                    Langsung ke konten utama
                </a>

                <aside className="hidden lg:flex lg:w-64 lg:shrink-0 lg:flex-col lg:border-r lg:border-border lg:bg-surface">
                    <div className="flex h-14 items-center border-b border-border px-4">
                        <Link
                            href={homeHref}
                            className="inline-flex min-h-11 items-center rounded-md px-1 text-base font-semibold tracking-tight text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                        >
                            {props.name}
                        </Link>
                    </div>
                    {renderSidebarNav()}
                    {renderAccountFooter()}
                </aside>

                {drawerOpen ? (
                    <div className="fixed inset-0 z-40 flex lg:hidden">
                        <button
                            type="button"
                            tabIndex={-1}
                            aria-label="Tutup panel menu"
                            onClick={() => setDrawerOpen(false)}
                            className="fixed inset-0 bg-ink/40"
                        />
                        <div
                            id="mobile-sidebar-drawer"
                            role="dialog"
                            aria-modal="true"
                            aria-label="Menu navigasi"
                            className="relative z-10 flex w-72 max-w-[85vw] flex-col border-r border-border bg-surface"
                        >
                            <div className="flex h-14 items-center justify-between gap-2 border-b border-border px-4">
                                <Link
                                    href={homeHref}
                                    onClick={() => setDrawerOpen(false)}
                                    className="inline-flex min-h-11 items-center rounded-md px-1 text-base font-semibold tracking-tight text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                >
                                    {props.name}
                                </Link>
                                <button
                                    ref={closeButtonRef}
                                    type="button"
                                    onClick={() => setDrawerOpen(false)}
                                    aria-label="Tutup menu"
                                    className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md border border-border-strong bg-surface text-ink hover:bg-surface-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                >
                                    <CloseIcon className="h-4 w-4" />
                                </button>
                            </div>
                            {renderSidebarNav(() => setDrawerOpen(false))}
                            {renderAccountFooter()}
                        </div>
                    </div>
                ) : null}

                <div className="flex min-w-0 flex-1 flex-col">
                    <header className="sticky top-0 z-20 flex h-14 items-center justify-between gap-3 border-b border-border bg-surface px-4 sm:px-6 lg:px-8">
                        <div className="flex min-w-0 items-center gap-3">
                            <button
                                ref={menuButtonRef}
                                type="button"
                                onClick={() => setDrawerOpen(true)}
                                aria-expanded={drawerOpen}
                                aria-controls="mobile-sidebar-drawer"
                                className="inline-flex min-h-11 min-w-11 items-center gap-2 rounded-md border border-border-strong bg-surface px-3 text-sm font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary active:opacity-90 lg:hidden"
                            >
                                <MenuIcon className="h-4 w-4 shrink-0" />
                                <span>Menu</span>
                            </button>
                            <span className="truncate text-sm font-medium text-ink-muted">{props.name}</span>
                        </div>

                        <div className="flex shrink-0 items-center gap-2">
                            {user ? (
                                <Link
                                    href="/profile"
                                    aria-current={isActiveRoute('/profile') ? 'page' : undefined}
                                    className={[
                                        'hidden min-h-11 items-center gap-2 rounded-md border px-3 text-sm font-medium',
                                        'transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2',
                                        'focus-visible:outline-primary sm:inline-flex',
                                        isActiveRoute('/profile')
                                            ? 'border-primary/40 bg-primary-soft text-primary-tint-ink'
                                            : 'border-border-strong bg-surface text-ink hover:bg-surface-subtle',
                                    ].join(' ')}
                                >
                                    <ProfileIcon className="h-4 w-4 shrink-0" />
                                    <span>Profil Saya</span>
                                </Link>
                            ) : null}
                            <ThemeToggle compact />
                        </div>
                    </header>

                    <main
                        id="main-content"
                        tabIndex={-1}
                        className="min-w-0 flex-1 px-4 py-6 focus:outline-none sm:px-6 lg:px-8"
                    >
                        <div className="mx-auto w-full max-w-6xl space-y-6">
                            <div className="flex flex-col gap-4 border-b border-border pb-4 sm:flex-row sm:items-center sm:justify-between">
                                <div className="min-w-0">
                                    <h1 className="text-2xl font-semibold tracking-tight text-ink">{title}</h1>
                                    {subtitle ? <p className="mt-1 text-sm text-ink-muted">{subtitle}</p> : null}
                                </div>
                                {actions ? (
                                    <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>
                                ) : null}
                            </div>

                            {children}
                        </div>
                    </main>
                </div>
            </div>
        </>
    );
}
