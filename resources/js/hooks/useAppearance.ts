import { useState } from 'react';

export type Appearance = 'light' | 'dark' | 'system';

const darkQuery = () => window.matchMedia('(prefers-color-scheme: dark)');

function stored(): Appearance {
    return (localStorage.getItem('appearance') as Appearance | null) ?? 'system';
}

function apply(appearance: Appearance) {
    const dark = appearance === 'dark' || (appearance === 'system' && darkQuery().matches);
    document.documentElement.classList.toggle('dark', dark);
}

export function initializeAppearance() {
    if (typeof window === 'undefined') {
        return;
    }

    apply(stored());
    darkQuery().addEventListener('change', () => apply(stored()));
}

export function useAppearance() {
    const [appearance, setAppearance] = useState<Appearance>(() =>
        typeof window === 'undefined' ? 'system' : stored(),
    );

    function update(next: Appearance) {
        localStorage.setItem('appearance', next);
        apply(next);
        setAppearance(next);
    }

    return { appearance, update };
}
