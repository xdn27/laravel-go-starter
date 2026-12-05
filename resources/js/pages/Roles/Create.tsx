import RoleForm from '../../components/RoleForm';
import AppLayout from '../../layouts/AppLayout';
import type { Permission } from '../../types';

export default function Create({ permissions }: { permissions: Permission[] }) {
    return (
        <AppLayout title="Buat role" description="Beri nama role dan pilih permission yang dimilikinya.">
            <RoleForm permissions={permissions} submit={(form) => form.post('/roles')} />
        </AppLayout>
    );
}
