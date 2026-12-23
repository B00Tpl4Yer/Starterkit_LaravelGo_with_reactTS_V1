import { AlertIcon } from '@/components/icons/ArchitecturalIcons';

interface FieldErrorProps {
    id?: string;
    message?: string;
    className?: string;
}

export function FieldError({ id, message, className = '' }: FieldErrorProps) {
    if (!message) {
        return null;
    }

    return (
        <p
            id={id}
            role="alert"
            className={`mt-1.5 flex items-start gap-1.5 text-xs font-medium text-danger-ink ${className}`}
        >
            <AlertIcon className="mt-0.5 h-3.5 w-3.5 shrink-0" />
            <span>{message}</span>
        </p>
    );
}
