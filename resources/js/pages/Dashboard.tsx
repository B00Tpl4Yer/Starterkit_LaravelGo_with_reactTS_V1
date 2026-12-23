import { EmptyState } from '@/components/feedback/EmptyState';
import { ShieldCheckIcon } from '@/components/icons/ArchitecturalIcons';
import { Badge } from '@/components/ui/Badge';
import { Card, CardContent, CardHeader } from '@/components/ui/Card';
import { usePermission } from '@/hooks/usePermission';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/format';

export default function Dashboard() {
    const { user, roles, permissions, isSuperAdmin } = usePermission();

    return (
        <AppLayout title="Dashboard" subtitle="Ringkasan identitas akun dan hak akses aktif pada sesi saat ini.">
            <Card>
                <CardHeader
                    title="Informasi Akun Aktif"
                    description="Data ini diambil langsung dari sesi autentikasi dan shared props server."
                />
                <CardContent>
                    {user ? (
                        <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            <div className="rounded-md border border-border bg-surface-subtle/40 p-4">
                                <dt className="text-xs font-medium text-ink-muted">Nama Pengguna</dt>
                                <dd className="mt-1.5 text-sm font-semibold text-ink">{user.name}</dd>
                            </div>

                            <div className="rounded-md border border-border bg-surface-subtle/40 p-4">
                                <dt className="text-xs font-medium text-ink-muted">Alamat Email</dt>
                                <dd className="mt-1.5 break-all text-sm font-semibold text-ink">{user.email}</dd>
                            </div>

                            <div className="rounded-md border border-border bg-surface-subtle/40 p-4 sm:col-span-2 lg:col-span-1">
                                <dt className="text-xs font-medium text-ink-muted">Status Verifikasi Email</dt>
                                <dd className="mt-1.5 flex flex-wrap items-center gap-2">
                                    {user.email_verified_at ? (
                                        <>
                                            <Badge variant="success">Terverifikasi</Badge>
                                            <span className="text-xs text-ink-muted tabular-nums">
                                                {formatDateTime(user.email_verified_at)}
                                            </span>
                                        </>
                                    ) : (
                                        <Badge variant="warning">Belum terverifikasi</Badge>
                                    )}
                                </dd>
                            </div>
                        </dl>
                    ) : (
                        <EmptyState
                            title="Data sesi tidak tersedia"
                            description="Tidak ada data pengguna aktif yang dikirim oleh server pada sesi ini."
                        />
                    )}
                </CardContent>
            </Card>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                <Card className="lg:col-span-5">
                    <CardHeader title="Role Aktif" description="Daftar role RBAC yang melekat pada akun Anda." />
                    <CardContent>
                        {roles.length > 0 ? (
                            <div className="flex flex-wrap gap-2">
                                {roles.map((roleName) => (
                                    <Badge key={roleName} variant={roleName === 'super-admin' ? 'primary' : 'neutral'}>
                                        {roleName}
                                    </Badge>
                                ))}
                            </div>
                        ) : (
                            <EmptyState
                                title="Belum ada role"
                                description="Akun Anda belum ditetapkan ke role mana pun oleh administrator."
                            />
                        )}

                        {isSuperAdmin ? (
                            <div className="mt-4 flex items-start gap-2.5 rounded-md border border-primary/30 bg-primary-soft px-3.5 py-3 text-xs leading-relaxed text-primary-tint-ink">
                                <ShieldCheckIcon className="mt-0.5 h-4 w-4 shrink-0" />
                                <span>
                                    Role super-admin aktif. Seluruh hak akses endpoint aplikasi diberikan oleh policy
                                    server.
                                </span>
                            </div>
                        ) : null}
                    </CardContent>
                </Card>

                <Card className="lg:col-span-7">
                    <CardHeader
                        title="Permission Tersimpan"
                        description="Izin langsung dan izin turunan role yang aktif dari database RBAC."
                        actions={
                            <span className="text-xs font-medium text-ink-muted tabular-nums">
                                {permissions.length} izin
                            </span>
                        }
                    />
                    <CardContent>
                        {permissions.length > 0 ? (
                            <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                                {permissions.map((permissionName) => (
                                    <li
                                        key={permissionName}
                                        className="rounded-md border border-border bg-surface-subtle/40 px-3 py-2 font-mono text-xs text-ink"
                                    >
                                        {permissionName}
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <EmptyState
                                title="Tidak ada daftar permission langsung"
                                description={
                                    isSuperAdmin
                                        ? 'Akun ini berjalan dengan akses super-admin, sehingga tidak membutuhkan penetapan permission satu per satu.'
                                        : 'Belum ada permission yang diberikan langsung ke role atau akun ini.'
                                }
                            />
                        )}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
