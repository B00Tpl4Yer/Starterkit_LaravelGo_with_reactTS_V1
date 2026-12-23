interface LoadingSkeletonProps {
    label?: string;
    rows?: number;
    className?: string;
}

export function LoadingSkeleton({ label = 'Memuat data...', rows = 4, className = '' }: LoadingSkeletonProps) {
    const lineWidths = ['w-full', 'w-5/6', 'w-4/6', 'w-11/12'];
    const rowItems = Array.from({ length: rows }, (_, index) => ({
        id: `skeleton-row-${index + 1}`,
        widthClass: lineWidths[index % lineWidths.length],
    }));

    return (
        <div
            aria-busy="true"
            aria-live="polite"
            className={`rounded-lg border border-border bg-surface p-5 ${className}`}
        >
            <p className="text-xs font-medium text-ink-muted">{label}</p>
            <div className="mt-4 space-y-3" aria-hidden="true">
                {rowItems.map((item) => (
                    <div key={item.id} className={`h-4 rounded bg-surface-subtle ${item.widthClass}`} />
                ))}
            </div>
        </div>
    );
}
