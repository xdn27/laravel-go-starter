import { usePage } from '@inertiajs/react';

export function useCan() {
    const { permissions } = usePage().props.auth;

    return (permission: string) => permissions.includes(permission);
}
