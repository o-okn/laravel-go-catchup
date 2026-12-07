import { Form, Link } from '@inertiajs/react';

import ProjectFields from '../../components/ProjectFields';
import AppLayout from '../../layouts/AppLayout';
import type { Project } from '../../types/global';

export default function Edit({ project }: { project: Project }) {
    return (
        <AppLayout title={`Edit ${project.name}`}>
            <h1 className="text-lg font-semibold text-gray-900">Edit project</h1>
            <Form action={`/projects/${project.id}`} method="put" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <ProjectFields project={project} errors={errors} />
                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            >
                                Save
                            </button>
                            <Link href={`/projects/${project.id}`} className="text-sm underline underline-offset-4">
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
