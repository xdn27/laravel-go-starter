import { Form, Link } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout
            title="Lupa kata sandi"
            description="Masukkan email Anda dan kami akan mengirimkan link untuk mengatur ulang kata sandi."
        >
            <Form action="/forgot-password" method="post" className="flex flex-col gap-5">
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

                        <SubmitButton processing={processing}>
                            {processing ? 'Mengirim…' : 'Kirim link reset'}
                        </SubmitButton>

                        <p className="text-center text-sm text-muted">
                            Ingat kata sandi?{' '}
                            <Link href="/login" className="font-medium text-ink underline underline-offset-4">
                                Kembali masuk
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
