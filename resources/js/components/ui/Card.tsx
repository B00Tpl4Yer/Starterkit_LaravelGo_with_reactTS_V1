import type { ReactNode } from 'react';

interface CardProps {
    className?: string;
    children: ReactNode;
}

export function Card({ className = '', children }: CardProps) {
    return <section className={`rounded-lg border border-border bg-surface ${className}`}>{children}</section>;
}

interface CardHeaderProps {
    title: string;
    description?: string;
    actions?: ReactNode;
    className?: string;
}

export function CardHeader({ title, description, actions, className = '' }: CardHeaderProps) {
    return (
        <div
            className={`flex flex-col gap-3 border-b border-border px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6 ${className}`}
        >
            <div className="min-w-0">
                <h2 className="text-base font-semibold text-ink">{title}</h2>
                {description ? <p className="mt-1 text-sm text-ink-muted">{description}</p> : null}
            </div>
            {actions ? <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div> : null}
        </div>
    );
}

interface CardContentProps {
    className?: string;
    children: ReactNode;
}

export function CardContent({ className = '', children }: CardContentProps) {
    return <div className={`p-4 sm:p-6 ${className}`}>{children}</div>;
}
