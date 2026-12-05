import { Form } from '@inertiajs/react';
import { useState } from 'react';

import Button from '../../components/Button';
import OneTimeCodeField from '../../components/OneTimeCodeField';
import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function TwoFactorChallenge() {
    const [recovery, setRecovery] = useState(false);

    return (
        <AuthLayout
            title="Autentikasi dua langkah"
            description={
                recovery
                    ? 'Masukkan salah satu kode pemulihan Anda. Setiap kode hanya bisa dipakai sekali.'
                    : 'Buka aplikasi autentikator Anda untuk melihat kode masuk.'
            }
        >
            <Form
                key={recovery ? 'recovery' : 'code'}
                action="/two-factor-challenge"
                method="post"
                resetOnError
                className="flex flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        {recovery ? (
                            <TextField
                                label="Kode pemulihan"
                                name="recovery_code"
                                autoComplete="off"
                                spellCheck={false}
                                required
                                autoFocus
                                error={errors.recovery_code}
                                className="font-mono"
                            />
                        ) : (
                            <OneTimeCodeField autoFocus error={errors.code} />
                        )}
                        <SubmitButton processing={processing}>Masuk</SubmitButton>
                    </>
                )}
            </Form>

            <Button variant="link" onClick={() => setRecovery(!recovery)}>
                {recovery
                    ? 'Pakai kode dari aplikasi autentikator'
                    : 'Tidak bisa membuka aplikasi? Pakai kode pemulihan'}
            </Button>
        </AuthLayout>
    );
}
