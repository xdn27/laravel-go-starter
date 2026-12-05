import { createContext, type ReactNode, useContext, useId, useRef, useState } from 'react';

import Button from './Button';

interface ConfirmOptions {
    title: string;
    description: string;
    confirmLabel: string;
    danger?: boolean;
}

type Confirm = (options: ConfirmOptions) => Promise<boolean>;

const ConfirmContext = createContext<Confirm | null>(null);

export function useConfirm() {
    const confirm = useContext(ConfirmContext);
    if (!confirm) {
        throw new Error('useConfirm must be used inside <ConfirmProvider>.');
    }

    return confirm;
}

export function ConfirmProvider({ children }: { children: ReactNode }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const resolver = useRef<((confirmed: boolean) => void) | null>(null);
    const [options, setOptions] = useState<ConfirmOptions | null>(null);
    const titleId = useId();
    const descriptionId = useId();

    const confirm: Confirm = (next) => {
        setOptions(next);
        dialog.current?.showModal();

        return new Promise((resolve) => {
            resolver.current = resolve;
        });
    };

    function onClose() {
        const element = dialog.current!;
        resolver.current?.(element.returnValue === 'confirm');
        resolver.current = null;
        element.returnValue = '';
    }

    return (
        <ConfirmContext value={confirm}>
            {children}

            <dialog
                ref={dialog}
                onClose={onClose}
                aria-labelledby={titleId}
                aria-describedby={descriptionId}
                {...({ closedby: 'any' } as object)}
                className="m-auto w-full max-w-md rounded-xl border border-line bg-surface p-6 text-ink shadow-xl backdrop:bg-black/40"
            >
                <h1 id={titleId} className="text-base font-semibold">
                    {options?.title}
                </h1>
                <p id={descriptionId} className="mt-2 text-sm text-muted">
                    {options?.description}
                </p>
                <form method="dialog" className="mt-6 flex justify-end gap-3">
                    <Button type="submit" value="cancel" variant="secondary" autoFocus>
                        Batal
                    </Button>
                    <Button type="submit" value="confirm" variant={options?.danger ? 'danger' : 'primary'}>
                        {options?.confirmLabel}
                    </Button>
                </form>
            </dialog>
        </ConfirmContext>
    );
}
