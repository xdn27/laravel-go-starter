import { Link, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import type { Role } from '../types';
import Card from './Card';
import SubmitButton from './SubmitButton';
import TextField from './TextField';

interface UserData {
    name: string;
    email: string;
    role_ids: number[];
}

interface Props {
    roles: Role[];
    initial?: UserData;
    submitLabel: string;
    emailHint?: ReactNode;
    submit: (form: ReturnType<typeof useForm<UserData>>) => void;
}

export default function UserForm({ roles, initial, submitLabel, emailHint, submit }: Props) {
    const form = useForm<UserData>(initial ?? { name: '', email: '', role_ids: [] });

    function toggle(id: number) {
        form.setData(
            'role_ids',
            form.data.role_ids.includes(id)
                ? form.data.role_ids.filter((roleId) => roleId !== id)
                : [...form.data.role_ids, id],
        );
    }

    function onSubmit(event: FormEvent) {
        event.preventDefault();
        submit(form);
    }

    return (
        <form onSubmit={onSubmit} className="flex flex-col gap-6">
            <div className="flex max-w-sm flex-col gap-5">
                <TextField
                    label="Nama"
                    name="name"
                    value={form.data.name}
                    onChange={(event) => form.setData('name', event.target.value)}
                    required
                    autoFocus
                    error={form.errors.name}
                />
                <div className="flex flex-col gap-1.5">
                    <TextField
                        label="Email"
                        name="email"
                        type="email"
                        value={form.data.email}
                        onChange={(event) => form.setData('email', event.target.value)}
                        required
                        error={form.errors.email}
                    />
                    {emailHint && <p className="text-xs text-muted">{emailHint}</p>}
                </div>
            </div>

            <div className="flex flex-col gap-3">
                <h2 className="text-sm font-medium">Role</h2>
                <Card>
                    <fieldset className="divide-y divide-line-soft">
                        <legend className="sr-only">Role</legend>
                        {roles.map((role) => (
                            <label key={role.id} className="flex cursor-pointer items-center gap-3 px-5 py-3 text-sm">
                                <input
                                    type="checkbox"
                                    checked={form.data.role_ids.includes(role.id)}
                                    onChange={() => toggle(role.id)}
                                    className="size-4 accent-ink"
                                />
                                <span className="font-medium">{role.name}</span>
                                {role.name === 'admin' && (
                                    <span className="text-muted">— memiliki semua permission</span>
                                )}
                            </label>
                        ))}
                    </fieldset>
                </Card>
                {form.errors.role_ids && <p className="text-sm text-danger">{form.errors.role_ids}</p>}
            </div>

            <div className="flex items-center gap-4">
                <div className="w-44">
                    <SubmitButton processing={form.processing}>{submitLabel}</SubmitButton>
                </div>
                <Link href="/users" className="text-sm text-muted hover:text-ink">
                    Batal
                </Link>
            </div>
        </form>
    );
}
