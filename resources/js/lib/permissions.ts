import type { PermissionItem } from '@/types/models';

export interface PermissionGroup {
    resource: string;
    items: PermissionItem[];
}

export function groupPermissionsByResource(permissions: PermissionItem[]): PermissionGroup[] {
    const groups = new Map<string, PermissionItem[]>();

    for (const perm of permissions) {
        const dotIndex = perm.name.indexOf('.');
        const resource = dotIndex > 0 ? perm.name.slice(0, dotIndex) : 'lainnya';
        const existing = groups.get(resource);
        if (existing) {
            existing.push(perm);
        } else {
            groups.set(resource, [perm]);
        }
    }

    return Array.from(groups.entries()).map(([resource, items]) => ({
        resource,
        items,
    }));
}

export function formatResourceLabel(resource: string): string {
    return resource.charAt(0).toUpperCase() + resource.slice(1);
}
