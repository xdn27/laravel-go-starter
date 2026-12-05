import { usePage } from '@inertiajs/react';

import UserForm from '../../components/UserForm';
import AppLayout from '../../layouts/AppLayout';
import type { Role, User } from '../../types';

interface Props {
    user: User;
    roles: Role[];
}

export default function Edit({ user, roles }: Props) {
    const { features } = usePage().props;

    return (
        <AppLayout title={`Ubah pengguna: ${user.name}`} description={user.email}>
            <UserForm
                roles={roles}
                initial={{ name: user.name, email: user.email, role_ids: user.roles?.map((role) => role.id) ?? [] }}
                submitLabel="Simpan"
                emailHint={
                    features.emailVerification
                        ? 'Jika email diganti, pengguna perlu memverifikasi alamat yang baru.'
                        : undefined
                }
                submit={(form) => form.put(`/users/${user.id}`)}
            />
        </AppLayout>
    );
}
