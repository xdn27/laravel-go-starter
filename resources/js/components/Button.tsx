import { Link, type InertiaLinkProps } from '@inertiajs/react';
import type { ButtonHTMLAttributes } from 'react';

type Variant = 'primary' | 'secondary' | 'danger' | 'link' | 'danger-link';

const variants: Record<Variant, string> = {
    primary: 'rounded-md bg-ink px-4 py-2 font-medium text-on-ink hover:bg-ink-strong',
    secondary: 'rounded-md border border-line px-3 py-1.5 hover:border-ink',
    danger: 'rounded-md bg-danger-solid px-4 py-2 font-medium text-white hover:bg-danger-solid/90',
    link: 'font-medium underline underline-offset-4',
    'danger-link': 'font-medium text-danger underline underline-offset-4',
};

export function buttonClass(variant: Variant = 'primary', className = '') {
    return `inline-flex items-center justify-center gap-2 text-sm transition disabled:cursor-not-allowed disabled:opacity-60 ${variants[variant]} ${className}`;
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
}

export default function Button({ variant, className, type = 'button', ...props }: ButtonProps) {
    return <button type={type} className={buttonClass(variant, className)} {...props} />;
}

export function ButtonLink({ variant, className, ...props }: InertiaLinkProps & { variant?: Variant }) {
    return <Link className={buttonClass(variant, className)} {...props} />;
}
