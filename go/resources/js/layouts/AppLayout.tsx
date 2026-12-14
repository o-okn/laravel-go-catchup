import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const { props, flash } = usePage();
    const user = props.auth.user;

    return (
        <>
            <Head title={title} />
            <div className="min-h-screen bg-gray-50 text-gray-700">
                <nav className="flex items-center justify-between gap-4 border-b border-gray-200 bg-white px-4 py-3">
                    <div className="flex items-center gap-4">
                        <Link href="/dashboard" className="font-semibold text-gray-900">
                            {props.name}
                        </Link>
                        <Link href="/projects" className="text-sm hover:text-gray-900">
                            Projects
                        </Link>
                    </div>
                    <div className="flex items-center gap-3 text-sm">
                        <span className="truncate">{user?.name}</span>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-md border border-gray-300 px-3 py-1.5 hover:bg-gray-50"
                        >
                            Log out
                        </Link>
                    </div>
                </nav>
                <main className="mx-auto grid max-w-4xl gap-4 p-4">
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
