import type { ReactNode } from 'react';

export default function Card({ children }: { children: ReactNode }) {
    return <div className="overflow-hidden rounded-xl border border-line bg-surface">{children}</div>;
}
