import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { PasswordInput } from '@/components/ui/PasswordInput';
import { AuthLayout } from '@/layouts/AuthLayout';

export default function Register() {
    const { data, setData, post, processing, errors, reset } = useForm({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        post('/register', {
            onFinish: () => reset('password', 'password_confirmation'),
        });
    };

    return (
        <AuthLayout title="Buat Akun Baru" subtitle="Daftarkan akun baru dengan peran pengguna standar.">
            <form onSubmit={handleSubmit} className="space-y-4" noValidate>
                <Input
                    label="Nama Lengkap"
                    type="text"
                    name="name"
                    autoComplete="name"
                    required
                    placeholder="Nama lengkap Anda"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    error={errors.name}
                />

                <Input
                    label="Email"
                    type="email"
                    name="email"
                    autoComplete="email"
                    required
                    placeholder="email@example.com"
                    value={data.email}
                    onChange={(event) => setData('email', event.target.value)}
                    error={errors.email}
                />

                <PasswordInput
                    label="Kata Sandi"
                    name="password"
                    autoComplete="new-password"
                    required
                    hint="Minimal 8 karakter."
                    value={data.password}
                    onChange={(event) => setData('password', event.target.value)}
                    error={errors.password}
                />

                <PasswordInput
                    label="Konfirmasi Kata Sandi"
                    name="password_confirmation"
                    autoComplete="new-password"
                    required
                    value={data.password_confirmation}
                    onChange={(event) => setData('password_confirmation', event.target.value)}
                    error={errors.password_confirmation}
                />

                <Button type="submit" loading={processing} loadingLabel="Mendaftarkan..." className="w-full">
                    Daftar Akun
                </Button>
            </form>

            <div className="mt-5 border-t border-border pt-4 text-center text-sm text-ink-muted">
                <span>Sudah punya akun? </span>
                <Link
                    href="/login"
                    className="inline-flex min-h-11 items-center rounded-md px-1 font-medium text-primary hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                >
                    Masuk
                </Link>
            </div>
        </AuthLayout>
    );
}
