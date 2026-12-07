import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    title: string;
    description?: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { flash } = usePage();

    return (
        <>
            <Head title={title} />
            <div className="flex min-h-screen items-center justify-center bg-gray-50 px-4 text-gray-700">
                <main className="grid w-full max-w-sm gap-6 rounded-lg border border-gray-200 bg-white p-6">
                    <header className="grid gap-1">
                        <h1 className="text-lg font-semibold text-gray-900">{title}</h1>
                        {description && <p className="text-sm text-gray-500">{description}</p>}
                    </header>
                    {typeof flash.status === 'string' && (
                        <div role="status" className="text-sm font-medium text-green-700">
                            {flash.status}
                        </div>
                    )}
                    {children}
                </main>
            </div>
        </>
    );
}
