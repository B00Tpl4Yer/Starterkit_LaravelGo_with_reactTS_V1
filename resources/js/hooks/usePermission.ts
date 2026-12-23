import { usePage } from '@inertiajs/react';
import { useCallback, useMemo } from 'react';

export function usePermission() {
    const { auth } = usePage().props;

    const roleSet = useMemo(() => new Set(auth.roles), [auth.roles]);
    const permissionSet = useMemo(() => new Set(auth.permissions), [auth.permissions]);
    const isSuperAdmin = roleSet.has('super-admin');

    const can = useCallback(
        (permission: string): boolean => isSuperAdmin || permissionSet.has(permission),
        [isSuperAdmin, permissionSet],
    );

    const canAny = useCallback(
        (required: string[]): boolean => {
            if (isSuperAdmin) {
                return true;
            }
            return required.some((permission) => permissionSet.has(permission));
        },
        [isSuperAdmin, permissionSet],
    );

    const canAll = useCallback(
        (required: string[]): boolean => {
            if (isSuperAdmin) {
                return true;
            }
            if (required.length === 0) {
                return false;
            }
            return required.every((permission) => permissionSet.has(permission));
        },
        [isSuperAdmin, permissionSet],
    );

    const hasRole = useCallback((role: string): boolean => roleSet.has(role), [roleSet]);

    const hasAnyRole = useCallback(
        (required: string[]): boolean => required.some((role) => roleSet.has(role)),
        [roleSet],
    );

    return {
        user: auth.user,
        roles: auth.roles,
        permissions: auth.permissions,
        isSuperAdmin,
        can,
        canAny,
        canAll,
        hasRole,
        hasAnyRole,
    };
}
