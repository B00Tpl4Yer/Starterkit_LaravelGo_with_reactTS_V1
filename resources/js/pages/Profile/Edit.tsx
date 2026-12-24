import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Card, CardContent, CardHeader } from '@/components/ui/Card';
import { Input } from '@/components/ui/Input';
import { PasswordInput } from '@/components/ui/PasswordInput';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/format';
import type { AuthUser } from '@/types';

interface ProfileEditProps {
    user: AuthUser;
}

export default function ProfileEdit({ user }: ProfileEditProps) {
    const profileForm = useForm({
        name: user.name,
        email: user.email,
    });

    const passwordForm = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    const handleProfileSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        profileForm.put('/profile', {
            errorBag: 'updateProfile',
            preserveScroll: true,
            onSuccess: (page) => {
                const nextUser = page.props.auth.user;
                if (nextUser !== null) {
                    profileForm.setData({ name: nextUser.name, email: nextUser.email });
                    profileForm.setDefaults({ name: nextUser.name, email: nextUser.email });
                }
            },
        });
    };

    const handlePasswordSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        passwordForm.put('/profile/password', {
            errorBag: 'updatePassword',
            preserveScroll: true,
            onSuccess: () => passwordForm.reset(),
        });
    };

    return (
        <AppLayout title="Profil Saya" subtitle="Perbarui informasi akun dan kata sandi untuk sesi aktif Anda.">
            <div className="max-w-3xl space-y-6">
                <Card>
                    <CardHeader
                        title="Informasi Profil"
                        description="Perubahan alamat email akan mereset status verifikasi email akun Anda."
                    />
                    <CardContent>
                        <form onSubmit={handleProfileSubmit} className="space-y-4" noValidate>
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <Input
                                    label="Nama Lengkap"
                                    type="text"
                                    name="name"
                                    autoComplete="name"
                                    required
                                    placeholder="Nama lengkap Anda"
                                    value={profileForm.data.name}
                                    onChange={(event) => profileForm.setData('name', event.target.value)}
                                    error={profileForm.errors.name}
                                />

                                <Input
                                    label="Alamat Email"
                                    type="email"
                                    name="email"
                                    autoComplete="email"
                                    required
                                    placeholder="email@example.com"
                                    value={profileForm.data.email}
                                    onChange={(event) => profileForm.setData('email', event.target.value)}
                                    error={profileForm.errors.email}
                                />
                            </div>

                            <div className="flex flex-wrap items-center gap-2 pt-1 text-xs text-ink-muted">
                                <span>Status verifikasi email:</span>
                                {user.email_verified_at ? (
                                    <>
                                        <Badge variant="success">Terverifikasi</Badge>
                                        <span className="tabular-nums">{formatDateTime(user.email_verified_at)}</span>
                                    </>
                                ) : (
                                    <Badge variant="warning">Belum terverifikasi</Badge>
                                )}
                            </div>

                            <div className="flex flex-wrap items-center gap-2 pt-2">
                                <Button type="submit" loading={profileForm.processing} loadingLabel="Menyimpan...">
                                    Simpan Profil
                                </Button>
                            </div>
                        </form>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader
                        title="Ubah Kata Sandi"
                        description="Setelah kata sandi diganti, sesi di perangkat lain akan otomatis keluar."
                    />
                    <CardContent>
                        <form onSubmit={handlePasswordSubmit} className="space-y-4" noValidate>
                            <PasswordInput
                                label="Kata Sandi Saat Ini"
                                name="current_password"
                                autoComplete="current-password"
                                required
                                value={passwordForm.data.current_password}
                                onChange={(event) => passwordForm.setData('current_password', event.target.value)}
                                error={passwordForm.errors.current_password}
                            />

                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <PasswordInput
                                    label="Kata Sandi Baru"
                                    name="password"
                                    autoComplete="new-password"
                                    required
                                    hint="Minimal 8 karakter."
                                    value={passwordForm.data.password}
                                    onChange={(event) => passwordForm.setData('password', event.target.value)}
                                    error={passwordForm.errors.password}
                                />

                                <PasswordInput
                                    label="Konfirmasi Kata Sandi Baru"
                                    name="password_confirmation"
                                    autoComplete="new-password"
                                    required
                                    value={passwordForm.data.password_confirmation}
                                    onChange={(event) =>
                                        passwordForm.setData('password_confirmation', event.target.value)
                                    }
                                    error={passwordForm.errors.password_confirmation}
                                />
                            </div>

                            <div className="flex flex-wrap items-center gap-2 pt-2">
                                <Button type="submit" loading={passwordForm.processing} loadingLabel="Memperbarui...">
                                    Perbarui Kata Sandi
                                </Button>
                            </div>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
