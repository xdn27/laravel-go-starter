import { Form, Link, usePage } from '@inertiajs/react';

import SocialLogin from '../../components/SocialLogin';
import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login({ socialProviders }: { socialProviders: string[] }) {
    const { features } = usePage().props;

    return (
        <AuthLayout title="Masuk ke akun Anda" description="Masukkan email dan kata sandi untuk melanjutkan.">
            <SocialLogin providers={socialProviders} />

            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="email"
                            autoFocus
                            required
                            error={errors.email}
                        />
                        <TextField
                            label="Kata sandi"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />

                        <div className="flex items-center justify-between">
                            <label className="flex items-center gap-2 text-sm text-muted">
                                <input type="checkbox" name="remember" value="1" className="size-4 accent-ink" />
                                Ingat saya
                            </label>
                            <Link href="/forgot-password" className="text-sm text-muted underline underline-offset-4">
                                Lupa kata sandi?
                            </Link>
                        </div>

                        <SubmitButton processing={processing}>{processing ? 'Memproses…' : 'Masuk'}</SubmitButton>

                        {features.registration && (
                            <p className="text-center text-sm text-muted">
                                Belum punya akun?{' '}
                                <Link href="/register" className="font-medium text-ink underline underline-offset-4">
                                    Daftar
                                </Link>
                            </p>
                        )}
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
