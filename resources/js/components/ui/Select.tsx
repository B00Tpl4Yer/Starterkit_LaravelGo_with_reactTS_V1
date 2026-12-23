import type { ReactNode, SelectHTMLAttributes } from 'react';
import { useId } from 'react';
import { FieldError } from '@/components/feedback/FieldError';

export interface SelectOption {
    value: string;
    label: string;
    disabled?: boolean;
}

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
    label: string;
    error?: string;
    hint?: string;
    options?: SelectOption[];
    placeholder?: string;
    containerClassName?: string;
    children?: ReactNode;
}

export function Select({
    id,
    label,
    error,
    hint,
    options,
    placeholder,
    required,
    containerClassName = '',
    className = '',
    children,
    ...props
}: SelectProps) {
    const generatedId = useId();
    const selectId = id ?? generatedId;
    const hintId = hint ? `${selectId}-hint` : undefined;
    const errorId = error ? `${selectId}-error` : undefined;
    const describedByIds = [hintId, errorId].filter((value): value is string => value !== undefined);
    const describedBy = describedByIds.length > 0 ? describedByIds.join(' ') : undefined;

    return (
        <div className={containerClassName}>
            <label htmlFor={selectId} className="block text-sm font-medium text-ink">
                <span>{label}</span>
                {required ? <span className="ml-1 text-danger-ink">*</span> : null}
            </label>
            {hint ? (
                <p id={hintId} className="mt-1 text-xs text-ink-muted">
                    {hint}
                </p>
            ) : null}
            <select
                id={selectId}
                required={required}
                aria-invalid={error ? 'true' : undefined}
                aria-describedby={describedBy}
                className={[
                    'mt-1.5 block min-h-11 w-full rounded-md border bg-surface px-3 py-2 text-sm text-ink',
                    'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary',
                    'disabled:cursor-not-allowed disabled:bg-surface-subtle disabled:opacity-70',
                    error ? 'border-danger' : 'border-border-strong',
                    className,
                ]
                    .filter(Boolean)
                    .join(' ')}
                {...props}
            >
                {placeholder ? <option value="">{placeholder}</option> : null}
                {options
                    ? options.map((option) => (
                          <option key={option.value} value={option.value} disabled={option.disabled}>
                              {option.label}
                          </option>
                      ))
                    : children}
            </select>
            <FieldError id={errorId} message={error} />
        </div>
    );
}
