export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    suspended_at: string | null;
    avatar_path: string | null;
    created_at: string;
    updated_at: string;
    roles?: Role[];
}

export interface Role {
    id: number;
    name: string;
    created_at: string;
    updated_at: string;
    permissions?: Permission[];
    permissions_count?: number;
    users_count?: number;
}

export interface Permission {
    id: number;
    name: string;
    description: string;
}

export interface Activity {
    id: number;
    action: string;
    description: string;
    created_at: string;
    user?: User | null;
}

export interface PaginationLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    links: PaginationLink[];
    from: number | null;
    to: number | null;
    total: number;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: {
            success?: string;
            error?: string;
            token?: string;
        };
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: {
                user: User | null;
                permissions: string[];
                impersonator: string | null;
                unreadNotifications: number;
            };
            features: { emailVerification: boolean; registration: boolean };
        };
    }
}

export interface BrowserSession {
    key: string;
    browser: string;
    platform: string;
    mobile: boolean;
    ip_address: string;
    last_active: string;
    current: boolean;
}

export interface AppNotification {
    id: number;
    title: string;
    body: string;
    url: string | null;
    read_at: string | null;
    created_at: string;
}

export interface ApiToken {
    id: number;
    name: string;
    last_used_at: string | null;
    expires_at: string | null;
    created_at: string;
}
