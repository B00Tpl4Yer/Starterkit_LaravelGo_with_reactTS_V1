import { RoleForm } from '@/components/roles/RoleForm';
import { AppLayout } from '@/layouts/AppLayout';
import type { PermissionItem, RoleItem } from '@/types/models';

interface RolesEditProps {
    role: RoleItem;
    assignedPermissions: string[];
    permissions: PermissionItem[];
}

export default function RolesEdit({ role, assignedPermissions, permissions }: RolesEditProps) {
    return (
        <AppLayout
            title={`Edit Peran: ${role.name}`}
            subtitle="Perbarui nama peran dan sinkronisasi daftar permission."
        >
            <RoleForm
                submitUrl={`/roles/${role.id}`}
                method="put"
                submitLabel="Simpan Perubahan"
                initialName={role.name}
                initialPermissions={assignedPermissions}
                permissions={permissions}
            />
        </AppLayout>
    );
}
