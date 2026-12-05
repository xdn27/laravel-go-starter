import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, string> = {
    401: 'Silakan masuk terlebih dahulu.',
    403: 'Anda tidak memiliki akses ke halaman ini.',
    404: 'Halaman tidak ditemukan.',
    419: 'Halaman sudah kedaluwarsa. Silakan muat ulang.',
    429: 'Terlalu banyak permintaan. Coba lagi sebentar lagi.',
    500: 'Terjadi kesalahan di server.',
    503: 'Layanan sedang dalam pemeliharaan.',
};

export default function Error({ error }: Props) {
    const title = titles[error.status] ?? 'Terjadi kesalahan.';
    const detail = error.status === 403 && error.message !== title ? error.message : null;

    return (
        <>
            <Head title={`${error.status}`} />

            <div className="flex min-h-screen flex-col items-center justify-center gap-6 bg-canvas px-6 text-ink">
                <main className="flex items-center gap-4 text-muted">
                    <span className="border-r border-line pr-4 text-lg font-medium text-ink">{error.status}</span>
                    <div className="flex flex-col gap-1 text-sm">
                        <p>{title}</p>
                        {detail && <p className="text-muted/80">{detail}</p>}
                    </div>
                </main>
                <Link href="/" className="text-sm text-muted underline underline-offset-4 hover:text-ink">
                    Kembali ke beranda
                </Link>
            </div>
        </>
    );
}
