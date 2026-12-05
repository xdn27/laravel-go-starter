import { Form, router, useForm, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';

import Avatar from '../../components/Avatar';

import Button from '../../components/Button';
import { useConfirm } from '../../components/ConfirmDialog';

import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';

export default function Profile({ hasPassword }: { hasPassword: boolean }) {
    const user = usePage().props.auth.user!;

    return (
        <SettingsLayout>
            <SettingsSection title="Foto profil" description="JPEG, PNG, GIF, atau WebP, maksimal 2 MB.">
                <AvatarForm />
            </SettingsSection>

            <SettingsSection
                title="Informasi profil"
                description="Jika email diganti, Anda perlu memverifikasi alamat yang baru."
            >
                <Form action="/settings/profile" method="put" className="flex max-w-md flex-col gap-5">
                    {({ errors, processing }) => (
                        <>
                            <TextField
                                label="Nama"
                                name="name"
                                defaultValue={user.name}
                                autoComplete="name"
                                required
                                error={errors.name}
                            />
                            <TextField
                                label="Email"
                                name="email"
                                type="email"
                                defaultValue={user.email}
                                autoComplete="email"
                                required
                                error={errors.email}
                            />
                            <div className="w-40">
                                <SubmitButton processing={processing}>Simpan</SubmitButton>
                            </div>
                        </>
                    )}
                </Form>
            </SettingsSection>

            <DeleteAccount hasPassword={hasPassword} />
        </SettingsLayout>
    );
}

function DeleteAccount({ hasPassword }: { hasPassword: boolean }) {
    const confirm = useConfirm();
    const confirmed = useRef(false);
    const section = useRef<HTMLDivElement>(null);

    function onBefore() {
        if (confirmed.current) {
            confirmed.current = false;
            return true;
        }

        void confirm({
            title: 'Hapus akun Anda?',
            description: 'Akun dan semua datanya akan dihapus permanen. Tindakan ini tidak bisa dibatalkan.',
            confirmLabel: 'Hapus akun',
            danger: true,
        }).then((ok) => {
            if (ok) {
                confirmed.current = true;
                section.current?.querySelector('form')?.requestSubmit();
            }
        });

        return false;
    }

    return (
        <SettingsSection
            title="Hapus akun"
            description="Akun dan semua datanya akan dihapus permanen. Tindakan ini tidak bisa dibatalkan."
            danger
        >
            <div ref={section}>
                <Form
                    action="/settings/profile"
                    method="delete"
                    resetOnError
                    onBefore={onBefore}
                    className="flex max-w-md flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            {hasPassword ? (
                                <TextField
                                    label="Konfirmasi dengan kata sandi"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.password}
                                />
                            ) : (
                                errors.password && <p className="text-sm text-danger">{errors.password}</p>
                            )}
                            <Button type="submit" variant="danger" disabled={processing} className="w-fit">
                                Hapus akun saya
                            </Button>
                        </>
                    )}
                </Form>
            </div>
        </SettingsSection>
    );
}

function AvatarForm() {
    const user = usePage().props.auth.user!;
    const form = useForm<{ avatar: File | null }>({ avatar: null });
    const input = useRef<HTMLInputElement>(null);
    const [preview, setPreview] = useState<string | null>(null);

    function choose(file: File | undefined) {
        if (!file) {
            return;
        }
        form.setData('avatar', file);
        setPreview((previous) => {
            if (previous) {
                URL.revokeObjectURL(previous);
            }
            return URL.createObjectURL(file);
        });
    }

    function reset() {
        form.reset();
        if (preview) {
            URL.revokeObjectURL(preview);
        }
        setPreview(null);
        if (input.current) {
            input.current.value = '';
        }
    }

    function upload() {
        form.post('/settings/avatar', { forceFormData: true, preserveScroll: true, onSuccess: reset });
    }

    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-4">
                {preview ? (
                    <img src={preview} alt="Pratinjau foto profil" className="size-20 rounded-full object-cover" />
                ) : (
                    <Avatar user={user} size="lg" />
                )}

                <input
                    ref={input}
                    id="avatar"
                    type="file"
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    className="sr-only"
                    aria-describedby={form.errors.avatar ? 'avatar-error' : undefined}
                    onChange={(event) => choose(event.target.files?.[0])}
                />

                {form.data.avatar ? (
                    <div className="flex items-center gap-3">
                        <Button onClick={upload} disabled={form.processing}>
                            {form.processing ? 'Mengunggah…' : 'Simpan foto'}
                        </Button>
                        <Button variant="link" onClick={reset}>
                            Batal
                        </Button>
                    </div>
                ) : (
                    <div className="flex items-center gap-3">
                        <label
                            htmlFor="avatar"
                            className="cursor-pointer rounded-md border border-line px-3 py-2 text-sm transition hover:border-ink"
                        >
                            {user.avatar_path ? 'Ganti foto' : 'Unggah foto'}
                        </label>
                        {user.avatar_path && (
                            <Button
                                variant="danger-link"
                                onClick={() => router.delete('/settings/avatar', { preserveScroll: true })}
                            >
                                Hapus foto
                            </Button>
                        )}
                    </div>
                )}
            </div>
            {form.errors.avatar && (
                <p id="avatar-error" className="text-sm text-danger">
                    {form.errors.avatar}
                </p>
            )}
        </div>
    );
}
