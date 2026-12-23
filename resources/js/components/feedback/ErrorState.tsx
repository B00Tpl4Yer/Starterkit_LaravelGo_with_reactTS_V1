import type { ReactNode } from 'react';
import { AlertIcon } from '@/components/icons/ArchitecturalIcons';

interface ErrorStateProps {
    title?: string;
    message: string;
    action?: ReactNode;
    className?: string;
}

export function ErrorState({ title = 'Gagal memuat data', message, action, className = '' }: ErrorStateProps) {
    return (
        <div
            role="alert"
            className={`rounded-lg border border-danger/30 bg-danger-soft px-5 py-5 text-danger-ink ${className}`}
        >
            <div className="flex items-start gap-3">
                <AlertIcon className="mt-0.5 h-5 w-5 shrink-0" />
                <div className="min-w-0 flex-1">
                    <h3 className="text-sm font-semibold text-danger-ink">{title}</h3>
                    <p className="mt-1 text-sm text-danger-ink">{message}</p>
                    {action ? <div className="mt-4">{action}</div> : null}
                </div>
            </div>
        </div>
    );
}
