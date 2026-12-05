import UserForm from '../../components/UserForm';
import AppLayout from '../../layouts/AppLayout';
import type { Role } from '../../types';

export default function Create({ roles }: { roles: Role[] }) {
    return (
        <AppLayout
            title="Undang pengguna"
            description="Pengguna akan menerima email berisi link untuk membuat kata sandinya sendiri."
        >
            <UserForm roles={roles} submitLabel="Kirim undangan" submit={(form) => form.post('/users')} />
        </AppLayout>
    );
}
