import type { ReactNode } from 'react';

import Button from './Button';

export default function SubmitButton({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <Button type="submit" disabled={processing} className="w-full">
            {children}
        </Button>
    );
}
