import { Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useEffect, useState } from 'react';
import { AlertIcon } from '@/components/icons/ArchitecturalIcons';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { PasswordInput } from '@/components/ui/PasswordInput';
import { AuthLayout } from '@/layouts/AuthLayout';

const LOCKOUT_PREFIX = 'Terlalu banyak percobaan masuk';

interface LockoutState {
    email: string;
    remainingMinutes: number;
}

function parseLockoutMinutes(message: string | undefined): number | null {
    if (!message || !message.includes(LOCKOUT_PREFIX)) {
        return null;
    }

    const match = /(\d+)\s+menit/i.exec(message);
    const rawMinutes = match?.[1];
    if (!rawMinutes) {
        return null;
    }

    const minutes = Number.parseInt(rawMinutes, 10);
    return Number.isFinite(minutes) && minutes > 0 ? minutes : null;
}

export default function Login() {
    const { props, flash } = usePage();
    const statusMessage = typeof props.status === 'string' && props.status.length > 0 ? props.status : null;
    const [lockout, setLockout] = useState<LockoutState | null>(null);

    const { data, setData, post, processing, errors, reset } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    const isTicking = lockout !== null && lockout.remainingMinutes > 0;

    useEffect(() => {
        if (!isTicking) {
            return undefined;
        }

        const intervalId = window.setInterval(() => {
            setLockout((current) => {
                if (current === null || current.remainingMinutes <= 0) {
                    return current;
                }
                return {
                    email: current.email,
                    remainingMinutes: Math.max(0, current.remainingMinutes - 1),
                };
            });
        }, 60_000);

        return () => {
            window.clearInterval(intervalId);
        };
    }, [isTicking]);

    const normalizedEmail = data.email.trim().toLowerCase();
    const lockedMinutes =
        lockout !== null && normalizedEmail === lockout.email && lockout.remainingMinutes > 0
            ? lockout.remainingMinutes
            : null;
    const isCurrentEmailLocked = lockedMinutes !== null;
    const errorLockoutMinutes = parseLockoutMinutes(errors.email);
    const flashLockoutMinutes = parseLockoutMinutes(flash.error);
    const activeLockoutMinutes =
        lockedMinutes !== null ? lockedMinutes : lockout === null ? (errorLockoutMinutes ?? flashLockoutMinutes) : null;

    const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (isCurrentEmailLocked) {
            return;
        }

        const submittedEmail = normalizedEmail;
        post('/login', {
            onFinish: () => reset('password'),
            onError: (formErrors) => {
                const minutes = parseLockoutMinutes(formErrors.email);
                if (minutes !== null) {
                    setLockout({ email: submittedEmail, remainingMinutes: minutes });
                    return;
                }
                setLockout((current) => (current?.email === submittedEmail ? null : current));
            },
        });
    };

    const emailFieldError = errorLockoutMinutes !== null ? undefined : errors.email;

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

            {activeLockoutMinutes !== null ? (
                <div
                    id="login-lockout-alert"
                    role="alert"
                    aria-live="polite"
                    className="mb-5 rounded-md border border-danger/35 bg-danger-soft px-3.5 py-3 text-danger-ink"
                >
                    <div className="flex items-start gap-2.5">
                        <AlertIcon className="mt-0.5 h-4 w-4 shrink-0" />
                        <div className="min-w-0 space-y-1 text-sm">
                            <p className="font-semibold">Akses masuk diblokir sementara</p>
                            <p className="leading-relaxed">
                                Terlalu banyak percobaan masuk yang gagal. Silakan coba lagi dalam{' '}
                                <span className="font-semibold tabular-nums">{activeLockoutMinutes} menit</span>.
                            </p>
                            {isCurrentEmailLocked ? (
                                <p className="text-xs leading-relaxed">
                                    Tombol masuk untuk email ini dinonaktifkan sementara. Anda tetap dapat memakai akun
                                    lain atau mengatur ulang kata sandi.
                                </p>
                            ) : null}
                        </div>
                    </div>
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
                    error={emailFieldError}
                    aria-invalid={
                        emailFieldError || isCurrentEmailLocked || errorLockoutMinutes !== null ? 'true' : undefined
                    }
                    aria-describedby={
                        activeLockoutMinutes !== null && emailFieldError === undefined
                            ? 'login-lockout-alert'
                            : undefined
                    }
                />

                <PasswordInput
                    label="Kata Sandi"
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

                <Button
                    type="submit"
                    loading={processing}
                    loadingLabel="Memproses..."
                    disabled={isCurrentEmailLocked}
                    className="w-full"
                >
                    {lockedMinutes !== null ? `Diblokir (${lockedMinutes} menit)` : 'Masuk'}
                </Button>
            </form>

            <div className="mt-5 border-t border-border pt-4 text-center text-sm text-ink-muted">
                <span>Belum punya akun? </span>
                <Link
                    href="/register"
                    className="inline-flex min-h-11 items-center rounded-md px-1 font-medium text-primary hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                >
                    Daftar
                </Link>
            </div>
        </AuthLayout>
    );
}
