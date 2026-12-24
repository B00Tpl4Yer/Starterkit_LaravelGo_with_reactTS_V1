import type { InputHTMLAttributes } from 'react';
import { useId, useState } from 'react';
import { FieldError } from '@/components/feedback/FieldError';
import { EyeIcon, EyeOffIcon } from '@/components/icons/ArchitecturalIcons';

export interface PasswordInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
    label: string;
    error?: string;
    hint?: string;
    containerClassName?: string;
}

export function PasswordInput({
    id,
    label,
    error,
    hint,
    required,
    containerClassName = '',
    className = '',
    ...props
}: PasswordInputProps) {
    const [visible, setVisible] = useState(false);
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
            <div className="relative mt-1.5">
                <input
                    id={inputId}
                    type={visible ? 'text' : 'password'}
                    required={required}
                    aria-invalid={error ? 'true' : undefined}
                    aria-describedby={describedBy}
                    className={[
                        'block min-h-11 w-full rounded-md border bg-surface py-2 pr-12 pl-3 text-sm text-ink',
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
                <button
                    type="button"
                    onClick={() => setVisible((prev) => !prev)}
                    aria-label={visible ? `Sembunyikan ${label}` : `Tampilkan ${label}`}
                    aria-pressed={visible}
                    aria-controls={inputId}
                    className="absolute inset-y-0 right-0 inline-flex min-h-11 min-w-11 items-center justify-center rounded-r-md text-ink-muted transition-colors duration-150 hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary"
                >
                    {visible ? <EyeOffIcon className="h-4 w-4" /> : <EyeIcon className="h-4 w-4" />}
                </button>
            </div>
            <FieldError id={errorId} message={error} />
        </div>
    );
}
