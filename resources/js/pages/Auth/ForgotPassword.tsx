import { Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { AuthLayout } from '@/layouts/AuthLayout';

export default function ForgotPassword() {
    const { props } = usePage();
    const statusMessage = typeof props.status === 'string' && props.status.length > 0 ? props.status : null;

    const { data, setData, post, processing, errors } = useForm({
        email: '',
    });

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        post('/forgot-password');
    };

    return (
        <AuthLayout
            title="Lupa Kata Sandi"
            subtitle="Masukkan alamat email akun Anda untuk menerima tautan pengaturan ulang kata sandi."
        >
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
                    autoComplete="email"
                    required
                    placeholder="email@example.com"
                    value={data.email}
                    onChange={(event) => setData('email', event.target.value)}
                    error={errors.email}
                />

                <Button type="submit" loading={processing} loadingLabel="Mengirim tautan..." className="w-full">
                    Kirim Tautan Reset
                </Button>
            </form>

            <div className="mt-5 border-t border-border pt-4 text-center">
                <Link
                    href="/login"
                    className="inline-flex min-h-11 items-center rounded-md px-2 text-sm font-medium text-primary hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                >
                    Kembali ke halaman masuk
                </Link>
            </div>
        </AuthLayout>
    );
}
