import type { ReactNode } from 'react';
import { EmptyState } from '@/components/feedback/EmptyState';
import { ErrorState } from '@/components/feedback/ErrorState';
import { LoadingSkeleton } from '@/components/feedback/LoadingSkeleton';
import { Button } from '@/components/ui/Button';

export interface DataTableColumn<T> {
    key: string;
    header: string;
    align?: 'left' | 'right';
    numeric?: boolean;
    className?: string;
    render: (row: T) => ReactNode;
}

interface DataTableProps<T> {
    columns: DataTableColumn<T>[];
    rows: T[];
    getRowKey: (row: T) => string | number;
    caption?: string;
    loading?: boolean;
    loadingLabel?: string;
    error?: string | null;
    onRetry?: () => void;
    emptyTitle?: string;
    emptyDescription?: string;
    emptyAction?: ReactNode;
}

export function DataTable<T>({
    columns,
    rows,
    getRowKey,
    caption,
    loading = false,
    loadingLabel,
    error = null,
    onRetry,
    emptyTitle = 'Belum ada data',
    emptyDescription = 'Belum ada data yang tersimpan atau sesuai dengan filter saat ini.',
    emptyAction,
}: DataTableProps<T>) {
    if (loading) {
        return <LoadingSkeleton label={loadingLabel ?? 'Memuat data tabel...'} rows={4} />;
    }

    if (error) {
        return (
            <ErrorState
                message={error}
                action={
                    onRetry ? (
                        <Button variant="secondary" size="sm" onClick={onRetry}>
                            Muat Ulang
                        </Button>
                    ) : undefined
                }
            />
        );
    }

    if (rows.length === 0) {
        return <EmptyState title={emptyTitle} description={emptyDescription} action={emptyAction} />;
    }

    return (
        <div className="min-w-0 overflow-x-auto rounded-lg border border-border bg-surface">
            <table className="w-full border-collapse text-left text-sm">
                {caption ? <caption className="sr-only">{caption}</caption> : null}
                <thead>
                    <tr className="border-b border-border bg-surface-subtle text-xs font-semibold text-ink-muted">
                        {columns.map((column) => (
                            <th
                                key={column.key}
                                scope="col"
                                className={[
                                    'px-4 py-3 whitespace-nowrap',
                                    column.align === 'right' ? 'text-right' : 'text-left',
                                    column.className ?? '',
                                ]
                                    .filter(Boolean)
                                    .join(' ')}
                            >
                                {column.header}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody className="divide-y divide-border">
                    {rows.map((row) => (
                        <tr key={getRowKey(row)} className="hover:bg-surface-subtle/50">
                            {columns.map((column) => (
                                <td
                                    key={column.key}
                                    className={[
                                        'px-4 py-3 align-middle text-ink',
                                        column.align === 'right' ? 'text-right' : 'text-left',
                                        column.numeric ? 'tabular-nums' : '',
                                        column.className ?? '',
                                    ]
                                        .filter(Boolean)
                                        .join(' ')}
                                >
                                    {column.render(row)}
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
