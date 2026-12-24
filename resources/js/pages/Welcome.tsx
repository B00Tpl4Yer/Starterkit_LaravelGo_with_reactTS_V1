import { Head, Link, usePage } from '@inertiajs/react';
import { FlashMessage } from '@/components/feedback/FlashMessage';
import { buttonClasses } from '@/components/ui/Button';
import { ThemeToggle } from '@/components/ui/ThemeToggle';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    const { props } = usePage();
    const isAuthenticated = props.auth.user !== null;

    return (
        <>
            <Head title="Beranda" />
            <FlashMessage />

            <div className="flex min-h-dvh flex-col bg-canvas px-4 py-6 text-ink sm:px-6 lg:px-8">
                <header className="mx-auto flex w-full max-w-4xl items-center justify-between gap-2">
                    <span className="inline-flex min-h-11 items-center text-base font-semibold tracking-tight text-ink">
                        {props.name}
                    </span>
                    <ThemeToggle compact />
                </header>

                <main className="mx-auto flex w-full max-w-4xl flex-1 flex-col justify-center py-12">
                    <h1 className="font-serif text-4xl tracking-tight text-ink sm:text-5xl">{props.name}</h1>
                    <p className="mt-4 max-w-2xl text-base leading-relaxed text-ink-muted">
                        Fondasi aplikasi web dengan backend Laravel for Go, Inertia React TypeScript, autentikasi sesi,
                        dan kontrol akses berbasis role.
                    </p>

                    <div className="mt-8 flex flex-wrap items-center gap-3">
                        {isAuthenticated ? (
                            <Link href="/dashboard" className={buttonClasses({ variant: 'primary' })}>
                                Buka Dashboard
                            </Link>
                        ) : (
                            <>
                                <Link href="/login" className={buttonClasses({ variant: 'primary' })}>
                                    Masuk ke Aplikasi
                                </Link>
                                <Link href="/register" className={buttonClasses({ variant: 'secondary' })}>
                                    Daftar Akun
                                </Link>
                            </>
                        )}
                    </div>

                    <dl className="mt-12 grid grid-cols-1 gap-4 border-t border-border pt-6 sm:grid-cols-3">
                        <div>
                            <dt className="text-xs font-medium text-ink-muted">Framework Backend</dt>
                            <dd className="mt-1 text-sm font-semibold text-ink tabular-nums">
                                Laravel for Go {laravelVersion}
                            </dd>
                        </div>
                        <div>
                            <dt className="text-xs font-medium text-ink-muted">Otorisasi RBAC</dt>
                            <dd className="mt-1 text-sm font-semibold text-ink">Spatie Permission Go</dd>
                        </div>
                        <div>
                            <dt className="text-xs font-medium text-ink-muted">Antarmuka Klien</dt>
                            <dd className="mt-1 text-sm font-semibold text-ink">Inertia v3 + React TS</dd>
                        </div>
                    </dl>
                </main>
            </div>
        </>
    );
}
