import { UserForm } from '@/components/users/UserForm';
import { AppLayout } from '@/layouts/AppLayout';
import type { RoleItem } from '@/types/models';

interface UsersCreateProps {
    roles: RoleItem[];
}

export default function UsersCreate({ roles }: UsersCreateProps) {
    return (
        <AppLayout title="Tambah Pengguna" subtitle="Buat akun baru dan tetapkan peran RBAC.">
            <UserForm submitUrl="/users" method="post" submitLabel="Simpan Pengguna" roles={roles} />
        </AppLayout>
    );
}
