import { Form, Link } from '@inertiajs/react';

import ProjectFields from '../../components/ProjectFields';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New project">
            <h1 className="text-lg font-semibold text-gray-900">New project</h1>
            <Form action="/projects" method="post" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <ProjectFields errors={errors} />
                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            >
                                Create project
                            </button>
                            <Link href="/projects" className="text-sm underline underline-offset-4">
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
