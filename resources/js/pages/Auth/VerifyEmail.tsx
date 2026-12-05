import { Form, Link } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import AuthLayout from '../../layouts/AuthLayout';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <AuthLayout
            title="Verifikasi email Anda"
            description={`Kami telah mengirimkan link verifikasi ke ${email}. Klik link tersebut untuk melanjutkan.`}
        >
            <Form action="/email/verification-notification" method="post" className="flex flex-col gap-4">
                {({ processing }) => (
                    <>
                        <SubmitButton processing={processing}>
                            {processing ? 'Mengirim…' : 'Kirim ulang link verifikasi'}
                        </SubmitButton>
                        <div className="flex items-center justify-between text-sm">
                            <Link href="/dashboard" className="text-muted underline underline-offset-4">
                                Nanti saja
                            </Link>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="text-muted underline underline-offset-4"
                            >
                                Keluar
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
