import { Form } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';

export default function Password({ hasPassword }: { hasPassword: boolean }) {
    return (
        <SettingsLayout>
            <SettingsSection
                title={hasPassword ? 'Ubah kata sandi' : 'Buat kata sandi'}
                description={
                    hasPassword
                        ? 'Mengubah kata sandi akan mengeluarkan akun Anda dari semua perangkat lain.'
                        : 'Akun Anda terhubung lewat login sosial. Buat kata sandi agar bisa masuk dengan email juga.'
                }
            >
                <Form
                    action="/settings/password"
                    method="put"
                    resetOnError
                    resetOnSuccess
                    className="flex max-w-md flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            {hasPassword && (
                                <TextField
                                    label="Kata sandi saat ini"
                                    name="current_password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.current_password}
                                />
                            )}
                            <TextField
                                label="Kata sandi baru"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                minLength={8}
                                required
                                error={errors.password}
                            />
                            <TextField
                                label="Konfirmasi kata sandi baru"
                                name="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                required
                                error={errors.password_confirmation}
                            />
                            <div className="w-40">
                                <SubmitButton processing={processing}>Simpan</SubmitButton>
                            </div>
                        </>
                    )}
                </Form>
            </SettingsSection>
        </SettingsLayout>
    );
}
