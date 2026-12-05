import { router } from '@inertiajs/react';

import { buttonClass } from '../../components/Button';
import Card from '../../components/Card';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { Activity, Paginator, User } from '../../types';

interface Filters {
    user_id: number;
    action: string;
    from: string;
    to: string;
}

interface Props {
    activities: Paginator<Activity>;
    filters: Filters;
    actions: string[];
    actors: User[];
}

const control = 'rounded-md border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-ink';

function query(filters: Filters) {
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(filters)) {
        if (value) {
            params.set(key, String(value));
        }
    }
    return params.toString();
}

const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

export default function Index({ activities, filters, actions, actors }: Props) {
    function apply(next: Partial<Filters>) {
        router.get(
            '/activities',
            { ...filters, ...next },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    }

    const exportQuery = query(filters);

    return (
        <AppLayout
            title="Log aktivitas"
            description={`${activities.total} aktivitas oleh admin.`}
            actions={
                <a
                    href={`/activities/export${exportQuery ? `?${exportQuery}` : ''}`}
                    download
                    className={buttonClass('secondary', 'rounded-md px-3 py-2')}
                >
                    Ekspor CSV
                </a>
            }
        >
            <div className="flex flex-wrap items-end gap-3">
                <select
                    value={filters.user_id || ''}
                    onChange={(event) => apply({ user_id: Number(event.target.value) })}
                    aria-label="Filter pelaku"
                    className={control}
                >
                    <option value="">Semua pelaku</option>
                    {actors.map((actor) => (
                        <option key={actor.id} value={actor.id}>
                            {actor.name}
                        </option>
                    ))}
                </select>
                <select
                    value={filters.action}
                    onChange={(event) => apply({ action: event.target.value })}
                    aria-label="Filter aksi"
                    className={control}
                >
                    <option value="">Semua aksi</option>
                    {actions.map((action) => (
                        <option key={action} value={action}>
                            {action}
                        </option>
                    ))}
                </select>
                <label className="flex flex-col gap-1 text-xs text-muted">
                    Dari
                    <input
                        type="date"
                        value={filters.from}
                        max={filters.to || undefined}
                        onChange={(event) => apply({ from: event.target.value })}
                        className={control}
                    />
                </label>
                <label className="flex flex-col gap-1 text-xs text-muted">
                    Sampai
                    <input
                        type="date"
                        value={filters.to}
                        min={filters.from || undefined}
                        onChange={(event) => apply({ to: event.target.value })}
                        className={control}
                    />
                </label>
                {exportQuery && (
                    <button
                        type="button"
                        onClick={() => apply({ user_id: 0, action: '', from: '', to: '' })}
                        className="py-2 text-sm text-muted underline-offset-4 hover:text-ink hover:underline"
                    >
                        Hapus filter
                    </button>
                )}
            </div>

            <Card>
                {activities.data.length === 0 ? (
                    <p className="px-5 py-10 text-center text-sm text-muted">Tidak ada aktivitas yang cocok.</p>
                ) : (
                    <ol className="divide-y divide-line-soft">
                        {activities.data.map((activity) => (
                            <li
                                key={activity.id}
                                className="flex flex-col gap-1 px-5 py-4 text-sm sm:flex-row sm:gap-6"
                            >
                                <time
                                    dateTime={activity.created_at}
                                    className="shrink-0 text-muted tabular-nums sm:w-44"
                                >
                                    {dateTime.format(new Date(activity.created_at))}
                                </time>
                                <div className="flex flex-col gap-0.5">
                                    <span>
                                        <span className="font-medium">
                                            {activity.user?.name ?? 'Pengguna terhapus'}
                                        </span>{' '}
                                        <span className="text-muted">·</span>{' '}
                                        <code className="text-xs text-muted">{activity.action}</code>
                                    </span>
                                    <span>{activity.description}</span>
                                </div>
                            </li>
                        ))}
                    </ol>
                )}
            </Card>

            <Pagination links={activities.links} />
        </AppLayout>
    );
}
