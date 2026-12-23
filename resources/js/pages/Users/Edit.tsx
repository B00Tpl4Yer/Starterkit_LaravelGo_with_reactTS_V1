import { UserForm } from '@/components/users/UserForm';
import { AppLayout } from '@/layouts/AppLayout';
import type { RoleItem, UserRow } from '@/types/models';

interface UsersEditProps {
    user: UserRow;
    assignedRoles: string[];
    roles: RoleItem[];
}

export default function UsersEdit({ user, assignedRoles, roles }: UsersEditProps) {
    return (
        <AppLayout
            title={`Edit Pengguna: ${user.name}`}
            subtitle="Perbarui identitas akun, kata sandi opsional, dan peran."
        >
            <UserForm
                submitUrl={`/users/${user.id}`}
                method="put"
                submitLabel="Simpan Perubahan"
                isEdit
                initialName={user.name}
                initialEmail={user.email}
                initialRoles={assignedRoles}
                roles={roles}
            />
        </AppLayout>
    );
}
