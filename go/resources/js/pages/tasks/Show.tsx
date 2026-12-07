import { Link } from '@inertiajs/react';

import { dueDate, priorityLabel, statusLabel, statuses } from '../../components/TaskLabels';
import AppLayout from '../../layouts/AppLayout';
import type { Project, Task } from '../../types/global';

interface Props {
    project: Project;
    task: Task;
}

export default function Show({ project, task }: Props) {
    const tasksPath = `/projects/${project.id}/tasks`;
    const taskPath = `${tasksPath}/${task.id}`;

    return (
        <AppLayout title={task.title}>
            <Link href={tasksPath} className="text-sm underline underline-offset-4">
                {project.name} tasks
            </Link>
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="grid gap-1">
                    <h1 className="text-lg font-semibold text-gray-900">{task.title}</h1>
                    {task.body && <p className="text-sm whitespace-pre-line">{task.body}</p>}
                </div>
                <div className="flex items-center gap-3">
                    <Link
                        href={`${taskPath}/edit`}
                        className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
                    >
                        Edit
                    </Link>
                    <Link
                        href={taskPath}
                        method="delete"
                        as="button"
                        onBefore={() => confirm(`Delete ${task.title}?`)}
                        className="rounded-md border border-red-300 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
                    >
                        Delete
                    </Link>
                </div>
            </div>

            <div role="group" aria-label="Status" className="flex flex-wrap gap-2">
                {statuses.map((status) =>
                    status.value === task.status ? (
                        <span
                            key={status.value}
                            aria-current="true"
                            className="rounded-md border border-gray-900 bg-gray-900 px-3 py-1.5 text-sm text-white"
                        >
                            {status.label}
                        </span>
                    ) : (
                        <Link
                            key={status.value}
                            href={taskPath}
                            method="patch"
                            data={{ status: status.value }}
                            as="button"
                            preserveScroll
                            className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
                        >
                            {status.label}
                        </Link>
                    ),
                )}
            </div>

            <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-2 rounded-md border border-gray-200 bg-white p-4 text-sm">
                <dt className="font-medium text-gray-900">Status</dt>
                <dd>{statusLabel(task.status)}</dd>
                <dt className="font-medium text-gray-900">Priority</dt>
                <dd>{priorityLabel(task.priority)}</dd>
                <dt className="font-medium text-gray-900">Due</dt>
                <dd>{dueDate(task.due_at) || '—'}</dd>
                <dt className="font-medium text-gray-900">Assignee</dt>
                <dd>{task.assignee?.name ?? 'Unassigned'}</dd>
                <dt className="font-medium text-gray-900">Created by</dt>
                <dd>{task.creator?.name}</dd>
            </dl>
        </AppLayout>
    );
}
