import { useCallback, useEffect, useSyncExternalStore } from 'react';

export type ThemeMode = 'light' | 'dark';

const THEME_STORAGE_KEY = 'starterkit-theme';
const listeners = new Set<() => void>();

function readStoredTheme(): ThemeMode {
    if (typeof window === 'undefined') {
        return 'light';
    }

    try {
        const stored = window.localStorage.getItem(THEME_STORAGE_KEY);
        if (stored === 'dark' || stored === 'light') {
            return stored;
        }
    } catch {
        // Storage access can be blocked in restricted browser contexts.
    }

    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export function applyThemeClass(theme: ThemeMode): void {
    if (typeof document === 'undefined') {
        return;
    }

    const root = document.documentElement;
    root.classList.toggle('dark', theme === 'dark');
    root.style.colorScheme = theme;
}

export function applyStoredTheme(): void {
    applyThemeClass(readStoredTheme());
}

function getThemeSnapshot(): ThemeMode {
    return readStoredTheme();
}

function getServerThemeSnapshot(): ThemeMode {
    return 'light';
}

function subscribeTheme(listener: () => void): () => void {
    listeners.add(listener);

    if (typeof window === 'undefined') {
        return () => {
            listeners.delete(listener);
        };
    }

    const handleStorage = (event: StorageEvent) => {
        if (event.key === THEME_STORAGE_KEY) {
            applyStoredTheme();
            listener();
        }
    };

    window.addEventListener('storage', handleStorage);

    return () => {
        listeners.delete(listener);
        window.removeEventListener('storage', handleStorage);
    };
}

function notifyThemeListeners(): void {
    listeners.forEach((listener) => listener());
}

export function useTheme() {
    const theme = useSyncExternalStore(subscribeTheme, getThemeSnapshot, getServerThemeSnapshot);

    useEffect(() => {
        applyThemeClass(theme);
    }, [theme]);

    const setTheme = useCallback((next: ThemeMode) => {
        try {
            window.localStorage.setItem(THEME_STORAGE_KEY, next);
        } catch {
            // Ignore write errors when browser storage is unavailable.
        }
        applyThemeClass(next);
        notifyThemeListeners();
    }, []);

    const toggleTheme = useCallback(() => {
        setTheme(theme === 'dark' ? 'light' : 'dark');
    }, [setTheme, theme]);

    return {
        theme,
        isDark: theme === 'dark',
        setTheme,
        toggleTheme,
    };
}
