import '@inertiajs/core';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
}

export interface AuthShared {
    user: AuthUser | null;
    roles: string[];
    permissions: string[];
}

export interface FlashMessages {
    success?: string;
    error?: string;
    warning?: string;
    info?: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: FlashMessages;
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: AuthShared;
        };
    }
}
