import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import Avatar from '../../components/Avatar';
import Button, { ButtonLink } from '../../components/Button';
import { useConfirm } from '../../components/ConfirmDialog';
import Pagination from '../../components/Pagination';
import RoleBadge from '../../components/RoleBadge';
import Table, { Td } from '../../components/Table';
import AppLayout from '../../layouts/AppLayout';
import type { Paginator, User } from '../../types';

interface Filters {
    search: string;
    role: string;
}

interface Can {
    create: boolean;
    update: boolean;
    suspend: boolean;
    delete: boolean;
    impersonate: boolean;
}

interface Props {
    users: Paginator<User>;
    filters: Filters;
    roles: string[];
    can: Can;
}

export default function Index({ users, filters, roles, can }: Props) {
    const currentUserId = usePage().props.auth.user?.id;
    const hasActions = can.update || can.suspend || can.delete || can.impersonate;

    return (
        <AppLayout
            title="Pengguna"
            description={`${users.total} pengguna ditemukan.`}
            actions={can.create && <ButtonLink href="/users/create">Undang pengguna</ButtonLink>}
        >
            <UserFilters filters={filters} roles={roles} />

            <Table
                columns={['Nama', 'Email', 'Role', 'Status', ...(hasActions ? [{ label: 'Aksi', srOnly: true }] : [])]}
                isEmpty={users.data.length === 0}
                empty="Tidak ada pengguna yang cocok dengan filter."
            >
                {users.data.map((user) => (
                    <tr key={user.id}>
                        <Td className="font-medium">
                            <span className="flex items-center gap-3">
                                <Avatar user={user} size="sm" />
                                {user.name}
                            </span>
                        </Td>
                        <Td className="text-muted">{user.email}</Td>
                        <Td>
                            <div className="flex flex-wrap gap-1">
                                {user.roles?.length ? (
                                    user.roles.map((role) => <RoleBadge key={role.id} name={role.name} />)
                                ) : (
                                    <span className="text-muted/60">—</span>
                                )}
                            </div>
                        </Td>
                        <Td>
                            <StatusBadge suspended={user.suspended_at !== null} />
                        </Td>
                        {hasActions && <Td>{user.id !== currentUserId && <UserActions user={user} can={can} />}</Td>}
                    </tr>
                ))}
            </Table>

            <Pagination links={users.links} />
        </AppLayout>
    );
}

function StatusBadge({ suspended }: { suspended: boolean }) {
    return suspended ? (
        <span className="rounded-full bg-danger-soft px-2 py-0.5 text-xs font-medium text-danger">Nonaktif</span>
    ) : (
        <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success">Aktif</span>
    );
}

function UserActions({ user, can }: { user: User; can: Can }) {
    const confirm = useConfirm();

    async function destroy() {
        const confirmed = await confirm({
            title: `Hapus ${user.name}?`,
            description: `Akun ${user.email} beserta datanya akan dihapus permanen. Tindakan ini tidak bisa dibatalkan.`,
            confirmLabel: 'Hapus pengguna',
            danger: true,
        });
        if (confirmed) {
            router.delete(`/users/${user.id}`, { preserveScroll: true });
        }
    }

    async function impersonate() {
        const confirmed = await confirm({
            title: `Masuk sebagai ${user.name}?`,
            description:
                'Anda akan melihat aplikasi persis seperti pengguna ini. Tindakan ini dicatat di log aktivitas. Kembali ke akun Anda lewat banner di atas halaman.',
            confirmLabel: 'Masuk sebagai pengguna',
        });
        if (confirmed) {
            router.post(`/users/${user.id}/impersonation`);
        }
    }

    async function toggleSuspension() {
        if (user.suspended_at) {
            router.delete(`/users/${user.id}/suspension`, { preserveScroll: true });
            return;
        }

        const confirmed = await confirm({
            title: `Nonaktifkan ${user.name}?`,
            description: 'Pengguna ini akan langsung keluar dan tidak bisa masuk sampai diaktifkan kembali.',
            confirmLabel: 'Nonaktifkan',
            danger: true,
        });
        if (confirmed) {
            router.post(`/users/${user.id}/suspension`, {}, { preserveScroll: true });
        }
    }

    return (
        <div className="flex justify-end gap-4 whitespace-nowrap">
            {can.update && (
                <ButtonLink href={`/users/${user.id}/edit`} variant="link">
                    Ubah
                </ButtonLink>
            )}
            {can.impersonate && !user.suspended_at && !user.roles?.some((role) => role.name === 'admin') && (
                <Button variant="link" onClick={impersonate}>
                    Masuk sebagai
                </Button>
            )}
            {can.suspend && (
                <Button variant={user.suspended_at ? 'link' : 'danger-link'} onClick={toggleSuspension}>
                    {user.suspended_at ? 'Aktifkan' : 'Nonaktifkan'}
                </Button>
            )}
            {can.delete && (
                <Button variant="danger-link" onClick={destroy}>
                    Hapus
                </Button>
            )}
        </div>
    );
}

function UserFilters({ filters, roles }: { filters: Filters; roles: string[] }) {
    const [search, setSearch] = useState(filters.search);
    const firstRender = useRef(true);

    function apply(next: Filters) {
        router.get('/users', { ...next }, { preserveState: true, preserveScroll: true, replace: true });
    }

    useEffect(() => {
        if (firstRender.current) {
            firstRender.current = false;
            return;
        }

        const timeout = setTimeout(() => apply({ ...filters, search }), 300);

        return () => clearTimeout(timeout);
    }, [search]);

    return (
        <div className="flex flex-wrap items-center gap-3">
            <input
                type="search"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Cari nama atau email…"
                aria-label="Cari pengguna"
                className="w-full max-w-xs rounded-md border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-ink focus:ring-2 focus:ring-ink/10"
            />
            <select
                value={filters.role}
                onChange={(event) => apply({ search, role: event.target.value })}
                aria-label="Filter role"
                className="rounded-md border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-ink"
            >
                <option value="">Semua role</option>
                {roles.map((role) => (
                    <option key={role} value={role}>
                        {role}
                    </option>
                ))}
                <option value="none">Tanpa role</option>
            </select>
        </div>
    );
}
