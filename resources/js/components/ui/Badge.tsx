import type { ReactNode } from 'react';

export type BadgeVariant = 'neutral' | 'primary' | 'success' | 'warning' | 'danger' | 'info';

const VARIANT_CLASSES: Record<BadgeVariant, string> = {
    neutral: 'border-border-strong bg-surface-subtle text-ink',
    primary: 'border-primary/35 bg-primary-soft text-primary-tint-ink',
    success: 'border-success-border/45 bg-success-soft text-success-ink',
    warning: 'border-warning-border/45 bg-warning-soft text-warning-ink',
    danger: 'border-danger/35 bg-danger-soft text-danger-ink',
    info: 'border-info-border/45 bg-info-soft text-info-ink',
};

interface BadgeProps {
    variant?: BadgeVariant;
    className?: string;
    children: ReactNode;
}

export function Badge({ variant = 'neutral', className = '', children }: BadgeProps) {
    return (
        <span
            className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium leading-5 ${VARIANT_CLASSES[variant]} ${className}`}
        >
            {children}
        </span>
    );
}
