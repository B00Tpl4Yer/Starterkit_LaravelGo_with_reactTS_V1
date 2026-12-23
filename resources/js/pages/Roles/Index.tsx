import { Link, router } from '@inertiajs/react';
import { Can } from '@/components/auth/Can';
import { Badge } from '@/components/ui/Badge';
import { Button, buttonClasses } from '@/components/ui/Button';
import type { DataTableColumn } from '@/components/ui/DataTable';
import { DataTable } from '@/components/ui/DataTable';
import { usePermission } from '@/hooks/usePermission';
import { AppLayout } from '@/layouts/AppLayout';
import { swal } from '@/lib/swal';
import type { RoleItem } from '@/types/models';

interface RolesIndexProps {
    roles: RoleItem[];
}

export default function RolesIndex({ roles }: RolesIndexProps) {
    const { can } = usePermission();

    const handleDelete = async (role: RoleItem) => {
        const confirmed = await swal.confirmDelete(role.name);
        if (confirmed) {
            router.delete(`/roles/${role.id}`, {
                preserveScroll: true,
            });
        }
    };

    const columns: DataTableColumn<RoleItem>[] = [
        {
            key: 'name',
            header: 'Peran',
            render: (role) => (
                <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium text-ink">{role.name}</span>
                    {role.name === 'super-admin' ? <Badge variant="primary">Sistem</Badge> : null}
                </div>
            ),
        },
        {
            key: 'guard_name',
            header: 'Guard',
            render: (role) => <span className="font-mono text-xs text-ink-muted">{role.guard_name}</span>,
        },
        {
            key: 'users_count',
            header: 'Pengguna',
            align: 'right',
            numeric: true,
            render: (role) => <span>{role.users_count ?? 0}</span>,
        },
        {
            key: 'permissions_count',
            header: 'Permission',
            align: 'right',
            numeric: true,
            render: (role) => <span>{role.permissions?.length ?? 0}</span>,
        },
        {
            key: 'actions',
            header: 'Aksi',
            align: 'right',
            render: (role) => {
                const isSystemRole = role.name === 'super-admin';
                const inUse = (role.users_count ?? 0) > 0;

                if (isSystemRole) {
                    return <span className="text-xs text-ink-muted">Dilindungi</span>;
                }

                return (
                    <div className="flex flex-wrap justify-end gap-2">
                        <Can permission="roles.update">
                            <Link
                                href={`/roles/${role.id}/edit`}
                                className={buttonClasses({ variant: 'secondary', size: 'sm' })}
                            >
                                Edit
                            </Link>
                        </Can>
                        <Can permission="roles.delete">
                            <Button
                                variant="danger"
                                size="sm"
                                disabled={inUse}
                                title={inUse ? 'Peran masih dipakai oleh pengguna aktif' : undefined}
                                onClick={() => void handleDelete(role)}
                            >
                                Hapus
                            </Button>
                        </Can>
                    </div>
                );
            },
        },
    ];

    return (
        <AppLayout
            title="Peran"
            subtitle="Kelola peran RBAC dan sinkronisasi izin akses dari database."
            actions={
                <Can permission="roles.create">
                    <Link href="/roles/create" className={buttonClasses({ variant: 'primary' })}>
                        Tambah Peran
                    </Link>
                </Can>
            }
        >
            <DataTable
                columns={columns}
                rows={roles}
                getRowKey={(role) => role.id}
                caption="Daftar peran RBAC"
                emptyTitle="Belum ada peran"
                emptyDescription="Tambahkan peran pertama untuk mengatur kelompok hak akses pengguna."
                emptyAction={
                    can('roles.create') ? (
                        <Link href="/roles/create" className={buttonClasses({ variant: 'primary' })}>
                            Tambah Peran
                        </Link>
                    ) : undefined
                }
            />
        </AppLayout>
    );
}
