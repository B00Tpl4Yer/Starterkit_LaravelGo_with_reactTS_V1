import { router } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { EmptyState } from '@/components/feedback/EmptyState';
import { Badge } from '@/components/ui/Badge';
import { Card, CardContent, CardHeader } from '@/components/ui/Card';
import { Input } from '@/components/ui/Input';
import { AppLayout } from '@/layouts/AppLayout';
import { formatResourceLabel, groupPermissionsByResource } from '@/lib/permissions';
import type { PermissionItem } from '@/types/models';

interface PermissionsIndexProps {
    permissions: PermissionItem[];
    filters: {
        search: string;
    };
}

export default function PermissionsIndex({ permissions, filters }: PermissionsIndexProps) {
    const [search, setSearch] = useState(filters.search);
    const isFirstRender = useRef(true);

    useEffect(() => {
        if (isFirstRender.current) {
            isFirstRender.current = false;
            return;
        }

        const timer = window.setTimeout(() => {
            router.get('/permissions', search.trim() ? { search: search.trim() } : {}, {
                only: ['permissions', 'filters'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
            });
        }, 300);

        return () => window.clearTimeout(timer);
    }, [search]);

    const grouped = useMemo(() => groupPermissionsByResource(permissions), [permissions]);

    return (
        <AppLayout
            title="Permission"
            subtitle="Daftar izin akses aplikasi yang didefinisikan pada kode RBAC dan seeder (read-only)."
        >
            <Card>
                <CardContent>
                    <div className="max-w-md">
                        <Input
                            label="Cari Permission"
                            name="search"
                            type="search"
                            placeholder="users.view"
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                    </div>
                </CardContent>
            </Card>

            {grouped.length === 0 ? (
                <EmptyState
                    title="Permission tidak ditemukan"
                    description={
                        search.trim()
                            ? `Tidak ada permission yang cocok dengan kata kunci "${search.trim()}".`
                            : 'Belum ada permission terdaftar pada database.'
                    }
                />
            ) : (
                <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                    {grouped.map((group) => (
                        <Card key={group.resource}>
                            <CardHeader
                                title={formatResourceLabel(group.resource)}
                                actions={
                                    <span className="text-xs font-medium text-ink-muted tabular-nums">
                                        {group.items.length} izin
                                    </span>
                                }
                            />
                            <CardContent className="p-0">
                                <ul className="divide-y divide-border">
                                    {group.items.map((perm) => (
                                        <li
                                            key={perm.id}
                                            className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:px-6"
                                        >
                                            <div className="min-w-0">
                                                <p className="font-mono text-xs font-medium text-ink">{perm.name}</p>
                                                <p className="mt-0.5 text-xs text-ink-muted">
                                                    guard: {perm.guard_name}
                                                </p>
                                            </div>
                                            <div className="flex flex-wrap gap-1.5">
                                                {perm.roles && perm.roles.length > 0 ? (
                                                    perm.roles.map((roleName) => (
                                                        <Badge key={roleName} variant="neutral">
                                                            {roleName}
                                                        </Badge>
                                                    ))
                                                ) : (
                                                    <span className="text-xs text-ink-muted">Belum ditetapkan</span>
                                                )}
                                            </div>
                                        </li>
                                    ))}
                                </ul>
                            </CardContent>
                        </Card>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
