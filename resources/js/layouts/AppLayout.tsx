import { Head, Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Avatar from '../components/Avatar';
import { ConfirmProvider } from '../components/ConfirmDialog';
import Toaster from '../components/Toaster';
import { useCan } from '../hooks/useCan';

interface Props {
    title: string;
    description?: string;
    actions?: ReactNode;
    children: ReactNode;
}

export default function AppLayout({ title, description, actions, children }: Props) {
    const { name, auth } = usePage().props;
    const can = useCan();

    const links = [
        { href: '/dashboard', label: 'Dashboard', visible: true },
        { href: '/users', label: 'Pengguna', visible: can('users.view') },
        { href: '/roles', label: 'Role', visible: can('roles.view') },
        { href: '/activities', label: 'Aktivitas', visible: can('activities.view') },
        { href: '/features', label: 'Fitur', visible: can('features.manage') },
    ];

    return (
        <ConfirmProvider>
            <Head title={title} />
            <Toaster />

            <div className="min-h-screen bg-canvas text-ink">
                {auth.impersonator && <ImpersonationBanner impersonator={auth.impersonator} />}
                <header className="border-b border-line bg-surface">
                    <nav className="mx-auto flex max-w-5xl items-center justify-between gap-6 px-6 py-4">
                        <div className="flex items-center gap-6">
                            <Link href="/dashboard" className="text-sm font-semibold tracking-tight text-brand">
                                {name}
                            </Link>
                            <div className="flex items-center gap-1">
                                {links
                                    .filter((link) => link.visible)
                                    .map((link) => (
                                        <NavLink key={link.href} href={link.href}>
                                            {link.label}
                                        </NavLink>
                                    ))}
                            </div>
                        </div>

                        <div className="flex items-center gap-4">
                            <NotificationBell unread={auth.unreadNotifications} />
                            {auth.user && (
                                <Link
                                    href="/settings/profile"
                                    className="flex items-center gap-2 text-sm text-muted hover:text-ink"
                                >
                                    <Avatar user={auth.user} size="sm" />
                                    <span className="hidden sm:inline">{auth.user.email}</span>
                                </Link>
                            )}
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-line px-3 py-1.5 text-sm transition hover:border-ink"
                            >
                                Keluar
                            </Link>
                        </div>
                    </nav>
                </header>

                <main className="mx-auto flex max-w-5xl flex-col gap-8 px-6 py-10">
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <div className="flex flex-col gap-1">
                            <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                            {description && <p className="text-sm text-muted">{description}</p>}
                        </div>
                        {actions}
                    </div>

                    {children}
                </main>
            </div>
        </ConfirmProvider>
    );
}

function NavLink({ href, children }: { href: string; children: ReactNode }) {
    const { url } = usePage();
    const active = url === href || url.startsWith(`${href}/`) || url.startsWith(`${href}?`);

    return (
        <Link
            href={href}
            aria-current={active ? 'page' : undefined}
            className="rounded-md px-3 py-1.5 text-sm text-muted transition hover:text-ink aria-[current=page]:bg-ink/5 aria-[current=page]:text-ink"
        >
            {children}
        </Link>
    );
}

function ImpersonationBanner({ impersonator }: { impersonator: string }) {
    const { auth } = usePage().props;

    return (
        <div role="status" className="bg-warning-soft text-warning">
            <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 px-6 py-2 text-sm">
                <span>
                    <strong>{impersonator}</strong>, Anda sedang masuk sebagai <strong>{auth.user?.name}</strong>.
                </span>
                <button
                    type="button"
                    onClick={() => router.delete('/impersonation')}
                    className="font-medium underline underline-offset-4"
                >
                    Kembali ke akun Anda
                </button>
            </div>
        </div>
    );
}

function NotificationBell({ unread }: { unread: number }) {
    const label = unread > 0 ? `Notifikasi, ${unread} belum dibaca` : 'Notifikasi';

    return (
        <Link
            href="/notifications"
            aria-label={label}
            title={label}
            className="relative rounded-md p-1.5 text-muted transition hover:bg-ink/5 hover:text-ink"
        >
            <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.75"
                className="size-5"
                aria-hidden="true"
            >
                <path d="M6 8a6 6 0 1 1 12 0c0 7 3 9 3 9H3s3-2 3-9" strokeLinecap="round" strokeLinejoin="round" />
                <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
            {unread > 0 && (
                <span className="absolute -top-0.5 -right-0.5 grid min-w-4 place-items-center rounded-full bg-danger px-1 text-[10px] leading-4 font-semibold text-white tabular-nums">
                    {unread > 99 ? '99+' : unread}
                </span>
            )}
        </Link>
    );
}
