export interface PermissionItem {
    id: number;
    name: string;
    guard_name: string;
    roles?: string[];
}

export interface RoleItem {
    id: number;
    name: string;
    guard_name: string;
    team_id?: string;
    users_count?: number;
    permissions?: PermissionItem[];
}

export interface UserRow {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at?: string;
    roles?: RoleItem[];
}
