import { Link, usePage } from '@inertiajs/react';

import Alert from '../components/Alert';
import AppLayout from '../layouts/AppLayout';

interface Props {
    totalUsers: number;
}

export default function Dashboard({ totalUsers }: Props) {
    const { auth, features } = usePage().props;
    const user = auth.user!;
    const permissions = auth.permissions;

    return (
        <AppLayout title={`Halo, ${user.name} 👋`} description="Selamat datang kembali di dashboard Anda.">
            {features.emailVerification && !user.email_verified_at && (
                <Alert tone="warning">
                    <span>Email Anda belum diverifikasi. Beberapa fitur baru bisa dipakai setelah verifikasi.</span>
                    <Link href="/email/verify" className="font-medium underline underline-offset-4">
                        Verifikasi sekarang
                    </Link>
                </Alert>
            )}

            <div className="grid gap-4 sm:grid-cols-3">
                <StatCard label="Total pengguna" value={totalUsers.toLocaleString('id-ID')} />
                <StatCard label="Anggota sejak" value={formatDate(user.created_at)} />
                <StatCard
                    label="Permission Anda"
                    value={permissions.length ? `${permissions.length} permission` : 'Belum ada'}
                />
            </div>

            <section className="rounded-xl border border-line bg-surface p-6">
                <h2 className="text-base font-semibold">Profil</h2>
                <dl className="mt-4 grid gap-4 text-sm sm:grid-cols-2">
                    <div className="flex flex-col gap-1">
                        <dt className="text-muted">Nama</dt>
                        <dd className="font-medium">{user.name}</dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-muted">Email</dt>
                        <dd className="font-medium">{user.email}</dd>
                    </div>
                </dl>
            </section>
        </AppLayout>
    );
}

function StatCard({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex flex-col gap-1 rounded-xl border border-line bg-surface p-5">
            <span className="text-sm text-muted">{label}</span>
            <span className="text-xl font-semibold tracking-tight">{value}</span>
        </div>
    );
}

function formatDate(value: string) {
    return new Date(value).toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        timeZone: 'UTC',
    });
}
