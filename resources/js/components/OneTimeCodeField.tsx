import TextField from './TextField';

interface Props {
    name?: string;
    label?: string;
    hint?: string;
    error?: string;
    autoFocus?: boolean;
}

// A single input, not six boxes: split inputs break one-time-code autofill and pasting.
export default function OneTimeCodeField({
    name = 'code',
    label = 'Kode autentikasi',
    hint = 'Masukkan 6 digit kode dari aplikasi autentikator Anda.',
    error,
    autoFocus,
}: Props) {
    return (
        <TextField
            label={label}
            name={name}
            hint={hint}
            type="text"
            inputMode="numeric"
            autoComplete="one-time-code"
            pattern="\d{6}"
            maxLength={6}
            required
            autoFocus={autoFocus}
            error={error}
            className="max-w-48 font-mono text-lg! tracking-[0.35em]"
        />
    );
}
