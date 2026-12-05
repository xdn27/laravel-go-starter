import type { User } from '../types';

const sizes = { sm: 'size-7 text-[11px]', md: 'size-9 text-xs', lg: 'size-20 text-2xl' };
const tones = ['bg-sky-600', 'bg-emerald-600', 'bg-violet-600', 'bg-amber-600', 'bg-rose-600', 'bg-teal-600'];

// Avatars live on the public disk, served at /storage. Change avatarUrl if they move to S3.
export function avatarUrl(user: Pick<User, 'avatar_path'>) {
    return user.avatar_path ? `/storage/${user.avatar_path}` : null;
}

function initials(name: string) {
    const words = name.trim().split(/\s+/);
    return ((words[0]?.[0] ?? '') + (words.length > 1 ? (words.at(-1)?.[0] ?? '') : '')).toUpperCase();
}

export default function Avatar({
    user,
    size = 'md',
}: {
    user: Pick<User, 'id' | 'name' | 'avatar_path'>;
    size?: keyof typeof sizes;
}) {
    const url = avatarUrl(user);

    if (url) {
        return <img src={url} alt="" className={`${sizes[size]} shrink-0 rounded-full object-cover`} />;
    }

    return (
        <span
            aria-hidden="true"
            className={`${sizes[size]} ${tones[user.id % tones.length]} grid shrink-0 place-items-center rounded-full font-semibold text-white`}
        >
            {initials(user.name)}
        </span>
    );
}
