import { Form, Link } from '@inertiajs/react';

import TaskFields from '../../components/TaskFields';
import AppLayout from '../../layouts/AppLayout';
import type { Project, ProjectMember, Task } from '../../types/global';

interface Props {
    project: Project;
    task: Task;
    members: ProjectMember[];
}

export default function Edit({ project, task, members }: Props) {
    const taskPath = `/projects/${project.id}/tasks/${task.id}`;

    return (
        <AppLayout title={`Edit ${task.title}`}>
            <h1 className="text-lg font-semibold text-gray-900">Edit task</h1>
            <Form action={taskPath} method="put" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <TaskFields task={task} members={members} errors={errors} />
                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            >
                                Save
                            </button>
                            <Link href={taskPath} className="text-sm underline underline-offset-4">
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
