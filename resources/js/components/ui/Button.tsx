import type { ButtonHTMLAttributes, ReactNode } from 'react';
import { SpinnerIcon } from '@/components/icons/ArchitecturalIcons';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'md' | 'sm';

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
    primary: 'border border-transparent bg-primary text-primary-contrast hover:bg-primary-hover',
    secondary: 'border border-border-strong bg-surface text-ink hover:bg-surface-subtle',
    danger: 'border border-transparent bg-danger text-white hover:bg-danger-hover',
    ghost: 'border border-transparent bg-transparent text-ink hover:bg-surface-subtle',
};

const SIZE_CLASSES: Record<ButtonSize, string> = {
    md: 'min-h-11 min-w-11 px-4 py-2 text-sm',
    sm: 'min-h-11 min-w-11 px-3 py-2 text-sm',
};

export function buttonClasses({
    variant = 'primary',
    size = 'md',
    className = '',
}: {
    variant?: ButtonVariant;
    size?: ButtonSize;
    className?: string;
} = {}): string {
    return [
        'inline-flex items-center justify-center gap-2 rounded-md font-medium',
        'transition-colors duration-150 active:opacity-90',
        'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary',
        'disabled:cursor-not-allowed disabled:opacity-60',
        VARIANT_CLASSES[variant],
        SIZE_CLASSES[size],
        className,
    ]
        .filter(Boolean)
        .join(' ');
}

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    loading?: boolean;
    loadingLabel?: string;
    children: ReactNode;
}

export function Button({
    variant = 'primary',
    size = 'md',
    loading = false,
    loadingLabel,
    type = 'button',
    disabled,
    className = '',
    children,
    ...props
}: ButtonProps) {
    const isDisabled = Boolean(disabled) || loading;

    return (
        <button
            type={type}
            disabled={isDisabled}
            aria-busy={loading || undefined}
            className={buttonClasses({ variant, size, className })}
            {...props}
        >
            {loading ? <SpinnerIcon className="h-4 w-4 shrink-0" /> : null}
            <span>{loading && loadingLabel ? loadingLabel : children}</span>
        </button>
    );
}
