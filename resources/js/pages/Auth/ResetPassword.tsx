import { Form } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

interface Props {
    token: string;
    email: string;
}

export default function ResetPassword({ token, email }: Props) {
    return (
        <AuthLayout title="Atur ulang kata sandi" description="Buat kata sandi baru untuk akun Anda.">
            <Form
                action="/reset-password"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            defaultValue={email}
                            readOnly
                            error={errors.email}
                        />
                        <TextField
                            label="Kata sandi baru"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            minLength={8}
                            autoFocus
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

                        <SubmitButton processing={processing}>
                            {processing ? 'Menyimpan…' : 'Simpan kata sandi'}
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
