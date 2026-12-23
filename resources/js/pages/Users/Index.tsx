import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Can } from '@/components/auth/Can';
import { Badge } from '@/components/ui/Badge';
import { Button, buttonClasses } from '@/components/ui/Button';
import { Card, CardContent } from '@/components/ui/Card';
import type { DataTableColumn } from '@/components/ui/DataTable';
import { DataTable } from '@/components/ui/DataTable';
import { Input } from '@/components/ui/Input';
import { Pagination } from '@/components/ui/Pagination';
import { Select } from '@/components/ui/Select';
import { usePermission } from '@/hooks/usePermission';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDate } from '@/lib/format';
import { swal } from '@/lib/swal';
import type { Paginated } from '@/types';
import type { RoleItem, UserRow } from '@/types/models';

interface UsersIndexProps {
    users: Paginated<UserRow>;
    roles: RoleItem[];
    filters: {
        search: string;
        role: string;
        sort: string;
        dir: string;
    };
}

export default function UsersIndex({ users, roles, filters }: UsersIndexProps) {
    const { user: currentUser, isSuperAdmin, can } = usePermission();
    const [search, setSearch] = useState(filters.search);
    const [roleFilter, setRoleFilter] = useState(filters.role);
    const isFirstRender = useRef(true);

    useEffect(() => {
        if (isFirstRender.current) {
            isFirstRender.current = false;
            return;
        }

        const timer = window.setTimeout(() => {
            const params: Record<string, string> = {};
            if (search.trim()) {
                params.search = search.trim();
            }
            if (roleFilter) {
                params.role = roleFilter;
            }
            if (filters.sort) {
                params.sort = filters.sort;
            }
            if (filters.dir) {
                params.dir = filters.dir;
            }

            router.get('/users', params, {
                only: ['users', 'filters'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
            });
        }, 300);

        return () => window.clearTimeout(timer);
    }, [search, roleFilter, filters.sort, filters.dir]);

    const handleDelete = async (target: UserRow) => {
        const confirmed = await swal.confirmDelete(target.name);
        if (confirmed) {
            router.delete(`/users/${target.id}`, {
                preserveScroll: true,
            });
        }
    };

    const hasActiveFilters = Boolean(search.trim() || roleFilter);

    const resetFilters = () => {
        setSearch('');
        setRoleFilter('');
    };

    const columns: DataTableColumn<UserRow>[] = [
        {
            key: 'name',
            header: 'Pengguna',
            render: (row) => (
                <div className="min-w-0">
                    <p className="font-medium text-ink">{row.name}</p>
                    <p className="truncate text-xs text-ink-muted">{row.email}</p>
                </div>
            ),
        },
        {
            key: 'roles',
            header: 'Peran',
            render: (row) => {
                const rowRoles = row.roles ?? [];
                if (rowRoles.length === 0) {
                    return <span className="text-xs text-ink-muted">Tanpa peran</span>;
                }
                return (
                    <div className="flex flex-wrap gap-1.5">
                        {rowRoles.map((role) => (
                            <Badge key={role.id} variant={role.name === 'super-admin' ? 'primary' : 'neutral'}>
                                {role.name}
                            </Badge>
                        ))}
                    </div>
                );
            },
        },
        {
            key: 'email_verified_at',
            header: 'Status Email',
            render: (row) =>
                row.email_verified_at ? (
                    <Badge variant="success">Terverifikasi</Badge>
                ) : (
                    <Badge variant="warning">Belum verifikasi</Badge>
                ),
        },
        {
            key: 'created_at',
            header: 'Terdaftar',
            numeric: true,
            render: (row) => <span className="whitespace-nowrap text-ink-muted">{formatDate(row.created_at)}</span>,
        },
        {
            key: 'actions',
            header: 'Aksi',
            align: 'right',
            render: (row) => {
                const isSelf = currentUser?.id === row.id;
                const targetIsSuper = (row.roles ?? []).some((role) => role.name === 'super-admin');
                const restricted = targetIsSuper && !isSuperAdmin;

                if (restricted) {
                    return <span className="text-xs text-ink-muted">Dilindungi</span>;
                }

                return (
                    <div className="flex flex-wrap justify-end gap-2">
                        <Can permission="users.update">
                            <Link
                                href={`/users/${row.id}/edit`}
                                className={buttonClasses({ variant: 'secondary', size: 'sm' })}
                            >
                                Edit
                            </Link>
                        </Can>
                        <Can permission="users.delete">
                            <Button
                                variant="danger"
                                size="sm"
                                disabled={isSelf}
                                title={isSelf ? 'Tidak dapat menghapus akun sendiri' : undefined}
                                onClick={() => void handleDelete(row)}
                            >
                                {isSelf ? 'Akun Anda' : 'Hapus'}
                            </Button>
                        </Can>
                    </div>
                );
            },
        },
    ];

    const roleOptions = roles.map((role) => ({
        value: role.name,
        label: role.name,
    }));

    return (
        <AppLayout
            title="Pengguna"
            subtitle="Kelola akun pengguna, pencarian, pagination, dan penetapan peran."
            actions={
                <Can permission="users.create">
                    <Link href="/users/create" className={buttonClasses({ variant: 'primary' })}>
                        Tambah Pengguna
                    </Link>
                </Can>
            }
        >
            <Card>
                <CardContent className="grid grid-cols-1 gap-4 sm:grid-cols-12">
                    <Input
                        label="Cari Pengguna"
                        name="search"
                        type="search"
                        placeholder="Nama atau email"
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                        containerClassName="sm:col-span-7"
                    />
                    <Select
                        label="Filter Peran"
                        name="role"
                        placeholder="Semua peran"
                        options={roleOptions}
                        value={roleFilter}
                        onChange={(event) => setRoleFilter(event.target.value)}
                        containerClassName="sm:col-span-5"
                    />
                </CardContent>
            </Card>

            <DataTable
                columns={columns}
                rows={users.data}
                getRowKey={(row) => row.id}
                caption="Daftar pengguna"
                emptyTitle={hasActiveFilters ? 'Pengguna tidak ditemukan' : 'Belum ada pengguna'}
                emptyDescription={
                    hasActiveFilters
                        ? 'Tidak ada pengguna yang cocok dengan pencarian atau filter peran saat ini.'
                        : 'Tambahkan pengguna pertama untuk mulai mengelola akses aplikasi.'
                }
                emptyAction={
                    hasActiveFilters ? (
                        <Button variant="secondary" onClick={resetFilters}>
                            Reset Filter
                        </Button>
                    ) : can('users.create') ? (
                        <Link href="/users/create" className={buttonClasses({ variant: 'primary' })}>
                            Tambah Pengguna
                        </Link>
                    ) : undefined
                }
            />

            <Pagination meta={users} />
        </AppLayout>
    );
}
