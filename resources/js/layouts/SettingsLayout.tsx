import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AppLayout from './AppLayout';

const tabs = [
    { href: '/settings/profile', label: 'Profil' },
    { href: '/settings/password', label: 'Kata sandi' },
    { href: '/settings/two-factor', label: '2FA' },
    { href: '/settings/sessions', label: 'Sesi' },
    { href: '/settings/api-tokens', label: 'Token API' },
    { href: '/settings/appearance', label: 'Tampilan' },
];

export default function SettingsLayout({ children }: { children: ReactNode }) {
    const { url } = usePage();

    return (
        <AppLayout title="Pengaturan" description="Kelola profil dan keamanan akun Anda.">
            <div className="flex flex-col gap-8 md:flex-row">
                <nav aria-label="Pengaturan" className="flex shrink-0 gap-1 md:w-48 md:flex-col">
                    {tabs.map((tab) => (
                        <Link
                            key={tab.href}
                            href={tab.href}
                            aria-current={url.startsWith(tab.href) ? 'page' : undefined}
                            className="rounded-md px-3 py-2 text-sm text-muted transition hover:text-ink aria-[current=page]:bg-ink/5 aria-[current=page]:font-medium aria-[current=page]:text-ink"
                        >
                            {tab.label}
                        </Link>
                    ))}
                </nav>
                <div className="flex min-w-0 flex-1 flex-col gap-6">{children}</div>
            </div>
        </AppLayout>
    );
}

export function SettingsSection({
    title,
    description,
    danger = false,
    children,
}: {
    title: string;
    description: string;
    danger?: boolean;
    children: ReactNode;
}) {
    return (
        <section
            className={`flex flex-col gap-5 rounded-xl border bg-surface p-6 ${danger ? 'border-danger-line' : 'border-line'}`}
        >
            <div className="flex flex-col gap-1">
                <h2 className={`text-base font-semibold ${danger ? 'text-danger' : ''}`}>{title}</h2>
                <p className="text-sm text-muted">{description}</p>
            </div>
            {children}
        </section>
    );
}
