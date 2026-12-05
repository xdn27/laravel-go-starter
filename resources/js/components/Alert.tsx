import type { ReactNode } from 'react';

const tones = {
    success: 'border-success-line bg-success-soft text-success',
    error: 'border-danger-line bg-danger-soft text-danger',
    warning: 'border-warning-line bg-warning-soft text-warning',
};

export default function Alert({ tone, children }: { tone: keyof typeof tones; children: ReactNode }) {
    return (
        <div
            role={tone === 'error' ? 'alert' : 'status'}
            className={`flex flex-wrap items-center justify-between gap-3 rounded-md border px-4 py-3 text-sm ${tones[tone]}`}
        >
            {children}
        </div>
    );
}
