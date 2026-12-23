import { Head, Link, usePage } from '@inertiajs/react';
import { FlashMessage } from '@/components/feedback/FlashMessage';
import { AlertIcon } from '@/components/icons/ArchitecturalIcons';
import { buttonClasses } from '@/components/ui/Button';
import { ThemeToggle } from '@/components/ui/ThemeToggle';
import type { HttpErrorPayload } from '@/types';

interface Props {
    error: HttpErrorPayload;
}

const STATUS_TITLES: Record<number, string> = {
    401: 'Autentikasi Diperlukan',
    403: 'Akses Ditolak',
    404: 'Halaman Tidak Ditemukan',
    419: 'Sesi Kedaluwarsa',
    429: 'Terlalu Banyak Permintaan',
    500: 'Kesalahan Server',
    503: 'Layanan Tidak Tersedia',
};

export default function ErrorPage({ error }: Props) {
    const { props } = usePage();
    const heading = STATUS_TITLES[error.status] ?? 'Terjadi Kesalahan';
    const isAuthenticated = props.auth.user !== null;

    return (
        <>
            <Head title={`${error.status} - ${heading}`} />
            <FlashMessage />

            <div className="flex min-h-dvh flex-col bg-canvas px-4 py-6 text-ink sm:px-6">
                <header className="mx-auto flex w-full max-w-lg items-center justify-between gap-2">
                    <Link
                        href={isAuthenticated ? '/dashboard' : '/'}
                        className="inline-flex min-h-11 items-center rounded-md px-1 text-base font-semibold tracking-tight text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    >
                        {props.name}
                    </Link>
                    <ThemeToggle compact />
                </header>

                <main className="mx-auto my-auto w-full max-w-lg py-8">
                    <section className="rounded-lg border border-border bg-surface p-6 sm:p-8">
                        <div className="flex items-center gap-3">
                            <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-md border border-danger/35 bg-danger-soft text-danger-ink">
                                <AlertIcon className="h-5 w-5" />
                            </span>
                            <div>
                                <p className="text-xs font-medium text-ink-muted tabular-nums">HTTP {error.status}</p>
                                <h1 className="text-xl font-semibold tracking-tight text-ink">{heading}</h1>
                            </div>
                        </div>

                        <p className="mt-4 text-sm leading-relaxed text-ink-muted">{error.message}</p>

                        <div className="mt-6 flex flex-wrap items-center gap-2">
                            {isAuthenticated ? (
                                <>
                                    <Link href="/dashboard" className={buttonClasses({ variant: 'primary' })}>
                                        Kembali ke Dashboard
                                    </Link>
                                    <Link href="/" className={buttonClasses({ variant: 'secondary' })}>
                                        Ke Beranda
                                    </Link>
                                </>
                            ) : (
                                <>
                                    <Link href="/" className={buttonClasses({ variant: 'primary' })}>
                                        Kembali ke Beranda
                                    </Link>
                                    <Link href="/login" className={buttonClasses({ variant: 'secondary' })}>
                                        Masuk ke Akun
                                    </Link>
                                </>
                            )}
                        </div>
                    </section>
                </main>
            </div>
        </>
    );
}
