import type { SVGProps } from 'react';

type IconProps = SVGProps<SVGSVGElement>;

export function AlertIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M10 2.5L18 16.5H2L10 2.5Z" />
            <path d="M10 8V11.5" />
            <path d="M10 14H10.01" />
        </svg>
    );
}

export function SunIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="7" y="7" width="6" height="6" />
            <path d="M10 2V4" />
            <path d="M10 16V18" />
            <path d="M2 10H4" />
            <path d="M16 10H18" />
            <path d="M4.3 4.3L5.7 5.7" />
            <path d="M14.3 14.3L15.7 15.7" />
            <path d="M15.7 4.3L14.3 5.7" />
            <path d="M5.7 14.3L4.3 15.7" />
        </svg>
    );
}

export function MoonIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M16.5 11.8A6.5 6.5 0 0 1 8.2 3.5a6.5 6.5 0 1 0 8.3 8.3Z" />
        </svg>
    );
}

export function MenuIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M3 5H17" />
            <path d="M3 10H17" />
            <path d="M3 15H17" />
        </svg>
    );
}

export function CloseIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M4.5 4.5L15.5 15.5" />
            <path d="M15.5 4.5L4.5 15.5" />
        </svg>
    );
}

export function DashboardGridIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="3" y="3" width="6" height="6" />
            <rect x="11" y="3" width="6" height="6" />
            <rect x="3" y="11" width="6" height="6" />
            <rect x="11" y="11" width="6" height="6" />
        </svg>
    );
}

export function ShieldCheckIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M10 2.5L16.5 5V10C16.5 13.8 13.7 16.7 10 17.8C6.3 16.7 3.5 13.8 3.5 10V5L10 2.5Z" />
            <path d="M7.2 10.2L9.1 12.1L13 8.2" />
        </svg>
    );
}

export function EmptyLedgerIcon({ className = 'h-8 w-8', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="4" y="3" width="16" height="18" />
            <path d="M8 8H16" />
            <path d="M8 12H16" />
            <path d="M8 16H12" />
        </svg>
    );
}

export function LogoutIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M8 3H3.5V17H8" />
            <path d="M12.5 6.5L16.5 10L12.5 13.5" />
            <path d="M7 10H16" />
        </svg>
    );
}

export function SpinnerIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.75}
            strokeLinecap="square"
            aria-hidden="true"
            className={`animate-spin ${className}`}
            {...props}
        >
            <path d="M10 3A7 7 0 1 1 3 10" />
        </svg>
    );
}

export function UsersIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="6.5" y="3.5" width="7" height="6" />
            <path d="M3 16.5V14.5C3 12.8 4.4 11.5 6 11.5H14C15.6 11.5 17 12.8 17 14.5V16.5" />
        </svg>
    );
}

export function KeyIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="3" y="7" width="6" height="6" />
            <path d="M9 10H17" />
            <path d="M14 10V13" />
            <path d="M17 10V12.5" />
        </svg>
    );
}

export function ProfileIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <rect x="2.5" y="2.5" width="15" height="15" />
            <rect x="7.5" y="5.5" width="5" height="4.5" />
            <path d="M5 17.5V15C5 13.3 6.3 12 8 12H12C13.7 12 15 13.3 15 15V17.5" />
        </svg>
    );
}

export function EyeIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M2 10L6 5.5H14L18 10L14 14.5H6L2 10Z" />
            <rect x="8" y="8" width="4" height="4" />
        </svg>
    );
}

export function EyeOffIcon({ className = 'h-4 w-4', ...props }: IconProps) {
    return (
        <svg
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
            className={className}
            {...props}
        >
            <path d="M2 10L6 5.5H14L18 10L14 14.5H6L2 10Z" />
            <path d="M3.5 16.5L16.5 3.5" />
        </svg>
    );
}
