import { type Appearance as Mode, useAppearance } from '../../hooks/useAppearance';
import SettingsLayout, { SettingsSection } from '../../layouts/SettingsLayout';

const options: { value: Mode; label: string; description: string }[] = [
    { value: 'light', label: 'Terang', description: 'Selalu gunakan tema terang.' },
    { value: 'dark', label: 'Gelap', description: 'Selalu gunakan tema gelap.' },
    { value: 'system', label: 'Ikuti sistem', description: 'Menyesuaikan pengaturan perangkat Anda.' },
];

export default function Appearance() {
    const { appearance, update } = useAppearance();

    return (
        <SettingsLayout>
            <SettingsSection title="Tema" description="Pilihan disimpan di browser ini.">
                <fieldset className="grid gap-3 sm:grid-cols-3">
                    <legend className="sr-only">Tema</legend>
                    {options.map((option) => (
                        <label
                            key={option.value}
                            className="flex cursor-pointer flex-col gap-1 rounded-lg border border-line p-4 text-sm transition has-checked:border-ink has-checked:ring-2 has-checked:ring-ink/10"
                        >
                            <span className="flex items-center gap-2 font-medium">
                                <input
                                    type="radio"
                                    name="appearance"
                                    value={option.value}
                                    checked={appearance === option.value}
                                    onChange={() => update(option.value)}
                                    className="accent-ink"
                                />
                                {option.label}
                            </span>
                            <span className="text-muted">{option.description}</span>
                        </label>
                    ))}
                </fieldset>
            </SettingsSection>
        </SettingsLayout>
    );
}
