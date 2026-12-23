import { Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { AuthLayout } from '@/layouts/AuthLayout';

export default function Login() {
    const { props } = usePage();
    const statusMessage = typeof props.status === 'string' && props.status.length > 0 ? props.status : null;

    const { data, setData, post, processing, errors, reset } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        post('/login', {
            onFinish: () => reset('password'),
        });
    };

    return (
        <AuthLayout title="Masuk ke Akun" subtitle="Gunakan email dan kata sandi yang terdaftar untuk melanjutkan.">
            {statusMessage ? (
                <div
                    role="status"
                    className="mb-5 rounded-md border border-info-border/45 bg-info-soft px-3.5 py-2.5 text-sm text-info-ink"
                >
                    {statusMessage}
                </div>
            ) : null}

            <form onSubmit={handleSubmit} className="space-y-4" noValidate>
                <Input
                    label="Email"
                    type="email"
                    name="email"
                    autoComplete="username"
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
                    autoComplete="current-password"
                    required
                    value={data.password}
                    onChange={(event) => setData('password', event.target.value)}
                    error={errors.password}
                />

                <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
                    <label className="inline-flex min-h-11 cursor-pointer items-center gap-2.5 text-sm text-ink">
                        <input
                            type="checkbox"
                            name="remember"
                            checked={data.remember}
                            onChange={(event) => setData('remember', event.target.checked)}
                            className="h-4 w-4 rounded border-border-strong accent-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                        />
                        <span>Ingat saya</span>
                    </label>

                    <Link
                        href="/forgot-password"
                        className="inline-flex min-h-11 items-center rounded-md px-1 text-sm font-medium text-primary hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    >
                        Lupa kata sandi?
                    </Link>
                </div>

                <Button type="submit" loading={processing} loadingLabel="Memproses..." className="w-full">
                    Masuk
                </Button>
            </form>
        </AuthLayout>
    );
}
