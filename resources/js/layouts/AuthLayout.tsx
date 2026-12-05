import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Alert from '../components/Alert';

interface Props {
    title: string;
    description: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { name } = usePage().props;
    const { success, error } = usePage().flash;

    return (
        <>
            <Head title={title} />

            <div className="flex min-h-screen flex-col items-center justify-center bg-canvas px-6 py-12 text-ink">
                <div className="flex w-full max-w-sm flex-col gap-8">
                    <div className="flex flex-col items-center gap-2 text-center">
                        <Link href="/" className="text-sm font-semibold tracking-tight text-brand">
                            {name}
                        </Link>
                        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                        <p className="text-sm text-muted">{description}</p>
                    </div>

                    {error && <Alert tone="error">{error}</Alert>}
                    {success && <Alert tone="success">{success}</Alert>}

                    <div className="rounded-xl border border-line bg-surface p-6 shadow-[0px_0px_1px_0px_rgba(0,0,0,0.03),0px_1px_2px_0px_rgba(0,0,0,0.06)]">
                        {children}
                    </div>
                </div>
            </div>
        </>
    );
}
