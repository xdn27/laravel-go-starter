import RoleForm from '../../components/RoleForm';
import AppLayout from '../../layouts/AppLayout';
import type { Permission, Role } from '../../types';

interface Props {
    role: Role;
    permissions: Permission[];
}

export default function Edit({ role, permissions }: Props) {
    return (
        <AppLayout title={`Ubah role: ${role.name}`}>
            <RoleForm
                permissions={permissions}
                initial={{
                    name: role.name,
                    permission_ids: role.permissions?.map((permission) => permission.id) ?? [],
                }}
                submit={(form) => form.put(`/roles/${role.id}`)}
            />
        </AppLayout>
    );
}
