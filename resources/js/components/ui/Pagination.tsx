import { Link } from '@inertiajs/react';
import type { Paginated } from '@/types';

interface PaginationProps {
    meta: Pick<Paginated<unknown>, 'links' | 'from' | 'to' | 'total' | 'last_page'>;
    className?: string;
}

function formatLinkLabel(rawLabel: string): string {
    const clean = rawLabel.replaceAll('&laquo;', '«').replaceAll('&raquo;', '»').replaceAll('&amp;', '&').trim();

    if (/previous/i.test(clean)) {
        return 'Sebelumnya';
    }
    if (/next/i.test(clean)) {
        return 'Berikutnya';
    }
    return clean;
}

export function Pagination({ meta, className = '' }: PaginationProps) {
    if (meta.total === 0 || meta.last_page <= 1 || meta.links.length === 0) {
        return null;
    }

    return (
        <nav
            aria-label="Navigasi halaman"
            className={`flex flex-col gap-3 pt-4 sm:flex-row sm:items-center sm:justify-between ${className}`}
        >
            <p className="text-sm text-ink-muted tabular-nums">
                Menampilkan {meta.from ?? 0} sampai {meta.to ?? 0} dari {meta.total} data
            </p>
            <div className="flex flex-wrap items-center gap-2">
                {meta.links.map((link, index) => {
                    const label = formatLinkLabel(link.label);

                    if (!link.url) {
                        return (
                            <span
                                key={`${label}-${index}`}
                                aria-disabled="true"
                                className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md border border-border bg-surface-subtle px-3 text-sm font-medium text-ink-muted opacity-60"
                            >
                                {label}
                            </span>
                        );
                    }

                    return (
                        <Link
                            key={`${label}-${index}`}
                            href={link.url}
                            preserveScroll
                            preserveState
                            aria-current={link.active ? 'page' : undefined}
                            className={[
                                'inline-flex min-h-11 min-w-11 items-center justify-center rounded-md border px-3 text-sm font-medium tabular-nums transition-colors duration-150',
                                'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary',
                                link.active
                                    ? 'border-transparent bg-primary text-primary-contrast'
                                    : 'border-border-strong bg-surface text-ink hover:bg-surface-subtle',
                            ].join(' ')}
                        >
                            {label}
                        </Link>
                    );
                })}
            </div>
        </nav>
    );
}
