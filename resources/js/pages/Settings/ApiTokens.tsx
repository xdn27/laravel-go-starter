import { Form, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import Alert from '../../components/Alert';
import Button from '../../components/Button';
import Card from '../../components/Card';
import { useConfirm } from '../../components/ConfirmDialog';
import SubmitButton from '../../components/SubmitButton';
import TextField from '../../components/TextField';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';
import type { ApiToken } from '../../types';

const date = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' });

export default function ApiTokens({ tokens }: { tokens: ApiToken[] }) {
    const newToken = usePage().flash.token;

    return (
        <SettingsLayout>
            <SettingsSection
                title="Buat token API"
                description="Token membuat aplikasi lain (skrip, aplikasi seluler, integrasi) bisa memanggil API atas nama Anda, dengan hak akses yang sama seperti akun Anda."
            >
                {newToken && <NewToken token={newToken} />}

                <Form
                    action="/settings/api-tokens"
                    method="post"
                    resetOnSuccess
                    className="flex max-w-md flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <TextField
                                label="Nama token"
                                name="name"
                                placeholder="mis. Skrip laporan harian"
                                required
                                error={errors.name}
                            />
                            <div className="flex flex-col gap-1.5">
                                <label htmlFor="days" className="text-sm font-medium">
                                    Masa berlaku
                                </label>
                                <select
                                    id="days"
                                    name="days"
                                    defaultValue="90"
                                    className="rounded-md border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-ink"
                                >
                                    <option value="30">30 hari</option>
                                    <option value="90">90 hari</option>
                                    <option value="365">1 tahun</option>
                                    <option value="0">Tidak pernah kedaluwarsa</option>
                                </select>
                                {errors.days && <p className="text-sm text-danger">{errors.days}</p>}
                            </div>
                            <div className="w-fit">
                                <SubmitButton processing={processing}>Buat token</SubmitButton>
                            </div>
                        </>
                    )}
                </Form>
            </SettingsSection>

            <SettingsSection title="Token aktif" description="Cabut token yang tidak lagi dipakai atau mungkin bocor.">
                {tokens.length === 0 ? (
                    <p className="text-sm text-muted">Belum ada token.</p>
                ) : (
                    <Card>
                        <ul className="divide-y divide-line-soft">
                            {tokens.map((token) => (
                                <TokenRow key={token.id} token={token} />
                            ))}
                        </ul>
                    </Card>
                )}
            </SettingsSection>
        </SettingsLayout>
    );
}

function NewToken({ token }: { token: string }) {
    const [copied, setCopied] = useState(false);

    async function copy() {
        await navigator.clipboard.writeText(token);
        setCopied(true);
    }

    return (
        <div className="mb-6 flex flex-col gap-3">
            <Alert tone="success">Token dibuat. Salin sekarang: token ini tidak akan ditampilkan lagi.</Alert>
            <div className="flex flex-wrap items-center gap-3">
                <code className="rounded-md border border-line bg-surface px-3 py-2 font-mono text-sm break-all select-all">
                    {token}
                </code>
                <Button variant="secondary" onClick={copy}>
                    {copied ? 'Tersalin' : 'Salin'}
                </Button>
            </div>
            <p className="text-sm text-muted">
                Kirim di header <code>Authorization: Bearer {'<token>'}</code>, misalnya ke <code>GET /api/user</code>.
            </p>
        </div>
    );
}

function TokenRow({ token }: { token: ApiToken }) {
    const confirm = useConfirm();
    const expired = token.expires_at !== null && new Date(token.expires_at) < new Date();

    async function revoke() {
        const confirmed = await confirm({
            title: `Cabut token “${token.name}”?`,
            description: 'Aplikasi yang memakai token ini langsung tidak bisa mengakses API lagi.',
            confirmLabel: 'Cabut token',
            danger: true,
        });
        if (confirmed) {
            router.delete(`/settings/api-tokens/${token.id}`, { preserveScroll: true });
        }
    }

    return (
        <li className="flex items-center justify-between gap-4 px-5 py-4">
            <div className="flex flex-col gap-0.5 text-sm">
                <span className="font-medium">{token.name}</span>
                <span className="text-muted">
                    {token.last_used_at
                        ? `Terakhir dipakai ${date.format(new Date(token.last_used_at))}`
                        : 'Belum pernah dipakai'}
                    {' · '}
                    {token.expires_at ? (
                        <span className={expired ? 'text-danger' : undefined}>
                            {expired ? 'Kedaluwarsa' : 'Berlaku sampai'} {date.format(new Date(token.expires_at))}
                        </span>
                    ) : (
                        'Tanpa kedaluwarsa'
                    )}
                </span>
            </div>
            <Button variant="danger-link" onClick={revoke}>
                Cabut
            </Button>
        </li>
    );
}
