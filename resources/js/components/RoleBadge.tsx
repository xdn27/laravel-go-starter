export default function RoleBadge({ name }: { name: string }) {
    const isAdmin = name === 'admin';

    return (
        <span
            className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                isAdmin ? 'bg-brand/10 text-brand' : 'bg-ink/5 text-ink'
            }`}
        >
            {name}
        </span>
    );
}
