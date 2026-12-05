import { Form, router } from '@inertiajs/react';

import Alert from '../../components/Alert';
import Button from '../../components/Button';
import { useConfirm } from '../../components/ConfirmDialog';
import OneTimeCodeField from '../../components/OneTimeCodeField';
import SubmitButton from '../../components/SubmitButton';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';

interface Props {
    enabled: boolean;
    setup: { qr: string; secret: string } | null;
    recoveryCodes: string[];
}

export default function TwoFactor({ enabled, setup, recoveryCodes }: Props) {
    return (
        <SettingsLayout>
            <SettingsSection
                title="Autentikasi dua langkah"
                description="Selain kata sandi, minta kode dari aplikasi autentikator di ponsel Anda (Google Authenticator, 1Password, Authy, dan lainnya) setiap kali masuk."
            >
                {enabled ? <Enabled recoveryCodes={recoveryCodes} /> : setup ? <Setup {...setup} /> : <Disabled />}
            </SettingsSection>
        </SettingsLayout>
    );
}

function Disabled() {
    return (
        <div className="flex flex-col items-start gap-4">
            <Alert tone="warning">Autentikasi dua langkah belum aktif.</Alert>
            <Button onClick={() => router.post('/settings/two-factor', {}, { preserveScroll: true })}>Aktifkan</Button>
        </div>
    );
}

function Setup({ qr, secret }: { qr: string; secret: string }) {
    return (
        <div className="flex flex-col gap-6">
            <ol className="flex list-decimal flex-col gap-1 pl-5 text-sm">
                <li>Pindai kode QR ini dengan aplikasi autentikator.</li>
                <li>Masukkan 6 digit kode yang muncul untuk menyelesaikan pengaturan.</li>
            </ol>

            <div className="flex flex-wrap items-center gap-6">
                {/* The server draws the QR code as SVG on a white background so it scans in dark mode too. */}
                <div
                    className="size-48 overflow-hidden rounded-md border border-line"
                    dangerouslySetInnerHTML={{ __html: qr }}
                />
                <div className="flex flex-col gap-1 text-sm">
                    <span className="text-muted">Tidak bisa memindai? Masukkan kunci ini secara manual:</span>
                    <code className="font-mono break-all select-all">{secret.match(/.{1,4}/g)?.join(' ')}</code>
                </div>
            </div>

            <Form
                action="/settings/two-factor/confirmation"
                method="post"
                resetOnError
                className="flex flex-col items-start gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <OneTimeCodeField error={errors.code} />
                        <div className="flex items-center gap-4">
                            <div className="w-44">
                                <SubmitButton processing={processing}>Konfirmasi</SubmitButton>
                            </div>
                            <Button
                                variant="link"
                                onClick={() => router.delete('/settings/two-factor', { preserveScroll: true })}
                            >
                                Batal
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}

function Enabled({ recoveryCodes }: { recoveryCodes: string[] }) {
    const confirm = useConfirm();

    async function regenerate() {
        const confirmed = await confirm({
            title: 'Buat kode pemulihan baru?',
            description: 'Semua kode pemulihan lama langsung tidak berlaku.',
            confirmLabel: 'Buat kode baru',
        });
        if (confirmed) {
            router.post('/settings/two-factor/recovery-codes', {}, { preserveScroll: true });
        }
    }

    async function disable() {
        const confirmed = await confirm({
            title: 'Nonaktifkan autentikasi dua langkah?',
            description: 'Akun Anda hanya akan dilindungi kata sandi.',
            confirmLabel: 'Nonaktifkan',
            danger: true,
        });
        if (confirmed) {
            router.delete('/settings/two-factor', { preserveScroll: true });
        }
    }

    return (
        <div className="flex flex-col gap-6">
            <Alert tone="success">Autentikasi dua langkah aktif.</Alert>

            <div className="flex flex-col gap-3">
                <h3 className="text-sm font-medium">Kode pemulihan</h3>
                <p className="text-sm text-muted">
                    Simpan di pengelola kata sandi. Jika ponsel Anda hilang, setiap kode bisa dipakai sekali untuk
                    masuk.
                </p>
                <ul className="grid max-w-sm grid-cols-2 gap-x-6 gap-y-1 rounded-md border border-line bg-surface p-4 font-mono text-sm">
                    {recoveryCodes.map((code) => (
                        <li key={code}>{code}</li>
                    ))}
                </ul>
                {recoveryCodes.length === 0 && (
                    <p className="text-sm text-danger">Semua kode sudah terpakai. Buat kode baru sekarang.</p>
                )}
            </div>

            <div className="flex flex-wrap gap-3">
                <Button variant="secondary" onClick={regenerate}>
                    Buat kode baru
                </Button>
                <Button variant="danger" onClick={disable}>
                    Nonaktifkan
                </Button>
            </div>
        </div>
    );
}
