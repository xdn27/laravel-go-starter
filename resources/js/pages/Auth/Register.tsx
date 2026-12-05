import { Form, Link } from '@inertiajs/react';

import SocialLogin from '../../components/SocialLogin';
import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register({ socialProviders }: { socialProviders: string[] }) {
    return (
        <AuthLayout title="Buat akun baru" description="Isi data berikut untuk mendaftar.">
            <SocialLogin providers={socialProviders} />

            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Nama"
                            name="name"
                            autoComplete="name"
                            autoFocus
                            required
                            error={errors.name}
                        />
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            error={errors.email}
                        />
                        <TextField
                            label="Kata sandi"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            minLength={8}
                            required
                            error={errors.password}
                        />
                        <TextField
                            label="Konfirmasi kata sandi"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password_confirmation}
                        />

                        <SubmitButton processing={processing}>{processing ? 'Memproses…' : 'Daftar'}</SubmitButton>

                        <p className="text-center text-sm text-muted">
                            Sudah punya akun?{' '}
                            <Link href="/login" className="font-medium text-ink underline underline-offset-4">
                                Masuk
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
