import { router } from '@inertiajs/react';

import Card from '../../components/Card';
import AppLayout from '../../layouts/AppLayout';

interface Feature {
    name: string;
    label: string;
    description: string;
    active: boolean;
}

export default function Index({ toggles }: { toggles: Feature[] }) {
    function toggle(feature: Feature) {
        router.put(`/features/${feature.name}`, { active: !feature.active }, { preserveScroll: true });
    }

    return (
        <AppLayout title="Fitur" description="Nyalakan atau matikan fitur untuk seluruh aplikasi tanpa deploy ulang.">
            <Card>
                <ul className="divide-y divide-line-soft">
                    {toggles.map((feature) => (
                        <li key={feature.name} className="flex items-start justify-between gap-6 px-5 py-4">
                            <div className="flex flex-col gap-1 text-sm">
                                <label htmlFor={`feature-${feature.name}`} className="font-medium">
                                    {feature.label}
                                </label>
                                <p id={`feature-${feature.name}-description`} className="text-muted">
                                    {feature.description}
                                </p>
                                <code className="text-xs text-muted">{feature.name}</code>
                            </div>
                            <input
                                id={`feature-${feature.name}`}
                                type="checkbox"
                                role="switch"
                                checked={feature.active}
                                onChange={() => toggle(feature)}
                                aria-describedby={`feature-${feature.name}-description`}
                                className="mt-1 size-5 shrink-0 accent-ink"
                            />
                        </li>
                    ))}
                </ul>
            </Card>
        </AppLayout>
    );
}
