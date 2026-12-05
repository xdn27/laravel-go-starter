import { Form } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function ConfirmPassword() {
    return (
        <AuthLayout
            title="Konfirmasi kata sandi"
            description="Ini area yang sensitif. Masukkan kata sandi Anda untuk melanjutkan."
        >
            <Form action="/confirm-password" method="post" resetOnError className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Kata sandi"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            autoFocus
                            error={errors.password}
                        />
                        <SubmitButton processing={processing}>Konfirmasi</SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
