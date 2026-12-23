import type { InputHTMLAttributes } from 'react';
import { useId } from 'react';
import { FieldError } from '@/components/feedback/FieldError';

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    error?: string;
    hint?: string;
    containerClassName?: string;
}

export function Input({
    id,
    label,
    error,
    hint,
    required,
    containerClassName = '',
    className = '',
    ...props
}: InputProps) {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const hintId = hint ? `${inputId}-hint` : undefined;
    const errorId = error ? `${inputId}-error` : undefined;
    const describedByIds = [hintId, errorId].filter((value): value is string => value !== undefined);
    const describedBy = describedByIds.length > 0 ? describedByIds.join(' ') : undefined;

    return (
        <div className={containerClassName}>
            <label htmlFor={inputId} className="block text-sm font-medium text-ink">
                <span>{label}</span>
                {required ? <span className="ml-1 text-danger-ink">*</span> : null}
            </label>
            {hint ? (
                <p id={hintId} className="mt-1 text-xs text-ink-muted">
                    {hint}
                </p>
            ) : null}
            <input
                id={inputId}
                required={required}
                aria-invalid={error ? 'true' : undefined}
                aria-describedby={describedBy}
                className={[
                    'mt-1.5 block min-h-11 w-full rounded-md border bg-surface px-3 py-2 text-sm text-ink',
                    'placeholder:text-ink-muted',
                    'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary',
                    'disabled:cursor-not-allowed disabled:bg-surface-subtle disabled:opacity-70',
                    error ? 'border-danger' : 'border-border-strong',
                    className,
                ]
                    .filter(Boolean)
                    .join(' ')}
                {...props}
            />
            <FieldError id={errorId} message={error} />
        </div>
    );
}
