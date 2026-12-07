import { Form, Link } from '@inertiajs/react';

import TaskFields from '../../components/TaskFields';
import AppLayout from '../../layouts/AppLayout';
import type { Project, ProjectMember } from '../../types/global';

interface Props {
    project: Project;
    members: ProjectMember[];
}

export default function Create({ project, members }: Props) {
    const tasksPath = `/projects/${project.id}/tasks`;

    return (
        <AppLayout title={`New task in ${project.name}`}>
            <h1 className="text-lg font-semibold text-gray-900">New task</h1>
            <Form action={tasksPath} method="post" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <TaskFields members={members} errors={errors} />
                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            >
                                Create task
                            </button>
                            <Link href={tasksPath} className="text-sm underline underline-offset-4">
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
