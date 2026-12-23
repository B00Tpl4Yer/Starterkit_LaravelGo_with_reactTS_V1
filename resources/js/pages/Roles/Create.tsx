import { RoleForm } from '@/components/roles/RoleForm';
import { AppLayout } from '@/layouts/AppLayout';
import type { PermissionItem } from '@/types/models';

interface RolesCreateProps {
    permissions: PermissionItem[];
}

export default function RolesCreate({ permissions }: RolesCreateProps) {
    return (
        <AppLayout title="Tambah Peran" subtitle="Buat peran baru dan tentukan daftar permission yang aktif.">
            <RoleForm submitUrl="/roles" method="post" submitLabel="Simpan Peran" permissions={permissions} />
        </AppLayout>
    );
}
