import { usePage } from '@inertiajs/react';

import AppLayout from '../layouts/AppLayout';

export default function Dashboard() {
    const { auth } = usePage().props;

    return (
        <AppLayout title="Dashboard">
            <h1 className="text-lg font-semibold text-gray-900">Dashboard</h1>
            <p className="text-sm">Hello, {auth.user?.name}.</p>
        </AppLayout>
    );
}
