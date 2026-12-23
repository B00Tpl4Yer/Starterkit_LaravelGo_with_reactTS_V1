import type { ErrorBag, Errors, SharedPageProps } from '@inertiajs/core';

export type { AuthShared, AuthUser, FlashMessages } from './inertia';

export type PageProps<T extends Record<string, unknown> = Record<string, unknown>> = T &
    SharedPageProps & {
        errors: Errors & ErrorBag;
    };

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number | null;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    first_page_url: string;
    from: number | null;
    last_page: number;
    last_page_url: string;
    links: PaginationLink[];
    next_page_url: string | null;
    path: string;
    per_page: number;
    prev_page_url: string | null;
    to: number | null;
    total: number;
}

export interface HttpErrorPayload {
    status: number;
    message: string;
}
