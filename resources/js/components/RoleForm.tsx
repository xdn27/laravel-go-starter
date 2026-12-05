import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { Permission } from '../types';
import Card from './Card';
import SubmitButton from './SubmitButton';
import TextField from './TextField';

interface Props {
    permissions: Permission[];
    initial?: { name: string; permission_ids: number[] };
    submit: (form: ReturnType<typeof useRoleForm>) => void;
}

const groupLabels: Record<string, string> = {
    users: 'Pengguna',
    roles: 'Role',
    activities: 'Aktivitas',
    features: 'Fitur',
};

export function useRoleForm(initial: Props['initial']) {
    return useForm(initial ?? { name: '', permission_ids: [] as number[] });
}

export default function RoleForm({ permissions, initial, submit }: Props) {
    const form = useRoleForm(initial);
    const groups = Object.groupBy(permissions, (permission) => permission.name.split('.')[0]);

    function toggle(ids: number[], checked: boolean) {
        const others = form.data.permission_ids.filter((id) => !ids.includes(id));
        form.setData('permission_ids', checked ? [...others, ...ids] : others);
    }

    function onSubmit(event: FormEvent) {
        event.preventDefault();
        submit(form);
    }

    return (
        <form onSubmit={onSubmit} className="flex flex-col gap-6">
            <div className="max-w-sm">
                <TextField
                    label="Nama role"
                    name="name"
                    value={form.data.name}
                    onChange={(event) => form.setData('name', event.target.value)}
                    required
                    autoFocus
                    error={form.errors.name}
                />
            </div>

            <div className="flex flex-col gap-3">
                <h2 className="text-sm font-medium">Permission</h2>
                <div className="grid gap-4 sm:grid-cols-2">
                    {Object.entries(groups).map(([group, items = []]) => {
                        const ids = items.map((permission) => permission.id);
                        const allChecked = ids.every((id) => form.data.permission_ids.includes(id));

                        return (
                            <Card key={group}>
                                <label className="flex cursor-pointer items-center gap-3 border-b border-line bg-ink/[0.02] px-5 py-3 text-sm font-medium">
                                    <input
                                        type="checkbox"
                                        checked={allChecked}
                                        onChange={(event) => toggle(ids, event.target.checked)}
                                        className="size-4 accent-ink"
                                    />
                                    {groupLabels[group] ?? group}
                                </label>
                                <div className="divide-y divide-line-soft">
                                    {items.map((permission) => (
                                        <label
                                            key={permission.id}
                                            className="flex cursor-pointer items-start gap-3 px-5 py-3 text-sm"
                                        >
                                            <input
                                                type="checkbox"
                                                checked={form.data.permission_ids.includes(permission.id)}
                                                onChange={(event) => toggle([permission.id], event.target.checked)}
                                                className="mt-0.5 size-4 accent-ink"
                                            />
                                            <span className="flex flex-col">
                                                <span className="font-mono text-xs">{permission.name}</span>
                                                <span className="text-muted">{permission.description}</span>
                                            </span>
                                        </label>
                                    ))}
                                </div>
                            </Card>
                        );
                    })}
                </div>
                {form.errors.permission_ids && <p className="text-sm text-danger">{form.errors.permission_ids}</p>}
            </div>

            <div className="flex items-center gap-4">
                <div className="w-40">
                    <SubmitButton processing={form.processing}>Simpan</SubmitButton>
                </div>
                <Link href="/roles" className="text-sm text-muted hover:text-ink">
                    Batal
                </Link>
            </div>
        </form>
    );
}
