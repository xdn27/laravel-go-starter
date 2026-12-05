import type { InputHTMLAttributes, ReactNode } from 'react';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    name: string;
    error?: string;
    hint?: ReactNode;
}

export default function TextField({ label, name, error, hint, className = '', ...input }: Props) {
    const errorId = `${name}-error`;
    const hintId = `${name}-hint`;
    const describedBy = [hint && hintId, error && errorId].filter(Boolean).join(' ') || undefined;

    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={name} className="text-sm font-medium">
                {label}
            </label>
            {hint && (
                <p id={hintId} className="text-sm text-muted">
                    {hint}
                </p>
            )}
            <input
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={describedBy}
                className={`rounded-md border border-line bg-surface px-3 py-2 text-sm outline-none transition focus:border-ink focus:ring-2 focus:ring-ink/10 aria-invalid:border-danger ${className}`}
                {...input}
            />
            {error && (
                <p id={errorId} className="text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
