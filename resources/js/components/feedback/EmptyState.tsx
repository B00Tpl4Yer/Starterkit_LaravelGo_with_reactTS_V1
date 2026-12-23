import type { ReactNode } from 'react';
import { EmptyLedgerIcon } from '@/components/icons/ArchitecturalIcons';

interface EmptyStateProps {
    title: string;
    description: string;
    action?: ReactNode;
    className?: string;
}

export function EmptyState({ title, description, action, className = '' }: EmptyStateProps) {
    return (
        <div
            className={`rounded-lg border border-dashed border-border-strong bg-surface-subtle/50 px-5 py-8 text-center sm:px-8 ${className}`}
        >
            <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-md border border-border bg-surface text-ink-muted">
                <EmptyLedgerIcon className="h-5 w-5" />
            </div>
            <h3 className="mt-3 text-sm font-semibold text-ink">{title}</h3>
            <p className="mx-auto mt-1 max-w-md text-sm text-ink-muted">{description}</p>
            {action ? <div className="mt-4 flex justify-center">{action}</div> : null}
        </div>
    );
}
