import { buttonClass } from './Button';

const labels: Record<string, string> = {
    google: 'Google',
    github: 'GitHub',
    microsoft: 'Microsoft',
};

export default function SocialLogin({ providers }: { providers: string[] }) {
    if (providers.length === 0) {
        return null;
    }

    return (
        <div className="flex flex-col gap-3">
            {providers.map((provider) => (
                <a
                    key={provider}
                    href={`/auth/${provider}/redirect`}
                    className={buttonClass('secondary', 'w-full py-2')}
                >
                    Lanjutkan dengan {labels[provider] ?? provider}
                </a>
            ))}
            <div className="flex items-center gap-3 text-xs text-muted">
                <span className="h-px flex-1 bg-line" />
                atau
                <span className="h-px flex-1 bg-line" />
            </div>
        </div>
    );
}
