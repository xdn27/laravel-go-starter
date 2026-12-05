import { Link, router, usePage } from '@inertiajs/react';

import Button from '../../components/Button';
import Card from '../../components/Card';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { AppNotification, Paginator } from '../../types';

const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

export default function Index({ notifications }: { notifications: Paginator<AppNotification> }) {
    const unread = usePage().props.auth.unreadNotifications;

    return (
        <AppLayout
            title="Notifikasi"
            description="Kabar tentang akun Anda."
            actions={
                unread > 0 && (
                    <Button
                        variant="secondary"
                        onClick={() => router.post('/notifications/read', {}, { preserveScroll: true })}
                    >
                        Tandai semua dibaca
                    </Button>
                )
            }
        >
            <Card>
                {notifications.data.length === 0 ? (
                    <p className="px-5 py-10 text-center text-sm text-muted">Belum ada notifikasi.</p>
                ) : (
                    <ol className="divide-y divide-line-soft">
                        {notifications.data.map((notification) => (
                            <li key={notification.id}>
                                <Link
                                    href={`/notifications/${notification.id}`}
                                    className="flex gap-3 px-5 py-4 text-sm transition hover:bg-ink/[0.03]"
                                >
                                    <span
                                        aria-hidden="true"
                                        className={`mt-1.5 size-2 shrink-0 rounded-full ${notification.read_at ? 'bg-transparent' : 'bg-brand'}`}
                                    />
                                    <span className="flex flex-col gap-0.5">
                                        <span className={notification.read_at ? '' : 'font-semibold'}>
                                            {notification.title}
                                            {!notification.read_at && <span className="sr-only"> (belum dibaca)</span>}
                                        </span>
                                        <span className="text-muted">{notification.body}</span>
                                        <time dateTime={notification.created_at} className="text-xs text-muted">
                                            {dateTime.format(new Date(notification.created_at))}
                                        </time>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ol>
                )}
            </Card>

            <Pagination links={notifications.links} />
        </AppLayout>
    );
}
