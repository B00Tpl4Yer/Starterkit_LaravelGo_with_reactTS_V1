import type { ReactNode } from 'react';
import { usePermission } from '@/hooks/usePermission';

interface CanProps {
    permission?: string;
    anyPermission?: string[];
    allPermissions?: string[];
    role?: string;
    anyRole?: string[];
    fallback?: ReactNode;
    children: ReactNode;
}

export function Can({ permission, anyPermission, allPermissions, role, anyRole, fallback = null, children }: CanProps) {
    const { can, canAny, canAll, hasRole, hasAnyRole } = usePermission();

    const hasConstraint =
        permission !== undefined ||
        anyPermission !== undefined ||
        allPermissions !== undefined ||
        role !== undefined ||
        anyRole !== undefined;

    if (!hasConstraint) {
        return <>{fallback}</>;
    }

    const allowed =
        (permission === undefined || can(permission)) &&
        (anyPermission === undefined || canAny(anyPermission)) &&
        (allPermissions === undefined || canAll(allPermissions)) &&
        (role === undefined || hasRole(role)) &&
        (anyRole === undefined || hasAnyRole(anyRole));

    return <>{allowed ? children : fallback}</>;
}
