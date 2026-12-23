import { MoonIcon, SunIcon } from '@/components/icons/ArchitecturalIcons';
import { useTheme } from '@/hooks/useTheme';

interface ThemeToggleProps {
    compact?: boolean;
    className?: string;
}

export function ThemeToggle({ compact = false, className = '' }: ThemeToggleProps) {
    const { isDark, toggleTheme } = useTheme();
    const label = isDark ? 'Tema terang' : 'Tema gelap';

    return (
        <button
            type="button"
            onClick={toggleTheme}
            aria-pressed={isDark}
            aria-label={isDark ? 'Aktifkan tema terang' : 'Aktifkan tema gelap'}
            className={[
                'inline-flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-md border border-border-strong',
                'bg-surface px-3 text-sm font-medium text-ink transition-colors duration-150',
                'hover:bg-surface-subtle focus-visible:outline-2 focus-visible:outline-offset-2',
                'focus-visible:outline-primary active:opacity-90',
                className,
            ].join(' ')}
        >
            {isDark ? <SunIcon className="h-4 w-4 shrink-0" /> : <MoonIcon className="h-4 w-4 shrink-0" />}
            <span className={compact ? 'hidden sm:inline' : 'inline'}>{label}</span>
        </button>
    );
}
