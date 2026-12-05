import { Form, router } from '@inertiajs/react';

import Alert from '../../components/Alert';
import Button from '../../components/Button';
import Card from '../../components/Card';
import { useConfirm } from '../../components/ConfirmDialog';
import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';
import type { BrowserSession } from '../../types';

interface Props {
    supported: boolean;
    sessions: BrowserSession[];
    hasPassword: boolean;
}

const relative = new Intl.RelativeTimeFormat('id-ID', { numeric: 'auto' });

function lastActive(value: string) {
    const minutes = Math.round((new Date(value).getTime() - Date.now()) / 60_000);
    if (minutes > -60) {
        return relative.format(minutes, 'minute');
    }
    const hours = Math.round(minutes / 60);
    return hours > -24 ? relative.format(hours, 'hour') : relative.format(Math.round(hours / 24), 'day');
}

export default function Sessions({ supported, sessions, hasPassword }: Props) {
    return (
        <SettingsLayout>
            <SettingsSection
                title="Sesi aktif"
                description="Browser dan perangkat yang sedang masuk ke akun Anda. Keluarkan yang tidak Anda kenali."
            >
                {supported ? (
                    <Card>
                        <ul className="divide-y divide-line-soft">
                            {sessions.map((session) => (
                                <SessionRow key={session.key} session={session} />
                            ))}
                        </ul>
                    </Card>
                ) : (
                    <Alert tone="warning">
                        Daftar sesi hanya tersedia dengan <code>SESSION_DRIVER=database</code>.
                    </Alert>
                )}
            </SettingsSection>

            {hasPassword && (
                <SettingsSection
                    title="Keluar dari semua perangkat lain"
                    description="Mengakhiri semua sesi selain yang ini, termasuk cookie “ingat saya”, misalnya di komputer umum yang lupa Anda logout."
                >
                    <Form
                        action="/settings/sessions"
                        method="delete"
                        errorBag="logoutOthers"
                        resetOnError
                        resetOnSuccess
                        className="flex max-w-md flex-col gap-5"
                    >
                        {({ errors, processing }) => (
                            <>
                                <TextField
                                    label="Konfirmasi dengan kata sandi"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.password}
                                />
                                <div className="w-fit">
                                    <SubmitButton processing={processing}>Keluar dari perangkat lain</SubmitButton>
                                </div>
                            </>
                        )}
                    </Form>
                </SettingsSection>
            )}
        </SettingsLayout>
    );
}

function SessionRow({ session }: { session: BrowserSession }) {
    const confirm = useConfirm();

    async function revoke() {
        const confirmed = await confirm({
            title: 'Keluarkan perangkat ini?',
            description: `${session.browser} di ${session.platform} akan langsung keluar dari akun Anda.`,
            confirmLabel: 'Keluarkan',
            danger: true,
        });
        if (confirmed) {
            router.delete(`/settings/sessions/${session.key}`, { preserveScroll: true });
        }
    }

    return (
        <li className="flex items-center justify-between gap-4 px-5 py-4">
            <div className="flex flex-col gap-0.5 text-sm">
                <span className="font-medium">
                    {session.browser} di {session.platform}
                    {session.mobile && <span className="text-muted"> · seluler</span>}
                </span>
                <span className="text-muted">
                    {session.ip_address || 'IP tidak diketahui'} ·{' '}
                    {session.current ? (
                        <span className="font-medium text-success">Perangkat ini</span>
                    ) : (
                        `aktif ${lastActive(session.last_active)}`
                    )}
                </span>
            </div>
            {!session.current && (
                <Button variant="danger-link" onClick={revoke}>
                    Keluarkan
                </Button>
            )}
        </li>
    );
}
