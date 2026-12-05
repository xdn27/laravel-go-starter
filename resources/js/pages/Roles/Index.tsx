import { router } from '@inertiajs/react';

import Button, { ButtonLink } from '../../components/Button';
import { useConfirm } from '../../components/ConfirmDialog';
import RoleBadge from '../../components/RoleBadge';
import Table, { Td } from '../../components/Table';
import AppLayout from '../../layouts/AppLayout';
import type { Role } from '../../types';

interface Can {
    create: boolean;
    update: boolean;
    delete: boolean;
}

export default function Index({ roles, can }: { roles: Role[]; can: Can }) {
    return (
        <AppLayout
            title="Role"
            description="Kelompokkan permission ke dalam role, lalu berikan role ke pengguna."
            actions={can.create && <ButtonLink href="/roles/create">Buat role</ButtonLink>}
        >
            <Table columns={['Nama', 'Permission', 'Pengguna', { label: 'Aksi', srOnly: true }]}>
                {roles.map((role) => {
                    const isAdmin = role.name === 'admin';

                    return (
                        <tr key={role.id}>
                            <Td>
                                <RoleBadge name={role.name} />
                            </Td>
                            <Td className="text-muted">{isAdmin ? 'Semua' : role.permissions_count}</Td>
                            <Td className="text-muted">{role.users_count}</Td>
                            <Td>{!isAdmin && <RoleActions role={role} can={can} />}</Td>
                        </tr>
                    );
                })}
            </Table>
        </AppLayout>
    );
}

function RoleActions({ role, can }: { role: Role; can: Can }) {
    const confirm = useConfirm();

    async function destroy() {
        const confirmed = await confirm({
            title: `Hapus role "${role.name}"?`,
            description: `${role.users_count ?? 0} pengguna dengan role ini akan kehilangan permission-nya.`,
            confirmLabel: 'Hapus role',
            danger: true,
        });
        if (confirmed) {
            router.delete(`/roles/${role.id}`, { preserveScroll: true });
        }
    }

    return (
        <div className="flex justify-end gap-4">
            {can.update && (
                <ButtonLink href={`/roles/${role.id}/edit`} variant="link">
                    Ubah
                </ButtonLink>
            )}
            {can.delete && (
                <Button variant="danger-link" onClick={destroy}>
                    Hapus
                </Button>
            )}
        </div>
    );
}
