import { ButtonLink } from '../../components/Button';

import AuthLayout from '../../layouts/AuthLayout';

export default function ResetLinkExpired() {
    return (
        <AuthLayout
            title="Link tidak berlaku"
            description="Link reset kata sandi ini sudah kedaluwarsa atau sudah pernah dipakai."
        >
            <ButtonLink href="/forgot-password" className="w-full">
                Minta link baru
            </ButtonLink>
        </AuthLayout>
    );
}
