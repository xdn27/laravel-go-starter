import { usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

interface Toast {
    id: number;
    tone: 'success' | 'error';
    message: string;
}

const tones = {
    success: 'border-success-line bg-success-soft text-success',
    error: 'border-danger-line bg-danger-soft text-danger',
};

const autoDismissMs = 6000;

export default function Toaster() {
    const { flash } = usePage();
    const [toasts, setToasts] = useState<Toast[]>([]);
    const [announcement, setAnnouncement] = useState('');
    const region = useRef<HTMLElement>(null);
    const nextId = useRef(0);

    useEffect(() => {
        const incoming: Toast[] = [];
        if (flash.success) incoming.push({ id: nextId.current++, tone: 'success', message: flash.success });
        if (flash.error) incoming.push({ id: nextId.current++, tone: 'error', message: flash.error });
        if (incoming.length === 0) return;

        setToasts((current) => [...current, ...incoming]);
        for (const toast of incoming) announce(toast.message);
    }, [flash]);

    useEffect(() => {
        const element = region.current;
        if (!element || !('showPopover' in element)) return;

        if (toasts.length > 0 && !element.matches(':popover-open')) element.showPopover();
        if (toasts.length === 0 && element.matches(':popover-open')) element.hidePopover();
    }, [toasts.length]);

    function announce(message: string) {
        const doc = document as Document & { ariaNotify?: (message: string) => void };
        if (doc.ariaNotify) {
            doc.ariaNotify(message);
        } else {
            setAnnouncement(message);
        }
    }

    function dismiss(id: number) {
        setToasts((current) => current.filter((toast) => toast.id !== id));
    }

    return (
        <>
            <section
                ref={region}
                popover="manual"
                aria-label="Notifikasi"
                className="fixed inset-auto right-4 bottom-4 m-0 flex w-[min(24rem,calc(100vw-2rem))] flex-col gap-2 overflow-visible bg-transparent p-0"
            >
                {toasts.map((toast) => (
                    <ToastItem key={toast.id} toast={toast} onDismiss={() => dismiss(toast.id)} />
                ))}
            </section>
            <div aria-live="polite" className="sr-only">
                {announcement}
            </div>
        </>
    );
}

function ToastItem({ toast, onDismiss }: { toast: Toast; onDismiss: () => void }) {
    const element = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (toast.tone === 'error') return;

        const timeout = setTimeout(() => {
            if (!element.current?.matches(':focus-within, :hover')) onDismiss();
        }, autoDismissMs);

        return () => clearTimeout(timeout);
    }, []);

    return (
        <div
            ref={element}
            className={`flex items-start justify-between gap-3 rounded-lg border px-4 py-3 text-sm shadow-lg ${tones[toast.tone]}`}
        >
            <p>{toast.message}</p>
            <button
                type="button"
                onClick={onDismiss}
                aria-label="Tutup notifikasi"
                className="-my-1 shrink-0 rounded px-1 text-lg leading-none opacity-70 hover:opacity-100"
            >
                ×
            </button>
        </div>
    );
}
