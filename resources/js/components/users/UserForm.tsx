import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { EmptyState } from '@/components/feedback/EmptyState';
import { FieldError } from '@/components/feedback/FieldError';
import { Badge } from '@/components/ui/Badge';
import { Button, buttonClasses } from '@/components/ui/Button';
import { Card, CardContent, CardHeader } from '@/components/ui/Card';
import { Input } from '@/components/ui/Input';
import { usePermission } from '@/hooks/usePermission';
import type { RoleItem } from '@/types/models';

interface UserFormProps {
    submitUrl: string;
    method: 'post' | 'put';
    submitLabel: string;
    isEdit?: boolean;
    initialName?: string;
    initialEmail?: string;
    initialRoles?: string[];
    roles: RoleItem[];
}

export function UserForm({
    submitUrl,
    method,
    submitLabel,
    isEdit = false,
    initialName = '',
    initialEmail = '',
    initialRoles = [],
    roles,
}: UserFormProps) {
    const { isSuperAdmin } = usePermission();

    const { data, setData, post, put, processing, errors, reset } = useForm({
        name: initialName,
        email: initialEmail,
        password: '',
        password_confirmation: '',
        roles: initialRoles,
    });

    const toggleRole = (roleName: string) => {
        if (roleName === 'super-admin' && !isSuperAdmin) {
            return;
        }
        if (data.roles.includes(roleName)) {
            setData(
                'roles',
                data.roles.filter((item) => item !== roleName),
            );
            return;
        }
        setData('roles', [...data.roles, roleName]);
    };

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const options = {
            onFinish: () => reset('password', 'password_confirmation'),
        };
        if (method === 'put') {
            put(submitUrl, options);
            return;
        }
        post(submitUrl, options);
    };

    return (
        <form onSubmit={handleSubmit} className="space-y-6" noValidate>
            <Card>
                <CardHeader title="Informasi Akun" description="Pastikan alamat email unik dan valid." />
                <CardContent className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <Input
                        label="Nama Lengkap"
                        name="name"
                        autoComplete="name"
                        required
                        placeholder="Nama Pengguna"
                        value={data.name}
                        onChange={(event) => setData('name', event.target.value)}
                        error={errors.name}
                    />

                    <Input
                        label="Alamat Email"
                        type="email"
                        name="email"
                        autoComplete="email"
                        required
                        placeholder="email@example.com"
                        value={data.email}
                        onChange={(event) => setData('email', event.target.value)}
                        error={errors.email}
                    />

                    <Input
                        label="Kata Sandi"
                        type="password"
                        name="password"
                        autoComplete="new-password"
                        required={!isEdit}
                        hint={isEdit ? 'Kosongkan jika tidak ingin mengubah kata sandi.' : 'Minimal 8 karakter.'}
                        value={data.password}
                        onChange={(event) => setData('password', event.target.value)}
                        error={errors.password}
                    />

                    <Input
                        label="Konfirmasi Kata Sandi"
                        type="password"
                        name="password_confirmation"
                        autoComplete="new-password"
                        required={!isEdit}
                        value={data.password_confirmation}
                        onChange={(event) => setData('password_confirmation', event.target.value)}
                        error={errors.password_confirmation}
                    />
                </CardContent>
            </Card>

            <Card>
                <CardHeader
                    title="Penetapan Peran"
                    description="Pilih peran RBAC yang berlaku untuk pengguna ini."
                    actions={
                        <span className="text-xs font-medium text-ink-muted tabular-nums">
                            {data.roles.length} peran
                        </span>
                    }
                />
                <CardContent className="space-y-3">
                    <FieldError message={errors.roles} />

                    {roles.length === 0 ? (
                        <EmptyState
                            title="Belum ada peran tersedia"
                            description="Tambahkan peran terlebih dahulu sebelum menetapkannya ke pengguna."
                        />
                    ) : (
                        <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
                            {roles.map((role) => {
                                const checked = data.roles.includes(role.name);
                                const locked = role.name === 'super-admin' && !isSuperAdmin;
                                return (
                                    <label
                                        key={role.id}
                                        className={[
                                            'flex min-h-11 items-center gap-3 rounded-md border px-3 py-2',
                                            locked
                                                ? 'cursor-not-allowed border-border bg-surface-subtle/50 opacity-60'
                                                : 'cursor-pointer border-border-strong bg-surface hover:bg-surface-subtle',
                                        ].join(' ')}
                                    >
                                        <input
                                            type="checkbox"
                                            checked={checked}
                                            disabled={locked}
                                            onChange={() => toggleRole(role.name)}
                                            className="h-4 w-4 rounded border-border-strong accent-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                        />
                                        <span className="min-w-0 flex-1 truncate text-sm font-medium text-ink">
                                            {role.name}
                                        </span>
                                        {role.name === 'super-admin' ? <Badge variant="primary">Sistem</Badge> : null}
                                    </label>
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
                <Link href="/users" className={buttonClasses({ variant: 'secondary' })}>
                    Batal
                </Link>
            </div>
        </form>
    );
}
