import type { ReactNode, TdHTMLAttributes } from 'react';

import Card from './Card';

interface Props {
    columns: (string | { label: string; srOnly?: boolean })[];
    empty?: ReactNode;
    isEmpty?: boolean;
    children: ReactNode;
}

export default function Table({ columns, empty, isEmpty = false, children }: Props) {
    return (
        <Card>
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-line bg-ink/[0.02] text-muted">
                        <tr>
                            {columns.map((column, index) => {
                                const { label, srOnly } = typeof column === 'string' ? { label: column } : column;

                                return (
                                    <th key={index} scope="col" className="px-5 py-3 font-medium whitespace-nowrap">
                                        <span className={srOnly ? 'sr-only' : undefined}>{label}</span>
                                    </th>
                                );
                            })}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line-soft">
                        {isEmpty ? (
                            <tr>
                                <td colSpan={columns.length} className="px-5 py-10 text-center text-muted">
                                    {empty}
                                </td>
                            </tr>
                        ) : (
                            children
                        )}
                    </tbody>
                </table>
            </div>
        </Card>
    );
}

export function Td({ className = '', ...props }: TdHTMLAttributes<HTMLTableCellElement>) {
    return <td className={`px-5 py-3 ${className}`} {...props} />;
}
