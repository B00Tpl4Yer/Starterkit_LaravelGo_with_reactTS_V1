import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { FlashMessage } from '@/components/feedback/FlashMessage';
import { ThemeToggle } from '@/components/ui/ThemeToggle';

interface AuthLayoutProps {
    title: string;
    subtitle?: string;
    children: ReactNode;
}

export function AuthLayout({ title, subtitle, children }: AuthLayoutProps) {
    const { props } = usePage();

    return (
        <>
            <Head title={title} />
            <FlashMessage />

            <div className="flex min-h-dvh flex-col bg-canvas px-4 py-6 text-ink sm:px-6">
                <header className="mx-auto flex w-full max-w-[420px] items-center justify-between gap-2">
                    <Link
                        href="/"
                        className="inline-flex min-h-11 items-center rounded-md px-1 text-base font-semibold tracking-tight text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    >
                        {props.name}
                    </Link>
                    <ThemeToggle compact />
                </header>

                <main className="mx-auto my-auto w-full max-w-[420px] py-8">
                    <section className="rounded-lg border border-border bg-surface p-6 sm:p-8">
                        <h1 className="text-2xl font-semibold tracking-tight text-ink">{title}</h1>
                        {subtitle ? <p className="mt-1.5 text-sm text-ink-muted">{subtitle}</p> : null}
                        <div className="mt-6">{children}</div>
                    </section>
                </main>
            </div>
        </>
    );
}
