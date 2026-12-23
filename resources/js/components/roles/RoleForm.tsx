import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useMemo } from 'react';
import { EmptyState } from '@/components/feedback/EmptyState';
import { FieldError } from '@/components/feedback/FieldError';
import { Button, buttonClasses } from '@/components/ui/Button';
import { Card, CardContent, CardHeader } from '@/components/ui/Card';
import { Input } from '@/components/ui/Input';
import { formatResourceLabel, groupPermissionsByResource } from '@/lib/permissions';
import type { PermissionItem } from '@/types/models';

interface RoleFormProps {
    submitUrl: string;
    method: 'post' | 'put';
    submitLabel: string;
    initialName?: string;
    initialPermissions?: string[];
    permissions: PermissionItem[];
}

export function RoleForm({
    submitUrl,
    method,
    submitLabel,
    initialName = '',
    initialPermissions = [],
    permissions,
}: RoleFormProps) {
    const { data, setData, post, put, processing, errors } = useForm({
        name: initialName,
        permissions: initialPermissions,
    });

    const grouped = useMemo(() => groupPermissionsByResource(permissions), [permissions]);

    const togglePermission = (permissionName: string) => {
        if (data.permissions.includes(permissionName)) {
            setData(
                'permissions',
                data.permissions.filter((item) => item !== permissionName),
            );
            return;
        }
        setData('permissions', [...data.permissions, permissionName]);
    };

    const toggleGroup = (items: PermissionItem[]) => {
        const names = items.map((item) => item.name);
        const allSelected = names.every((name) => data.permissions.includes(name));

        if (allSelected) {
            setData(
                'permissions',
                data.permissions.filter((item) => !names.includes(item)),
            );
            return;
        }

        const merged = Array.from(new Set([...data.permissions, ...names]));
        setData('permissions', merged);
    };

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (method === 'put') {
            put(submitUrl);
            return;
        }
        post(submitUrl);
    };

    return (
        <form onSubmit={handleSubmit} className="space-y-6" noValidate>
            <Card>
                <CardHeader title="Identitas Peran" description="Gunakan huruf kecil, angka, atau tanda hubung." />
                <CardContent>
                    <Input
                        label="Nama Peran"
                        name="name"
                        required
                        placeholder="editor"
                        hint="Contoh: editor, auditor, operator-keuangan"
                        value={data.name}
                        onChange={(event) => setData('name', event.target.value)}
                        error={errors.name}
                    />
                </CardContent>
            </Card>

            <Card>
                <CardHeader
                    title="Matriks Permission"
                    description="Pilih izin akses yang diberikan kepada peran ini."
                    actions={
                        <span className="text-xs font-medium text-ink-muted tabular-nums">
                            {data.permissions.length} dipilih
                        </span>
                    }
                />
                <CardContent className="space-y-4">
                    <FieldError message={errors.permissions} />

                    {grouped.length === 0 ? (
                        <EmptyState
                            title="Belum ada permission terdaftar"
                            description="Jalankan seeder RBAC untuk mengisi daftar permission dasar aplikasi."
                        />
                    ) : (
                        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
                            {grouped.map((group) => {
                                const allChecked = group.items.every((item) => data.permissions.includes(item.name));
                                return (
                                    <div
                                        key={group.resource}
                                        className="rounded-md border border-border bg-surface-subtle/30 p-4"
                                    >
                                        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-2.5">
                                            <h3 className="text-sm font-semibold text-ink">
                                                {formatResourceLabel(group.resource)}
                                            </h3>
                                            <button
                                                type="button"
                                                onClick={() => toggleGroup(group.items)}
                                                className="inline-flex min-h-11 items-center rounded-md px-2 text-xs font-medium text-primary hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                            >
                                                {allChecked ? 'Hapus semua' : 'Pilih semua'}
                                            </button>
                                        </div>
                                        <div className="mt-2 space-y-1">
                                            {group.items.map((perm) => {
                                                const checked = data.permissions.includes(perm.name);
                                                return (
                                                    <label
                                                        key={perm.id}
                                                        className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-2 hover:bg-surface-subtle"
                                                    >
                                                        <input
                                                            type="checkbox"
                                                            checked={checked}
                                                            onChange={() => togglePermission(perm.name)}
                                                            className="h-4 w-4 rounded border-border-strong accent-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                                        />
                                                        <span className="font-mono text-xs text-ink">{perm.name}</span>
                                                    </label>
                                                );
                                            })}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </CardContent>
            </Card>

            <div className="flex flex-wrap items-center gap-2">
                <Button type="submit" loading={processing} loadingLabel="Menyimpan...">
                    {submitLabel}
                </Button>
                <Link href="/roles" className={buttonClasses({ variant: 'secondary' })}>
                    Batal
                </Link>
            </div>
        </form>
    );
}
